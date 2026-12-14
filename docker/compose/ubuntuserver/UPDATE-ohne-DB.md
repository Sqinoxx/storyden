# Update auf den Ubuntu-Server – ohne Datenbank-Transfer

Diese Anleitung bringt eine neue Version von Storyden auf den laufenden
Ubuntu-Server. **Nur das Programm (Docker-Image) wird ausgetauscht.**
Datenbank, Uploads und Konfiguration bleiben auf dem Server und werden nicht
angefasst.

| Was | Wo | Beim Update |
| - | - | - |
| Datenbank | Server, Docker-Volume `storyden_postgres-data` | bleibt |
| Uploads/Bilder | Server, `~/storyden/data` | bleibt |
| Konfiguration/Secrets | Server, `~/storyden/.env` | bleibt |
| Programm (Frontend + Backend) | Docker-Image `storyden-server` | **wird ersetzt** |

Neue Tabellen und Spalten legt die App beim Start selbst an. Ein eigener
Migrationsschritt ist nicht nötig.

Dauer: etwa 10–20 Minuten, der Server ist davon nur 1–2 Minuten offline.

Der Hauptweg läuft **vom Mac** aus. Einrichtung und Start der Docker-VM
stehen in `../mac/README.md`, Hintergründe zu Speicher und Fehlern in
[MACOS-Ubuntu-Release.md](MACOS-Ubuntu-Release.md). Der alte Weg vom
Windows-PC steht im [Anhang](#anhang-vom-windows-pc).

Reihenfolge: **Code holen → bauen → übertragen → Backup → neu starten → prüfen.**

---

## Schritt 0 – Code auf dem Mac aktualisieren

Im Terminal auf dem Mac:

```bash
source /Volumes/Martin1TB/DockerMac/env.sh
cd /Volumes/Martin1TB/Coden/Forum/storyden
git checkout main
git pull
```

Gebaut wird genau dieser Stand. Was hier nicht aktuell ist, landet auch nicht
auf dem Server. Ist der Server nicht erreichbar, erst das Heimnetz-VPN
verbinden: `scutil --nc start "Heimnetzwerk verbinden"`.

---

## Schritt 1 – Image auf dem Mac bauen

Vorher andere Claude-Sitzungen, Browser und Editoren schließen. Der Mac hat
nur 8 GB RAM, und wenn er auslagert, bricht der Build mit einem
postcss-Timeout ab.

```bash
.claude/skills/release-ubuntu/mac-build.sh
```

- Das Skript startet die Docker-VM neu, prüft den Speicher, leert den
  Turbopack-Cache und baut dann für `linux/amd64` (etwa 4–10 Minuten).
- Meldet es zu viele Claude-Sitzungen oder zu viel Swap, Programme schließen
  und neu starten.
- Ohne die Prüfungen geht es auch direkt: `docker/compose/ubuntuserver/build-image.sh`.
- Vergibt zusätzlich einen Tag aus Datum und Build-Nummer (z. B.
  `storyden-server:2026-12-14-b3621`), damit man später zurückrollen kann.
  Auf dem Mac bleibt nur die neueste Version, älteres wird aufgeräumt.

---

## Schritt 2 – Nur das Image übertragen

```bash
docker/compose/ubuntuserver/copy-to-server.sh --image-only
```

`--image-only` ist der entscheidende Schalter: **Es werden weder `db.sql` noch
`data.tar.gz` noch `.env` übertragen.**

> **Niemals ohne `--image-only` aufrufen**, wenn der Server schon läuft. Sonst
> werden `.env` und alte Dumps vom Mac mitkopiert.

So funktioniert die Übertragung:

1. Auf dem Server startet eine kleine Registry (`storyden-registry`), die nur
   lokal auf dem Server erreichbar ist.
2. Der Mac baut einen SSH-Tunnel dorthin auf und schiebt das Image hinein.
   Dabei gehen **nur die geänderten Schichten** über das Netz, meist nur der
   Forum-Code. Normal dauert das 5–30 Sekunden.
3. Der Server holt das Image aus der Registry und nennt es
   `storyden-server:latest` und `storyden-server:<tag>`.
4. Die Registry wird wieder gestoppt. Auf dem Server bleiben die 3 neuesten
   Versionen zum Zurückrollen, ältere werden gelöscht.

Der laufende Container wird dabei nicht angefasst. Beim allerersten Mal (oder
wenn das Volume `storyden-registry` gelöscht wurde) muss das ganze Image
einmal hinüber, das dauert etwa 4 Minuten.

Funktioniert die Registry nicht, geht der alte Weg mit dem ganzen Image als
tar:

```bash
docker/compose/ubuntuserver/build-image.sh --save-tar
docker/compose/ubuntuserver/copy-to-server.sh --image-only --tar
```

---

## Schritt 3 – Geänderte Server-Dateien prüfen

`--image-only` überträgt nur das Programm. Hat sich im Repo z. B.
`docker-compose.yml` geändert (neue Variablen), muss die Datei separat auf den
Server:

```bash
ssh unidentist@192.168.178.105 'cat ~/storyden/docker-compose.yml' | diff - docker/compose/ubuntuserver/docker-compose.yml
```

Keine Ausgabe heißt: gleich. Sonst die alte Datei auf dem Server nach
`backups/` sichern, die neue mit `scp` hinüberkopieren und mit
`docker compose config -q` prüfen. Dasselbe gilt für `watchdog.sh`,
`backup.sh` und `Caddyfile`.

---

## Schritt 4 – Backup auf dem Server (Pflicht)

Auch wenn die Datenbank nicht übertragen wird: Beim Start passt die neue
Version das Datenbankschema an. Deshalb vorher sichern. Das Backup darf auch
schon laufen, während der Mac noch baut.

```bash
ssh unidentist@192.168.178.105
cd ~/storyden && sudo bash backup.sh
```

Dauert etwa 2 Minuten. Am Ende steht
`Backup fertig: ./backups/db-<stempel>.sql.gz, ./backups/assets-<stempel>.tar.gz`.
Prüfen:

```bash
cd ~/storyden/backups
ls -lh *<stempel>*
gzip -t db-<stempel>.sql.gz && gzip -t assets-<stempel>.tar.gz && echo GZIP_OK
zcat db-<stempel>.sql.gz | tail -3
```

Beide Dateien müssen da sein (DB einige MB, Assets einige GB), `GZIP_OK`
erscheinen und die letzte Zeile des Dumps mit `\unrestrict` beginnen.

> Meldet `backup.sh` `Datei hat sich beim Lesen geändert`, hat jemand während
> des Backups etwas hochgeladen. Das Archiv ist trotzdem vollständig.

---

## Schritt 5 – Auf dem Server neu starten und prüfen

```bash
cd ~/storyden
docker compose up -d
docker compose ps
```

Alle Container sollten nach etwa einer Minute `Up` bzw. `healthy` zeigen. Zeigt
`storyden-storyden-1` immer wieder `Up Less than a second`, startet er in einer
Schleife neu: sofort zurückrollen (siehe unten). Die Logs beim ersten Start
beobachten (Beenden mit `Strg+C`):

```bash
docker compose logs -f storyden
```

Alternativ im Menü: `./menu.sh` → Health-Check. Von außen:
`https://unidentists.de/healthz` muss `"status":"ok"` liefern.

Dann kurz im Browser prüfen:

1. Das Forum öffnen, mit dem Admin-Konto einloggen.
2. Einen Beitrag öffnen, ein Bild ansehen.
3. Läuft alles flüssig, das Release festhalten:
   `echo "$(date -Is) storyden-server:<tag> <commit>" >> ~/storyden/release-history.log`

Schritt 6 ist nur einmalig nach dem ersten Update mit den Sicherheitsfixes
nötig.

---

## Schritt 6 – Einmalig: Admin-Einstellungen setzen

Aufrufen: `https://<deine-domain>/admin?tab=system`
(Admin → Tab **System**)

### 6a) Client-IP: damit die App echte Besucher-IPs sieht

**Worum es geht:** Auf dem Server nimmt nicht Storyden die Besucher entgegen,
sondern Caddy. Caddy sorgt für HTTPS und reicht jede Anfrage an Storyden
weiter:

```
Besucher A (IP 91.12.34.56)  ┐
Besucher B (IP 84.98.76.54)  ├──►  Caddy (172.18.0.3)  ──►  Storyden
Angreifer  (IP 5.6.7.8)      ┘
```

Storyden sieht deshalb bei **jeder** Anfrage nur Caddy als Absender, also
immer dieselbe interne Adresse `172.18.0.x`. Die echte IP des Besuchers
schreibt Caddy in einen Zusatz-Header namens `X-Forwarded-For`. Storyden liest
ihn aber nur, wenn man ihm sagt, dass Caddy vertrauenswürdig ist.

**Warum das wichtig ist:** Das Rate-Limit („höchstens N Anfragen pro Stunde“)
wird **pro IP-Adresse** gezählt. Wenn alle dieselbe IP haben, teilen sich
alle Besucher ein gemeinsames Kontingent. Ein einzelner Angreifer oder Bot,
der viele Anfragen schickt, verbraucht das Kontingent dann für alle, und das
ganze Forum antwortet mit „Too many requests“.

**Einstellung** unter *Client IP strategy*:

| Feld | Wert |
| - | - |
| Client IP mode | **X-Forwarded-For with trusted proxy CIDRs** |
| Trusted proxy CIDRs | `172.16.0.0/12` |

`172.16.0.0/12` ist der Adressbereich, aus dem Docker die internen Adressen
der Container vergibt, also auch Caddys Adresse. Sinngemäß heißt die
Einstellung: „Anfragen, die von Caddy kommen, darfst du die echte
Besucher-IP glauben, allen anderen nicht.“

Unten auf **Save** klicken.

**Kontrolle:** Weiter unten auf derselben Seite zeigt Storyden an, welche IP
es für dich erkennt (*resolved IP*). Dort muss jetzt deine öffentliche
Internet-IP stehen (zum Vergleich z. B. auf wieistmeineip.de nachsehen), nicht
mehr `172.x.x.x`. Im Heimnetz kann dort auch deine lokale Adresse
`192.168.178.x` stehen, das ist ebenfalls richtig.

Das lässt sich bewusst nicht über die `.env` einstellen. Diese Einstellung
steht in der Datenbank und bleibt bei allen künftigen Updates erhalten, sie
ist also nur **einmal** nötig.

### 6b) Login-Sperre einstellen (optional)

Unter *Login lockout*:

| Feld | Bedeutung | Standard |
| - | - | - |
| Failed logins before lockout | So viele falsche Passwörter in Folge darf ein Konto bekommen, bevor es gesperrt wird | 5 |
| Lockout duration | So lange bleibt das Konto nach dem letzten Fehlversuch gesperrt | 15 Minuten |

Die Sperre gilt **pro Konto** (E-Mail-Adresse oder Benutzername), egal von
welcher IP die Versuche kommen. Ein erfolgreicher Login vor Erreichen der
Grenze setzt den Zähler zurück. Wer gesperrt ist, bekommt auch mit dem
richtigen Passwort erst nach Ablauf der Sperrzeit wieder Zugang.

Die Rate-Limits pro IP stehen darüber unter *Rate limits*. Die
Standardwerte passen für ein Forum dieser Größe und müssen normalerweise nicht
geändert werden.

---

## Falls etwas schiefgeht: zurückrollen

**1. Altes Image wählen:**

```bash
docker images storyden-server
```

Den Tag der Vorversion in `~/storyden/.env` eintragen:

```
STORYDEN_IMAGE=storyden-server:2026-12-14-b3614
```

Nach dem nächsten erfolgreichen Update wieder auf `storyden-server:latest`
zurückstellen.

**2. Datenbank auf den Stand vor dem Update zurücksetzen.** Die neue Version
hat das Schema erweitert. Die alte Version kommt mit dem erweiterten Schema
nicht sicher zurecht, deshalb das Backup aus Schritt 4 einspielen:

```bash
cd ~/storyden
docker compose stop storyden
docker compose exec -T postgres psql -U storyden -d postgres -c "DROP DATABASE storyden WITH (FORCE);"
docker compose exec -T postgres psql -U storyden -d postgres -c "CREATE DATABASE storyden OWNER storyden;"
gunzip -c backups/db-<stempel-aus-schritt-4>.sql.gz | docker compose exec -T postgres psql -U storyden storyden
docker compose up -d storyden
```

Achtung: Alles, was zwischen Update und Zurückrollen im Forum geschrieben
wurde, geht dabei verloren. Deshalb nach dem Update zügig prüfen (Schritt 5).

---

## Kurzfassung (Mac)

```bash
source /Volumes/Martin1TB/DockerMac/env.sh
cd /Volumes/Martin1TB/Coden/Forum/storyden && git pull
.claude/skills/release-ubuntu/mac-build.sh
docker/compose/ubuntuserver/copy-to-server.sh --image-only
```
```bash
# Server
cd ~/storyden && sudo bash backup.sh      # Backup prüfen!
docker compose up -d && docker compose ps
```

---

## Anhang: vom Windows-PC

Auf dem Windows-PC gibt es keine Registry-Übertragung: Das ganze Image geht
als tar hinüber und wird mit `docker load` geladen. Das dauert einige Minuten,
und alte Versionen werden auf dem Server nicht automatisch aufgeräumt.

**Code aktualisieren** (PowerShell):

```powershell
cd F:\Zahnmedizin\Forum\storyden
git checkout main
git pull
```

**Backup** auf dem Server wie in Schritt 4. Zusätzlich lässt es sich auf den
PC holen:

```powershell
scp -r unidentist@192.168.178.105:~/storyden/backups F:\Storyden-Backups\
```

**Image bauen:**

```powershell
cd F:\Zahnmedizin\Forum\storyden\docker\compose\ubuntuserver
.\build-image.ps1
```

- Baut für `linux/amd64`. Falls `uname -m` auf dem Server `aarch64` zeigt:
  `.\build-image.ps1 -Platform linux/arm64`
- Vergibt zusätzlich einen Datums-Tag zum Zurückrollen.

**Nur das Image übertragen:**

```powershell
.\copy-to-server.ps1 -ServerUser unidentist -ImageOnly
```

**Niemals ohne `-ImageOnly`**, sonst werden `.env` und alte Dumps vom PC
mitkopiert.

**Neu starten und prüfen** wie in Schritt 5.

Kurzfassung Windows:

```powershell
cd F:\Zahnmedizin\Forum\storyden; git pull
cd docker\compose\ubuntuserver
.\build-image.ps1
.\copy-to-server.ps1 -ServerUser unidentist -ImageOnly
```
```bash
# Server
cd ~/storyden && sudo bash backup.sh && docker compose up -d && docker compose ps
```
