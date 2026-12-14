# Release vom Mac auf den Ubuntu-Server

Schritt für Schritt: neue Version auf dem Mac bauen und **nur das Image** auf
den Ubuntu-Server bringen. Datenbank, Uploads und `.env` auf dem Server
bleiben unangetastet.

| | |
| - | - |
| Server | `unidentist@192.168.178.105` (x86_64 → Image `linux/amd64`) |
| Projekt auf dem Server | `~/storyden` |
| Projekt auf dem Mac | `/Volumes/Martin1TB/Coden/Forum/storyden` |
| Docker auf dem Mac | `/Volumes/Martin1TB/DockerMac` (einmalige Einrichtung: `../mac/README.md`) |

Reihenfolge immer: **bauen → übertragen → Backup → neu starten → prüfen.**
Der Server läuft bis Schritt 6 ganz normal weiter und ist nur 1–2 Minuten
offline.

Dauer: ca. 20–30 Minuten, das meiste davon ist Warten auf den Build.

---

## Schritt 1 – Terminal vorbereiten und Docker starten

Die externe Platte muss angeschlossen sein. Im Terminal auf dem Mac:

```bash
source /Volumes/Martin1TB/DockerMac/env.sh
docker info >/dev/null 2>&1 || dockermac_start
```

`dockermac_start` braucht ca. 20 Sekunden und zeigt am Ende eine Zeile mit
`/swapfile ... 6G`. Das ist richtig so.

> Die erste Zeile (`source ...`) braucht **jedes neue Terminalfenster**,
> sonst findet der Mac `docker` nicht.

---

## Schritt 2 – Code aktualisieren

```bash
cd /Volumes/Martin1TB/Coden/Forum/storyden
git checkout main
git pull
git status
```

`git status` muss `nothing to commit, working tree clean` zeigen. Gebaut wird
genau dieser Stand. Gibt es noch ungespeicherte Änderungen, diese zuerst
committen. Sonst bekommt die Version im Admin-Bereich den Zusatz `-dirty`.

---

## Schritt 3 – Image bauen

```bash
cd /Volumes/Martin1TB/Coden/Forum/storyden/docker/compose/ubuntuserver
./build-image.sh
```

- Läuft in zwei Teilen: `1/2 Go-API vorbauen`, dann `2/2 Komplettes Image bauen`.
- Dauer: beim ersten Mal ca. 11 Minuten, danach meist deutlich weniger.
- Der Mac wird währenddessen langsam. Das ist normal.

Fertig ist es bei:

```
Build fertig in 11:00 min
Aufraeumen (aeltere storyden-server-Tags, verwaiste Images, Build-Cache ueber 15gb) ...
Weiter mit: ./copy-to-server.sh --image-only
```

Nach dem Build räumt das Skript den Mac automatisch auf: ältere
`storyden-server`-Images, verwaiste Images und Build-Cache über 15 GB werden
gelöscht. Abschalten mit `./build-image.sh --no-cleanup`, Grenze ändern mit
`DOCKER_CACHE_MAX=20gb ./build-image.sh`.

Ganz oben stehen außerdem die **Tags**, z. B.
`storyden-server:2026-11-29-b3518`. Diesen Tag notieren, er ist später der
Rücksprungpunkt.

**Bricht der Build ab** mit `error reading from server: EOF`, war der
Speicher zu knapp:

```bash
dockermac_swap
./build-image.sh
```

---

## Schritt 4 – Nur das Image übertragen

```bash
./copy-to-server.sh --image-only
```

- Startet auf dem Server kurz eine kleine Registry (Container
  `storyden-registry`), die nur über einen SSH-Tunnel vom Mac erreichbar ist,
  und schickt das Image dorthin. Docker überträgt dabei **nur die Schichten,
  die der Server noch nicht hat**, meist nur den geänderten Forum-Code.
  LibreOffice, Node usw. gehen nur beim allerersten Mal über die Leitung.
- Der Server holt sich das Image dann aus der Registry und gibt ihm die Tags
  `storyden-server:latest` und `storyden-server:<Tag aus Schritt 3>`. Danach
  wird die Registry wieder gestoppt.
- Anschließend räumt das Skript den Server auf: Es bleiben die **3 neuesten
  Versionen** zum Zurückrollen, ältere werden gelöscht. Eine Version, die
  gerade läuft, wird nie gelöscht. Mehr behalten: `--keep 5`, gar nicht
  aufräumen: `--no-cleanup`.
