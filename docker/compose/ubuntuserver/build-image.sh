#!/usr/bin/env bash
# Mac-Gegenstueck zu build-image.ps1: baut das Storyden-Fullstack-Image fuer
# den Ubuntu-Server. Zum Server kommt es danach mit ./copy-to-server.sh, das nur
# die geaenderten Schichten uebertraegt.
#
#   ./build-image.sh                       # linux/amd64 fuer den Server
#   ./build-image.sh --save-tar            # zusaetzlich transfer/*.tar fuer
#                                          # copy-to-server.sh --tar (alter Weg)
#   ./build-image.sh --platform linux/arm64 --repo storyden-mac
#                                          # natives Mac-Image, siehe ../mac/
#
# Nach dem Build wird lokal aufgeraeumt: aeltere Tags von --repo, verwaiste
# Images und Build-Cache ueber DOCKER_CACHE_MAX (Standard 15gb). Abschalten
# mit --no-cleanup.
#
# Voraussetzung: Docker-VM laeuft (siehe ../mac/README.md):
#   source /Volumes/Martin1TB/DockerMac/env.sh && dockermac_start
#
# Go und Next.js laufen nativ auf arm64 und erzeugen plattformneutralen Output
# (Go cross-compiliert). Nur die Runtime-Stage (apk add) laeuft fuer amd64
# unter Rosetta. Der Go-Teil wird vorab separat gebaut, weil Go und Next.js
# parallel mehr RAM brauchen, als die VM hat.
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "$0")" && pwd)"
REPO_ROOT="$(cd "$SCRIPT_DIR/../../.." && pwd)"

PLATFORM="linux/amd64"
REPO="storyden-server"
TAG="$(date +%Y-%m-%d)"
SAVE_TAR=0
CLEANUP=1

while [ $# -gt 0 ]; do
    case "$1" in
        --platform) PLATFORM="$2"; shift 2 ;;
        --repo) REPO="$2"; shift 2 ;;
        --tag) TAG="$2"; shift 2 ;;
        --save-tar) SAVE_TAR=1; shift ;;
        --skip-save) SAVE_TAR=0; shift ;;
        --no-cleanup) CLEANUP=0; shift ;;
        *) echo "Unbekannter Parameter: $1" >&2; exit 2 ;;
    esac
done

if [ -f /Volumes/Martin1TB/DockerMac/env.sh ] && [ -z "${DOCKERMAC:-}" ]; then
    . /Volumes/Martin1TB/DockerMac/env.sh
fi

if ! docker info >/dev/null 2>&1; then
    echo "Docker laeuft nicht. Starten mit:" >&2
    echo "  source /Volumes/Martin1TB/DockerMac/env.sh && dockermac_start" >&2
    exit 1
fi

. "$REPO_ROOT/docker/compose/get-build-info.sh"
get_build_info "$REPO_ROOT"
TAG="$TAG-b$BUILD_NUMBER"

ARCH="${PLATFORM#linux/}"
OUT_DIR="$SCRIPT_DIR/transfer"
TAR_PATH="$OUT_DIR/storyden-$ARCH.tar"
mkdir -p "$OUT_DIR"

echo "Projekt-Root : $REPO_ROOT"
echo "Build        : $BUILD_NUMBER ($BUILD_COMMIT, $BUILD_DATE)"
echo "Plattform    : $PLATFORM"
echo "Tags         : $REPO:latest, $REPO:$TAG"
echo ""

STARTED=$(date +%s)

echo "1/2 Go-API vorbauen ..."
docker buildx build \
    --platform "$PLATFORM" \
    --provenance=false \
    --sbom=false \
    --target api-builder \
    -f "$REPO_ROOT/docker/all/Dockerfile" \
    "$REPO_ROOT"

# provenance/sbom aus: sonst landet ein Attestation-Manifest im Image und
# "docker load" auf dem Server bricht mit "does not support loading
# multi-platform images" ab.
echo ""
echo "2/2 Komplettes Image bauen ..."
docker buildx build \
    --platform "$PLATFORM" \
    --provenance=false \
    --sbom=false \
    --build-arg "BUILD_NUMBER=$BUILD_NUMBER" \
    --build-arg "BUILD_COMMIT=$BUILD_COMMIT" \
    --build-arg "BUILD_DATE=$BUILD_DATE" \
    -t "$REPO:latest" \
    -t "$REPO:$TAG" \
    -f "$REPO_ROOT/docker/all/Dockerfile" \
    --load \
    "$REPO_ROOT"

ELAPSED=$(( $(date +%s) - STARTED ))
echo ""
printf "Build fertig in %02d:%02d min\n" $((ELAPSED / 60)) $((ELAPSED % 60))

cleanup_local() {
    echo ""
    echo "Aufraeumen (aeltere $REPO-Tags, verwaiste Images, Build-Cache ueber ${DOCKER_CACHE_MAX:-15gb}) ..."
    local t removed=0
    for t in $(docker images "$REPO" --format '{{.Tag}}'); do
        case "$t" in latest|"$TAG"|"<none>") continue ;; esac
        docker rmi "$REPO:$t" >/dev/null 2>&1 && removed=$((removed + 1))
    done
    docker image prune -f >/dev/null
    docker buildx prune -f --max-used-space "${DOCKER_CACHE_MAX:-15gb}" >/dev/null 2>&1 || true
    echo "  $removed alte Tags entfernt."
    docker system df --format '  {{.Type}}: {{.Size}}' 2>/dev/null | head -4 || true
}

[ "$CLEANUP" -eq 1 ] && cleanup_local

if [ "$SAVE_TAR" -eq 1 ]; then
    echo "Schreibe $TAR_PATH ..."
    docker save "$REPO:latest" "$REPO:$TAG" -o "$TAR_PATH"
    echo ""
    echo "Fertig: $TAR_PATH ($(du -h "$TAR_PATH" | cut -f1))"
    echo "Weiter mit: ./copy-to-server.sh --image-only --tar"
    exit 0
fi

# Ein liegengebliebenes tar wuerde mit --tar sonst eine alte Version ausrollen.
rm -f "$TAR_PATH"

[ "$PLATFORM" = "linux/amd64" ] && echo "Weiter mit: ./copy-to-server.sh --image-only"
exit 0
