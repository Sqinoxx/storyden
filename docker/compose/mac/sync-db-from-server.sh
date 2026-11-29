#!/usr/bin/env bash
# Holt einen frischen Datenbank-Dump vom Ubuntu-Server und spielt ihn in die
# lokale Mac-Instanz ein. Die lokale Datenbank wird dabei komplett ersetzt;
# auf dem Server wird nur gelesen.
#
#   ./sync-db-from-server.sh
set -euo pipefail

cd "$(dirname "$0")"

SERVER="${SERVER:-unidentist@192.168.178.105}"
REMOTE_DIR="${REMOTE_DIR:-~/storyden}"

if [ -z "${DOCKERMAC:-}" ]; then . /Volumes/Martin1TB/DockerMac/env.sh; fi

mkdir -p backups
DUMP="backups/db-$(date +%Y-%m-%d-%H%M).sql"

echo "1/3 Dump auf dem Server erzeugen ..."
ssh "$SERVER" "cd $REMOTE_DIR && docker compose exec -T postgres pg_dump -U storyden -d storyden --no-owner --no-privileges > /tmp/storyden-mac-sync.sql"
scp "$SERVER:/tmp/storyden-mac-sync.sql" "$DUMP"
ssh "$SERVER" "rm -f /tmp/storyden-mac-sync.sql"
echo "  -> $DUMP ($(du -h "$DUMP" | cut -f1))"

echo "2/3 Lokale Datenbank neu aufsetzen ..."
docker compose stop storyden >/dev/null 2>&1 || true
docker compose rm -fsv postgres >/dev/null 2>&1 || true
docker volume rm storyden-mac_postgres-data >/dev/null 2>&1 || true
docker compose up -d --wait postgres

echo "3/3 Dump einspielen ..."
docker compose exec -T postgres psql -q -v ON_ERROR_STOP=1 -U storyden -d storyden < "$DUMP"
docker compose exec -T postgres psql -U storyden -d storyden -c "ANALYZE" >/dev/null

echo ""
echo "Fertig. Starten mit: docker compose up -d"
echo "Hinweis: Uploads/Bilder sind nicht dabei, nur die Datenbank."
