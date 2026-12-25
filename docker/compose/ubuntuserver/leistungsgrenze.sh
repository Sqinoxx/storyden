#!/usr/bin/env bash
# Begrenzt Leistung und Temperatur des Prozessors, damit der Server bei langer
# Last (z.B. PDF-Zusammenfassungen in der Nacht) kuehl und leise bleibt.
#
#   sudo bash leistungsgrenze.sh setzen       # 15 Watt, auch nach Neustarts
#   sudo bash leistungsgrenze.sh setzen 20    # anderer Wert (8 bis 28 Watt)
#   sudo bash leistungsgrenze.sh entfernen    # vorherige Werte wiederherstellen
#   bash leistungsgrenze.sh status            # Grenzen, Temperatur, Takt
#
# "setzen" stellt drei Dinge ein:
#   - Dauergrenze: Durchschnitt ueber rund eine Minute
#   - Kurzzeitgrenze: 25 Watt statt 50, sonst werden es in den ersten
#     Sekunden unter Last 100 Grad
#   - Hitzegrenze: ab 85 Grad bremst sich der Prozessor selbst (statt ab 100)
#
# Dabei wird thermald abgeschaltet ("entfernen" schaltet es wieder ein):
# thermald regelt dieselbe Dauergrenze und stellt sie unter Last sonst zurueck.
set -euo pipefail

SYS="${SYS_ROOT:-}/sys"
RAPL="$SYS/class/powercap/intel-rapl:0"
DAUER="$RAPL/constraint_0_power_limit_uw"
KURZ="$RAPL/constraint_1_power_limit_uw"
KURZ_WATT=25
MAX_GRAD=85
UNIT=storyden-leistungsgrenze.service
UNIT_FILE="${SYS_ROOT:-}/etc/systemd/system/$UNIT"
BIN="${SYS_ROOT:-}/usr/local/sbin/storyden-leistungsgrenze"

die() { echo "Fehler: $*" >&2; exit 1; }

has_thermald() { systemctl cat thermald.service >/dev/null 2>&1; }

need_root() {
  [ "$(id -u)" -eq 0 ] || die "bitte mit sudo starten: sudo bash $0 $*"
}

coretemp() {
  local hw
  for hw in "$SYS"/class/hwmon/hwmon*; do
    if [ "$(cat "$hw/name")" = "coretemp" ]; then
      echo "$hw"
      return
    fi
  done
  die "kein Temperatursensor des Prozessors gefunden"
}

# Abstand zur hoechsten erlaubten Temperatur, ab dem der Prozessor bremst.
tcc_offset() {
  local dev
  for dev in "$SYS"/class/thermal/cooling_device*; do
    if [ "$(cat "$dev/type")" = "TCC Offset" ]; then
      echo "$dev/cur_state"
      return
    fi
  done
  die "dieser Prozessor bietet keine einstellbare Hitzegrenze an"
}

check_hardware() {
  [ -f "$DAUER" ] && [ -f "$KURZ" ] || die "dieser Prozessor bietet keine einstellbare Leistungsgrenze an"
  [ "$(cat "$RAPL/constraint_0_name")" = "long_term" ] || die "unerwartete Leistungsgrenze unter $RAPL"
  [ "$(cat "$RAPL/constraint_1_name")" = "short_term" ] || die "unerwartete Leistungsgrenze unter $RAPL"
  TCC="$(tcc_offset)"
  SENSOR="$(coretemp)"
  TJMAX="$(($(cat "$SENSOR/temp1_crit") / 1000))"
}

# schreiben <dauer_uw> <kurz_uw> <tcc_abstand>
schreiben() {
  need_root schreiben "$@"
  check_hardware
  echo "$3" > "$TCC"
  echo "$1" > "$DAUER"
  echo "$2" > "$KURZ"
  [ "$(cat "$DAUER") $(cat "$KURZ") $(cat "$TCC")" = "$1 $2 $3" ] || die "der Prozessor hat die Werte nicht uebernommen"
}

aufraeumen() {
  rm -f "$UNIT_FILE" "$BIN"
  systemctl daemon-reload
  if has_thermald; then
    systemctl enable --now thermald.service
  fi
}

setzen() {
  local watt="${1:-15}" kurz="$KURZ_WATT" neu vorher
  [[ "$watt" =~ ^[0-9]+$ ]] && [ "$watt" -ge 8 ] && [ "$watt" -le 28 ] || die "bitte einen Wert von 8 bis 28 Watt angeben"
  need_root setzen "$watt"
  check_hardware
  [ "$watt" -le "$kurz" ] || kurz="$watt"

  if has_thermald; then
    systemctl disable --now thermald.service
  fi
  if [ -f "$UNIT_FILE" ]; then
    systemctl disable --now "$UNIT"
  fi
  vorher="$(cat "$DAUER") $(cat "$KURZ") $(cat "$TCC")"
  neu="$((watt * 1000000)) $((kurz * 1000000)) $((TJMAX - MAX_GRAD))"

  install -m 755 "$0" "$BIN"
  cat > "$UNIT_FILE" <<EOF
[Unit]
Description=Leistungs- und Hitzegrenze des Prozessors ($watt Watt, $MAX_GRAD Grad)

[Service]
Type=oneshot
RemainAfterExit=yes
ExecStart=$BIN schreiben $neu
ExecStop=$BIN schreiben $vorher

[Install]
WantedBy=multi-user.target
EOF

  systemctl daemon-reload
  if ! systemctl enable --now "$UNIT"; then
    systemctl disable "$UNIT" || true
    schreiben $vorher || true
    aufraeumen
    die "Grenzen konnten nicht gesetzt werden, alles ist wieder wie vorher"
  fi
  status
}

entfernen() {
  need_root entfernen
  [ -f "$UNIT_FILE" ] || die "es ist keine Leistungsgrenze eingerichtet"
  systemctl disable --now "$UNIT"
  aufraeumen
  status
}

status() {
  local dauer kurz abstand
  check_hardware
  dauer="$(cat "$DAUER")"
  kurz="$(cat "$KURZ")"
  abstand="$(cat "$TCC")"
  echo "Dauergrenze:    $((dauer / 1000000)) Watt"
  echo "Kurzzeitgrenze: $((kurz / 1000000)) Watt"
  echo "Hitzegrenze:    $((TJMAX - abstand)) Grad"
  echo "Temperatur:     $(($(cat "$SENSOR/temp1_input") / 1000)) Grad"
  if systemctl is-enabled --quiet "$UNIT" 2>/dev/null; then
    echo "Nach Neustart:  bleibt aktiv"
    if ! grep -qx "ExecStart=$BIN schreiben $dauer $kurz $abstand" "$UNIT_FILE"; then
      echo "Achtung: Es gelten andere Werte als eingerichtet, bitte 'setzen' erneut ausfuehren"
    fi
  else
    echo "Nach Neustart:  keine eigene Grenze eingerichtet"
  fi
}

case "${1:-}" in
  setzen) setzen "${2:-15}" ;;
  entfernen) entfernen ;;
  schreiben) schreiben "$2" "$3" "$4" ;;
  status) status ;;
  *) sed -n '2,17s/^# \{0,1\}//p' "$0"; exit 1 ;;
esac
