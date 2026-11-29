#!/usr/bin/env bash
# Baut das lokale Mac-Image aus dem aktuellen Arbeitsstand (auch ohne Commit)
# neu und startet Storyden damit. Datenbank und Uploads bleiben erhalten.
#
#   ./rebuild.sh
#   KEEP_IMAGES=5 ./rebuild.sh     # mehr alte Images zum Zurueckrollen behalten
set -euo pipefail

cd "$(dirname "$0")"

KEEP_IMAGES="${KEEP_IMAGES:-3}"

if [ -z "${DOCKERMAC:-}" ]; then . /Volumes/Martin1TB/DockerMac/env.sh; fi
docker info >/dev/null 2>&1 || dockermac_start

STARTED=$(date +%s)

../ubuntuserver/build-image.sh --platform linux/arm64 --repo storyden-mac --skip-save

echo ""
echo "Storyden mit neuem Image starten ..."
docker compose up -d postgres storyden

echo -n "Warte auf http://localhost:8000"
for _ in $(seq 1 60); do
  if curl -sf -o /dev/null http://localhost:8000/api/version; then
    echo " - bereit."
    break
  fi
  if [ "$(docker compose ps -a --format '{{.State}}' storyden)" = "exited" ]; then
    echo "" >&2
    echo "Container ist abgestuerzt:" >&2
    docker compose logs --tail 40 storyden >&2
    exit 1
  fi
  echo -n "."
  sleep 2
done

if ! curl -sf -o /dev/null http://localhost:8000/api/version; then
  echo "" >&2
  echo "Storyden antwortet nach 2 min nicht. Logs:" >&2
  docker compose logs --tail 40 storyden >&2
  exit 1
fi

docker images storyden-mac --format '{{.Tag}}' | grep -v '^latest$' | sort -r \
  | tail -n +"$((KEEP_IMAGES + 1))" | while read -r tag; do
      docker rmi "storyden-mac:$tag" >/dev/null 2>&1 || true
    done
docker image prune -f >/dev/null

ELAPSED=$(( $(date +%s) - STARTED ))
echo ""
printf "Fertig in %02d:%02d min: http://localhost:8000\n" $((ELAPSED / 60)) $((ELAPSED % 60))
echo "Logs: docker compose logs -f storyden"
