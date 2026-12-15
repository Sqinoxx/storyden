#!/usr/bin/env bash
# Externe Festplatte als zusaetzlichen Upload-Speicher einrichten.
#
#   sudo bash externe-platte.sh liste                 # angeschlossene Platten zeigen
#   sudo bash externe-platte.sh einrichten /dev/sdb   # Platte einbinden (fragt vor dem Formatieren)
#   sudo bash externe-platte.sh status                # eingehaengt? wie voll?
#   sudo bash externe-platte.sh auswerfen             # sicher aushaengen, bevor man sie absteckt
#   sudo bash externe-platte.sh einhaengen            # nach dem Wiederanstecken
#
# Was "einrichten" macht:
#   - nutzt eine vorhandene ext4/xfs/btrfs-Partition oder formatiert die Platte
#     (nur nach Bestaetigung) als ext4
#   - traegt sie per UUID mit "nofail" in /etc/fstab ein: fehlt die Platte
#     beim Booten, startet der Server trotzdem
#   - haengt sie unter /mnt/storyden-extern/platte ein und legt darin
#     storyden-data/.storyden-volume an. Nur mit dieser Datei schreibt Storyden
#     auf die Platte - steckt sie nicht, landet nichts im leeren Ordner auf der
#     internen Platte
#   - setzt EXTERN_DISK=on in .env, damit der Watchdog warnt, wenn sie fehlt
#
# Die Container binden /mnt/storyden-extern ein, die Platte haengt eine Ebene
# tiefer. So kommt das Ein- und Aushaengen per Mount-Propagation in den
# Containern an, und "auswerfen" haengt sie wirklich ueberall aus.
#
# Danach gehen neue Uploads auf die externe Platte, solange dort mindestens
# ASSET_STORAGE_MIN_FREE_GB (Default 20) frei sind. Vorhandene Dateien bleiben,
# wo sie sind; Storyden findet sie auf beiden Platten.
set -euo pipefail

cd "$(dirname "$0")"

BASE="${EXTERN_MOUNT:-/mnt/storyden-extern}"
MOUNT="$BASE/platte"
DATA="$MOUNT/storyden-data"
MARKER="$DATA/.storyden-volume"
IN_CONTAINER="/storyden/extern/platte/storyden-data/.storyden-volume"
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

# Alle physischen Platten unter / (auch bei LVM oder RAID).
root_disks() {
  lsblk -nslo NAME,TYPE "$(findmnt -no SOURCE /)" 2>/dev/null | awk '$2 == "disk" { print $1 }'
}

is_mounted() { findmnt -rno TARGET "$MOUNT" >/dev/null 2>&1; }

has_compose() { command -v docker >/dev/null 2>&1 && [ -f docker-compose.yml ]; }

container_sees_disk() {
  docker compose exec -T storyden test -f "$IN_CONTAINER" </dev/null 2>/dev/null
}

set_env() {
  local key="$1" value="$2" owner
  [ -f .env ] || touch .env
  owner="$(stat -c %u:%g .)"
  if grep -qE "^$key=" .env; then
    sed -i "s|^$key=.*|$key=$value|" .env
  else
    printf '%s=%s\n' "$key" "$value" >> .env
  fi
  chown "$owner" .env
}

