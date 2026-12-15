#!/bin/sh
# Watchdog fuer den Storyden-Stack. Laeuft als eigener Container (siehe
# docker-compose.yml, Service "watchdog") und prueft jede Minute:
#
#   - Container "unhealthy"  -> neu starten (hoechstens WATCHDOG_MAX_RESTARTS
#                               pro Stunde), danach nur noch Alarm
#   - Container abgestuerzt  -> Alarm (Docker startet ihn selbst neu)
#   - Festplatte fast voll   -> Alarm
#   - Externe Platte fehlt   -> Alarm (nur wenn EXTERN_DISK=on in .env)
#   - Backup zu alt          -> Alarm
#
# Ausserdem schreibt er die Liste "Container-ID Dienstname" nach
# NAMES_FILE. Storyden liest daraus, welcher cgroup welcher Dienst ist,
# fuer die CPU/RAM-Aufteilung pro Dienst im Admin-Bereich.
#
# Nachrichten gehen per ntfy an NTFY_URL - nur wenn etwas nicht stimmt, plus
# eine leise Entwarnung, sobald es wieder passt. Solange alles laeuft, kommt
# nichts.

set -u

INTERVAL="${WATCHDOG_INTERVAL:-60}"
PROJECT="${WATCHDOG_PROJECT:-storyden}"
MAX_RESTARTS="${WATCHDOG_MAX_RESTARTS:-3}"
RESTART_WINDOW="${WATCHDOG_RESTART_WINDOW:-3600}"
STOP_TIMEOUT="${WATCHDOG_STOP_TIMEOUT:-60}"
DISK_PATH="${WATCHDOG_DISK_PATH:-/watch/data}"
DISK_WARN="${WATCHDOG_DISK_WARN_PERCENT:-90}"
DISK_REALERT="${WATCHDOG_DISK_REALERT:-43200}"
EXTERN_EXPECTED="${WATCHDOG_EXTERN_EXPECTED:-off}"
EXTERN_PATH="${WATCHDOG_EXTERN_PATH:-/watch/extern/platte/storyden-data}"
EXTERN_WARN="${WATCHDOG_EXTERN_WARN_PERCENT:-95}"
BACKUP_DIR="${WATCHDOG_BACKUP_DIR:-/watch/backups}"
BACKUP_MAX_AGE="${WATCHDOG_BACKUP_MAX_AGE_HOURS:-26}"
NOTIFY_RECOVERY="${WATCHDOG_NOTIFY_RECOVERY:-true}"
STATE="${WATCHDOG_STATE_DIR:-/tmp/watchdog}"
NAME="${WATCHDOG_NAME:-Forum}"
NAMES_FILE="${WATCHDOG_NAMES_FILE:-/watch/laufzeit/container-namen.txt}"

mkdir -p "$STATE"

now() { date +%s; }

log() { echo "$(date '+%Y-%m-%d %H:%M:%S') $*"; }

# notify <titel> <prioritaet> <tags> <text>
# Titel nur ASCII: HTTP-Header vertragen keine Umlaute.
notify() {
    log "ALARM [$2] $1: $4"
    [ -n "${NTFY_URL:-}" ] || return 0

    if [ -n "${NTFY_TOKEN:-}" ]; then
        wget -q -O /dev/null -T 15 \
            --header "Title: $NAME: $1" \
            --header "Priority: $2" \
            --header "Tags: $3" \
            --header "Authorization: Bearer $NTFY_TOKEN" \
            --post-data "$4" "$NTFY_URL" || log "ntfy nicht erreichbar"
    else
        wget -q -O /dev/null -T 15 \
            --header "Title: $NAME: $1" \
            --header "Priority: $2" \
            --header "Tags: $3" \
            --post-data "$4" "$NTFY_URL" || log "ntfy nicht erreichbar"
    fi
}

recover() {
    log "OK: $1"
    [ "$NOTIFY_RECOVERY" = "true" ] || return 0
    notify "$1" low white_check_mark "$2"
}

state_get() { cat "$STATE/$1" 2>/dev/null || true; }
state_set() { echo "$2" > "$STATE/$1"; }
state_del() { rm -f "$STATE/$1"; }
state_has() { [ -f "$STATE/$1" ]; }

