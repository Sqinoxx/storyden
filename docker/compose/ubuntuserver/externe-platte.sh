#!/usr/bin/env bash
# Externe Festplatte als zusaetzlichen Upload-Speicher einrichten.
#
#   sudo bash externe-platte.sh liste                 # angeschlossene Platten zeigen
#   sudo bash externe-platte.sh einrichten            # neue Platte anstecken, dann das - findet sie selbst
#   sudo bash externe-platte.sh einrichten /dev/sdb   # oder eine bestimmte Platte nehmen
#   sudo bash externe-platte.sh status                # eingehaengt? wie voll?
#   sudo bash externe-platte.sh auswerfen             # sicher aushaengen, bevor man sie absteckt
#   sudo bash externe-platte.sh einhaengen            # nach dem Wiederanstecken
#   sudo bash externe-platte.sh auto-installieren     # Automatik nachruesten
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
#   - schaltet das automatische Einhaengen nach dem Wiederanstecken an
#     (im Admin unter "Speicher" abschaltbar)
#   - richtet die Automatik ein: Ist sie im Admin unter "Speicher"
#     eingeschaltet, haengt eine udev-Regel die Platte beim Anstecken sofort
#     ein. Die App schreibt den Schalter nach data/.extern-automount, dieses
#     Skript (als systemd-Dienst) meldet das Ergebnis in data/.extern-host
#
# Die Container binden /mnt/storyden-extern ein, die Platte haengt eine Ebene
# tiefer. So kommt das Ein- und Aushaengen per Mount-Propagation in den
# Containern an, und "auswerfen" haengt sie wirklich ueberall aus.
#
# Danach gehen neue Uploads auf die externe Platte, solange dort mindestens
# ASSET_STORAGE_MIN_FREE_GB (Default 20) frei sind. Vorhandene Dateien bleiben,
# wo sie sind; Storyden findet sie auf beiden Platten.
set -euo pipefail

SELF="$(readlink -f "$0")"
cd "${STORYDEN_DIR:-$(dirname "$SELF")}"

BASE="${EXTERN_MOUNT:-/mnt/storyden-extern}"
MOUNT="$BASE/platte"
DATA="$MOUNT/storyden-data"
MARKER="$DATA/.storyden-volume"
IN_CONTAINER="/storyden/extern/platte/storyden-data/.storyden-volume"
LABEL="storyden-extern"
APP_UID=1001
AUTO_FLAG="data/.extern-automount"
AUTO_STATUS="data/.extern-host"
AUTO_BIN=/usr/local/sbin/storyden-externe-platte
AUTO_UNIT=storyden-extern-auto
UDEV_RULE=/etc/udev/rules.d/99-storyden-extern.rules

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
  echo "Einrichten: sudo bash $SELF einrichten   (findet die angesteckte Platte selbst)"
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

