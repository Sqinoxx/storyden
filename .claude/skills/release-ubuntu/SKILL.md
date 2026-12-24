---
name: release-ubuntu
description: Release the current Storyden (unidentists.de) version to the production Ubuntu server - build the amd64 image on the Mac, push only changed layers through a temporary registry over SSH, back up the server, restart, and verify including a logged-in admin performance check. Use when the user asks to release, deploy, ship or update the live forum.
---

# Release Storyden to the Ubuntu server

Production: `unidentists.de`, server `192.168.178.105` (x86_64), SSH user `unidentist`,
compose project `~/storyden` (containers `storyden-storyden-1`, `storyden-postgres-1`,
`storyden-caddy-1`, `storyden-watchdog-1`). Scripts live in `docker/compose/ubuntuserver/`.
Human-facing version of this process: `docker/compose/ubuntuserver/UPDATE-ohne-DB.md`.

The main path is the **Mac** (repo `/Volumes/Martin1TB/Coden/Forum/storyden`, Docker in a
Colima VM on the external drive, see `docker/compose/mac/README.md`). The Windows PC flow is
in the appendix.

Talk to the user in German. Order: **build → transfer image → backup → release → verify**.
Backup may run in parallel with the build (it only loads the server), but never restart the
app before a verified backup exists.

## 0. Ask up front (one message)

The repo is PUBLIC. Never write passwords into files, commits or memory.

Ask for:
- the server's sudo password (needed for the backup, `backups/` is owned by root)
- admin login (username + password) for the post-release performance check, ONLY if the user
  invoked the skill with the argument `admin-check` (`/release-ubuntu admin-check`). Without
  that argument do not ask for it and skip the logged-in admin check in step 6 (the anonymous
  checks still run); say in the final report that it was skipped.

SSH itself works with the key, no password. Test with
`ssh -o BatchMode=yes unidentist@192.168.178.105 "echo ok"`. If unreachable from the Mac,
connect the home VPN: `scutil --nc start "Heimnetzwerk verbinden"`.

## 1. Preflight

```bash
cd /Volumes/Martin1TB/Coden/Forum/storyden
git fetch origin main; git status -sb
```

- Uncommitted changes would ship. Ask whether to commit them first. The build tag is
  `YYYY-MM-DD-b<commit count>`; rebuilding the same commit overwrites the tag on the server,
  which removes that rollback point. Commit first.
- What is new since the last release: `ssh ... "tail -3 ~/storyden/release-history.log"`
  (written in step 5) and `git log --oneline <last-commit>..HEAD`.
- **Check the running prod for a crash loop before releasing**:
  `docker inspect storyden-storyden-1 --format '{{.RestartCount}} {{.State.StartedAt}}'` and
  `journalctl -k --since -3h | grep -i "killed process"`. On 2026-11-17 the API was OOM-killed
  every ~15 min for 9 hours unnoticed: a truncated PDF made `ledongthuc/pdf` loop forever in
  OCR text extraction, and the backfill retried the asset stuck in `processing` after each
  restart. The log line right before each `storyden http server starting` names the culprit.
  Stop the loop first by setting that asset's `ocr_status` to `skipped` (ask the user: prod
  DB write), then fix the code.
- **Review new frontend code for the 2026-11-11 regression pattern**: any `<Menu.Root>`,
  `<Popover.Root>`, `<Dialog.Root>` etc. with `<Portal>` that is rendered once per list
  item (sidebar categories, thread cards, members) MUST have `lazyMount`, otherwise every
  hidden menu is rendered up front. Nested submenus listing the whole category tree inside
  each category menu produced 64,000 DOM nodes and made the site unusable for admins only.
  Use `lazyMount` but NOT `unmountOnExit` when the menu contains dialog/modal triggers
  (edit/delete/create items), or those dialogs close with the menu.
  Quick check: `git diff <last-commit>..HEAD -- web/src | grep -nE "Menu.Root|Portal"`.
- Image-only transfer never updates the server's files. Diff them:
  `ssh ... 'cat ~/storyden/docker-compose.yml' | diff - docker/compose/ubuntuserver/docker-compose.yml`
  (same for `watchdog.sh`, `backup.sh`, `Caddyfile` if they changed in the release). If the
  repo version differs (e.g. new env vars), ask the user before copying it (back up the old
  one to `backups/` first, then `docker compose config -q`).

