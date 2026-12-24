# Nautilus — the details

A Telegram bot that puts a Linux home server in a chat — system health, Docker containers, Radarr,
Sonarr, Prowlarr, Jellyfin and Bazarr — with Claude for questions in plain words. A single static
Go binary. To install the published image, see [INSTALL.md](INSTALL.md).

## Tools

**77 tools — an overview, a digest, seven families and one that reads reference documents — and
never all at once.** A default install registers 10; the rest appear only when the environment authorises them. Full specifications,
one page per family:

| Family | Tools | Reference |
| --- | --- | --- |
| **Overview** | one call that checks every family below and reports only what is wrong | [docs/tools/README.md](tools/README.md#nautilus_overview) |
| **Digest** | the same over the last day: what arrived, failed, is late or restarted, and the totals to compare with tomorrow | [docs/tools/README.md](tools/README.md#nautilus_daily_digest) |
| **System** | host info, CPU, memory, disk, systemd units | [docs/tools/SYSTEM.md](tools/SYSTEM.md) |
| **Docker** | container status, logs, and — opt-in — exec and restart | [docs/tools/DOCKER.md](tools/DOCKER.md) |
| **Radarr** | library, queue, lookup, health, interactive search, import, history, calendar, and seven writes | [docs/tools/RADARR.md](tools/RADARR.md) |
| **Sonarr** | library, missing episodes, queue, lookup, health, interactive search, import, history, calendar, and nine writes | [docs/tools/SONARR.md](tools/SONARR.md) |
| **Prowlarr** | indexer status and tests, app sync, direct search, and four writes | [docs/tools/PROWLARR.md](tools/PROWLARR.md) |
| **Jellyfin** | sessions, health, users, library search, activity log, and seven writes | [docs/tools/JELLYFIN.md](tools/JELLYFIN.md) |
| **Bazarr** | subtitle status, wanted list, providers, manual search, and six writes | [docs/tools/BAZARR.md](tools/BAZARR.md) |

What they are for, in one line each: [docs/tools/README.md](tools/README.md).

Claude is given two more things: **[procedures](tools/PROCEDURES.md)**, which state the order to
diagnose something in, and **[reference documents](tools/RESOURCES.md)**, which hold what the tools
accept: the quality profiles and root folders each `*arr` actually has, and
[what this install registered](tools/RESOURCES.md#nautilusserverconfiguration) along with the
variable that would enable whatever it did not.

The point of the whole thing is the details a plain `df -h` / `docker ps` / a glance at
Radarr will not tell you:

- **Inode exhaustion.** A filesystem can fail with `no space left on device` while still
  showing free bytes.
- **Crash loops that read as healthy.** A service or container restarting every few seconds
  is `active` and `running` in any point-in-time check.
- **Containers killed for their memory limit.** `docker ps` shows `Exited (137)`, which reads
  like an application error.
- **Logs that exist nowhere on disk.** Most images write to stdout, so looking for a log file
  inside the container finds nothing.
- **Downloads that are not downloading.** A stalled torrent and a healthy one are both a row
  with a progress bar — and a download that finished but could not be imported leaves the file
  on disk with the movie still missing.
- **A film that is late versus one that is not out.** Radarr shows both as monitored with no
  file; only one of them is a problem.
- **A series is never simply there.** "Monitored" says nothing about a show with 59 of its
  62 episodes on disk — the answer is a count, and which three are missing is a level below
  that again.
- **One download, fourteen queue rows.** A Sonarr season pack is a single file that appears
  once per episode it holds, so removing any one of those rows removes all of them.
- **A pinned CPU that is not a fault.** A media server transcoding and one in trouble look
  identical from a load average — and "transcoding" itself covers a container rewrite costing
  nothing and a re-encode costing a whole core, per viewer.
- **A stream playing to nobody.** A client that lost its network is still *playing* as far as
  Jellyfin is concerned, and the transcode behind it is still running.
- **A library scan that has been failing.** Radarr reports the film imported, the file is on
  disk, and it is in no library anyone can see.

## Requirements

- **Go 1.26+** to build ([install](https://go.dev/dl/))
- **Linux** for the intended target. It compiles and runs on macOS and Windows too, but the
  filtering heuristics (snap packages, Docker layers) and the CPU breakdown assume a Linux host.
- Or **Docker** alone, in place of Go — [docs/INSTALL.md](INSTALL.md)

Docker access needs membership in the `docker` group. The read-only system tools need no
elevation, and the bot runs with the privileges of whoever launches it — normally the
`User=` of [its systemd unit](#under-systemd), not root.

## Clone and build

```sh
git clone https://github.com/DeLucca990/Homelab-MCP.git
cd Homelab-MCP
make build
```

That produces `bin/nautilus-bot`. Equivalent without `make`:

```sh
go build -o bin/nautilus-bot ./cmd/nautilus-bot
```

## Configuration

Everything is environment variables, read **once, at startup** — restart the bot after
changing any of them.

| Variable | Enables | Reference |
| --- | --- | --- |
| `NAUTILUS_ALLOW_CONTAINER_NAMES` | `docker_container_exec`, `docker_container_restart` | [docs/tools/DOCKER.md](tools/DOCKER.md#turning-them-on) |
| `SERVER_URL` + `RADARR_API_KEY` | the whole Radarr family | [docs/tools/RADARR.md](tools/RADARR.md#configuration) |
| `NAUTILUS_RADARR_READONLY` | drops Radarr's seven writes | [docs/tools/RADARR.md](tools/RADARR.md#configuration) |
| `SERVER_URL` + `SONARR_API_KEY` | the whole Sonarr family | [docs/tools/SONARR.md](tools/SONARR.md#configuration) |
| `NAUTILUS_SONARR_READONLY` | drops Sonarr's nine writes | [docs/tools/SONARR.md](tools/SONARR.md#configuration) |
| `SERVER_URL` + `PROWLARR_API_KEY` | the whole Prowlarr family | [docs/tools/PROWLARR.md](tools/PROWLARR.md#configuration) |
| `NAUTILUS_PROWLARR_READONLY` | drops Prowlarr's four writes | [docs/tools/PROWLARR.md](tools/PROWLARR.md#configuration) |
| `SERVER_URL` + `JELLYFIN_API_KEY` | the whole Jellyfin family | [docs/tools/JELLYFIN.md](tools/JELLYFIN.md#configuration) |
| `NAUTILUS_JELLYFIN_READONLY` | drops Jellyfin's seven writes | [docs/tools/JELLYFIN.md](tools/JELLYFIN.md#configuration) |
| `SERVER_URL` + `BAZARR_API_KEY` | the whole Bazarr family | [docs/tools/BAZARR.md](tools/BAZARR.md#configuration) |
| `NAUTILUS_BAZARR_READONLY` | drops Bazarr's five writes | [docs/tools/BAZARR.md](tools/BAZARR.md#configuration) |
| `DOCKER_GID` | **required in Docker** — the host's `docker` group, which the container joins to reach the socket | [docs/INSTALL.md](INSTALL.md#the-env) |
| `TELEGRAM_BOT_TOKEN` + `TELEGRAM_ALLOWED_USER_IDS` | **required** — the bot, and who may use it | [docs/modules/telegram.md](modules/telegram.md#2-the-env) |
| `TELEGRAM_ADMIN_USER_IDS` | the bot's users who may also remove, stop, restart and reconfigure — the rest read and add | [docs/modules/telegram.md](modules/telegram.md#admins) |
| `TELEGRAM_DAILY_BUDGET_USD` | the most a day of the bot's natural language may cost before it pauses until midnight | [docs/modules/telegram.md](modules/telegram.md#spending-cost-and-the-daily-budget) |
| `TELEGRAM_DIGEST_AT` | when the bot sends the admins its daily digest — `17:00` unless set, `off` for never | [docs/modules/telegram.md](modules/telegram.md#the-daily-digest) |
| `WHISPER_URL` | voice messages, transcribed by a Whisper of your own; `WHISPER_API_KEY` when it has a key | [docs/modules/telegram.md](modules/telegram.md#voice-messages) |

### A `.env` file

The simplest way to configure it, and the only one that works the same on every machine
with a clone: a `.env` at the root of the repo, read on startup.

```sh
# .env — chmod 600, and already in .gitignore
SERVER_URL=http://localhost
RADARR_API_KEY=your-radarr-key
SONARR_API_KEY=your-sonarr-key
JELLYFIN_API_KEY=your-jellyfin-key
BAZARR_API_KEY=your-bazarr-key
PROWLARR_API_KEY=your-prowlarr-key
NAUTILUS_ALLOW_CONTAINER_NAMES=jellyfin,sonarr,radarr
```

One `SERVER_URL` serves every service because each fills in its own port — Radarr's 7878,
Sonarr's 8989, Prowlarr's 9696, Jellyfin's 8096, Bazarr's 6767 — so keep it a bare host. Written with a port
(`http://nas:7878`) it can only reach one of them.

`make build` and run — no wrapper, no shell. The rules:

- **Where it is looked for**, in order: next to the executable, then one directory above it
  (`bin/nautilus-bot` → the root of the repo), then the working directory. The cwd is last and cannot
  be relied on — a systemd unit without `WorkingDirectory=` runs with `/` — but it is what lets
  `go run ./cmd/nautilus-bot` from the repo root find the file, since `go run` builds the binary into
  a temporary directory.
- **The environment always wins.** A variable already set is left alone, so a systemd
  `EnvironmentFile` or `VAR=x ./bin/nautilus-bot` still overrides the file. It is a fallback, not an authority.
- **Syntax**: `KEY=VALUE`, one per line, parsed by
  [`joho/godotenv`](https://github.com/joho/godotenv). `#` comments, blank lines and a leading
  `export` are fine. Only the first `=` splits, so a base64 key ending in `=` survives. Quote a
  value to protect spaces or a `#`. **A `$` is expanded**, so single-quote any secret containing
  one — `KEY='a$b'`. Unquoted or in double quotes it is read as a variable reference and the
  value arrives truncated. A malformed line is an error quoting the text it choked on.
- Finding no file at all is not an error — the variables may come from the environment.

Prefer a wrapper? The same file is valid shell:

```sh
#!/bin/sh
set -a; . /home/ubuntu/repos/Homelab-MCP/.env; set +a
exec /home/ubuntu/repos/Homelab-MCP/bin/nautilus-bot
```

**What to avoid is the `VAR=value command` prefix for an API key.** The whole command line is
world-readable through `/proc`, so `ps aux` on that machine shows it to any local user. A
container allowlist is not a secret and is fine there; a key is not. For the same reason, keep
the `.env` itself `chmod 600` — the bot does not check the permissions for you.

### Checking whether it took

The bot states what it registered on startup, on stderr — `make logs` in Docker,
`journalctl -u nautilus-bot` for a systemd install:

```
[nautilus-bot] radarr at http://localhost:7878: read and write
[nautilus-bot] sonarr at http://localhost:8989: read and write
[nautilus-bot] jellyfin at http://localhost:8096: read and write
[nautilus-bot] bazarr at http://localhost:6767: read and write
[nautilus-bot] prowlarr at http://localhost:9696: read and write
[nautilus-bot] telegram bot running for 1 user(s), 1 of them admin, with 75 tools: …
```

A service missing from those lines was not configured, and its tools were never registered. If
the assistant says it has no way to act on something, that is why: it is telling the truth.

The `.env` itself is read silently. Only a failure to read one is logged, and it is not fatal:

```
[nautilus-bot] env file: /home/ubuntu/repos/Homelab-MCP/.env: unexpected character "\n" in variable name near "BROKEN LINE" — continuing without it
```

So a file that seems to have had no effect is either off the search path, or holds a variable
that was already set in the environment and lost to it. Neither case is reported — check the
service lines above against the `.env` you expected to be read.

## Approving actions

Thirty-five tools change something, and thirty-four of them stop before acting. They
describe the operation, wait for a decision, and bind the approval to that exact operation with a
fingerprint — so approving `ls /config` cannot execute `rm -rf /config`, approving one
film cannot add another, and approving a search of season 3 cannot search all nine seasons.

The exception is `bazarr_library_sync`, which only runs now the copy of Radarr's or Sonarr's
library that Bazarr makes on its own schedule anyway.

The question arrives in the chat as a message with **Aprovar** / **Recusar** buttons, showing the
exact operation. No answer in two minutes counts as no, and no setting skips it. The Docker
allowlist holds whatever anyone approves.

The mechanism, and what the fingerprint does and does not protect:
[docs/ARCHITECTURE.md §3](ARCHITECTURE.md#3-waiting-for-a-user-response).

## On Telegram

`/status`, `/disk`, `/queue` and the rest call their tool directly, and anything else — *"why
hasn't Dune downloaded?"* — goes to Claude with every tool this install has. Long polling, so it
needs no inbound port.

```sh
# .env
TELEGRAM_BOT_TOKEN=123456:ABC...      # from @BotFather
TELEGRAM_ALLOWED_USER_IDS=11111111    # numeric ids; everyone else is ignored
TELEGRAM_ADMIN_USER_IDS=11111111      # only these may remove, restart or reconfigure
ANTHROPIC_API_KEY=sk-ant-...          # optional: without it, commands only
```

Setup, systemd unit, and how the approval buttons are bound to the person who asked:
[docs/modules/telegram.md](modules/telegram.md).

## Running it

One long-lived process, which logs to **stderr** and shuts down cleanly on `Ctrl+C` (SIGINT) and
on SIGTERM. Run only one per bot token: Telegram answers a second with `409 Conflict`.

```sh
./bin/nautilus-bot
make dev            # built from source, with the services' writes off; WRITE=1 turns them on
```

### In Docker

`compose.yml` runs it from the same `.env`, plus `DOCKER_GID`:

```sh
cp .env.example .env && chmod 600 .env   # or the .env you already have
make up                                  # docker compose up -d --build
make logs
```

The container is given the host — its network and processes, its filesystems read-only,
the Docker socket and the system bus — so every tool answers about the machine, not the
container, and the `.env` reads as it does outside Docker. What each mount is for, the image on
Docker Hub and moving from the unit below: [docs/INSTALL.md](INSTALL.md).

### Under systemd

The unit, and what each line is for: [docs/modules/telegram.md](modules/telegram.md#3-systemd). No
`EnvironmentFile` is needed: the binary finds the `.env` itself, next to the executable and one
directory above it. That also avoids the differences between systemd's parser and
[this one](#a-env-file). The `User=` must be in the `docker` group for the container tools.

To update: `git pull && make build && sudo systemctl restart nautilus-bot`.

## Documentation

```
docs/tools/            the specification — what each tool, procedure and resource takes and answers
docs/modules/          the design — how each integration is built, and why
docs/ARCHITECTURE.md   the shape both of those sit in
```

| | |
| --- | --- |
| [docs/tools/README.md](tools/README.md) | the tool index, the overview tool, and the conventions every tool shares |
| [docs/tools/PROCEDURES.md](tools/PROCEDURES.md) · [docs/tools/RESOURCES.md](tools/RESOURCES.md) | the order to diagnose in, and the values the tools accept |
| [docs/tools/SYSTEM.md](tools/SYSTEM.md) · [docs/tools/DOCKER.md](tools/DOCKER.md) · [docs/tools/RADARR.md](tools/RADARR.md) · [docs/tools/SONARR.md](tools/SONARR.md) · [docs/tools/JELLYFIN.md](tools/JELLYFIN.md) · [docs/tools/BAZARR.md](tools/BAZARR.md) · [docs/tools/PROWLARR.md](tools/PROWLARR.md) | per-family reference |
| [docs/ARCHITECTURE.md](ARCHITECTURE.md) | layering, tool registration, approvals, the fingerprint |
| [docs/INSTALL.md](INSTALL.md) | running it in Docker: the image, what the container is given and why, health |
| [docs/modules/](modules/) | one page per integration: [system](modules/system.md), [docker](modules/docker.md), [radarr](modules/radarr.md), [sonarr](modules/sonarr.md), [jellyfin](modules/jellyfin.md), [bazarr](modules/bazarr.md), [prowlarr](modules/prowlarr.md), [telegram](modules/telegram.md) |

## Project layout

```
cmd/nautilus-bot/    entrypoint: .env loading, signal handling
internal/dotenv/     reads a .env into the environment before anything is registered
internal/tools/      what the bot can do — tool registration, schemas, text rendering, approval,
                     procedures and resources
internal/overview/   every cheap check at once, composed from the collectors below
internal/system/     collection layer — gopsutil calls
internal/services/   systemd units, over systemctl
internal/containers/ docker, over the Engine API on the unix socket
internal/radarr/     radarr, over its v3 HTTP API
internal/sonarr/     sonarr, over its v3 HTTP API
internal/quality/    matches "4k" to a quality profile, for Radarr and Sonarr
internal/jellyfin/   jellyfin, over its HTTP API
internal/bazarr/     bazarr, over its HTTP API
internal/prowlarr/   prowlarr, over its v1 HTTP API
internal/whisper/    speech to text, over whisper-asr-webservice's HTTP API
internal/telegram/   the chat — commands, Claude for plain words, voice messages, approval buttons,
                     the daily digest
```

The split is deliberate: the collectors know nothing about tools or Telegram, so they stay testable
and reusable, and `internal/tools` owns everything the model sees — tool descriptions, JSON schemas
and the rendered tables.

```sh
go test ./...
```

covers the Radarr client against a mock Radarr — URL normalisation, queue classification,
missing versus unreleased, id resolution and every refusal the add path makes — and the same
for Sonarr, plus what is only true there: episode counting, season packs sharing one
download, and the three search scopes hashing apart so an approval for one season cannot run
against a whole series. The interactive search, manual import and editor tools
are covered on both: Radarr's and Sonarr's own release order kept, a guid of any length handed
back byte for byte behind an 8-character id, an import that sends back the quality and languages
the *arr parsed, an edit that sends only the named fields, and the 400 that testall answers with
read as the result it is.

The Jellyfin client is covered the same way, against a mock Jellyfin: the authorization header
it sends — which is the one thing it cannot borrow from the `*arr` clients, and a regression
there would look exactly like an expired key — the tick and timestamp conversions, the
four-way split of what a stream actually costs, a stale session told apart from a paused one,
and a health call that degrades into warnings rather than failing when the key turns out not
to be an administrator key. Its writes are covered against a second mock that records every
request: a user's preferences and policy sent back whole with only the named fields changed,
every spelling of Brazilian Portuguese landing on `por`, the pre-10.9 routes tried when the
current ones 404, and a stale stream stopped by ending its transcode rather than by a command
its absent app would never receive.

The Bazarr client has its own mock Bazarr: every spelling of Brazilian Portuguese landing on
Bazarr's invented `pb` rather than the European `pt`, a throttled provider told apart from an
unused `*arr`, a search that has not landed yet reported as pending rather than found or
failed, a manual-search token of kilobytes handed back byte for byte behind an 8-character
id, and the shift syntax Bazarr's own UI sends.

The Prowlarr client is covered against a mock Prowlarr: a backoff that has run out told
apart from a failing indexer, Prowlarr's tag rule for which app receives what, the 400 that
`testall` answers with read as the result it is, an edit that sends only the fields named, a
search that never returns the download link carrying Prowlarr's key, and an add whose
credentials are masked in the confirmation and sent byte for byte.

It also covers the surfaces added around those: the overview, including that a service being
down does not withhold the checks that worked, and `internal/tools`: that only an explicit yes
acts, that an approval does not cover what changed while it was open, that arguments are
validated, and that procedures and resources appear only where the tools they name do.

## Built with

- [go-telegram/bot](https://github.com/go-telegram/bot) — Telegram
- [anthropics/anthropic-sdk-go](https://github.com/anthropics/anthropic-sdk-go) — Claude
- [google/jsonschema-go](https://github.com/google/jsonschema-go) — tool schemas and their validation
- [shirou/gopsutil](https://github.com/shirou/gopsutil) — system metrics

## Contributions
Feel free to reach me out or open a PR!
