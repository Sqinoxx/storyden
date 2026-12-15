#!/usr/bin/env bash
# Mac-Gegenstueck zu copy-to-server.ps1.
#
#   ./copy-to-server.sh --image-only      # normales Code-Update
#   ./copy-to-server.sh                   # Erstinstallation inkl. .env und Daten
#   ./copy-to-server.sh --image-only --tar
#                                         # alter Weg: ganzes Image als tar
#
# Das Image geht ueber eine kleine Registry auf dem Server, die nur waehrend
# der Uebertragung laeuft und nur ueber einen SSH-Tunnel erreichbar ist. Docker
# schickt dabei nur die Schichten, die der Server noch nicht hat - meist nur
# den geaenderten Forum-Code, nicht LibreOffice, Node und Co.
#
# Danach wird automatisch aufgeraeumt: auf dem Server bleiben die neuesten
# --keep Versionen (Standard 3) zum Zurueckrollen, aeltere werden geloescht.
#
# Ohne --image-only werden .env, db.sql und data.tar.gz von hier auf den
# Server kopiert und ueberschreiben die dortigen. Fuer Updates daher IMMER
# --image-only. Startet auf dem Server nichts.
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "$0")" && pwd)"
TRANSFER="$SCRIPT_DIR/transfer"

SERVER_HOST="192.168.178.105"
SERVER_USER="unidentist"
REMOTE_DIR=""
IMAGE_ONLY=0
SKIP_IMAGE=0
USE_TAR=0
CLEANUP=1
KEEP=3
ARCH="amd64"
REPO="storyden-server"

REG_PORT=5055
REG_CONTAINER="storyden-registry"
REG_VOLUME="storyden-registry"
REG_IMAGE="registry:2"
# Adresse, unter der der Docker-Daemon in der Colima-VM den Tunnel auf dem Mac
# erreicht. Muss in colima.yaml unter docker.insecure-registries stehen.
PUSH_HOST="${STORYDEN_PUSH_HOST:-host.lima.internal:$REG_PORT}"

while [ $# -gt 0 ]; do
    case "$1" in
        --host) SERVER_HOST="$2"; shift 2 ;;
        --user) SERVER_USER="$2"; shift 2 ;;
        --remote-dir) REMOTE_DIR="$2"; shift 2 ;;
        --arch) ARCH="$2"; shift 2 ;;
        --repo) REPO="$2"; shift 2 ;;
        --keep) KEEP="$2"; shift 2 ;;
        --image-only) IMAGE_ONLY=1; shift ;;
        --skip-image) SKIP_IMAGE=1; shift ;;
        --tar) USE_TAR=1; shift ;;
        --no-cleanup) CLEANUP=0; shift ;;
        *) echo "Unbekannter Parameter: $1" >&2; exit 2 ;;
    esac
done

[ -z "$REMOTE_DIR" ] && REMOTE_DIR="/home/$SERVER_USER/storyden"
TARGET="$SERVER_USER@$SERVER_HOST"

send_file() {
    local path="$1" label="$2"
    if [ ! -f "$path" ]; then
        echo "WARNUNG: $label nicht gefunden ($path) - uebersprungen." >&2
        return 0
    fi
    echo "-> $label ($(du -h "$path" | cut -f1))"
    scp -C "$path" "$TARGET:$REMOTE_DIR/"
}

need_local_docker() {
    if [ -f /Volumes/Martin1TB/DockerMac/env.sh ] && [ -z "${DOCKERMAC:-}" ]; then
        . /Volumes/Martin1TB/DockerMac/env.sh
    fi
    if ! docker info >/dev/null 2>&1; then
        echo "Docker laeuft nicht. Starten mit:" >&2
        echo "  source /Volumes/Martin1TB/DockerMac/env.sh && dockermac_start" >&2
        exit 1
    fi
}

local_tag() {
    docker image inspect "$REPO:latest" --format '{{range .RepoTags}}{{println .}}{{end}}' \
        | sed -n "s#^$REPO:##p" | grep -v '^latest$' | sort | tail -1 || true
}

TUNNEL_PID=""
stop_transfer() {
    if [ -n "$TUNNEL_PID" ]; then
        kill "$TUNNEL_PID" 2>/dev/null || true
        TUNNEL_PID=""
    fi
    ssh "$TARGET" "docker stop $REG_CONTAINER >/dev/null 2>&1 || true"
}