cmd_liste() {
  echo "Angeschlossene Platten (Systemplatte: $(root_disks | tr '\n' ' '))"
  echo
  lsblk -o NAME,SIZE,TRAN,MODEL,FSTYPE,LABEL,MOUNTPOINT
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

  local p
  for p in $(lsblk -lnpo NAME,TYPE "$dev" | awk '$2 == "part" { print $1 }'); do
    wipefs -a "$p" >/dev/null
  done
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

# Startet die Container neu, falls sie die Platte nicht schon per
# Propagation sehen (z. B. weil docker-compose.yml neu ist).
sync_containers() {
  has_compose || return 0
  echo
  echo "Container uebernehmen die Platte ..."
  docker compose up -d storyden watchdog
  if ! container_sees_disk; then
    docker compose up -d --force-recreate storyden watchdog
  fi
  if container_sees_disk; then
    echo "Storyden sieht die Platte. Neue Uploads landen ab jetzt dort."
  else
    echo "WARNUNG: Storyden sieht die Platte nicht. Ist docker-compose.yml aktuell (Mount /storyden/extern)?"
  fi
}

cmd_einrichten() {
  need_root einrichten "$@"
  local dev="${1:-}"
  [ -n "$dev" ] || die "welche Platte? z. B. sudo bash $0 einrichten /dev/sdb (siehe: $0 liste)"
  [ -b "$dev" ] || die "$dev ist kein Laufwerk"

  local type disk
  type="$(lsblk -dno TYPE "$dev")"
  case "$type" in
    part) disk="$(lsblk -no PKNAME "$dev" | head -n1)" ;;
    disk|loop) disk="$(basename "$dev")" ;;
    *) die "$dev ist weder Platte noch Partition ($type)" ;;
  esac
  if root_disks | grep -qx "$disk"; then
    die "$dev liegt auf der Systemplatte"
  fi

  is_mounted && die "unter $MOUNT ist schon etwas eingehaengt (siehe: $0 status)"
  if lsblk -nro MOUNTPOINT "/dev/$disk" | grep -q .; then
    die "auf /dev/$disk ist schon etwas eingehaengt, erst aushaengen (umount)"
  fi

  local part fstype
  if [ "$type" = "part" ]; then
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

  if [ -d "$DATA" ]; then
    echo "Vorhandener Storyden-Ordner auf der Platte wird weiterverwendet."
  else
    mkdir -p "$DATA"
  fi
  touch "$MARKER"
  chown "$APP_UID:$APP_UID" "$DATA" "$MARKER"

  set_env EXTERN_DISK on

  echo
  echo "Eingehaengt:"
  df -h "$MOUNT"

  sync_containers
}

cmd_einhaengen() {
  need_root einhaengen
  is_mounted && { echo "Ist schon eingehaengt."; return 0; }
  grep -qE "[[:space:]]$MOUNT[[:space:]]" /etc/fstab || die "keine Platte eingerichtet, erst: $0 einrichten /dev/sdX"
  mount "$MOUNT" || die "Platte nicht gefunden. Angesteckt? (siehe: $0 liste)"
  [ -f "$MARKER" ] || die "eingehaengt, aber $MARKER fehlt - ist es die richtige Platte?"
  df -h "$MOUNT"
  sync_containers
}

cmd_status() {
  echo "Interne Platte (./data):"
  df -h ./data 2>/dev/null || df -h /
  echo
  if is_mounted; then
    echo "Externe Platte ($MOUNT):"
    df -h "$MOUNT"
    if [ -f "$MARKER" ]; then
      echo "Als Storyden-Speicher markiert, wird genutzt."
      echo "Dateien darauf: $(find "$DATA" -type f ! -name .storyden-volume 2>/dev/null | wc -l)"
    else
      echo "Eingehaengt, aber ohne $MARKER: wird nicht genutzt."
    fi
    if has_compose && ! container_sees_disk; then
      echo "WARNUNG: der Storyden-Container sieht die Platte nicht. Beheben: sudo bash $0 einhaengen"
    fi
  elif grep -qE "[[:space:]]$MOUNT[[:space:]]" /etc/fstab 2>/dev/null; then
    echo "Externe Platte ist eingetragen, aber NICHT eingehaengt."
    echo "Angesteckt? Dann: sudo bash $0 einhaengen"
  else
    echo "Keine externe Platte eingerichtet."
  fi
}

cmd_auswerfen() {
  need_root auswerfen
  is_mounted || die "unter $MOUNT ist nichts eingehaengt"
  echo "Dateien auf der externen Platte sind danach im Forum nicht abrufbar,"
  echo "bis sie wieder steckt (sudo bash $0 einhaengen). Neue Uploads gehen solange auf die interne Platte."
  confirm "AUSWERFEN" || die "abgebrochen"
  sync
  umount "$MOUNT" || die "die Platte wird gerade benutzt (z. B. laufender Upload oder Backup). Kurz warten und nochmal versuchen."
  if has_compose && container_sees_disk; then
    die "der Storyden-Container haelt die Platte noch fest. NICHT abstecken. Erst: docker compose up -d --force-recreate storyden watchdog, dann nochmal auswerfen."
  fi
  echo "Ausgehaengt, die Platte kann jetzt abgesteckt werden."
}

case "${1:-}" in
  liste) cmd_liste ;;
  einrichten) shift; cmd_einrichten "$@" ;;
  einhaengen) cmd_einhaengen ;;
  status) cmd_status ;;
  auswerfen) cmd_auswerfen ;;
  *)
    sed -n '2,9p' "$0" | sed 's/^# \{0,1\}//'
    exit 1
    ;;
esac
