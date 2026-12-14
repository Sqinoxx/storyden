#!/usr/bin/env bash
# Mac-Gegenstueck zu copy-to-server.ps1.
#
#   ./copy-to-server.sh --image-only      # normales Code-Update
#   ./copy-to-server.sh                   # Erstinstallation inkl. .env und Daten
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
ARCH="amd64"

while [ $# -gt 0 ]; do
    case "$1" in
        --host) SERVER_HOST="$2"; shift 2 ;;
        --user) SERVER_USER="$2"; shift 2 ;;
        --remote-dir) REMOTE_DIR="$2"; shift 2 ;;
        --arch) ARCH="$2"; shift 2 ;;
        --image-only) IMAGE_ONLY=1; shift ;;
        --skip-image) SKIP_IMAGE=1; shift ;;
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

echo "Ziel: $TARGET : $REMOTE_DIR"
echo ""

ssh "$TARGET" "mkdir -p '$REMOTE_DIR'"

if [ "$IMAGE_ONLY" -eq 0 ]; then
    for f in docker-compose.yml Caddyfile backup.sh restore-db.sh menu.sh watchdog.sh ddns-config.example.json .env; do
        send_file "$SCRIPT_DIR/$f" "$f"
    done
    send_file "$TRANSFER/db.sql" "db.sql"
    send_file "$TRANSFER/data.tar.gz" "data.tar.gz"
fi

if [ "$SKIP_IMAGE" -eq 0 ]; then
    TAR="$TRANSFER/storyden-$ARCH.tar"
    [ -f "$TAR" ] || { echo "$TAR fehlt - erst ./build-image.sh ausfuehren." >&2; exit 1; }
    send_file "$TAR" "storyden-$ARCH.tar"

    echo ""
    echo "Lade Image auf dem Server (dauert 1-3 Minuten) ..."
    ssh "$TARGET" "docker load -i '$REMOTE_DIR/storyden-$ARCH.tar'"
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
