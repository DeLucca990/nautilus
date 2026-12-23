# The service families' writes, switched off for `make dev` unless WRITE=1.
READONLY_ENV := NAUTILUS_RADARR_READONLY=1 NAUTILUS_SONARR_READONLY=1 \
	NAUTILUS_PROWLARR_READONLY=1 NAUTILUS_BAZARR_READONLY=1 \
	NAUTILUS_JELLYFIN_READONLY=1

.PHONY: build test dev up down logs

build:
	go build -o bin/nautilus-bot ./cmd/nautilus-bot

test:
	go test ./...

# Needs a bot token of its own: two processes polling one token fail with 409 Conflict.
dev: build
	NAUTILUS_ALLOW_CONTAINER_NAMES= $(if $(WRITE),,$(READONLY_ENV)) ./bin/nautilus-bot

up:
	mkdir -p data
	docker compose up -d --build

down:
	docker compose down

logs:
	docker compose logs -f nautilus-bot