recent_restarts() {
    f="$STATE/restarts_$1"
    [ -f "$f" ] || { echo 0; return; }
    cutoff=$(( $(now) - RESTART_WINDOW ))
    awk -v c="$cutoff" '$1 > c' "$f" > "$f.tmp" && mv "$f.tmp" "$f"
    wc -l < "$f" | tr -d ' '
}

health_reason() {
    out=$(docker inspect -f '{{if .State.Health}}{{range .State.Health.Log}}{{.Output}}{{"\n"}}{{end}}{{end}}' "$1" 2>/dev/null \
        | grep -v '^[[:space:]]*$' | tail -n 1 | cut -c1-200)
    [ -n "$out" ] && echo "Letzte Pruefung: $out"
}

check_container() {
    name="$1"
    info=$(docker inspect -f '{{.State.Status}}|{{if .State.Health}}{{.State.Health.Status}}{{else}}none{{end}}|{{.RestartCount}}|{{.State.OOMKilled}}' "$name" 2>/dev/null) || return 0

    status=$(echo "$info" | cut -d'|' -f1)
    health=$(echo "$info" | cut -d'|' -f2)
    restarts=$(echo "$info" | cut -d'|' -f3)
    oom=$(echo "$info" | cut -d'|' -f4)

    prev=$(state_get "restartcount_$name")
    state_set "restartcount_$name" "$restarts"
    if [ -n "$prev" ] && [ "$restarts" -gt "$prev" ]; then
        reason="ist abgestuerzt und wurde von Docker neu gestartet."
        [ "$oom" = "true" ] && reason="hatte zu wenig Arbeitsspeicher (mem_limit) und wurde neu gestartet."
        notify "Container abgestuerzt" high warning "$name $reason Neustarts insgesamt: $restarts."
    fi

    # Docker meldet auch gestoppte Container als "unhealthy". Wer einen
    # Container absichtlich stoppt (Wartung, Restore), will ihn nicht
    # zurueckbekommen.
    if [ "$status" = "running" ] && [ "$health" = "unhealthy" ]; then
        state_set "problem_$name" unhealthy
        count=$(recent_restarts "$name")
        if [ "$count" -lt "$MAX_RESTARTS" ]; then
            reason=$(health_reason "$name")
            log "$name ist unhealthy, starte neu ($((count + 1))/$MAX_RESTARTS)"
            if docker restart -t "$STOP_TIMEOUT" "$name" > /dev/null; then
                now >> "$STATE/restarts_$name"
                state_set "restartcount_$name" "$(docker inspect -f '{{.RestartCount}}' "$name" 2>/dev/null || echo "$restarts")"
                notify "Container neu gestartet" high arrows_counterclockwise \
                    "$name antwortete nicht mehr und wurde automatisch neu gestartet ($((count + 1)). Mal in der letzten Stunde). $reason"
            else
                notify "Neustart fehlgeschlagen" urgent rotating_light "$name ist unhealthy und liess sich nicht neu starten."
            fi
        elif ! state_has "gaveup_$name"; then
            state_set "gaveup_$name" 1
            notify "Container bleibt defekt" urgent rotating_light \
                "$name ist nach $MAX_RESTARTS Neustarts weiterhin unhealthy. Automatische Neustarts pausieren eine Stunde, bitte selbst nachsehen: docker compose logs --tail 100 $(docker inspect -f '{{index .Config.Labels "com.docker.compose.service"}}' "$name" 2>/dev/null)"
        fi
        return 0
    fi

    if [ "$status" = "running" ] && { [ "$health" = "healthy" ] || [ "$health" = "none" ]; }; then
        state_del "gaveup_$name"
        if state_has "problem_$name"; then
            state_del "problem_$name"
            recover "Wieder in Ordnung" "$name laeuft wieder normal."
        fi
    fi
}

check_containers() {
    docker ps -a \
        --filter "label=com.docker.compose.project=$PROJECT" \
        --filter "label=com.docker.compose.oneoff=False" \
        --format '{{.Names}}|{{.Label "com.docker.compose.service"}}' 2>/dev/null |
    while IFS='|' read -r name service; do
        [ -n "$name" ] || continue
        [ "$service" = "watchdog" ] && continue
        check_container "$name"
    done
}