- Das laufende Forum merkt davon nichts.
- Am Ende steht z. B. `Image uebertragen in 25s: storyden-server:latest und
  storyden-server:2026-12-14-b3614` und `Uebertragung fertig.`

> **Einmalige Einrichtung auf dem Mac:** Docker in der Colima-VM muss an den
> Tunnel ohne HTTPS schicken dürfen. In
> `/Volumes/Martin1TB/DockerMac/colima/default/colima.yaml` steht dafür:
>
> ```yaml
> docker:
>   insecure-registries:
>     - host.lima.internal:5055
> ```
>
> Nach einer Änderung dort `dockermac_stop && dockermac_start`. Fehlt der
> Eintrag, bricht `copy-to-server.sh` mit genau diesem Hinweis ab. Die
> Registry ist trotzdem nicht offen: Sie hört auf dem Server nur auf
> `127.0.0.1`, und der Mac erreicht sie nur über SSH.

> **Notfall – alter Weg mit tar:** `./build-image.sh --save-tar` und dann
> `./copy-to-server.sh --image-only --tar`. Das überträgt wieder das ganze
> Image (mit LibreOffice ca. 600 MB).

> **Immer mit `--image-only`.** Ohne den Schalter werden `.env`, `db.sql` und
> `data.tar.gz` vom Mac auf den Server kopiert und überschreiben dort die
> echten Daten und Passwörter.

---

## Schritt 5 – Backup auf dem Server (Pflicht)

Die neue Version passt beim Start eventuell das Datenbankschema an. Deshalb
vorher sichern. Auf dem Server einloggen:

```bash
ssh unidentist@192.168.178.105
```

Dann **auf dem Server**:

```bash
cd ~/storyden
sudo bash backup.sh
```

- Fragt nach dem sudo-Passwort des Servers.
- Dauert ca. 2 Minuten (die Uploads sind ~3 GB). Das Forum kann in der Zeit
  etwas träge sein.
- Ende: `Backup fertig: ./backups/db-2026-11-29-1430.sql.gz, ./backups/assets-...`

Den Stempel (hier `2026-11-29-1430`) merken und das Backup prüfen:

```bash
cd ~/storyden/backups
ls -lh *2026-11-29-1430*
sudo gzip -t db-2026-11-29-1430.sql.gz && sudo gzip -t assets-2026-11-29-1430.tar.gz && echo GZIP_OK
sudo zcat db-2026-11-29-1430.sql.gz | tail -3
```

In Ordnung ist es, wenn:

- beide Dateien da sind: DB ca. 3–4 MB, Assets ca. 3 GB,
- `GZIP_OK` erscheint,
- die letzte Zeile des Dumps mit `\unrestrict` beginnt.

**Fehlt etwas davon: hier aufhören und nicht neu starten.**

> Meldet `backup.sh` `Datei hat sich beim Lesen geändert`, hat jemand während
> des Backups etwas hochgeladen. Das Archiv ist trotzdem vollständig. Wie oben
> prüfen und weitermachen.

---

## Schritt 6 – Neue Version starten

Weiter **auf dem Server**:

```bash
cd ~/storyden
docker compose up -d
sleep 40
docker compose ps
```

`storyden-storyden-1` muss `Up ... (healthy)` zeigen. Zusätzlich:

```bash
docker inspect storyden-storyden-1 --format 'Neustarts: {{.RestartCount}}'
grep STORYDEN_IMAGE .env
```

- `Neustarts: 0` ist richtig. Eine steigende Zahl oder `Up Less than a second`
  bedeutet Absturzschleife → sofort **Zurückrollen** (unten).
- `STORYDEN_IMAGE` muss fehlen oder `storyden-server:latest` sein. Steht dort
  ein altes Datum, läuft weiter die alte Version.

Release festhalten (Tag aus Schritt 3 einsetzen):

```bash
echo "$(date -Is) storyden-server:2026-11-29-b3518" >> ~/storyden/release-history.log
```

---

## Schritt 7 – Prüfen

Weiter **auf dem Server**, Fehler im Log der letzten 5 Minuten:

```bash
docker compose logs --since 5m storyden 2>&1 | grep -E '"level":"(ERROR|WARN)"' | tail
```

Leer oder nur einzelne Warnungen ist in Ordnung.

Dann im Browser auf https://unidentists.de:

1. **Mit dem Admin-Konto einloggen.** Viele Probleme treten nur eingeloggt
   als Admin auf.
