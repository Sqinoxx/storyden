#!/usr/bin/env bash
# Steuert den lokalen Storyden-Server auf dem Mac (http://localhost:8000).
# Huelle um die Befehle aus README.md, damit man sie sich nicht merken muss.
#
#   ./menu.sh                 interaktives Menue
#   ./menu.sh start|stop|restart|rebuild|status|logs|open|off
#
# Laeuft mit dem macOS-Bash 3.2 (kein mapfile).
set -uo pipefail

cd "$(dirname "$0")"

URL="http://localhost:8000"

COLOR_GREEN='\033[0;32m'
COLOR_YELLOW='\033[0;33m'
COLOR_RED='\033[0;31m'
COLOR_BOLD='\033[1m'
COLOR_RESET='\033[0m'

if [ -z "${DOCKERMAC:-}" ]; then
  # shellcheck disable=SC1091
  . /Volumes/Martin1TB/DockerMac/env.sh || exit 1
fi

pause() {
  echo
  read -rp "Weiter mit Enter... " _
}

confirm() {
  local word="$1" reply
  read -rp "Zum Bestaetigen '$word' eingeben: " reply
  [[ "$reply" == "$word" ]]
}

vm_running() {
  docker info >/dev/null 2>&1
}

ensure_vm() {
  if ! vm_running; then
    echo "Docker-VM starten ..."
    dockermac_start || { echo -e "${COLOR_RED}VM-Start fehlgeschlagen.${COLOR_RESET}"; return 1; }
  fi
}

web_up() {
  curl -sf -o /dev/null --max-time 2 "$URL/api/version"
}

wait_for_web() {
  echo -n "Warte auf $URL"
  for _ in $(seq 1 60); do
    if web_up; then
      echo -e " - ${COLOR_GREEN}bereit.${COLOR_RESET}"
      return 0
    fi
    if [ "$(docker compose ps -a --format '{{.State}}' storyden 2>/dev/null)" = "exited" ]; then
      echo
      echo -e "${COLOR_RED}Container ist abgestuerzt:${COLOR_RESET}"
      docker compose logs --tail 40 storyden
      return 1
    fi
    echo -n "."
    sleep 2
  done
  echo
  echo -e "${COLOR_RED}Storyden antwortet nach 2 min nicht. Logs:${COLOR_RESET}"
  docker compose logs --tail 40 storyden
  return 1
}

header() {
  clear
  echo -e "${COLOR_BOLD}Storyden - lokal auf dem Mac${COLOR_RESET}"
  echo "$(date '+%Y-%m-%d %H:%M')"
  echo
  if ! vm_running; then
    echo -e "Docker-VM: ${COLOR_RED}aus${COLOR_RESET}"
    echo
    return
  fi
  echo -e "Docker-VM: ${COLOR_GREEN}laeuft${COLOR_RESET}"
  local running total
  running="$(docker compose ps --status running -q 2>/dev/null | wc -l | tr -d ' ')"
  total="$(docker compose ps -q --all 2>/dev/null | wc -l | tr -d ' ')"
  if [[ "$total" -gt 0 && "$running" == "$total" ]]; then
    echo -e "Container: ${COLOR_GREEN}${running}/${total} laufen${COLOR_RESET}"
  elif [[ "$running" -gt 0 ]]; then
    echo -e "Container: ${COLOR_YELLOW}${running}/${total} laufen${COLOR_RESET}"
  else
    echo -e "Container: ${COLOR_RED}keiner laeuft${COLOR_RESET}"
  fi
  if web_up; then
    echo -e "Web:       ${COLOR_GREEN}$URL erreichbar${COLOR_RESET}"
  else
    echo -e "Web:       ${COLOR_RED}$URL nicht erreichbar${COLOR_RESET}"
  fi
  echo
}

action_start() {
  ensure_vm || return
  docker compose up -d && wait_for_web
}

action_stop() {
  vm_running || { echo "Docker-VM ist schon aus."; return; }
  docker compose down
  echo -e "${COLOR_GREEN}Gestoppt, Daten bleiben erhalten.${COLOR_RESET}"
}

action_restart() {
  ensure_vm || return
  docker compose restart storyden && wait_for_web
}

action_rebuild() {
  ./rebuild.sh
}

action_status() {
  vm_running || { echo "Docker-VM ist aus."; return; }
  docker compose ps -a
  echo
  docker system df
}

action_logs() {
  vm_running || { echo "Docker-VM ist aus."; return; }
  local svc=""
  if [ "${1:-}" = "storyden" ]; then
    svc="storyden"
  else
    echo "Logs von welchem Dienst?"
    echo "  1) storyden"
    echo "  2) postgres"
    echo "  a) alle"
    echo "  0) Abbrechen"
    read -rp "> " choice
    case "$choice" in
      1) svc="storyden" ;;
      2) svc="postgres" ;;
      a) svc="" ;;
      *) echo "Abgebrochen."; return ;;
    esac
  fi
  echo "Strg+C beendet die Log-Ansicht."
  echo
  trap 'true' INT
  if [ -n "$svc" ]; then
    docker compose logs -f --tail=100 "$svc"
  else
    docker compose logs -f --tail=100
  fi
  trap - INT
}

action_open() {
  open "$URL"
}

