#!/usr/bin/env bash
# Externe Festplatte als zusaetzlichen Upload-Speicher einrichten.
#
#   sudo bash externe-platte.sh liste                 # angeschlossene Platten zeigen
#   sudo bash externe-platte.sh einrichten /dev/sdb   # Platte einbinden (fragt vor dem Formatieren)
#   sudo bash externe-platte.sh status                # eingehaengt? wie voll?
#   sudo bash externe-platte.sh auswerfen             # sicher aushaengen, bevor man sie absteckt
#
# Was "einrichten" macht:
#   - nutzt eine vorhandene ext4/xfs/btrfs-Partition oder formatiert die Platte
#     (nur nach Bestaetigung) als ext4
#   - traegt sie per UUID mit "nofail" in /etc/fstab ein: fehlt die Platte
#     beim Booten, startet der Server trotzdem
#   - haengt sie unter /mnt/storyden-extern ein und legt darin
#     storyden-data/.storyden-volume an. Nur mit dieser Datei schreibt Storyden
#     auf die Platte - steckt sie nicht, landet nichts im leeren Ordner auf der
#     internen Platte
#   - setzt EXTERN_DISK=on in .env, damit der Watchdog warnt, wenn sie fehlt
#
# Danach gehen neue Uploads auf die externe Platte, solange dort mindestens
# ASSET_STORAGE_MIN_FREE_GB (Default 20) frei sind. Vorhandene Dateien bleiben,
# wo sie sind; Storyden findet sie auf beiden Platten.
set -euo pipefail

cd "$(dirname "$0")"

MOUNT="${EXTERN_MOUNT:-/mnt/storyden-extern}"
DATA="$MOUNT/storyden-data"
MARKER="$DATA/.storyden-volume"
LABEL="storyden-extern"
APP_UID=1001

die() { echo "Fehler: $*" >&2; exit 1; }

need_root() {
  [ "$(id -u)" -eq 0 ] || die "bitte mit sudo starten: sudo bash $0 $*"
}

confirm() {
  local word="$1" reply
  read -rp "Zum Bestaetigen '$word' eingeben: " reply
  [ "$reply" = "$word" ]
}

root_disk() {
  local src
  src="$(findmnt -no SOURCE /)"
  lsblk -no PKNAME "$src" 2>/dev/null | head -n1
}

set_env() {
  local key="$1" value="$2" owner
  [ -f .env ] || touch .env
  owner="$(stat -c %u:%g . )"
  if grep -qE "^$key=" .env; then
    sed -i "s|^$key=.*|$key=$value|" .env
  else
    printf '%s=%s\n' "$key" "$value" >> .env
  fi
  chown "$owner" .env
}

cmd_liste() {
  echo "Angeschlossene Platten (die Systemplatte ist /dev/$(root_disk)):"
  echo
  lsblk -o NAME,SIZE,TRAN,MODEL,FSTYPE,LABEL,MOUNTPOINTS
  echo
  echo "Einrichten mit z. B.: sudo bash $0 einrichten /dev/sdb"
}

first_partition() {
  lsblk -lnpo NAME,TYPE "$1" | awk '$2 == "part" { print $1; exit }'
}

format_disk() {
  local dev="$1"
  {
    echo
    echo "ACHTUNG: $dev wird komplett geloescht und als ext4 formatiert."
    lsblk -o NAME,SIZE,MODEL,FSTYPE,LABEL "$dev"
  } >&2
  confirm "FORMATIEREN" || die "abgebrochen"

  wipefs -a "$dev" >/dev/null
  parted -s "$dev" mklabel gpt mkpart "$LABEL" ext4 0% 100%
  udevadm settle
  local part
  part="$(first_partition "$dev")"
  [ -n "$part" ] || die "keine Partition auf $dev nach dem Partitionieren"
  # -m 0: keine fuer root reservierten Bloecke, es ist eine reine Datenplatte.
  mkfs.ext4 -F -q -m 0 -L "$LABEL" "$part"
  udevadm settle
  echo "$part"
}

