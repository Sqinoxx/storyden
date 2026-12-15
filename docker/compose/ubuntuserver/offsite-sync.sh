#!/usr/bin/env bash
# Kopiert die neuesten Backups auf einen anderen Rechner (z.B. Nextcloud am Pi).
# Dort liegen immer nur die zwei neuesten Datenbank-Dumps und ein Spiegel der
# Uploads, die aeltere Historie bleibt auf dem Server (siehe backup.sh).
#
# Manuell:  bash offsite-sync.sh
# Taeglich nach backup.sh (crontab -e als unidentist):
#   45 3 * * * cd /home/unidentist/storyden && bash offsite-sync.sh >> offsite.log 2>&1
#
# Einrichtung siehe Anleitung.md, Abschnitt "Backups woanders ablegen".
set -euo pipefail

cd "$(dirname "$0")"

OFFSITE_HOST="${OFFSITE_HOST:-pi@192.168.178.30}"
OFFSITE_KEY="${OFFSITE_KEY:-$HOME/.ssh/offsite_backup}"
OFFSITE_KEEP="${OFFSITE_KEEP:-2}"
BACKUP_DIR="${BACKUP_DIR:-./backups}"

SSH="ssh -i $OFFSITE_KEY -o BatchMode=yes -o ConnectTimeout=15"

mapfile -t NEWEST < <(ls -1 "$BACKUP_DIR" | grep -E '^db-.*\.sql\.gz$' | sort -r | head -n "$OFFSITE_KEEP")
if [ "${#NEWEST[@]}" -eq 0 ]; then
  echo "Keine Dumps in $BACKUP_DIR gefunden" >&2
  exit 1
fi

INCLUDES=()
for f in "${NEWEST[@]}"; do INCLUDES+=("--include=$f"); done

rsync -rt --chmod=D755,F644 -e "$SSH" \
  --delete --delete-excluded "${INCLUDES[@]}" --exclude='*' \
  "$BACKUP_DIR/" "$OFFSITE_HOST:db/"

# semdex ist der KI-Suchindex: fuer uns nicht lesbar, wird aus der Datenbank neu aufgebaut.
rsync -rt --chmod=D755,F644 -e "$SSH" --delete --exclude='/semdex/' \
  ./data/ "$OFFSITE_HOST:uploads/"

# Uploads auf der externen Platte (externe-platte.sh). Nur wenn sie steckt,
# sonst wuerde --delete den Spiegel leeren.
EXTERN_DATA="${EXTERN_MOUNT:-/mnt/storyden-extern}/platte/storyden-data"
if [ -f "$EXTERN_DATA/.storyden-volume" ]; then
  rsync -rt --chmod=D755,F644 -e "$SSH" --delete \
    "$EXTERN_DATA/" "$OFFSITE_HOST:uploads-extern/"
  echo "$(date '+%F %T') Offsite-Kopie fertig: ${NEWEST[*]} + uploads + uploads-extern -> $OFFSITE_HOST"
elif grep -qE '^EXTERN_DISK=on' .env 2>/dev/null; then
  echo "$(date '+%F %T') WARNUNG: externe Platte nicht eingehaengt, uploads-extern nicht gesichert" >&2
  echo "$(date '+%F %T') Offsite-Kopie fertig: ${NEWEST[*]} + uploads -> $OFFSITE_HOST"
else
  echo "$(date '+%F %T') Offsite-Kopie fertig: ${NEWEST[*]} + uploads -> $OFFSITE_HOST"
fi