## 2. Build (Mac)

**Close inactive Claude sessions first** (the user wants this as part of every release; they
cannot see which sessions are open). `mcp__ccd_session_mgmt__list_sessions` (limit ~20) lists
them; each row with `live: true` has a `pid`. Kill (`kill <pid>`) every live session whose
`state` is `idle` or `unread`. Never touch one that is `working` or `needs_input`, this session
itself, or `claude rc` (Remote Control). The transcript survives; the app restarts the session
when it is opened. Name the closed sessions in the final report. Then
`mac-build.sh --check` must report at most 6 `claude` processes.

If it still reports more than 6 (2026-12-20: 8), the extras are Remote Control child sessions
(`claude --print --sdk-url ...`, parent = `claude rc`, not listed by `list_sessions`). The user
has authorized closing unnecessary ones: find this session's own pid by walking `$PPID` up
(`ps -o pid=,ppid=,command=`), never kill that one or `claude rc` itself, and kill the OLDEST
child sessions with low CPU (`ps -o pid,etime,time,%cpu`) until the count is 6. Keep the newest
ones, the user may be using them. Name the killed pids and ages in the final report. Do not use
`--force` as a shortcut.

```bash
.claude/skills/release-ubuntu/mac-build.sh   # run_in_background, ~4-10 min
```

Success ends with `Compiled successfully` and `Build fertig in ...`. The script keeps only the
newest local tag and <=15 GB build cache.

The Mac has only 8 GB RAM; the Colima VM takes 5 GB. With many Claude sessions open the
Mac swaps, everything in the VM runs 10-20x slower, and Next.js fails with `Node.js
subprocess crashed while evaluating loaders [postcss] ... timeout while receiving message
from process` on `src/app/global.css` (Panda extraction: 60-90 s healthy, 450-1600 s when
swapping). Turbopack then stores that failure in the `/storyden/.next/cache` build cache mount
and replays it on every later build (identical `Extracted in (...ms)` number = replay).
`mac-build.sh` handles all of it: restarts the VM, refuses to build when more than 6 `claude`
processes run or Mac swap is above 3.5 GB (exit 3: ask the user to close other Claude
sessions/browsers, then rerun), deletes that cache mount, builds, and prints the diagnosis if
the timeout still happens. `--check` runs only the preflight, `--force` builds anyway. Do not
"fix" this with background priority (`taskpolicy -b`) or lower Go parallelism: that only
makes the VM slower (tried and reverted 2026-12-07).

## 3. Transfer the image only

```bash
docker/compose/ubuntuserver/copy-to-server.sh --image-only
```

**Never without `--image-only`**: otherwise the Mac's `.env` and old dumps overwrite the
server's.

The script starts a `registry:2` container on the server (`storyden-registry`, bound to
127.0.0.1:5055, volume `storyden-registry`), opens an SSH tunnel, pushes, lets the server pull
and tag `storyden-server:latest` + `:<tag>`, then stops the registry again. Only changed
layers travel: ~5-30 s for a normal release, ~2 s when nothing changed. The registry volume
keeps the layers (~600 MB); if it is ever deleted, the next push sends everything once
(~4 min, as on the first run 2026-12-14). Afterwards it cleans up: the server keeps the 3
newest `storyden-server` tags (never the running one, `--keep N` to change), garbage-collects
the registry, and prints free disk space. Loading does not touch the running container.

Requires `host.lima.internal:5055` under `docker.insecure-registries` in
`$COLIMA_HOME/default/colima.yaml`; the script says so if it is missing. If the registry way
fails and cannot be fixed quickly, fall back to the full tar:
`docker/compose/ubuntuserver/build-image.sh --save-tar` +
`copy-to-server.sh --image-only --tar`.

## 4. Backup (server, needs sudo)

```bash
printf '%s\n' "$PW" | ssh -o BatchMode=yes unidentist@192.168.178.105 \
  "sudo -S -p '' bash -c 'bash /home/unidentist/storyden/backup.sh </dev/null'"
```

`</dev/null` must be inside the `bash -c`, otherwise sudo itself gets no stdin. Takes a few
seconds: uploads go to a snapshot folder `assets-<STAMP>/` where unchanged files are hardlinks
to the previous snapshot. Then verify with the stamp it printed (`db-YYYY-MM-DD-HHMM`):