# Platten, die als externe Platte in Frage kommen: nicht die Systemplatte,
# kein Snap-/Loop-Geraet, nichts ausser Desktop-Einhaengungen unter /media.
candidates() {
  local roots name mp
  roots="$(root_disks)"
  while read -r name; do
    grep -qx "$name" <<<"$roots" && continue
    while IFS= read -r mp; do
      case "$mp" in ""|/media/*) ;; *) continue 2 ;; esac
    done < <(lsblk -nro MOUNTPOINT "/dev/$name")
    echo "/dev/$name"
  done < <(lsblk -dnro NAME,TYPE | awk '$2 == "disk" { print $1 }')
}

pick_disk() {
  local found
  mapfile -t found < <(candidates)
  case "${#found[@]}" in
    0) die "keine externe Platte gefunden. Angesteckt? Ein paar Sekunden warten und nochmal (siehe: $0 liste)" ;;
    1) ;;
    *)
      {
        echo "Mehrere Platten gefunden:"
        lsblk -do NAME,SIZE,TRAN,MODEL "${found[@]}"
        echo "Bitte die richtige angeben, z. B.: sudo bash $0 einrichten ${found[0]}"
      } >&2
      exit 1
      ;;
  esac
  {
    echo "Gefunden:"
    lsblk -o NAME,SIZE,TRAN,MODEL,FSTYPE,LABEL "${found[0]}"
    echo
  } >&2
  local reply
  read -rp "Diese Platte als Speicher fuer Storyden nehmen? [j/N] " reply
  [[ "$reply" =~ ^[jJ]$ ]] || die "abgebrochen"
  echo "${found[0]}"
}

cmd_einrichten() {
  need_root einrichten "$@"
  local dev="${1:-}"
  [ -n "$dev" ] || dev="$(pick_disk)"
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
  local mp
  while IFS= read -r mp; do
    [ -n "$mp" ] || continue
    mp="$(printf '%b' "$mp")"
    case "$mp" in
      /media/*)
        echo "Der Desktop hat die Platte unter $mp eingehaengt, haenge sie dort aus."
        umount "$mp" || die "$mp ist belegt, erst Dateimanager schliessen"
        ;;
      *) die "auf /dev/$disk ist schon etwas eingehaengt ($mp), erst aushaengen (umount)" ;;
    esac
  done < <(lsblk -nro MOUNTPOINT "/dev/$disk")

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
  if [ -d data ] && [ ! -f "$AUTO_FLAG" ]; then
    echo on > "$AUTO_FLAG"
    chown "$APP_UID:$APP_UID" "$AUTO_FLAG"
  fi

  echo
  echo "Eingehaengt:"
  df -h "$MOUNT"

  sync_containers
  echo
  cmd_auto_installieren
}

fstab_uuid() {
  awk -v m="$MOUNT" '$2 == m && $1 ~ /^UUID=/ { sub(/^UUID=/, "", $1); print $1; exit }' /etc/fstab
}

host_status() {
  [ -d data ] || return 0
  printf 'installiert=1\nzeit=%s\nergebnis=%s\n' "$(date -Iseconds)" "$1" > "$AUTO_STATUS.tmp"
  chmod 644 "$AUTO_STATUS.tmp"
  mv "$AUTO_STATUS.tmp" "$AUTO_STATUS"
}

automount_on() { [ "$(cat "$AUTO_FLAG" 2>/dev/null | tr -d '[:space:]')" = "on" ]; }

cmd_auto_installieren() {
  need_root auto-installieren
  local uuid dir
  uuid="$(fstab_uuid)"
  [ -n "$uuid" ] || die "keine Platte eingerichtet, erst: $0 einrichten"
  dir="$(pwd -P)"
  [ -d "$dir/data" ] || die "$dir/data fehlt"

  install -m 755 -o root -g root "$SELF" "$AUTO_BIN"

  cat > "/etc/systemd/system/$AUTO_UNIT.service" <<UNIT
[Unit]
Description=Storyden: externe Festplatte automatisch einhaengen
After=local-fs.target

[Service]
Type=oneshot
Environment=STORYDEN_DIR=$dir
ExecStart=$AUTO_BIN auto
UNIT

  cat > "/etc/systemd/system/$AUTO_UNIT.path" <<UNIT
[Unit]
Description=Storyden: Admin-Schalter fuer externe Festplatte beobachten

[Path]
PathChanged=$dir/$AUTO_FLAG
Unit=$AUTO_UNIT.service

[Install]
WantedBy=multi-user.target
UNIT

  # UDISKS_IGNORE: der Desktop (GNOME) haengt die Platte nicht zusaetzlich
  # unter /media ein, sonst waere sie nach "auswerfen" noch belegt.
  {
    printf 'SUBSYSTEM=="block", ENV{ID_FS_UUID}=="%s", ENV{UDISKS_IGNORE}="1"\n' "$uuid"
    printf 'ACTION=="add", SUBSYSTEM=="block", ENV{ID_FS_UUID}=="%s", TAG+="systemd", ENV{SYSTEMD_WANTS}+="%s.service"\n' \
      "$uuid" "$AUTO_UNIT"
  } > "$UDEV_RULE"

  systemctl daemon-reload
  udevadm control --reload
  systemctl enable --now "$AUTO_UNIT.path" >/dev/null 2>&1
  host_status "Automatik eingerichtet"
  echo "Automatik eingerichtet. Ein- und ausschalten im Admin unter \"Speicher\"."
}

cmd_auto() {
  need_root auto
  if ! automount_on; then
    host_status "Automatik ist aus"
    return 0
  fi
  if is_mounted; then
    host_status "Platte war schon eingehängt"
    return 0
  fi
  local uuid
  uuid="$(fstab_uuid)"
  if [ -z "$uuid" ]; then
    host_status "Keine Platte in /etc/fstab eingerichtet"
    return 0
  fi
  if [ ! -e "/dev/disk/by-uuid/$uuid" ]; then
    host_status "Platte nicht angesteckt"
    return 0
  fi
  local err
  if ! err="$(mount "$MOUNT" 2>&1)" && ! is_mounted; then
    host_status "Einhängen fehlgeschlagen: $(echo "$err" | tr '\n' ' ' | cut -c1-200)"
    return 1
  fi
  if [ ! -f "$MARKER" ]; then
    host_status "Eingehängt, aber .storyden-volume fehlt"
    return 1
  fi
  host_status "Platte eingehängt"
}

cmd_einhaengen() {
  need_root einhaengen
  is_mounted && { echo "Ist schon eingehaengt."; return 0; }
  grep -qE "[[:space:]]$MOUNT[[:space:]]" /etc/fstab || die "keine Platte eingerichtet, erst: $0 einrichten"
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
    echo "Keine externe Platte eingerichtet. Speicher erweitern: Platte anstecken, dann"
    echo "  sudo bash $SELF einrichten"
  fi
}

cmd_auswerfen() {
  need_root auswerfen
  is_mounted || die "unter $MOUNT ist nichts eingehaengt"
  echo "Dateien auf der externen Platte sind danach im Forum nicht abrufbar,"
  echo "bis sie wieder steckt (sudo bash $0 einhaengen). Neue Uploads gehen solange auf die interne Platte."
  confirm "AUSWERFEN" || die "abgebrochen"
  sync
  local src t
  src="$(findmnt -rno SOURCE "$MOUNT")"
  umount "$MOUNT" || die "die Platte wird gerade benutzt (z. B. laufender Upload oder Backup). Kurz warten und nochmal versuchen."
  while IFS= read -r t; do
    [ -n "$t" ] || continue
    t="$(printf '%b' "$t")"
    umount "$t" || die "die Platte ist noch unter $t eingehaengt und belegt. NICHT abstecken."
  done < <(findmnt -rno TARGET -S "$src")
  if has_compose && container_sees_disk; then
    die "der Storyden-Container haelt die Platte noch fest. NICHT abstecken. Erst: docker compose up -d --force-recreate storyden watchdog, dann nochmal auswerfen."
  fi
  echo "Ausgehaengt, die Platte kann jetzt abgesteckt werden."
}

case "${1:-}" in
  liste) cmd_liste ;;
  einrichten) shift; cmd_einrichten "$@" ;;
  einhaengen) cmd_einhaengen ;;
  auto) cmd_auto ;;
  auto-installieren) cmd_auto_installieren ;;
  status) cmd_status ;;
  auswerfen) cmd_auswerfen ;;
  *)
    sed -n '2,11p' "$SELF" | sed 's/^# \{0,1\}//'
    exit 1
    ;;
esac
