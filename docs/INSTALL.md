# Running it in Docker

One image, [`pedrodl/nautilus`](https://hub.docker.com/r/pedrodl/nautilus), for amd64 and arm64,
holds one binary, `/nautilus-bot`. It is Debian slim because the bot runs `systemctl`.

The bot watches the machine it runs on, so its container is given that machine — its
network, its processes, its filesystems read-only, the Docker socket and the system bus. Each is
[explained below](#what-the-container-is-given). It is for a **Linux host running systemd**; on Docker
Desktop it would report the desktop's VM.

## The `.env`

The same variables as [outside Docker](DETAILS.md#configuration), plus one:

```sh
curl -fsSL -o .env https://raw.githubusercontent.com/DeLucca990/Homelab-MCP/main/.env.example
chmod 600 .env
getent group docker | cut -d: -f3   # → DOCKER_GID
```

| Variable | |
| --- | --- |
| `DOCKER_GID` | **required**: the id of the host's `docker` group, which the container joins to reach the socket |
| `SERVER_URL` and the API keys | the services to include — `http://localhost` reaches the ports the `*arr`s publish |
| `TELEGRAM_BOT_TOKEN`, `TELEGRAM_ALLOWED_USER_IDS` | **required**: the bot, and who may use it — [the rest of its settings](modules/telegram.md#2-the-env) |

The image sets `TZ=America/Sao_Paulo`, for the digest's hour and the times in answers; a `TZ` in
the `.env` replaces it.

## From a clone

```sh
git clone https://github.com/DeLucca990/Homelab-MCP.git && cd Homelab-MCP
cp .env.example .env && chmod 600 .env   # then fill it in
make up                                  # docker compose up -d --build
make logs
# [nautilus-bot] radarr at http://localhost:7878: read and write
# [nautilus-bot] telegram bot running for 1 user(s), 1 of them admin, with 25 tools: …
```

To update: `git pull && make up`.

## From Docker Hub

No source needed: the `.env` above, an empty `data` folder beside it (`mkdir data`) and a
`compose.yml` — on its own, or this service added to a compose you already have:

```yaml
services:
  nautilus-bot:
    image: pedrodl/nautilus:latest
    container_name: nautilus-bot
    env_file: .env
    network_mode: host
    pid: host
    user: "1000:1000"
    group_add: ["${DOCKER_GID}"]
    environment:
      - HOST_ROOT=/host
      - HOST_ETC=/host/etc
    volumes:
      - ./data:/data
      - /:/host:ro,rslave
      - /var/run/docker.sock:/var/run/docker.sock
      - /run/dbus:/run/dbus:ro
      - /run/systemd/system:/run/systemd/system:ro
    read_only: true
    tmpfs: [/tmp]
    restart: unless-stopped
```

```sh
docker compose up -d                          # start
docker compose pull && docker compose up -d   # update
```

| Tag | |
| --- | --- |
| `latest` | the newest release |
| `1` | every 1.x release, never a 2.0 that may break a `.env` that works |
| `1.2.3` | that release, for good |
| `edge` | the newest commit on `main`, not yet released |

## Voice messages

With a [Whisper container](modules/telegram.md#voice-messages) on the same host, set `WHISPER_URL`
in the `.env`, and `WHISPER_API_KEY` if it has an `API_KEY`. `compose.yml` stays as it is: under
`network_mode: host` the bot reaches Whisper at the port it **publishes** on the host, as it does
the `*arr`s, and cannot join a Docker network. A Whisper that only shares a network with other
containers needs a port of its own published, and `127.0.0.1` is enough:

```yaml
services:
  whisper:
    ports:
      - "127.0.0.1:9000:9000"   # WHISPER_URL=http://localhost:9000/asr?…
```

## What the container is given

Nothing in the container is privileged: it adds no capabilities, its filesystem is read-only, and
it runs as an ordinary user. What it can see of the host is what these lines hand it:

| In `compose.yml` | For | Without it |
| --- | --- | --- |
| `network_mode: host` | the `.env` meaning what it does outside Docker: `SERVER_URL=http://localhost` reaches the `*arr`s, and the hostname is the host's | `localhost` is the container; the `*arr`s need the host's address |
| `pid: host` | `/proc/1/mountinfo` being the host's mounts, and the process count the host's | the disks listed are the container's own |
| `/:/host:ro,rslave`, `HOST_ROOT=/host` | each of those mountpoints statted at `/host/<mountpoint>`; `rslave` lets a disk mounted later appear | every disk row is an error |
| `HOST_ETC=/host/etc` | the OS in `system_host_info` read from the host's `os-release` | it names the image's Debian |
| `/var/run/docker.sock`, `group_add: DOCKER_GID` | the Docker tools | they report that there is no Docker daemon |
| `/run/dbus`, `/run/systemd/system` | `system_service_status`: `systemctl` reaches the host's systemd over the system bus, as an unprivileged user — `list-units` and `show`, the two verbs it ever runs, are open to anyone there | services read as absent: *"in a container, mount the host's /run/systemd/system and /run/dbus"* |
| `user: "1000:1000"` | statting a mountpoint under a home directory, which only its owner can reach — as the systemd unit's `User=` did — and owning `data/` | that mountpoint's row says *permission denied* |
| `./data:/data` | [the bot's files](#the-bots-files) | the bot does not start: its filesystem is read-only |

The Docker socket is the one that matters: whoever can talk to it is root on the host, in a
container or out of one. It is why the [action tools](tools/DOCKER.md#turning-them-on) are off
until `NAUTILUS_ALLOW_CONTAINER_NAMES` names something. It is also why the bot's token and the
Anthropic key, both in the `.env`, are worth as much care as an SSH key: the process that holds
them holds the socket. Nothing listens on a port — the bot only opens connections outwards.

## The bot's files

The digest's totals (`digest.json`) and the [spending ledger](modules/telegram.md#spending-cost-and-the-daily-budget)
(`spend.jsonl`) are kept in `data/`, beside the `compose.yml`, mounted at `/data` — the image sets
`STATE_DIRECTORY=/data`, which is where the bot looks for its directory under systemd too. They
are plain files: `cat data/spend.jsonl` reads one, `scp` copies them off, and a backup of the
folder the compose is in takes them along.

`user:` makes the bot the folder's owner — `id -u` and `id -g`, 1000 for Ubuntu's first user — so
the files it writes are yours. Create the folder before the first start (`make up` does): one
that Docker creates belongs to root, and the bot will not start in a folder it cannot write,
rather than run and forget the day's spending on every restart:

```
[nautilus-bot] the bot's files go in /data, which it cannot write: open /data/.write-check-…: permission denied — …
```

Installed when these files were kept in a volume, `nautilus-bot-data`, they move to the folder
with the bot stopped:

```sh
docker compose stop nautilus-bot
mkdir -p data
docker run --rm -v nautilus-bot-data:/from:ro -v "$PWD/data":/to alpine \
  sh -c "cp -a /from/. /to/ && chown -R $(id -u):$(id -g) /to"
```

Then the bot's two new lines in `compose.yml` — `user:` and `./data:/data` in place of the
volume — the `volumes:` block at the end removed, and `docker compose up -d`. Once `/cost`
remembers what it did, `docker volume rm nautilus-bot-data`.

## Health

`docker ps` shows `healthy` within a couple of minutes. Every 30 seconds the bot asks Telegram who
it is and, when Telegram answers, touches a file in `/tmp`; `nautilus-bot healthcheck` is unhealthy
once that file is two minutes old. A service of yours being down does not count against it: saying
so is the bot's job.

Docker reports an unhealthy container; it does not restart it. A crash is what `restart:
unless-stopped` handles.

## Moving from the two-container version

Nautilus used to be two processes: an MCP server, `nautilus-mcp`, and the bot, which was its client.
The bot now does both jobs. Replace both services in `compose.yml` with the one above, and:

```sh
docker compose up -d --remove-orphans   # starts the bot, removes the old nautilus-mcp
```

`data/` and the `.env` carry over as they are. `NAUTILUS_HTTP_ADDR`, `NAUTILUS_HTTP_TOKEN` and
`NAUTILUS_URL` are no longer read and can go. An MCP client that was pointed at the server, such as
Claude Code, has nothing left to connect to: `claude mcp remove nautilus`.

## Moving from systemd

The unit and the container cannot run side by side: two bots on one token fail with `409 Conflict`.
Stop the unit, bring the bot's files into the folder, and start:

```sh
sudo systemctl disable --now nautilus-bot   # and nautilus-mcp, if it is from before the merge
mkdir -p data
sudo cp -a /var/lib/nautilus-bot/. data/ && sudo chown -R "$(id -u):$(id -g)" data
docker compose up -d
```

The `.env` carries over as it is, plus `DOCKER_GID`.

Installed before the project was called Nautilus, the units are `homelab-mcp` and
`homelab-telegram-bot`, the bot's files are in `/var/lib/homelab-telegram-bot`, and the `.env`
names its variables `HOMELAB_MCP_…` where they are now `NAUTILUS_…`:

```sh
sed -i 's/^HOMELAB_MCP_/NAUTILUS_/' .env
```

## When it does not work

| Symptom | Cause |
| --- | --- |
| `required variable DOCKER_GID is missing a value` | the `.env` has no `DOCKER_GID` |
| `cannot access the docker socket … permission denied` | `DOCKER_GID` is not the socket's group: `stat -c %g /var/run/docker.sock` |
| `path / is mounted on / but it is not a shared or slave mount` | a host whose `/` is not shared (systemd's default is shared): drop `,rslave` |
| a disk row saying *permission denied* | `user:` cannot reach that mountpoint: make it the owner's `id -u`:`id -g` |
| `the bot's files go in /data, which it cannot write` | `data/` is not the bot's `user:` — Docker created it, as root, because it was missing: `sudo chown -R 1000:1000 data` |
| `telegram: … 409 Conflict` | another process polls the same bot token — the systemd unit, or another install |