```bash
ssh -o BatchMode=yes unidentist@192.168.178.105 "cd ~/storyden/backups && ls -lh db-<STAMP>.sql.gz && gzip -t db-<STAMP>.sql.gz && echo GZIP_OK && zcat db-<STAMP>.sql.gz | tail -3 && ls assets-<STAMP> && du -sh --exclude=semdex assets-<STAMP>"
```

Required: DB ~3-5 MB (not tiny), `GZIP_OK`, the dump ends with a `\unrestrict ...` line
(pg_dump finished), and `assets-<STAMP>/` exists with `assets` inside (`du -sh` on the folder
alone shows the full ~3-4 GB, hardlinks included). `semdex/` is `drwx------` and not readable
without sudo, hence `--exclude=semdex`; otherwise `du` exits 1 with `Permission denied`. The script's last line reports how many
files were new. Otherwise stop and report.

## 5. Release

```bash
ssh -o BatchMode=yes unidentist@192.168.178.105 "cd ~/storyden && docker compose up -d 2>&1 | tail -5 && sleep 40 && docker compose ps --format '{{.Name}} {{.Image}} {{.Status}}' && docker inspect storyden-storyden-1 --format '{{.Image}} restarts={{.RestartCount}}'"
```

- `storyden-storyden-1` must be `Up ... (healthy)` with `restarts=0`; its image ID must equal
  `docker images storyden-server:latest --format '{{.ID}}'` on the Mac.
- `Up Less than a second` after the 40 s sleep means a crash loop (2026-11-14: a startup
  backfill panicked because it uploaded an asset without a session in the context). Roll back
  at once with `STORYDEN_IMAGE=storyden-server:<previous tag>` in `.env` +
  `docker compose up -d storyden`; no DB restore is needed if the release had no migration.
  Set it back to `latest` afterwards.
- `~/storyden/.env` must not pin `STORYDEN_IMAGE` to an old tag (`grep STORYDEN_IMAGE`).
- Record the release:
  `ssh ... "echo \"\$(date -Is) storyden-server:<tag> <commit>\" >> ~/storyden/release-history.log"`

## 6. Verify

```bash
ssh -o BatchMode=yes unidentist@192.168.178.105 'cd ~/storyden; docker compose logs --since 5m storyden 2>&1 | grep -E "\"level\":\"(ERROR|WARN)\"" | cut -c1-250 | tail; curl -s -o /dev/null -k --resolve unidentists.de:443:127.0.0.1 -w "HTTP %{http_code} %{time_total}s\n" https://unidentists.de/; curl -s -k --resolve unidentists.de:443:127.0.0.1 https://unidentists.de/healthz'
```

Server-side request durations are in the app log (`"duration"` field). Normal: almost all
under 100 ms; one slow first request after restart is fine. `/healthz` must report
`"status":"ok"`.

**Logged-in admin check (only with the `admin-check` argument, otherwise skip).** Anonymous checks missed the 2026-11-11 regression
because it only affected admins. The web path must be absolute:

```bash
STORYDEN_USER='<admin>' STORYDEN_PASS='<password>' \
PLAYWRIGHT_BROWSERS_PATH=/Volumes/Martin1TB/ms-playwright \
node .claude/skills/release-ubuntu/perf-check.mjs "$PWD/web"
```

Healthy baseline: DOM ~3,200 on `/`, ~6,300 on `/d`; longtasks max < 400 ms; heap 35-60 MB;
body portals 5-60. The script prints `RESULT: SLOW` (exit 1) above DOM 10k / longtask 1 s /
300 portals / 150 MB. `pre-rendered submenus` shows which menu renders eagerly - that is
where to add `lazyMount`. If slow: fix, rebuild, transfer, `docker compose up -d storyden`
(no new backup needed for frontend-only fixes), re-check.

## Rollback

1. `docker images storyden-server` on the server, pick the previous tag, set
   `STORYDEN_IMAGE=storyden-server:<tag>` in `~/storyden/.env`.
2. The new version may have migrated the schema, so restore the step-4 backup:

```bash
cd ~/storyden
docker compose stop storyden
docker compose exec -T postgres psql -U storyden -d postgres -c "DROP DATABASE storyden WITH (FORCE);"
docker compose exec -T postgres psql -U storyden -d postgres -c "CREATE DATABASE storyden OWNER storyden;"
gunzip -c backups/db-<STAMP>.sql.gz | docker compose exec -T postgres psql -U storyden storyden
docker compose up -d storyden
```

Everything written to the forum after the release is lost. Confirm with the user first.

## Other pitfalls

- Never run `pnpm dev` or `go run ./cmd/backend` (CLAUDE.md). `task test:e2e:ci -- <spec>` is allowed.
- `tests/category/category-move-into.spec.ts` fails at `row.hover()` even on unchanged code
  (onboarding covers the collapsed sidebar on a fresh test DB). Not a release blocker.
- Foreground `sleep` is blocked; long steps go in `run_in_background` and you get notified.
- Never write DB dumps, `.env` copies or keys under tracked paths (`transfer/` is gitignored).
- Final report to the user: build tag + commit, transfer time, backup file names/sizes,
  container status, perf-check numbers, anything skipped. Remind them to change any password
  they pasted into chat.

---

## Appendix: Windows PC

Repo `F:\Zahnmedizin\Forum\storyden`, Docker Desktop (~6 GB RAM). Steps 0, 1, 4-6 are the same
except for the commands below. There is no registry transfer on Windows: the full image goes
over as a tar (~190 MB+, minutes).

**Build.** Building Go and Next.js in parallel crashed the daemon (`failed to receive status:
rpc error: code = Unavailable desc = error reading from server: EOF`), so `build-image.ps1`
builds the Go stage first on its own. Run it with `run_in_background: true` and **no output
redirection**: in Windows PowerShell 5.1, `*>&1`/`2>&1` turns docker's progress output on
stderr into a terminating NativeCommandError under `$ErrorActionPreference = "Stop"`.

```powershell
cd F:\Zahnmedizin\Forum\storyden\docker\compose\ubuntuserver; .\build-image.ps1
```

The build number is a runtime env of the image (last Dockerfile lines), not part of the
Next.js build: a commit that only touches Go must show the `next build` step as `CACHED`.

If the daemon crashes: check `docker info`, then retry. Success ends with
`Fertig: ...\transfer\storyden-amd64.tar`. If the output stops for over 10 minutes (often in
`Creating an optimized production build`) and `docker info` hangs, the daemon is stuck: stop
the build, kill `Docker Desktop`, `com.docker.backend` and `docker`, run
`wsl.exe --terminate docker-desktop`, then start
`C:\Users\schmi\AppData\Local\Programs\DockerDesktop\Docker Desktop.exe` and rebuild.

**Transfer.**

```powershell
cd F:\Zahnmedizin\Forum\storyden\docker\compose\ubuntuserver
.\copy-to-server.ps1 -ServerUser unidentist -ImageOnly
```

Never without `-ImageOnly`. Old tags are not cleaned up automatically on this path.

**Backup.** PowerShell pipes stdin to native programs with a UTF-8 BOM and CRLF, so the
password arrives as `\xEF\xBB\xBFpassword\r\n` and sudo rejects it. Strip both on the server
side. Do not retry blindly after a failure: inspect with `"x" | ssh ... "od -c"` first.

```powershell
"<SUDO_PASSWORD>" | ssh -o BatchMode=yes unidentist@192.168.178.105 "tail -c +4 | tr -d '\r' | sudo -S -p '' bash -c 'bash /home/unidentist/storyden/backup.sh </dev/null'"
```

**Verify.** Use the Bash tool (Git Bash) for commands with nested quotes/JSON; PowerShell
mangles them. Perf check:

```powershell
$env:STORYDEN_USER="<admin>"; $env:STORYDEN_PASS="<password>"
node F:\Zahnmedizin\Forum\storyden\.claude\skills\release-ubuntu\perf-check.mjs F:\Zahnmedizin\Forum\storyden\web
Remove-Item Env:STORYDEN_USER, Env:STORYDEN_PASS
```

**Pitfall.** The e2e harness leaves `next start --port 3001` running, so the next run fails
with `EADDRINUSE :::3001`. Before rerunning, kill only that process (check its command line
contains `next` `start` `3001`).