2. Startseite, eine Kategorie und einen Beitrag öffnen, ein Bild ansehen.
3. Seiten sollen flott laden. Hängt die Seite eingeloggt spürbar, war früher
   oft ein Menü schuld, das zu viel auf einmal anzeigt. Dann zurückrollen und
   melden.

Server-Sitzung beenden: `exit`.

---

## Schritt 8 – Mac aufräumen

```bash
dockermac_stop
```

Das gibt die 5 GB RAM wieder frei. **Vor dem Abziehen der externen Platte
immer `dockermac_stop`.**

Alte Images und Build-Cache räumen `build-image.sh` und `copy-to-server.sh`
selbst auf, auf dem Mac und auf dem Server.

---

## Falls etwas schiefgeht: zurückrollen

**Auf dem Server.** Erst die vorhandenen Versionen anzeigen:

```bash
cd ~/storyden
docker images storyden-server
tail -3 release-history.log
```

Es sind immer die 3 neuesten Versionen da (siehe Schritt 4). Den Tag der
**vorherigen** Version in `.env` eintragen (`nano .env`):

```
STORYDEN_IMAGE=storyden-server:2026-11-20-b3480
```

```bash
docker compose up -d storyden
```

Reicht das nicht, weil die neue Version die Datenbank verändert hat, das
Backup aus Schritt 5 einspielen:

```bash
docker compose stop storyden
docker compose exec -T postgres psql -U storyden -d postgres -c "DROP DATABASE storyden WITH (FORCE);"
docker compose exec -T postgres psql -U storyden -d postgres -c "CREATE DATABASE storyden OWNER storyden;"
sudo gunzip -c backups/db-2026-11-29-1430.sql.gz | docker compose exec -T postgres psql -U storyden storyden
docker compose up -d storyden
```

Achtung: Alles, was seit dem Update im Forum geschrieben wurde, geht dabei
verloren.

Ist der Fehler behoben und eine neue Version da: in `.env` wieder
`STORYDEN_IMAGE=storyden-server:latest` setzen, sonst bleibt der Server auf
der alten Version.

---

## Kurzfassung

```bash
# Mac
source /Volumes/Martin1TB/DockerMac/env.sh
docker info >/dev/null 2>&1 || dockermac_start
cd /Volumes/Martin1TB/Coden/Forum/storyden && git checkout main && git pull && git status
cd docker/compose/ubuntuserver
./build-image.sh
./copy-to-server.sh --image-only
ssh unidentist@192.168.178.105
```

```bash
# Server
cd ~/storyden && sudo bash backup.sh          # Backup prüfen (Schritt 5)!
docker compose up -d && sleep 40 && docker compose ps
docker inspect storyden-storyden-1 --format 'Neustarts: {{.RestartCount}}'
echo "$(date -Is) storyden-server:<tag>" >> release-history.log
exit
```

```bash
# Mac
dockermac_stop
```

---

## Häufige Probleme

| Meldung | Ursache | Lösung |
| - | - | - |
| `command not found: docker` | `env.sh` nicht geladen | `source /Volumes/Martin1TB/DockerMac/env.sh` |
| `Docker laeuft nicht` | VM aus | `dockermac_start` |
| `Externe Platte nicht gemountet` | Platte nicht angeschlossen | Platte anschließen, dann Schritt 1 |
| Build: `error reading from server: EOF` | Speicher voll | `dockermac_swap`, Build wiederholen |
| Build hängt > 10 min ohne Ausgabe | VM festgefahren | `Strg+C`, `dockermac_stop`, `dockermac_start`, neu bauen |
| `Permission denied (publickey)` bei ssh/scp | SSH-Schlüssel fehlt auf diesem Mac | `ssh-copy-id unidentist@192.168.178.105` |
| Server: `pull access denied` / `404` | Image nicht geladen | Schritt 4 wiederholen |
| `Docker erlaubt keinen Push an host.lima.internal:5055` | Eintrag in `colima.yaml` fehlt | Siehe Kasten in Schritt 4 |
| `SSH-Tunnel konnte nicht aufgebaut werden` | Port 5055 auf dem Mac belegt (alter Tunnel) | `lsof -i :5055`, Prozess beenden, Schritt 4 wiederholen |
| Kein Platz mehr in der VM | Build-Cache voll | `DOCKER_CACHE_MAX=8gb ./build-image.sh` oder `docker builder prune` |