cmd_einrichten() {
  need_root einrichten "$@"
  local dev="${1:-}"
  [ -n "$dev" ] || die "welche Platte? z. B. sudo bash $0 einrichten /dev/sdb (siehe: $0 liste)"
  [ -b "$dev" ] || die "$dev ist kein Laufwerk"

  local disk
  if [ "$(lsblk -no TYPE "$dev" | head -n1)" = "part" ]; then
    disk="$(lsblk -no PKNAME "$dev" | head -n1)"
  else
    disk="$(basename "$dev")"
  fi
  [ "$disk" != "$(root_disk)" ] || die "$dev ist die Systemplatte"

  if findmnt -rno TARGET "$MOUNT" >/dev/null; then
    die "unter $MOUNT ist schon etwas eingehaengt (siehe: $0 status)"
  fi
  if lsblk -no MOUNTPOINTS "$dev" | grep -q .; then
    die "$dev ist schon eingehaengt, erst aushaengen (umount)"
  fi

  local part fstype
  if [ "$(lsblk -no TYPE "$dev" | head -n1)" = "part" ]; then
    part="$dev"
  else
    part="$(first_partition "$dev")"
    [ -n "$part" ] || part="$dev"
  fi
  fstype="$(blkid -s TYPE -o value "$part" 2>/dev/null || true)"

  case "$fstype" in
    ext4|xfs|btrfs)
      echo "Nutze vorhandenes $fstype auf $part, nichts wird geloescht."
      ;;
    *)
      echo "$part hat ${fstype:-kein Dateisystem}. Storyden braucht Linux-Rechte (ext4, xfs oder btrfs);"
      echo "NTFS, exFAT und FAT gehen nicht."
      part="$(format_disk "/dev/$disk")"
      fstype=ext4
      ;;
  esac

  local uuid
  uuid="$(blkid -s UUID -o value "$part")"
  [ -n "$uuid" ] || die "keine UUID fuer $part gefunden"

  cp /etc/fstab "/etc/fstab.bak-$(date +%F-%H%M%S)"
  sed -i "\\|[[:space:]]$MOUNT[[:space:]]|d" /etc/fstab
  printf 'UUID=%s %s %s defaults,nofail,noatime,x-systemd.device-timeout=10s 0 2\n' \
    "$uuid" "$MOUNT" "$fstype" >> /etc/fstab
  systemctl daemon-reload

  mkdir -p "$MOUNT"
  mount "$MOUNT"

  mkdir -p "$DATA"
  touch "$MARKER"
  chown -R "$APP_UID:$APP_UID" "$DATA"

  set_env EXTERN_DISK on

  echo
  echo "Eingehaengt:"
  df -h "$MOUNT"

  if command -v docker >/dev/null 2>&1 && [ -f docker-compose.yml ]; then
    echo
    echo "Container uebernehmen die Platte ..."
    docker compose up -d storyden watchdog
    if ! docker compose exec -T storyden test -f /storyden/extern/storyden-data/.storyden-volume 2>/dev/null; then
      docker compose up -d --force-recreate storyden watchdog
    fi
    if docker compose exec -T storyden test -f /storyden/extern/storyden-data/.storyden-volume 2>/dev/null; then
      echo "Storyden sieht die Platte. Neue Uploads landen ab jetzt dort."
    else
      echo "Storyden sieht die Platte noch nicht: docker-compose.yml aktuell? (Mount /storyden/extern)"
    fi
  fi
}

cmd_status() {
  echo "Interne Platte (./data):"
  df -h ./data 2>/dev/null || df -h /
  echo
  if findmnt -rno TARGET "$MOUNT" >/dev/null; then
    echo "Externe Platte ($MOUNT):"
    df -h "$MOUNT"
    if [ -f "$MARKER" ]; then
      echo "Als Storyden-Speicher markiert, wird genutzt."
      echo "Dateien darauf: $(find "$DATA" -type f ! -name .storyden-volume 2>/dev/null | wc -l)"
    else
      echo "Eingehaengt, aber ohne $MARKER: wird nicht genutzt."
    fi
  elif grep -qE "[[:space:]]$MOUNT[[:space:]]" /etc/fstab 2>/dev/null; then
    echo "Externe Platte ist eingetragen, aber NICHT eingehaengt."
    echo "Angesteckt? Dann: sudo mount $MOUNT"
  else
    echo "Keine externe Platte eingerichtet."
  fi
}

cmd_auswerfen() {
  need_root auswerfen
  findmnt -rno TARGET "$MOUNT" >/dev/null || die "unter $MOUNT ist nichts eingehaengt"
  echo "Dateien auf der externen Platte sind danach im Forum nicht abrufbar,"
  echo "bis sie wieder steckt (sudo mount $MOUNT). Neue Uploads gehen solange auf die interne Platte."
  confirm "AUSWERFEN" || die "abgebrochen"
  sync
  umount "$MOUNT"
  echo "Ausgehaengt, die Platte kann jetzt abgesteckt werden."
}

case "${1:-}" in
  liste) cmd_liste ;;
  einrichten) shift; cmd_einrichten "$@" ;;
  status) cmd_status ;;
  auswerfen) cmd_auswerfen ;;
  *)
    sed -n '2,8p' "$0" | sed 's/^# \{0,1\}//'
    exit 1
    ;;
esac
