<p align="center">
  <img src="assets/nautilus.png" alt="Nautilus" width="480">
</p>

# Nautilus

A Telegram bot that puts a Linux home server in your chat — disks, memory, systemd, Docker, Radarr,
Sonarr, Prowlarr, Jellyfin and Bazarr — with Claude to answer in plain words. Ask *"why hasn't Dune
downloaded?"* instead of SSH-ing in.

## Lore

In Jules Verne's *Twenty Thousand Leagues Under the Sea*, the Nautilus is Captain Nemo's
submarine. From its salon he watches the sea through great windows, and on the walls of his room
hang the instruments he sails by — the manometer that gives the depth, the thermometer, the
compass, the log. This Nautilus reads a server the same way, below the surface a glance at it
shows: a disk out of inodes with bytes to spare, a container restarting every few seconds while
it reads as *running*, a download that finished and was never imported.

## Install

You need a Linux server with systemd and Docker, a bot of your own from
[@BotFather](https://t.me/BotFather) and your numeric id from [@userinfobot](https://t.me/userinfobot);
for questions in plain words, an Anthropic API key from [platform.claude.com](https://platform.claude.com).

```sh
mkdir -p data   # the bot's files
curl -fsSL -o .env https://raw.githubusercontent.com/DeLucca990/Homelab-MCP/main/.env.example
chmod 600 .env   # DOCKER_GID, the bot's token and users, the API keys
```

A `compose.yml` beside it:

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

The bot is handed the host — its network, processes, filesystems read-only, the Docker socket
and the system bus — so it answers about the machine, not the container. It keeps its files
— the digest's history and what Claude has cost — in `data/`, as the folder's owner: `user:` is
`id -u`:`id -g`, 1000 for Ubuntu's first user. What each line is for, and moving from systemd:
[docs/INSTALL.md](docs/INSTALL.md).

## Using it

`/status`, `/disk`, `/docker`, `/queue` and `/sessions` call one tool each and cost nothing;
`/help` lists the rest. Anything else goes to Claude with every tool this install has. The admins get a digest of the last day at 17:00.

With a [Whisper](docs/modules/telegram.md#voice-messages) container of your own, what you would
write to Claude can be said in a voice message instead.

Radarr, Sonarr, Prowlarr, Jellyfin and Bazarr appear only when their key is in the `.env`, and
container exec and restart only for the containers `NAUTILUS_ALLOW_CONTAINER_NAMES` names.
Nothing that changes the server — adding a film, restarting a container — runs before you approve
that exact operation, with **Aprovar** / **Recusar** buttons in the chat.

## More

- [docs/INSTALL.md](docs/INSTALL.md) — the Docker install: what the container is given and why, health, moving from systemd
- [docs/DETAILS.md](docs/DETAILS.md) — every setting, approvals, running from source and under systemd, tests
- [docs/tools/README.md](docs/tools/README.md) — every tool, procedure and resource
- [docs/modules/telegram.md](docs/modules/telegram.md) — the bot: commands, admins, the digest, spending
- [docs/ARCHITECTURE.md](docs/ARCHITECTURE.md) — how it is built
