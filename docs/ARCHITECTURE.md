# Architecture

How the tools are built, how one stops midway to ask the user for permission,
and what the approval fingerprint does and does not protect.

This document is the **general** shape. What is specific to one integration lives
next to it:

| Module | Design notes | Tool reference |
| --- | --- | --- |
| System and systemd | [modules/system.md](modules/system.md) | [tools/SYSTEM.md](tools/SYSTEM.md) |
| Docker | [modules/docker.md](modules/docker.md) | [tools/DOCKER.md](tools/DOCKER.md) |
| Radarr | [modules/radarr.md](modules/radarr.md) | [tools/RADARR.md](tools/RADARR.md) |
| Sonarr | [modules/sonarr.md](modules/sonarr.md) | [tools/SONARR.md](tools/SONARR.md) |
| Jellyfin | [modules/jellyfin.md](modules/jellyfin.md) | [tools/JELLYFIN.md](tools/JELLYFIN.md) |
| Prowlarr | [modules/prowlarr.md](modules/prowlarr.md) | [tools/PROWLARR.md](tools/PROWLARR.md) |
| Bazarr | [modules/bazarr.md](modules/bazarr.md) | [tools/BAZARR.md](tools/BAZARR.md) |

---

## 1. Layout

```
cmd/nautilus-bot/main.go     .env loading, signal handling
internal/dotenv/             .env → process environment, before registration
internal/telegram/           the chat — commands, Claude, voice messages, approval buttons, the daily digest
internal/whisper/            speech to text                     (whisper-asr-webservice's HTTP API)
internal/tools/              what the bot can do — registration, handlers, rendering, approval,
                             procedures and resources
internal/overview/           every cheap check at once          (composes the collectors below)
internal/digest/             what happened over a window        (composes the same, and the overview)
internal/quality/            "4k" → the quality profile for it  (shared by radarr and sonarr)
internal/system/             host, CPU, memory, disk            (gopsutil)
internal/services/           systemd units                      (systemctl)
internal/containers/         docker                             (Engine API over the unix socket)
internal/radarr/             radarr                             (v3 HTTP API)
internal/sonarr/             sonarr                             (v3 HTTP API)
internal/jellyfin/           jellyfin                           (HTTP API)
internal/prowlarr/           prowlarr                           (v1 HTTP API)
internal/bazarr/             bazarr                             (HTTP API, form-encoded writes)
```

Each layer knows only the ones below it. **`internal/tools` never touches the OS
and never hears of Telegram**: it asks for an approval through a function it was
given. **The collectors never know tools exist**: they return plain structs, and
`internal/tools` decides how to present them.

That has one consequence worth stating on its own, because it was originally
violated and the bug it caused was invisible: **warnings are computed in the
collector, not in the renderer.** The overview and the digest are built from the
structs, so a warning that exists only in a rendered table never reaches them.

---

## 2. How a tool works

### Registration

Everything is registered in `internal/tools/register.go`:

```go
Add(s, Tool{
    Name:        "system_disk_usage",
    Everyone:    true,
    Description: "...",
}, handleDiskStats)
```

`Add` is generic over the handler's input type. From that Go type it generates
the tool's **input schema** by reflection, so the schema the model sees is
derived from the struct — it cannot drift from the code. `jsonschema:"..."`
struct tags become field descriptions:

```go
type diskInput struct {
    IncludeAll bool `json:"include_all,omitempty" jsonschema:"if true, includes pseudo-filesystems, snaps and duplicate mounts that are normally filtered out"`
}
```

Those tags are the only documentation the model gets about a parameter. Treat
them as prompt text, not as comments.

### Handler shape

Every handler has the same signature:

```go
func(ctx context.Context, in In) (string, error)
```

The arguments are validated against the schema before the handler runs, so an
unknown or misspelt one is an error rather than silently dropped. The text is
the whole answer: Claude and the commands get the same one. An error goes to
Claude as a failed tool result, in its own words.

Rendering is deliberate, not decorative: `system_disk_usage` returns a `df`-style
table and `system_memory_stats` a `free`-style one, because that shape is dense
and already familiar. The shared table renderer lives in
`internal/tools/render.go`.

### Who may call it