check_disk_at() {
    path="$1"; key="$2"; warn="$3"; title="$4"; label="$5"; hint="$6"
    used=$(df -P "$path" | awk 'NR==2 { gsub("%", "", $5); print $5 }')
    free=$(df -Ph "$path" | awk 'NR==2 { print $4 }')
    [ -n "$used" ] || return 0

    if [ "$used" -ge "$warn" ]; then
        last=$(state_get "$key")
        if [ -z "$last" ] || [ $(( $(now) - last )) -ge "$DISK_REALERT" ]; then
            state_set "$key" "$(now)"
            notify "$title" high floppy_disk \
                "$label ist zu ${used}% belegt, noch ${free} frei. $hint"
        fi
    elif state_has "$key" && [ "$used" -lt $(( warn - 5 )) ]; then
        state_del "$key"
        recover "Speicherplatz wieder ok" "$label ist nur noch zu ${used}% belegt."
    fi
}

check_disk() {
    [ -d "$DISK_PATH" ] || return 0
    check_disk_at "$DISK_PATH" disk_alert "$DISK_WARN" "Festplatte fast voll" "Die Festplatte" \
        "Alte Backups oder ungenutzte Image-Layer aufraeumen: docker image prune"
}

check_extern() {
    [ "$EXTERN_EXPECTED" = "on" ] || return 0

    if [ ! -f "$EXTERN_PATH/.storyden-volume" ]; then
        last=$(state_get extern_alert)
        if [ -z "$last" ] || [ $(( $(now) - last )) -ge "$DISK_REALERT" ]; then
            state_set extern_alert "$(now)"
            notify "Externe Festplatte fehlt" high warning \
                "Die externe Festplatte ist nicht eingehaengt. Dateien darauf sind im Forum nicht abrufbar, neue Uploads landen auf der internen Platte. Pruefen: sudo bash externe-platte.sh einhaengen"
        fi
        return 0
    fi

    if state_has extern_alert; then
        state_del extern_alert
        recover "Externe Festplatte wieder da" "Die externe Festplatte ist wieder eingehaengt."
    fi
    check_disk_at "$EXTERN_PATH" extern_disk_alert "$EXTERN_WARN" "Externe Festplatte fast voll" "Die externe Festplatte" \
        "Neue Uploads gehen ab ASSET_STORAGE_MIN_FREE_GB Restplatz wieder auf die interne Platte."
}

check_backup() {
    [ -d "$BACKUP_DIR" ] || return 0
    newest=$(ls -1t "$BACKUP_DIR"/db-*.sql.gz 2>/dev/null | head -n 1)
    [ -n "$newest" ] || return 0

    fresh=$(find "$BACKUP_DIR" -maxdepth 1 -name 'db-*.sql.gz' -mmin -$(( BACKUP_MAX_AGE * 60 )) 2>/dev/null | head -n 1)
    if [ -z "$fresh" ]; then
        if ! state_has backup_alert; then
            state_set backup_alert 1
            notify "Backup fehlt" high warning \
                "Seit mehr als ${BACKUP_MAX_AGE} Stunden kein neues Datenbank-Backup, das letzte ist $(basename "$newest"). Cron und backup.log pruefen."
        fi
    elif state_has backup_alert; then
        state_del backup_alert
        recover "Backup wieder aktuell" "Neues Backup: $(basename "$newest")."
    fi
}

write_container_names() {
    dir=$(dirname "$NAMES_FILE")
    [ -d "$dir" ] || return 0
    docker ps --no-trunc \
        --filter "label=com.docker.compose.project=$PROJECT" \
        --format '{{.ID}} {{.Label "com.docker.compose.service"}}' > "$NAMES_FILE.tmp" 2>/dev/null &&
        chmod 644 "$NAMES_FILE.tmp" &&
        mv "$NAMES_FILE.tmp" "$NAMES_FILE"
}

run_once() {
    write_container_names
    check_containers
    check_disk
    check_extern
    check_backup
}

if [ "${WATCHDOG_ONCE:-}" = "1" ]; then
    run_once
    exit 0
fi

log "Watchdog gestartet (Projekt $PROJECT, alle ${INTERVAL}s, ntfy $( [ -n "${NTFY_URL:-}" ] && echo an || echo aus ))"

while true; do
    run_once
    sleep "$INTERVAL"
done