push_via_registry() {
    need_local_docker

    docker image inspect "$REPO:latest" >/dev/null 2>&1 \
        || { echo "$REPO:latest fehlt lokal - erst ./build-image.sh ausfuehren." >&2; exit 1; }

    if ! docker info --format '{{json .RegistryConfig.IndexConfigs}}' | grep -q "\"$PUSH_HOST\""; then
        echo "Docker erlaubt keinen Push an $PUSH_HOST." >&2
        echo "In \$COLIMA_HOME/default/colima.yaml eintragen und VM neu starten:" >&2
        echo "  docker:" >&2
        echo "    insecure-registries:" >&2
        echo "      - $PUSH_HOST" >&2
        echo "  (dockermac_stop && dockermac_start)" >&2
        echo "Oder der alte Weg: ./build-image.sh --save-tar && $0 --tar ..." >&2
        exit 1
    fi

    local tag
    tag="$(local_tag)"
    [ -z "$tag" ] && tag="$(date +%Y-%m-%d)-manuell"
    echo "Image: $REPO:latest = $REPO:$tag"

    echo "Registry auf dem Server starten ..."
    ssh "$TARGET" "docker start $REG_CONTAINER >/dev/null 2>&1 || docker run -d --name $REG_CONTAINER \
        -p 127.0.0.1:$REG_PORT:5000 -v $REG_VOLUME:/var/lib/registry $REG_IMAGE >/dev/null"
    trap stop_transfer EXIT

    ssh -N -o ExitOnForwardFailure=yes -o ServerAliveInterval=15 \
        -L "127.0.0.1:$REG_PORT:127.0.0.1:$REG_PORT" "$TARGET" &
    TUNNEL_PID=$!

    local i
    for i in $(seq 1 30); do
        curl -sf -o /dev/null "http://127.0.0.1:$REG_PORT/v2/" && break
        kill -0 "$TUNNEL_PID" 2>/dev/null \
            || { echo "SSH-Tunnel konnte nicht aufgebaut werden (Port $REG_PORT belegt?)." >&2; exit 1; }
        [ "$i" -eq 30 ] && { echo "Registry ueber den Tunnel nicht erreichbar." >&2; exit 1; }
        sleep 1
    done

    local started push_ref remote_ref
    started=$(date +%s)
    push_ref="$PUSH_HOST/$REPO:release"
    remote_ref="127.0.0.1:$REG_PORT/$REPO:release"

    echo "Uebertrage nur geaenderte Schichten ..."
    docker tag "$REPO:latest" "$push_ref"
    if ! docker push -q "$push_ref" >/dev/null; then
        docker rmi "$push_ref" >/dev/null 2>&1 || true
        echo "Push fehlgeschlagen." >&2
        exit 1
    fi
    docker rmi "$push_ref" >/dev/null

    echo "Server holt das Image aus der Registry ..."
    ssh "$TARGET" "set -e
        docker pull -q $remote_ref >/dev/null
        docker tag $remote_ref $REPO:$tag
        docker tag $remote_ref $REPO:latest
        docker rmi $remote_ref >/dev/null"

    stop_transfer
    trap - EXIT
    printf "Image uebertragen in %ds: %s:latest und %s:%s\n" \
        $(( $(date +%s) - started )) "$REPO" "$REPO" "$tag"
}

push_via_tar() {
    local tar="$TRANSFER/storyden-$ARCH.tar"
    [ -f "$tar" ] || { echo "$tar fehlt - erst ./build-image.sh --save-tar ausfuehren." >&2; exit 1; }
    send_file "$tar" "storyden-$ARCH.tar"

    echo ""
    echo "Lade Image auf dem Server (dauert 1-3 Minuten) ..."
    ssh "$TARGET" "docker load -i '$REMOTE_DIR/storyden-$ARCH.tar'"
}

cleanup_server() {
    echo ""
    echo "Aufraeumen auf dem Server (behalte die neuesten $KEEP Versionen) ..."
    ssh "$TARGET" "REPO='$REPO' KEEP='$KEEP' DIR='$REMOTE_DIR' REG_VOLUME='$REG_VOLUME' REG_IMAGE='$REG_IMAGE' bash -s" <<'EOF'
set -u
if docker volume inspect "$REG_VOLUME" >/dev/null 2>&1; then
    docker run --rm -v "$REG_VOLUME:/var/lib/registry" "$REG_IMAGE" \
        garbage-collect --delete-untagged /etc/docker/registry/config.yml >/dev/null 2>&1 \
        || echo "  WARNUNG: alte Registry-Schichten konnten nicht geloescht werden"
fi

in_use=" $(docker ps --format '{{.Image}}' | tr '\n' ' ') "
removed=0
for t in $(docker images "$REPO" --format '{{.CreatedAt}}|{{.Tag}}' | sort -r | cut -d'|' -f2 \
        | grep -vE '^(latest|<none>)$' | tail -n +$((KEEP + 1))); do
    case "$in_use" in *" $REPO:$t "*) continue ;; esac
    docker rmi "$REPO:$t" >/dev/null 2>&1 && removed=$((removed + 1))
done
docker image prune -f >/dev/null
rm -f "$DIR"/storyden-*.tar

echo "  $removed alte Versionen entfernt, behalten:"
docker images "$REPO" --format '{{.CreatedAt}}|{{.Tag}}' | sort -r | cut -d'|' -f2 | sed 's/^/    /'
echo "  Platz: $(df -h / | awk 'NR==2 {print $4 " frei"}')"
EOF
}

echo "Ziel: $TARGET : $REMOTE_DIR"
echo ""

ssh "$TARGET" "mkdir -p '$REMOTE_DIR'"

if [ "$IMAGE_ONLY" -eq 0 ]; then
    for f in docker-compose.yml Caddyfile backup.sh restore-db.sh menu.sh watchdog.sh externe-platte.sh offsite-sync.sh ddns-config.example.json .env; do
        send_file "$SCRIPT_DIR/$f" "$f"
    done
    send_file "$TRANSFER/db.sql" "db.sql"
    send_file "$TRANSFER/data.tar.gz" "data.tar.gz"
fi

if [ "$SKIP_IMAGE" -eq 0 ]; then
    if [ "$USE_TAR" -eq 1 ]; then
        push_via_tar
    else
        push_via_registry
    fi
    if [ "$CLEANUP" -eq 1 ]; then
        cleanup_server
    fi
fi

if [ "$IMAGE_ONLY" -eq 0 ]; then
    ssh "$TARGET" "chmod 600 '$REMOTE_DIR/.env' 2>/dev/null; chmod +x '$REMOTE_DIR'/*.sh 2>/dev/null; true"
fi

echo ""
echo "Uebertragung fertig."
echo ""
if [ "$IMAGE_ONLY" -eq 1 ]; then
    echo "Naechster Schritt (nach dem Backup!):"
    echo "  ssh $TARGET 'cd $REMOTE_DIR && docker compose up -d'"
else
    echo "Naechste Schritte auf dem Server: siehe Anleitung.md"
fi