`Everyone: true` opens a tool to every allowed user; **a tool that says nothing is
admin only**, so forgetting the field never opens one up. The bot enforces it
before the tool runs ([modules/telegram.md](modules/telegram.md#admins)).

### Conditional registration

A tool the environment does not authorise is **never created**, which is a
stronger guarantee than one that exists and refuses:

```go
if allowed := containers.ActionAllowlist(); len(allowed) > 0 { ... }  // docker actions
if radarr.Configured() { ... }                                       // the radarr family
if radarr.ReadOnly() { return }                                      // its seven writes
if sonarr.Configured() { ... }                                       // and the same, per service
if jellyfin.Configured() { ... }                                     // the jellyfin family
if jellyfin.ReadOnly() { return }                                    // its seven writes
if bazarr.Configured() { ... }                                       // the bazarr family
if bazarr.ReadOnly() { return }                                      // its five writes
if prowlarr.Configured() { ... }                                     // the prowlarr family
if prowlarr.ReadOnly() { return }                                    // its four writes
```

Every family with writes has its own read-only switch, and a family without
writes has none: a setting that turns nothing off is worse than an absent one,
because an operator who sets it believes something happened. Jellyfin was that
case until its first write, and the switch arrived with it.

**Which means the environment must be complete before `tools.New()` is called.**
`cmd/nautilus-bot/main.go` loads the `.env` first for exactly that reason: a variable
that arrives after registration changes nothing, because the tool it would have
enabled was already not created. `internal/dotenv` never overwrites a variable
that is already set, so the file is a fallback: whatever the operator supplied
deliberately still wins.

The same predicates decide the procedures and the resources, for a stronger reason:
a tool that does not exist cannot be called, but a **procedure** naming a tool
that does not exist reads as authoritative and sends the model at nothing. So
the one for downloads is left out without an `*arr`, and the tool names inside
both expand to the ones this install actually has.

The result is 10 tools on a default install and up to 77 fully configured:

| Family | Always | Needs config | Confirms |
|---|---|---|---|
| Overview and digest (2) | all | – | – |
| Reference documents (1) | `nautilus_resource_read` | – | – |
| System (5) | all | – | – |
| Docker (4) | status, logs | exec, restart — **allowlist** | exec, restart |
| Radarr (15) | – | all — **URL + API key** | add, search, remove, queue_remove, release_grab, import, movie_edit |
| Sonarr (18) | – | all — **URL + API key** | add, season_monitor, search, remove, queue_remove, release_grab, import, series_edit, episode_monitor |
| Jellyfin (12) | – | all — **URL + API key** | library_scan, session_stop, session_message, user_preferences_set, user_access_set, transcoding_set, mark_played |
| Prowlarr (10) | – | all — **URL + API key** | indexer_update, indexer_add, indexer_remove, apps_sync |
| Bazarr (10) | – | all — **URL + API key** | search, download, sync, profile_set, providers_reset |

The five service families gate independently: one configured and the others not
is a normal install, and each has its own key. Jellyfin has a second axis the
others do not — most of what its health tool reads is administrator-only, so a
key that authenticates can still be refused per request. That is handled inside
the module rather than at registration: a tool that exists and answers with the
sections it could read beats one that is absent because a subset of its requests
would fail. See [modules/jellyfin.md](modules/jellyfin.md#admin-rights-are-a-second-axis-of-configured).

### Procedures, resources, and what belongs in each

Three things, and the choice between them is not stylistic. A **tool** answers
a question about the machine right now. A **resource** holds reference data that
is stable, read through the one tool `nautilus_resource_read`. A **procedure**
holds knowledge about the order to do things in, which no single tool
description can carry because a model meets those one at a time; it goes in the
system prompt.

The test that settled every case here: *would this be a round trip whose
successful outcome is an error?* Discovering a quality profile otherwise means
guessing a name and reading the refusal that lists them. That is reference data
wearing a tool's clothes, so it became [a resource](tools/RESOURCES.md). And
*would a model reading only one tool description ever learn this?* The reason a
Sonarr search finds nothing is that the season is unmonitored — a fact that
lives in a different tool entirely, so it became
[a procedure](tools/PROCEDURES.md).

### The overview composes; it does not duplicate

`nautilus_overview` runs every cheap check at once and reports only what needs
attention. It lives in `internal/overview/`, which imports the other collectors
and imports nothing from `internal/tools` — the same rule as every other collector,
applied to a collector whose sources are collectors.

**Every warning it reports is the one that area's own tool produced, unchanged.**
That is what stops the overview and the tool behind it from ever disagreeing, and
it is why the overview cannot be the place a new judgement is invented. It makes
exactly two of its own, both stated where they are computed and both conditions
no existing collector calls a warning: a writable filesystem over 90%, and memory
over 90% or swap over 50%.

**It drops warnings in exactly one place, and that is a different act from
altering one.** Jellyfin's health collector marks its encoding findings as
`StandingWarnings`: they describe how the server is *configured* rather than
what is wrong with it *now*. A machine with no GPU has no hardware acceleration
every second of its life, and an overview that opens with that on every glance
is one nobody reads twice — so the jellyfin section leaves them out and stays
`ok`. The two surfaces do not disagree, because they are not answering the same
question: `jellyfin_system_health` is asked "how is this set up", and it still
reports every one of them. And the condition stops being standing the moment
something is paying for it, which arrives in the overview anyway — as a
software-transcode warning out of the session list.

Two distinctions it holds that a simple aggregate would lose:

- **Absent is not failed.** A host with no Docker daemon and a host whose Docker
  daemon is refusing connections are different answers with different fixes.
- **Fullest is not filling up.** The disk section is about the fullest filesystem
  something can still *write* to. A read-only mount at 100% is an ISO or a
  squashfs image, and reporting it is how a monitor teaches its reader to ignore
  it.

### The digest is the overview over time, and remembers nothing

`nautilus_daily_digest` (`internal/digest/`) answers what happened over a window —
by default the last day — the way the overview answers what is wrong now, and
under the same rule: it imports collectors and nothing from `internal/tools`, and
what needs attention in it is the overview's own warnings, taken unchanged.

It keeps **no state**. Everything in it is either an event a service
timestamped — an import, a failure, a release date, a sign-in — filtered to the
window, or a reading of the machine now. Nothing is "since the last call",
because a report that remembered would answer one person differently depending
on what another had asked before. Comparing today with yesterday is the
caller's job, and `Totals` is what it is given to do it with: disk use per
writable filesystem, subtitles wanted, failing indexers, container restart
counts. The scheduled digest keeps those in a file of its own
([modules/telegram.md](modules/telegram.md#the-daily-digest)).

Two judgements are its own, stated where they are computed:

- **Late has a grace.** A release is late once it has been out six hours
  without a file; an episode that aired an hour ago with nothing yet is the
  normal case. The late window is the digest window shifted back by that
  grace, so digests 24 hours apart judge each release exactly once — never
  twice, never not at all.
- **A reboot is one line, not twenty.** Containers whose state began with the
  boot are left out of the container list, since "the host rebooted" already
  says why.

---

## 3. Waiting for a user response

A tool that changes something has to stop halfway, reach the human, and continue
only if the answer is yes. `internal/tools/approval.go` implements it in one
place for every one of them — a fix applied to one copy and missed in another
would fail silently.

The handler works out what it is about to do and says so:

```go
if err := requireApproval(ctx, approval{message: ..., fingerprint: ...}); err != nil {
    return "", err
}
// only reached once the user has approved exactly this
```

`Set.Call` drives it:

1. **The handler runs** and stops at `requireApproval`, which returns a
   `needsApproval` error carrying the question. Nothing has changed yet.
2. **`Set.Call` asks**, through the `Approver` the set was built with — in the
   bot, `Approvals.Ask`, which sends the message with its two buttons and waits.
3. **On a yes, the handler runs again from the top**, with the approved
   fingerprint in its context. `requireApproval` compares it with the one just
   computed, and lets the handler through only if they match.

```mermaid
sequenceDiagram
    participant M as Claude
    participant S as Set.Call
    participant H as handler
    participant U as user, in the chat

    M->>S: docker_container_restart{container: jellyfin}
    S->>H: run
    H-->>S: needsApproval{question, fingerprint}
    S->>U: Restart the container "jellyfin"?
    U-->>S: Aprovar
    S->>H: run again, with the approved fingerprint
    H->>H: same fingerprint?
    H->>H: restart, poll until settled
    H-->>S: result
    S-->>M: result
```

**Why run it twice instead of waiting in the middle.** A question can stay open for
minutes, and the state it was about moves meanwhile: Radarr reassigns queue ids
whenever the queue refreshes. Resolving everything again after the answer is what
notices (§4.3), and doing it in `Set.Call` means no handler can forget to.

### Reading the answer

Anything short of an explicit yes stops the action:

| Answer | Outcome |
|---|---|
| approved | proceed to the fingerprint check |
| declined | `<refusal>: the user declined it` |
| no answer in time, the question could not be sent, anything else | `<refusal>: the user did not answer` |
| asking failed | `<refusal>: asking the user: …` |

The `refusal` prefix ("command not run", "movie not added", "no search was
started") is phrased so that whatever the model reports back names **what did not
happen**. A model that paraphrases an error loosely still cannot turn it into
"done".

---

## 4. Security

### 4.1 The layers

| Layer | Applies to | Depends on |
|---|---|---|
| Registration gate | every action tool | the environment alone |
| Docker allowlist | exec, restart | the environment alone |
| Admin only | what destroys or administers | who sent the message |
| Human confirmation | every action tool but `bazarr_library_sync` | a person reading it |
| Fingerprint | the same | what the handler puts in it |

The first two hold regardless of how a user or a model behaves. None of them
holds against someone who controls the process itself: it has the Docker socket.
What each module gates on is in its own page:
[docker](modules/docker.md#the-three-layers),
[radarr](modules/radarr.md#configuration-and-reachability),
[sonarr](modules/sonarr.md#configuration).

### 4.2 The fingerprint

The gap the other layers leave: the question and the action are two runs of the
handler, minutes apart. The fingerprint ties them: a hash of what the operation
**is**, taken when the question is asked and again when it is about to act. If
they differ, the action is refused:

```go
func fingerprint(parts ...string) string {
	h := sha256.New()
	for _, p := range parts {
		binary.Write(h, binary.BigEndian, uint32(len(p)))
		h.Write([]byte(p))
	}
	return hex.EncodeToString(h.Sum(nil))[:32]
}
```

Callers pass the tool name as the first part, so an approval given for one tool
cannot satisfy another. That is not hypothetical: the Docker tools once had a
helper of their own that hashed `(container, argv)` without the tool name, and
`docker_container_restart` passed it the synthetic argv `["restart"]` — the same
fingerprint as an exec of the literal command `restart` in the same container.
Both now go through `fingerprint`, and `internal/tools/approval_test.go` holds
them apart.

**Why the length prefixes.** Concatenating the parts would make `["rm","-rf"]`
and `["rm-rf"]` hash identically — the boundary between two values is semantic,
and a hash that ignores it lets an approval for one operation authorise a
different one. Writing each part's length before its bytes makes the encoding
unambiguous.

| Property | Result |
|---|---|
| `["rm","-rf"]` vs `["rm-rf"]` | different |
| `("ab",["x"])` vs `("a",["bx"])` | different |
| `docker_container_restart radarr` vs `docker_container_exec radarr restart` | different |

**What it proves:** the operation now being executed is the one that was shown to
the human. It is only as good as its parts: what a handler leaves out can change
unnoticed.

### 4.3 Where an argument is not self-describing, fingerprint the resolution

The Docker tools hash arguments the caller supplied, and that is enough because
`(container, argv)` says everything about what will happen.

The Radarr and Sonarr tools cannot: `tmdb_id: 438631` and `queue_id: 9` mean
whatever the service currently says they mean, and the service changes
underneath. So those handlers **resolve first and hash the resolution** — the
film, the quality profile, the folder, the queue item's title — on both runs.
The human then approves "Dune (2021) at UHD-2160p into /movies" rather than a
number, and state that moved while the question was open produces a
mismatch instead of an action against different values. Worked examples in
[modules/radarr.md](modules/radarr.md#adding-resolve-first-act-second).

Sonarr adds a second thing to hash, because there the arguments hide **how much**
an operation does as well as what it touches. `sonarr_series_search` is one tool
over three Sonarr commands, so the resolved scope — series, season, sorted
episode ids — is what gets fingerprinted, and an approval for one season cannot
execute against the whole series. Likewise the number of episodes riding on a
queue row: a row that was one episode when it was shown and a fourteen-episode
season pack by the time it was approved is a different removal, and hashes as
one. See [modules/sonarr.md](modules/sonarr.md#scale-is-part-of-the-operation).

The general shape: **a confirmation is only worth as much as the distance between
what the human read and what the code then did.**

### 4.4 Untrusted input that reaches something that executes

Two places take a model-supplied string toward execution, and each is handled in
its module:

- **systemd unit names** reach `systemctl`'s argv —
  [modules/system.md](modules/system.md#running-systemctl)
- **container names** never reach a request path at all —
  [modules/docker.md](modules/docker.md#no-caller-supplied-string-reaches-a-request-path)

### 4.5 Bounds

Every call out of this process is bounded, and every cap is reported rather than
silent. Silent truncation reads as a complete answer.

| Bound | Value | Why |
|---|---|---|
| `systemctl` timeout | 5s | systemd wedged would otherwise block the call |
| Docker API timeout | 5s | same, for an unresponsive daemon |
| statfs timeout | 2s | a dead NFS mount hangs statfs for minutes and ignores `ctx` |
| exec timeout | 30s default, 120s max | |
| exec output | 16 KiB, truncation reported | |
| log output | 16 KiB, truncation reported | |
| restart settle | 15s, 3s stable window | Docker reports "running" the instant the process spawns |
| Radarr/Sonarr API timeout | 10s | answered from the service's local database |
| Jellyfin API timeout | 10s | answered from memory or its own database |
| Prowlarr API timeout | 15s | answered from its own database |
| Prowlarr search / indexer test | 2 min | goes out to the sites, some behind Cloudflare and FlareSolverr |
| Prowlarr indexer catalogue | 1 min to read, kept 1h | several megabytes, and it changes when Prowlarr updates, not between calls |
| Prowlarr indexer numbers | last 7 days | |
| Voice message | 2 min of audio, 20 MB | the size is the most Telegram lets a bot download |
| Voice transcription | 3 min, one at a time | downloading, waiting for the turn and Whisper's work, together |
| Bazarr API timeout | 15s | answered from its own database |
| Bazarr provider search / download | 3 min | fans out to every subtitle site over the internet, and older versions answer only once all have |
| Bazarr audio sync | 5 min | decodes the whole audio track |
| Bazarr library sync wait | 90s, read every 2s | Bazarr answers before the sync has run, so the item named is read back until it arrives |
| Bazarr manual-search ids | 30 min, 2 000 kept | the token behind each stays in the process (§ [bazarr](modules/bazarr.md#a-manual-search-result-never-leaves-the-server)) |
| Jellyfin session window | 900s | anything playing checks in constantly, so this excludes only idle devices |
| Radarr/Sonarr lookup timeout | 30s | proxied to a metadata service over the internet |
| Radarr/Sonarr interactive search, manual import, client test | 3 min | goes out to every indexer, or reads a whole download folder |
| Radarr/Sonarr release and import ids | 30 min | the *arr's own cache of an interactive search lasts as long |
| Radarr/Sonarr queue page | 200 items | the API pages at 10 |
| Radarr/Sonarr library listing | 25 default, 200 max | a full dump buries the answer |
| Sonarr episode listing | 25 default, 200 max | a library-wide Wanted list runs to thousands |

---

## 5. When something looks wrong

| Symptom | Where to look |
|---|---|
| Claude says it has no action tools | `NAUTILUS_ALLOW_CONTAINER_NAMES` is unset, or the bot was not restarted after setting it |
| Claude says it has no Radarr tools | One of `SERVER_URL` / `RADARR_API_KEY` is unset, or the URL would not parse — the startup log says which |
| Claude says it has no Sonarr tools | Same, for `SERVER_URL` / `SONARR_API_KEY` |
| Claude says it has no Jellyfin tools | Same, for `SERVER_URL` / `JELLYFIN_API_KEY` |
| Claude says it has no Prowlarr tools | Same, for `SERVER_URL` / `PROWLARR_API_KEY` |
| Disabled an indexer in Prowlarr and Sonarr still uses it | Sonarr is on Add Only, which never receives edits (§ [prowlarr](modules/prowlarr.md#where-a-change-lands)) |
| An indexer works in Prowlarr and is missing from an app | The app has tags and the indexer shares none — `prowlarr_applications` lists what reaches each |
| Claude says it has no Bazarr tools | Same, for `SERVER_URL` / `BAZARR_API_KEY` |
| A Bazarr subtitle arrived in European Portuguese | `pt` was asked for; Brazilian is Bazarr's own `pb`. The tools map `pt-BR` onto it — a bare `pt` is taken at its word (§ [bazarr](modules/bazarr.md#languages-bazarrs-codes-are-not-iso)) |
| `bazarr_subtitle_download` says the id is unknown | Older than 30 minutes, or listed before the bot restarted — run `bazarr_subtitle_candidates` again |
| One service answers and another does not | `SERVER_URL` names a port, so it can only reach one of them — it has to stay a bare host for each to resolve its own (7878, 8989, 9696, 8096, 6767) |
| Jellyfin health is missing its storage, tasks and plugins | The key authenticates but is not an administrator key; the warnings say so per section (§ [jellyfin](modules/jellyfin.md#admin-rights-are-a-second-axis-of-configured)) |
| Jellyfin rejects a key that is definitely correct | It was sent as `X-Api-Key`, the way the `*arr` clients do it. Jellyfin reads neither that nor `X-Emby-Token` — only its own `Authorization: MediaBrowser …` scheme |
| Approved but refused | Fingerprint mismatch: what the operation resolves to moved while the question was open (§4.3) |
| A tool shows a warning the overview does not | It was built in the renderer instead of the collector (§1) |
| A `.env` exists and had no effect | It is not on the search path (beside the executable, one above, then the cwd — never trust the cwd), or the variable was already set in the environment and left alone. Neither is logged — only a file that failed to parse is |
| Radarr answers a web page, not JSON | The URL points at a reverse proxy or the wrong port, or a subfolder install is missing its url base |

---

## 6. Where to change what

| Change | File |
|---|---|
| Add a tool | `internal/tools/register.go` + a `tool_*.go` |
| Change who may call a tool | `Everyone` in `internal/tools/register.go` |
| Change what the user reads before approving | the `approval.message` in the tool's handler |
| Change the confirmation flow itself | `internal/tools/approval.go` — one place, on purpose |
| Change table formatting | `internal/tools/render.go` |
| Change what may be acted on | `internal/containers/allowlist.go` |
| Change how Radarr, Sonarr, Prowlarr, Jellyfin or Bazarr is addressed or authenticated | `internal/radarr/client.go`, `internal/sonarr/client.go`, `internal/prowlarr/client.go`, `internal/jellyfin/client.go`, `internal/bazarr/client.go` |
| Change which Jellyfin user fields a write may touch | `PlanPreferences` / `PlanAccess` in `internal/jellyfin/userwrite.go` |
| Change what counts as a credential | `isSecret` in `internal/prowlarr/apps.go` |
| Change which spellings map to a Bazarr language | `languageAliases` in `internal/bazarr/languages.go` |
| Change what a Jellyfin stream is judged to cost | `classifyWork` in `internal/jellyfin/sessions.go` |
| Change what is resolved before an add is approved | `radarr.Plan` / `sonarr.Plan` in the module's `add.go` |
| Change how much a Sonarr search covers | `sonarr.ResolveSearch` in `internal/sonarr/search.go` |
| Change where configuration is read from | `internal/dotenv/` |
| Add a Telegram command | `toolCommands` in `internal/telegram/commands.go` |
| Change how an approval looks or who may answer it | `internal/telegram/approvals.go` |
| Change the bot's model, system prompt or history limits | `internal/telegram/agent.go` |
| Change what voice messages are accepted, or how they are answered | `internal/telegram/voice.go` |
| Change what the digest reports, or what counts as late | `internal/digest/digest.go` |
| Change how the bot writes the digest, compares days or asks for its headline | `internal/telegram/digest.go` |