action_sync_db() {
  echo -e "${COLOR_YELLOW}Ersetzt die lokale Datenbank durch eine Kopie vom Server (dort nur lesend).${COLOR_RESET}"
  confirm "SYNC" || { echo "Abgebrochen."; return; }
  ensure_vm || return
  ./sync-db-from-server.sh && docker compose up -d && wait_for_web
}

action_restore() {
  local dumps=() d
  while IFS= read -r d; do
    dumps+=("$d")
  done < <(ls -t "$HOME"/Downloads/db-*.sql.gz backups/db-*.sql.gz backups/db-*.sql 2>/dev/null)

  local dump=""
  if [ ${#dumps[@]} -gt 0 ]; then
    echo "Welches Backup einspielen?"
    local i=1
    for d in "${dumps[@]}"; do
      echo "  $i) $d"
      i=$((i + 1))
    done
    echo "  p) anderen Pfad eingeben"
    echo "  0) Abbrechen"
    read -rp "> " choice
    if [[ "$choice" =~ ^[0-9]+$ ]] && (( choice >= 1 && choice <= ${#dumps[@]} )); then
      dump="${dumps[$((choice - 1))]}"
    elif [ "$choice" != "p" ]; then
      echo "Abgebrochen."
      return
    fi
  fi
  if [ -z "$dump" ]; then
    read -rp "Pfad zum Dump (.sql oder .sql.gz): " dump
    dump="${dump/#\~/$HOME}"
  fi
  if [ ! -f "$dump" ]; then
    echo -e "${COLOR_RED}Datei nicht gefunden: $dump${COLOR_RESET}"
    return
  fi

  local args=()
  read -rp "Uploads vom Server holen (rsync, ~3,6 GB beim ersten Mal)? [j/N] " yn
  if [[ "$yn" =~ ^[jJ]$ ]]; then
    args+=(--fetch-uploads)
  fi

  echo -e "${COLOR_RED}${COLOR_BOLD}Ersetzt lokale Datenbank und Uploads komplett.${COLOR_RESET}"
  confirm "WIEDERHERSTELLEN" || { echo "Abgebrochen."; return; }
  ./restore-from-backup.sh ${args[@]+"${args[@]}"} "$dump"
}

action_psql() {
  ensure_vm || return
  echo "Postgres-Shell (\\q zum Beenden)."
  docker compose exec postgres psql -U storyden storyden
}

action_cleanup() {
  vm_running || { echo "Docker-VM ist aus."; return; }
  docker system df
  echo
  read -rp "Build-Cache leeren (docker builder prune)? [j/N] " yn
  [[ "$yn" =~ ^[jJ]$ ]] && docker builder prune -f
  read -rp "Ungenutzte Images loeschen (docker image prune -a)? [j/N] " yn
  [[ "$yn" =~ ^[jJ]$ ]] && docker image prune -a -f
}

action_wipe() {
  echo -e "${COLOR_RED}${COLOR_BOLD}Loescht lokale Datenbank UND Uploads (docker compose down -v).${COLOR_RESET}"
  confirm "LOESCHEN" || { echo "Abgebrochen."; return; }
  ensure_vm || return
  docker compose down -v
  echo -e "${COLOR_GREEN}Lokale Daten geloescht. Naechster Start beginnt leer.${COLOR_RESET}"
}

action_off() {
  if vm_running; then
    docker compose down
    dockermac_stop
  fi
  echo -e "${COLOR_GREEN}Alles aus - die Platte kann abgezogen werden.${COLOR_RESET}"
}

main_menu() {
  header
  cat <<'EOF'
 1) Starten
 2) Stoppen (Daten bleiben)
 3) Storyden neu starten
 4) Neu bauen nach Code-Aenderung
 5) Status
 6) Logs ansehen
 7) Im Browser oeffnen
 8) Datenbank vom Server holen
 9) Backup einspielen
10) Postgres-Shell
11) Aufraeumen (Build-Cache, Images)
12) Lokale Daten loeschen
13) Alles ausschalten (vor dem Abziehen der Platte)
 0) Beenden
EOF
  echo
}

if [ $# -gt 0 ]; then
  case "$1" in
    start) action_start ;;
    stop) action_stop ;;
    restart) action_restart ;;
    rebuild) action_rebuild ;;
    status) action_status ;;
    logs) action_logs storyden ;;
    open) action_open ;;
    off) action_off ;;
    *)
      echo "Aufruf: $0 [start|stop|restart|rebuild|status|logs|open|off]" >&2
      exit 1
      ;;
  esac
  exit $?
fi

while true; do
  main_menu
  read -rp "> " choice
  echo
  case "$choice" in
    1) action_start ;;
    2) action_stop ;;
    3) action_restart ;;
    4) action_rebuild ;;
    5) action_status ;;
    6) action_logs ;;
    7) action_open; continue ;;
    8) action_sync_db ;;
    9) action_restore ;;
    10) action_psql ;;
    11) action_cleanup ;;
    12) action_wipe ;;
    13) action_off ;;
    0) echo "Tschuess."; exit 0 ;;
    *) echo -e "${COLOR_RED}Ungueltige Auswahl.${COLOR_RESET}" ;;
  esac
  pause
done
