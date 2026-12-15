#!/usr/bin/env bash
# Spielt ein Backup (Datenbank-Dump und optional Uploads) in die lokale
# Mac-Instanz ein. Lokale Datenbank und Uploads werden komplett ersetzt.
#
#   ./restore-from-backup.sh ~/Downloads/db-2026-11-29-0330.sql.gz
#   ./restore-from-backup.sh ~/Downloads/db-....sql.gz backups/uploads
#   ./restore-from-backup.sh --fetch-uploads ~/Downloads/db-....sql.gz
#
# --fetch-uploads holt die Uploads vorher per rsync vom Server (nur lesend)
# nach backups/uploads.
set -euo pipefail

cd "$(dirname "$0")"

SERVER="${SERVER:-unidentist@192.168.178.105}"
REMOTE_DIR="${REMOTE_DIR:-storyden}"

FETCH=""
if [ "${1:-}" = "--fetch-uploads" ]; then FETCH=1; shift; fi

DUMP="${1:-}"
UPLOADS="${2:-}"
if [ -n "$FETCH" ]; then UPLOADS="${UPLOADS:-backups/uploads}"; fi

if [ -z "$DUMP" ] || [ ! -f "$DUMP" ]; then
  echo "Aufruf: $0 [--fetch-uploads] <db.sql|db.sql.gz> [uploads-ordner]" >&2
  exit 1
fi

if [ -z "${DOCKERMAC:-}" ]; then . /Volumes/Martin1TB/DockerMac/env.sh; fi
docker info >/dev/null 2>&1 || dockermac_start

if [ -n "$FETCH" ]; then
  echo "0/4 Uploads vom Server holen -> $UPLOADS ..."
  mkdir -p "$UPLOADS"
  rsync -rt --delete --exclude='/semdex/' -e "ssh -o BatchMode=yes" \
    "$SERVER:$REMOTE_DIR/data/" "$UPLOADS/"
  # Uploads auf der externen Platte des Servers (externe-platte.sh).
  EXTERN_DATA=/mnt/storyden-extern/platte/storyden-data
  if ssh -o BatchMode=yes "$SERVER" "test -f $EXTERN_DATA/.storyden-volume"; then
    mkdir -p "$UPLOADS-extern"
    rsync -rt --delete -e "ssh -o BatchMode=yes" \
      "$SERVER:$EXTERN_DATA/" "$UPLOADS-extern/"
  elif [ -d "$UPLOADS-extern" ]; then
    echo "   Externe Platte am Server nicht eingehaengt, nehme den alten Stand aus $UPLOADS-extern."
  fi
fi

if [ -n "$UPLOADS" ] && [ ! -d "$UPLOADS" ]; then
  echo "Uploads-Ordner '$UPLOADS' nicht gefunden." >&2
  exit 1
fi

echo "1/4 Storyden stoppen, lokale Datenbank neu aufsetzen ..."
docker compose stop storyden >/dev/null 2>&1 || true
docker compose rm -fsv postgres >/dev/null 2>&1 || true
docker volume rm storyden-mac_postgres-data >/dev/null 2>&1 || true
docker compose up -d --wait postgres

echo "2/4 Dump einspielen ($DUMP) ..."
case "$DUMP" in
  *.gz) gzip -dc "$DUMP" ;;
  *) cat "$DUMP" ;;
esac | docker compose exec -T postgres psql -q -v ON_ERROR_STOP=1 -U storyden -d storyden >/dev/null
docker compose exec -T postgres psql -U storyden -d storyden -c "ANALYZE" >/dev/null

if [ -n "$UPLOADS" ]; then
  echo "3/4 Uploads einspielen ($UPLOADS, $(du -sh "$UPLOADS" | cut -f1)) ..."
  docker compose rm -fsv storyden >/dev/null 2>&1 || true
  docker volume rm storyden-mac_storyden-data >/dev/null 2>&1 || true
  docker compose create storyden >/dev/null 2>&1
  ROOTS=("$UPLOADS")
  if [ -d "$UPLOADS-extern" ]; then ROOTS+=("$UPLOADS-extern"); fi
  # HFS+/APFS liefern Umlaute als NFD, Storyden erwartet die NFC-Namen vom Server.
  python3 -I -c '
import os, sys, tarfile, unicodedata
with tarfile.open(fileobj=sys.stdout.buffer, mode="w|") as tar:
  for root in sys.argv[1:]:
    for dirpath, dirs, files in os.walk(root):
        rel = os.path.relpath(dirpath, root)
        if rel == ".":
            dirs[:] = [d for d in dirs if d != "semdex"]
        for name in files:
            if name in (".DS_Store", ".storyden-volume") or name.startswith("._"):
                continue
            path = os.path.join(dirpath, name)
            arc = unicodedata.normalize("NFC", os.path.normpath(os.path.join(rel, name)))
            tar.add(path, arcname=arc, recursive=False)
' "${ROOTS[@]}" \
    | docker run --rm -i -v storyden-mac_storyden-data:/data alpine \
        sh -c 'tar -xf - -C /data && chown -R 1001:65533 /data'
else
  echo "3/4 Keine Uploads angegeben, lokale Uploads bleiben wie sie sind."
fi

echo "4/4 Storyden starten ..."
docker compose up -d

echo ""
docker compose exec -T postgres psql -U storyden -d storyden -tAc \
  "select 'Accounts: ' || (select count(*) from accounts) || ', Beitraege: ' || (select count(*) from posts) || ', Assets: ' || (select count(*) from assets)"
echo "Fertig: http://localhost:8000"
