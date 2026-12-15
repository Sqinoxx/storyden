#!/usr/bin/env bash
# Sichert Datenbank und hochgeladene Dateien.
#
# Uploads landen als Ordner backups/assets-<stempel>/. Unveraenderte Dateien
# sind Hardlinks auf die vorige Sicherung: jeder Ordner ist vollstaendig,
# Platz kosten aber nur neue Dateien.
#
# Manuell:  bash backup.sh
# Taeglich per cron (crontab -e), 03:30 Uhr:
#   30 3 * * * cd /home/unidentist/storyden && bash backup.sh >> backup.log 2>&1
set -euo pipefail

cd "$(dirname "$0")"

BACKUP_DIR="${BACKUP_DIR:-./backups}"
KEEP_DAYS="${KEEP_DAYS:-14}"
STAMP="$(date +%F-%H%M)"

mkdir -p "$BACKUP_DIR"

# shellcheck disable=SC1091
POSTGRES_USER="$(grep -E '^POSTGRES_USER=' .env | cut -d= -f2- | tr -d '\r')"
POSTGRES_DB="$(grep -E '^POSTGRES_DB=' .env | cut -d= -f2- | tr -d '\r')"

docker compose exec -T postgres \
  pg_dump -U "${POSTGRES_USER:-storyden}" "${POSTGRES_DB:-storyden}" \
  | gzip > "$BACKUP_DIR/db-$STAMP.sql.gz.partial"
mv "$BACKUP_DIR/db-$STAMP.sql.gz.partial" "$BACKUP_DIR/db-$STAMP.sql.gz"

# Nur die interne Platte. Die externe (externe-platte.sh) wird von
# offsite-sync.sh gespiegelt.
SNAP="$BACKUP_DIR/assets-$STAMP"
rm -rf "$SNAP" "$BACKUP_DIR"/assets-*.partial
PREV="$(find "$BACKUP_DIR" -mindepth 1 -maxdepth 1 -type d -name 'assets-*' | sort | tail -n 1)"

LINK_DEST=()
[ -n "$PREV" ] && LINK_DEST=(--link-dest="$(realpath "$PREV")")

# 24 = Datei waehrend des Laufs geloescht, die Sicherung ist trotzdem gueltig.
rc=0
ionice -c2 -n7 rsync -a "${LINK_DEST[@]}" ./data/ "$SNAP.partial/" || rc=$?
if [ "$rc" -ne 0 ] && [ "$rc" -ne 24 ]; then
  echo "rsync der Uploads fehlgeschlagen (Code $rc)" >&2
  exit "$rc"
fi
mv "$SNAP.partial" "$SNAP"
touch "$SNAP"

find "$BACKUP_DIR" -maxdepth 1 -type f -name '*.gz' -mtime "+$KEEP_DAYS" -delete
find "$BACKUP_DIR" -mindepth 1 -maxdepth 1 -type d -name 'assets-*' -mtime "+$KEEP_DAYS" -exec rm -rf {} +

FILES="$(find "$SNAP" -type f | wc -l)"
NEW="$(find "$SNAP" -type f -links 1 | wc -l)"
echo "Backup fertig: $BACKUP_DIR/db-$STAMP.sql.gz, $SNAP/ ($FILES Dateien, $NEW neu)"
