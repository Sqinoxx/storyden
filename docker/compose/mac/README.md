# Storyden auf dem Mac (externe Platte)

Alles Docker-bezogene liegt unter `/Volumes/Martin1TB/DockerMac` – die interne
Platte wird nicht benutzt:

| Pfad | Inhalt |
| --- | --- |
| `bin/`, `lima/` | colima, docker-CLI (arm64) |
| `docker-config/` | Docker-Config inkl. buildx/compose-Plugins (ersetzt `~/.docker`) |
| `colima/` | die Linux-VM: Images, Volumes, Build-Cache (~60 GB fest belegt) |
| `env.sh` | setzt PATH & Co. für das aktuelle Terminal |

Die Platte ist HFS+ (keine Sparse-Dateien), deshalb belegen die VM-Disks
sofort ihre volle Größe: 40 GB Daten + 20 GB System.

## Jedes Mal zuerst

```bash
source /Volumes/Martin1TB/DockerMac/env.sh
dockermac_start        # VM hochfahren (~20 s), danach geht docker
```

Ausschalten (gibt den RAM wieder frei): `dockermac_stop`.
Vor dem Abziehen der Platte **immer** `dockermac_stop`.

Die VM bekommt 5 GB RAM, 4 Kerne und 6 GB Swap (Swap-Datei in der VM,
wird von `dockermac_start` automatisch eingeschaltet). Ohne Swap killt der
OOM-Killer beim Build den Go-Compiler, der Daemon stirbt dann mit
`error reading from server: EOF`. Passiert das trotzdem: `dockermac_swap`
ausführen und den Build einfach nochmal starten.

## A) Image für den Ubuntu-Server bauen und ausliefern

Ersetzt `build-image.ps1` / `copy-to-server.ps1` vom Windows-PC.

```bash
cd /Volumes/Martin1TB/Coden/Forum/storyden/docker/compose/ubuntuserver
./build-image.sh                    # baut linux/amd64 als storyden-server:latest
./copy-to-server.sh --image-only    # nur geaenderte Schichten per SSH-Tunnel zum Server
```

`copy-to-server.sh` schickt das Image an eine Registry auf dem Server, die nur
während der Übertragung läuft und nur über einen SSH-Tunnel erreichbar ist.
Damit Docker in der VM dorthin ohne HTTPS schicken darf, steht in
`colima/default/colima.yaml` (seit 2026-12-14 eingetragen; nach Änderungen
`dockermac_stop && dockermac_start`):

```yaml
docker:
  insecure-registries:
    - host.lima.internal:5055
```

Beide Skripte räumen danach selbst auf (alte Images, Build-Cache über 15 GB,
auf dem Server alles außer den 3 neuesten Versionen). Ablauf im Detail:
`../ubuntuserver/MACOS-Ubuntu-Release.md`.

Danach wie gewohnt: Backup auf dem Server, dann `docker compose up -d`
(siehe `UPDATE-ohne-DB.md`). **Nie ohne `--image-only`** bei Updates – sonst
überschreibt die lokale `.env` die des Servers.

Erster Build ~11 min (Downloads), danach greift der Build-Cache. Ergebnis:
`transfer/storyden-amd64.tar`, ~195 MB.
Go und Next.js laufen nativ, nur der letzte Image-Schritt läuft für amd64
unter Rosetta.

## B) Das Forum lokal auf dem Mac laufen lassen

```bash
cd /Volumes/Martin1TB/Coden/Forum/storyden/docker/compose/ubuntuserver
./build-image.sh --platform linux/arm64 --repo storyden-mac --skip-save

cd ../mac
docker compose up -d
open http://localhost:8000
```

### Steuerung per Menü

```bash
./menu.sh                 # interaktives Menü (Start, Stop, Logs, Rebuild, Backup, ...)
./menu.sh start           # VM bei Bedarf hochfahren + Forum starten
./menu.sh stop            # Container stoppen, Daten bleiben
./menu.sh restart|rebuild|status|logs|open
./menu.sh off             # alles aus, danach kann die Platte ab
```

`env.sh` wird automatisch geladen.

Nach Code-Änderungen neu bauen und neu starten (Daten bleiben erhalten):

```bash
./rebuild.sh
```

Startet mit leerer Datenbank (erster registrierter Account wird Admin).
Mit den echten Forendaten testen:

```bash
./sync-db-from-server.sh            # Server-DB kopieren (nur lesend auf dem Server)
docker compose up -d
```

Dann ist das eine lokale Kopie mit echten Accounts – E-Mail-Versand ist hier
absichtlich aus, Bilder/Uploads fehlen (nur DB).

Mit Uploads, aus einem Backup-Dump (z.B. aus der Nextcloud):

```bash
./restore-from-backup.sh --fetch-uploads ~/Downloads/db-2026-11-29-0330.sql.gz
```

`--fetch-uploads` holt die Uploads per rsync vom Server nach `backups/uploads`
(nur lesend, ~3,6 GB, danach nur noch Änderungen). Ohne den Schalter kann als
zweites Argument ein vorhandener Uploads-Ordner angegeben werden. Umlaute in
Dateinamen werden beim Kopieren in den Container korrigiert (HFS+ speichert
sie zerlegt, Storyden findet die Dateien sonst nicht).

Nützlich:

```bash
docker compose logs -f storyden
docker compose down                 # stoppen, Daten bleiben
docker compose down -v              # stoppen UND lokale DB/Uploads löschen
```

## Platz aufräumen

```bash
docker system df                    # was belegt wie viel in der VM
docker builder prune                # Build-Cache leeren
docker image prune -a               # ungenutzte Images löschen
```

Das gibt Platz *innerhalb* der 40 GB frei, die Datei auf der Platte bleibt
gleich groß.
