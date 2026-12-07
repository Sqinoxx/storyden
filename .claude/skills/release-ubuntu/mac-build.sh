#!/usr/bin/env bash
# Mac (8 GB RAM) build for the Ubuntu server: memory preflight, fresh Docker VM,
# clean Turbopack cache, build, and a clear diagnosis if the postcss timeout returns.
#
#   .claude/skills/release-ubuntu/mac-build.sh            # preflight + build
#   .claude/skills/release-ubuntu/mac-build.sh --check    # preflight only
#   .claude/skills/release-ubuntu/mac-build.sh --force    # build despite a failed preflight
set -uo pipefail

REPO_ROOT="$(cd "$(dirname "$0")/../../.." && pwd)"
MAX_CLAUDE=6
MAX_SWAP_MB=3500
CHECK_ONLY=0
FORCE=0
for a in "$@"; do
    case "$a" in
        --check) CHECK_ONLY=1 ;;
        --force) FORCE=1 ;;
        *) echo "Unbekannter Parameter: $a" >&2; exit 2 ;;
    esac
done

source /Volumes/Martin1TB/DockerMac/env.sh || exit 1

swap_mb() { sysctl -n vm.swapusage | awk '{gsub("M","",$6); printf "%d", $6}'; }
claude_count() { pgrep -x claude | wc -l | tr -d ' '; }

preflight() {
    local c s ok=0
    c=$(claude_count); s=$(swap_mb)
    echo "Preflight: claude-Prozesse=$c (max $MAX_CLAUDE), Mac-Swap=${s} MB (max $MAX_SWAP_MB, nach VM-Neustart)"
    [ "$c" -gt "$MAX_CLAUDE" ] && { echo "  ZU VIELE Claude-Sessions offen: andere Sessions schliessen."; ok=1; }
    [ "$s" -gt "$MAX_SWAP_MB" ] && { echo "  Mac lagert stark aus: Browser/Editoren/Sessions schliessen."; ok=1; }
    return $ok
}

echo "== Docker-VM neu starten (gibt ausgelagerten VM-Speicher frei)"
dockermac_stop >/dev/null 2>&1
sleep 3

if ! preflight; then
    if [ "$FORCE" -eq 0 ]; then
        echo "Abbruch: erst Speicher freimachen, dann erneut starten (oder --force)."
        exit 3
    fi
    echo "--force: baue trotzdem."
fi
dockermac_start >/dev/null 2>&1 || { echo "dockermac_start fehlgeschlagen" >&2; exit 1; }
[ "$CHECK_ONLY" -eq 1 ] && { echo "Preflight OK."; exit 0; }
docker info >/dev/null 2>&1 || { echo "Docker laeuft nicht" >&2; exit 1; }

echo "== Turbopack-Build-Cache loeschen (speichert sonst einen postcss-Timeout dauerhaft)"
ID=$(docker buildx du --verbose 2>/dev/null | awk '/^ID:/{id=$2} /with id "\/\/storyden\/.next\/cache"/{print id}')
[ -n "$ID" ] && docker buildx prune -f --filter "id=$ID" | tail -1

LOG="$(mktemp -t storyden-build)"
echo "== Build (Log: $LOG)"
(
    while sleep 60; do
        echo "[mem $(date +%T)] swap=$(swap_mb)MB claude=$(claude_count)"
    done
) &
MON=$!
"$REPO_ROOT/docker/compose/ubuntuserver/build-image.sh" 2>&1 | tee "$LOG"
RC=${PIPESTATUS[0]}
kill "$MON" 2>/dev/null

if [ "$RC" -ne 0 ]; then
    if grep -q "timeout while receiving message from process" "$LOG"; then
        echo ""
        echo "DIAGNOSE: postcss/Panda-Timeout = Mac hat zu wenig RAM (lagert aus)."
        echo "  Swap jetzt: $(swap_mb) MB, claude-Prozesse: $(claude_count)."
        echo "  Sessions/Programme schliessen und dieses Skript erneut starten"
        echo "  (es loescht den vergifteten Turbopack-Cache automatisch)."
    fi
    exit "$RC"
fi
grep -E "Extracted in|Compiled successfully|^Fertig" "$LOG"
