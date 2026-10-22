*This project has been created as part of the 42 curriculum by ele-roux, lleriche.*

# TAP - The Answer Protocol

A small shared-world text adventure (a MUD) with a TCP server, a command-line client and a graphical client, all speaking the line-based protocol of **RFC 42TAP**. The world is themed on *Resident Evil*: explore Spencer Mansion, talk to survivors, fight the infected and finish quests together with other players.

## Description

**Goal.** Build, in Go, a multiplayer text adventure where several players share one persistent-feeling world: they explore rooms, chat, pick up and drop items, talk to NPCs, fight enemies, form groups and complete quests in real time.

**What is delivered.**

| Component | Description |
|---|---|
| **Server** (`src/server`) | Implements every command and event of the protocol, loads and validates the world, handles concurrency, combat, quests, groups, chat and structured logging. |
| **CLI client** (`src/cli`) | Minimal terminal client that sends what you type and prints everything the server sends, in real time. |
| **GUI client** (`src/gui`) | Web-based graphical client (rooms, inventory, chat, buttons for every action). |
| **World data** (`data/world.yaml`) | Rooms, items, NPCs and quests, in YAML. |
| **Build tool** (`Makefile`) | `install`, `build`, `run-server`, `run-client`, `run-client-gui`, `lint`, `clean`. |

**Protocol in one minute.** One UTF-8 message per line (`\n` terminated) over TCP. The client sends commands; the server answers each one with exactly one `OK ...` or `ERR <code> <NAME>` line, and pushes asynchronous `EVT ...` lines at any time.

```
S: OK hello proto=1
C: CONNECT jill
S: OK connected
C: LOOK
S: OK {"room":{"id":"main_hall","name":"Spencer Mansion - Main Hall",...},"players":["jill"],"items":["first_aid_spray"],"npcs":["rebecca_chambers","zombie"]}
C: CHAT GLOBAL Hello everyone
S: OK
S: EVT GLOBAL CHAT jill Hello everyone
```

Commands: `CONNECT LOOK MOVE CHAT TAKE DROP INVENTORY TALK ATTACK STATUS QUEST QUESTS WHO GROUP QUIT` (case-insensitive).

## Instructions

Requirements: Go (the version declared in `go.mod`) and `make`. The only external Go dependency is `gopkg.in/yaml.v3`.

```bash
make install                 # resolve module dependencies
make build                   # build the server, the CLI and the GUI into ./bin
make run-server              # terminal 1: start the server
make run-client              # terminal 2: start a CLI client, then type: CONNECT <name>
make run-client-gui          # optional: start the web GUI
```

Everything about compilation, options and tools is detailed in [Building and Running](#building-and-running).

## Architecture

### Overview

```
                +---------------------------------------------+
                |                    Hub                      |
                |  mu sync.Mutex  (protects everything below) |
  client A ---> |  clients  map[username]*Client              |
  client B ---> |  rooms    map[id]*Room (players, items, NPCs)|
  client C ---> |  groups   map[id]*Group                     |
                |  definitions: items, npcs, quests (read-only)|
                +---------------------------------------------+
```

There is **one world**, shared by all connected players. A client does not own a world: it has a *position* in the shared one (`Client.room`). Static definitions come from the YAML (`world` package) and never change; the runtime state (who is where, which items lie on the floor, how many HP an NPC has left) lives in the Hub.

### Dispatcher, not inline handling

Each command has its own handler method (`handleLook`, `handleMove`, `handleTake`, ...). A single `switch` in `Client.handleCommand` routes the (upper-cased) verb to its handler. Before logging in, only `CONNECT` and `QUIT` are accepted (`ERR 101 NOT_CONNECTED` otherwise). Unknown commands answer `ERR 102 UNKNOWN_COMMAND`. Handlers are grouped by theme in separate files:

| File | Content |
|---|---|
| `server.go` | `main`: flags, world loading, listener, accept loop |
| `Hub.go` | `Hub`, `Room`, `NPCInstance`, `NewHub` (with world validation), connection lifecycle |
| `commands.go` | `Client` struct and the command dispatcher |
| `pump_handler.go` | `readPump`, `writePump`, `push` |
| `handle_commands.go` | `CONNECT`, `QUIT`, `LOOK`, `WHO` |
| `handle_inventory.go` | `INVENTORY`, `TAKE`, `DROP` |
| `handle_combats.go` | `ATTACK`, `STATUS`, `TALK`, `MOVE` |
| `handle_group.go` | `GROUP CREATE / INVITE / JOIN / LEAVE` |
| `handle_chat.go` | `CHAT` |
| `quests.go` | `QUEST`, `QUESTS`, progress hooks, quest validation |

### Concurrency model

* **One goroutine per connection.** The accept loop starts `serveConn` in a new goroutine for each client. A slow or silent client never blocks the others.
* **Two goroutines per client.** `readPump` reads lines (a `bufio.Scanner` limited to 1024 bytes, so fragmented or coalesced TCP packets are handled line by line) and runs the commands **sequentially**, so one client's commands are processed in order. `writePump` is the **only** goroutine that writes to the socket.
* **One outgoing queue per client.** Everything sent to a client goes through `Client.push`, which puts the line into a buffered channel (64 lines). `push` never blocks: if the buffer is full the line is dropped. This is what allows the Hub to broadcast to many clients while holding its lock: a dead or slow client cannot freeze the server, and a client that disconnects in the middle of a broadcast is simply skipped.
* **One mutex for the shared state.** `Hub.mu` protects the maps, rooms, items, NPC instances and groups. Every handler that reads or writes shared state takes it first (`defer Unlock`). Nothing slow (network or disk I/O) happens while it is held. A single lock was preferred to one lock per room because `MOVE` touches two rooms (a lock-ordering risk), and the workload (a few dozen players, microsecond operations) does not need finer granularity. Helper methods that expect the lock to be held end with `Locked` (`enterRoomLocked`, `leaveGroupLocked`, ...).
* **Clean disconnection.** When `readPump` ends (QUIT, network error, line too long), `removeClient` removes the player from the clients map, its room and its group **before** broadcasting the `LEAVE` events, then closes the outgoing channel. `serveConn` waits up to 2 seconds for `writePump` to flush the last reply (for example `OK bye`) before closing the socket.
* **No timers, no extra goroutines for game logic.** NPC respawn is *lazy* (see [Combat System](#combat-system)), which removes a whole class of concurrency problems.

### Data model

* **Items** are stored as ids. Taking an item removes one occurrence from the room's list and appends it to the player's inventory (and the reverse for dropping), under the lock, so an item can never be duplicated or taken by two players. Items of the same type are interchangeable (same id); this is documented as a deliberate simplification of "unique instances": there is never more than one holder of a given physical item.
* **NPCs** are *instances*: `world.NPC` is a shared, read-only definition; each spawn creates an `NPCInstance` with its own HP, death flag and respawn time. Two zombies in a room are independent, and one player's kill does not remove the definition for everybody.
* **Resource names.** Items and NPCs can be referenced by their id or by their display name, case-insensitively, and multi-word names are supported (everything after the verb is the name): `TAKE first aid spray`, `TAKE FIRST_AID_SPRAY` and `TAKE First Aid Spray` are equivalent.

### World loading and validation

`NewHub` refuses to start (with a message naming the faulty entry) if: an exit points to an unknown room or is not valid, a spawn uses an unknown NPC type, a room lists an unknown item, the start room does not exist, a quest has an unknown type or target, a `reward_item` does not exist, or an NPC lists an unknown quest. A broken world never reaches the players.

## Protocol Implementation

The server implements **every command** of RFC 42TAP. Where the RFC leaves a choice open, or where we had to go beyond it, the decision is listed here.

### Commands and replies

| Command | Reply on success | Notes |
|---|---|---|
| `CONNECT <name>` | `OK connected` | Name: no spaces. The player spawns in the start room. |
| `LOOK` | `OK {room, players, items, npcs}` | JSON as in the RFC; `npcs` lists only living NPCs. |
| `MOVE <direction>` | `OK room=<id>` | `ERR 301 NO_EXIT` if there is no such exit. |
| `CHAT <GLOBAL\|ROOM\|GROUP> <text>` | `OK` | Then `EVT <scope> CHAT <user> <text>`, **also sent to the sender**, as in the RFC example. |
| `TAKE <item>` / `DROP <item>` | `OK taken=<id>` / `OK dropped=<id>` | Id or display name. |
| `INVENTORY` | `OK ["id", ...]` | |
| `TALK <npc>` | `OK <text>` | One random line of the NPC's dialogue. |
| `ATTACK <npc>` | `OK {attacker_hp, target_hp, damage, status}` | See [Combat System](#combat-system). |
| `STATUS` | `OK {hp, max_hp, status}` | `status` is `healthy` or `dead`. |
| `QUEST <npc>` / `QUESTS` | `OK {quest_id, ...}` / `OK [{quest_id, status, progress}]` | See [Quest System](#quest-system). |
| `WHO` | `OK players=<n>` | <!-- TODO(ele-roux): handleWho currently counts the players of the room; the RFC says total player count. Fix the code or change this line. --> Total number of connected players. |
| `GROUP CREATE / INVITE <name> / JOIN <leader> / LEAVE` | `OK group=<id>` / `OK` | See below. |
| `QUIT` | `OK bye` | The server then closes the connection. |

Commands, scopes and sub-commands are case-insensitive. A line is limited to 1024 bytes: a longer line answers `ERR 104 LINE_TOO_LONG` and closes the connection.

### Events

| Event | Sent to |
|---|---|
| `EVT ROOM PRESENCE ENTER <user>` / `LEAVE <user>` | Other players of the room entered or left |
| `EVT GLOBAL CHAT` / `EVT ROOM CHAT` / `EVT GROUP CHAT <user> <text>` | Everybody / the room / the group |
| `EVT GROUP INVITE <leader>` | The invited player |
| `EVT GROUP JOIN <user>` / `EVT GROUP LEAVE <user>` | The other group members |
| `EVT ROOM COMBAT <player> <npc> <damage> <npc_hp> <status>` | The other players of the room (**extension**, see below) |

<!-- TODO(ele-roux): EVT STATS players=<n> (RFC 6.2.4) is not sent yet. Implement it on connect/disconnect, or state here that it is not implemented. -->

### Error codes

Codes defined by the RFC and used as specified: `201 NAME_IN_USE`, `301 NO_EXIT`, `401 NOT_IN_GROUP`, `402 ALREADY_IN_GROUP`, `404 ITEM_NOT_FOUND / ITEM_NOT_IN_INVENTORY / NPC_NOT_FOUND`, `405 NPC_NOT_HOSTILE`, `406 NO_QUEST_AVAILABLE`.

The RFC does not define codes for several situations, so we added the following (all outside the codes reserved by the RFC, so they never collide with it):

| Code | Name | Used when |
|---|---|---|
| 101 | `NOT_CONNECTED` | a command other than `CONNECT`/`QUIT` before logging in |
| 102 | `UNKNOWN_COMMAND` | unknown verb |
| 103 | `INVALID_ARGUMENTS` | missing, empty or invalid argument (unknown chat scope, control characters, ...) |
| 104 | `LINE_TOO_LONG` | line over 1024 bytes |
| 105 | `RATE_LIMITED` | chat flooding |
| 106 | `MESSAGE_TOO_LONG` | chat message over 500 bytes |
| 202 | `ALREADY_CONNECTED` | `CONNECT` when already logged in |
| 203 | `INVALID_USERNAME` | empty name or name containing spaces |
| 407 | `PLAYER_NOT_FOUND` | `GROUP INVITE` of an unknown player |
| 408 | `GROUP_NOT_FOUND` | `GROUP JOIN` impossible (unknown leader, no group, or not invited) |
| 409 | `NPC_CANNOT_TALK` | `TALK` to an NPC without dialogue |
| 410 | `ENEMY_ALREADY_DEAD` | `ATTACK` on a dead NPC (the RFC's 406 means "no quest available") |
| 500 | `INTERNAL` / `NOT_IN_ROOM` | server-side failure that should never happen |

### Deviations and extensions, with the reason

1. **Ids are the plain YAML keys** (`main_hall`, `first_aid_spray`), not prefixed (`loc.bakery`, `item.herbs` in the RFC examples). The RFC only shows the prefixed form as an example of canonical ids; keeping the YAML keys avoids a translation layer and keeps the data readable.
2. **`QUEST` accepts and reports in one command**, and answers `"status":"active"` (the RFC example shows `"available"`). We did not add an `ACCEPT_QUEST` command so that any RFC-compliant client works unchanged. The reply carries two extra fields, `name` and `progress` (`"1/3"`), which tolerant clients ignore.
3. **`EVT ROOM COMBAT`** is an extension: the subject requires combat results to be broadcast to the players concerned, and the RFC defines no event for it. Clients that do not know it should ignore it (the CLI prints it as-is).
4. **`GROUP JOIN` requires an invitation.** The RFC says "join a group" by leader name; allowing anybody to join anybody's group would make `GROUP INVITE` pointless. Any member can invite. Group ids are `grp.<n>`. When the leader leaves, the first remaining member in alphabetical order becomes the leader; when the last member leaves the group disappears. A pending invitation is cancelled when the invited player disconnects.
5. **Chat hardening** (RFC 9.2 and 9.4): messages with control characters or invalid UTF-8 are *rejected* (not silently cleaned, so the sender knows), messages are limited to 500 bytes, and each player may send at most 5 chat messages per 10 seconds.
6. **`TALK` answers a single `OK <text>`** with one random dialogue line (a dialogue is multi-line in the YAML, but a command gets exactly one reply). Line breaks are removed so the answer stays on one line.
7. **The player always receives `OK` before the events** that his own command triggered.

## Combat System

### Rules

* Every player starts with **100 HP** (`max_hp` is also 100). Enemies have the HP and damage given in the YAML (`stats.hp`, `stats.damage`).
* Only NPCs with the role `enemy` can be attacked (`ERR 405 NPC_NOT_HOSTILE` otherwise), and the NPC must be **in the player's room**.
* **One `ATTACK` is one combat round, turn-based.** The initiative is fixed: the **player strikes first**, then the enemy counter-attacks **only if it is still alive**.
* **Damage formula:** the player always deals **15** damage; the enemy deals its YAML `damage` value. There is no randomness, so results are predictable and easy to test.
* **The reply** carries `attacker_hp` (the player's HP after the round), `target_hp` (the enemy's HP, 0 if dead), `damage` (dealt by the player) and a `status`:

| `status` | Meaning |
|---|---|
| `combat` | Both are still standing; the fight goes on. |
| `finished` | The enemy died this round (no counter-attack). |
| `defeated` | The counter-attack brought the player to 0 HP or less. |

* **Player defeat:** the player leaves the room (the others get the `LEAVE` event), **respawns in the start room with 50 HP**, and enters it (the others there get the `ENTER` event). The enemy keeps the damage it took.
* **Enemy death:** the NPC instance is marked dead and disappears from `LOOK`. It **respawns with full HP after 30 seconds**. The respawn is *lazy*: the NPC is revived the next time anyone looks at it, so no timer or goroutine is needed.
* **Shared fights:** the enemy instance belongs to the room, so several players attacking the same enemy reduce the same HP pool. Other players of the room are told about each round with `EVT ROOM COMBAT <player> <npc> <damage> <npc_hp> <status>`.
* **Bosses:** *Nemesis* (9999 HP, 9999 damage) is a deliberately unbeatable boss: a single counter-attack defeats any player.

### Additional combat commands

<!-- TODO(ele-roux): the subject asks for additional combat commands (DEFEND, FLEE, ...). None is implemented yet. Implement them, or keep this paragraph and justify it. -->
No additional combat command is implemented in this version: a round is a single `ATTACK`, and a player escapes a fight simply by moving to another room. `DEFEND` (reducing the next counter-attack) and `FLEE` (leaving with a chance of failure) would plug into the same round logic.

### Logging

Each round logs `world.combat`; kills log `world.npc_killed`; defeats log `world.player_defeated`.

## Quest System

### Data

Quests are defined in the YAML (`world.quests`), and an NPC lists the quests it gives (`npcs.<id>.quests`). Each quest has:

| Field | Meaning |
|---|---|
| `name`, `description`, `goal` | Texts shown to the player |
| `type` | `fetch` (bring items), `kill` (kill an NPC type) or `talk` (talk to an NPC). Aliases: `collect`/`gather`, `defeat`/`hunt`/`slay`, `find`/`visit`/`explore`/`multi_stage` |
| `target` | An item id (`fetch`) or an NPC id (`kill`, `talk`) |
| `count` | How many items/kills (default 1; a numeric `goal` is also accepted) |
| `reward` | The text shown on completion |
| `reward_item` | Optional item id added to the inventory on completion |
| `reward_heal` | Optional: fully heals the player on completion |

### Progression

* Each **player has their own quest log** (`quest_id -> status + counter`). Quests are never shared, and a player can finish a quest another player has already finished.
* **`fetch`** progress is *computed live* from the inventory, so there is nothing to keep in sync and no way to cheat by dropping and re-taking items.
* **`kill`** progress is a counter, incremented when the player kills the target. **Group members who are in the same room** as the killer are credited too.
* **`talk`** progress is a counter, incremented when the player successfully talks to the target NPC *after* accepting the quest.

### Commands and completion

* `QUEST <npc>` (the NPC must be in the room and alive): the **first call accepts** the quest and shows it (`"status":"active"`, `"progress":"0/2"`). Calling it again reports the progress. When the objective is reached, the call **completes** the quest: items are consumed (`fetch`), rewards are applied, and the reply carries `"status":"completed"`.
* **Turn-in is manual, at the quest giver.** Automatic completion would need an event that the RFC does not define, so clients from other groups would never see it.
* **One quest at a time per giver, in the order of its `quests` list.** The next quest of a giver becomes available once the previous one is completed; this is how "Unlocked new quest" is implemented, with no prerequisite field. When a giver has nothing left to offer, `QUEST` answers `ERR 406 NO_QUEST_AVAILABLE`.
* `QUESTS` lists the player's accepted quests with `active` + `progress`, or `completed`.
* A `fetch` quest can be completed on acceptance if the player already holds the items; `kill` and `talk` count only what happens after acceptance.

### Quests of the current world

| Quest | Giver | Type | Objective | Reward |
|---|---|---|---|---|
| `find_item_box` "Safe Storage" | Rebecca Chambers | `talk` | Talk to the Item Box in the Hidden Basement | Combat Knife (+ unlocks the next quest) |
| `clear_zombie` "Clear the Infestation" | Rebecca Chambers | `kill` | Kill 2 zombies | Full HP |

### Logging

`quest.accept`, `quest.progress` and `quest.complete` events are logged with the player and the quest id.

## World Design

The world is `data/world.yaml`: 9 rooms, 6 NPCs, 4 items and 2 quests, themed on *Resident Evil* (Spencer Mansion).

### Map

```
 hidden_basement
        |
   main_hall -- dining_room -- art_gallery
        |                          |
   west_wing                  laboratory
        |                          |
   graveyard -- courtyard -- greenhouse
```

The 8 outer rooms form **one full loop** (`main_hall -> dining_room -> art_gallery -> laboratory -> greenhouse -> courtyard -> graveyard -> west_wing -> main_hall`), so the map is not a line, and `hidden_basement` is the optional dead-end **branch**. All exits are reciprocal. Players start in `main_hall`.

### Rooms

| Room | Content |
|---|---|
| `main_hall` (start) | Rebecca Chambers, 1 zombie, First Aid Spray |
| `hidden_basement` (branch) | Item Box |
| `dining_room` | Barry Burton, Combat Knife |
| `art_gallery` | empty (a quiet corridor) |
| `laboratory` | Hunter and Nemesis (boss arena) |
| `greenhouse` | Green Herb |
| `courtyard` | empty |
| `graveyard` | Mansion Key |
| `west_wing` | 3 zombies |

### NPC roles

| Role | NPCs |
|---|---|
| `quest_giver` | Rebecca Chambers |
| `dialogue` | Barry Burton, Item Box |
| `enemy` | Zombie (30 HP, 10 dmg), Hunter (100 HP, 25 dmg), Nemesis (9999 HP, 9999 dmg) |

### Items

First Aid Spray, Green Herb, Combat Knife and Mansion Key. All four can be picked up (`obtainable: true`) and are spread across the loop, so exploring is rewarded.

### Adding content

The format is documented by the file itself. After editing it, simply start the server: validation reports any dangling reference (room, NPC, item or quest) with the name of the faulty entry. YAML must be indented with **spaces** (tabs are invalid YAML).

## Server Logging

### Format and destination

Logs are **structured JSON, one object per line**, written to the **standard output** with Go's `log/slog`. Every line has a precise RFC 3339 timestamp (`time`), a level (`level`: `INFO`, `WARN`, `ERROR`), a message (`msg`) and, for game events, a stable `event` name plus fields. Because the output is JSON, messages typed by players are escaped automatically and cannot forge log lines. To keep a file as well: `make run-server 2>&1 | tee server.log`.

### Events

| `event` | Level | When |
|---|---|---|
| `conn.open` / `conn.close` | INFO | connection and disconnection, with the remote address |
| `conn.read_error`, `conn.read_end` | WARN / INFO | line too long / connection ended |
| `world.move` | INFO | a player changes room (from, to) |
| `world.take` / `world.drop` | INFO | item movements (player, item, room) |
| `world.talk` | INFO | NPC interaction |
| `world.combat`, `world.npc_killed`, `world.player_defeated` | INFO | combat results |
| `quest.accept`, `quest.progress`, `quest.complete` | INFO | quest life cycle |
| `chat.message` | INFO | a chat message (scope, number of recipients, text) |
| `abuse.chat_flood` | WARN | a player exceeded the chat rate limit (address included) |
| *(startup)* | INFO / ERROR | `world loaded` counters, `server started`, validation errors |

<!-- TODO(ele-roux): the subject also asks to log every command received (with parameters), every reply/error code sent, and to detect rapid connections and general command flooding. Only chat flooding is detected today. Implement cmd.recv / cmd.reply / abuse.rapid_connect, then list them in the table above. -->

### Monitoring and abuse detection

With `jq`:

```bash
make run-server 2>&1 | jq -c 'select(.level=="WARN")'              # warnings only
make run-server 2>&1 | jq -c 'select(.event=="abuse.chat_flood")'  # chat flooding
make run-server 2>&1 | jq -c 'select(.event|startswith("quest"))'  # quest activity
```

Chat abuse is detected per player with a sliding window (5 messages per 10 seconds); further messages are refused with `ERR 105 RATE_LIMITED` and each refusal is logged with the player's name and address. Logging cost is negligible: lines are small, and no log call performs network I/O.

## Resources

### References

* RFC 42TAP, the protocol document provided with the subject.
* Go documentation: [Effective Go](https://go.dev/doc/effective_go), the [`net`](https://pkg.go.dev/net), [`sync`](https://pkg.go.dev/sync), [`bufio`](https://pkg.go.dev/bufio), [`encoding/json`](https://pkg.go.dev/encoding/json) and [`log/slog`](https://pkg.go.dev/log/slog) packages.
* [The Go Race Detector](https://go.dev/doc/articles/race_detector), used to check the concurrency of the server.
* [`gopkg.in/yaml.v3`](https://pkg.go.dev/gopkg.in/yaml.v3) for the world file.
* [Multi-user dungeon](https://en.wikipedia.org/wiki/MUD) (background on the genre).

### How AI was used

| Task | How AI helped |
|---|---|
| Learning Go networking and concurrency | Explanations (sockets, goroutines, channels, mutexes, maps, slices, JSON, `slog`), with questions to check understanding |
| Server design | Discussion of the architecture (reader/writer goroutines, non-blocking `push`, single mutex), then code review of the author's own files: compilation errors, protocol mismatches, data races |
| Code reviews | `handleLook`/JSON replies, `MOVE`/`TAKE`/`DROP`, NPC instances and the combat round, the group commands, the quest module (`quests.go`), the chat module (`handle_chat.go`) |
| Documentation | Drafted this README from the code and the RFC; the author checked it against the implementation |

## Group Contributions

| Member | Responsibilities |
|---|---|
| **ele-roux** | Server (all of `src/server`: connections, dispatcher, hub, rooms, items, NPC instances, combat, groups, chat, quests, logging), CLI client, server-side documentation (this README) |
| **lleriche** | World data and loading (`src/world`, `src/server/parsing`), GUI client (`src/gui`) |

Both members have commits in the repository.

## Building and Running

### Requirements

Go (version declared in `go.mod`), `make` and a terminal. The GUI additionally needs a web browser.

### Makefile targets

| Target | Action |
|---|---|
| `make install` | Resolve and download module dependencies (`go mod tidy`) |
| `make build` | Build `bin/tap-server`, `bin/tap-cli` and `bin/tap-gui` |
| `make run-server` | Build and run the server |
| `make run-client` | Build and run the CLI client |
| `make run-client-gui` | Build and run the GUI client |
| `make lint` | `go vet` and a `gofmt` check (fails if a file is not formatted) |
| `make clean` | Remove the `bin/` directory |
| `make help` | List the targets |

Variables (override on the command line):

| Variable | Default | Meaning |
|---|---|---|
| `ADDR` | `127.0.0.1:4242` | TCP address of the server (listened on by the server, dialled by the clients) |
| `WORLD` | `data/world.yaml` | World file loaded by the server |
| `HTTP` | `127.0.0.1:8080` | HTTP address of the GUI |

```bash
make run-server ADDR=0.0.0.0:4242 WORLD=data/world.yaml
make run-client ADDR=192.168.1.20:4242
make run-client-gui ADDR=127.0.0.1:4242 HTTP=127.0.0.1:8080     # then open http://127.0.0.1:8080
```

### Running each component

**Server.** `bin/tap-server -addr <host:port> -world <file> -start <room id>`. The start room defaults to `main_hall`. The server logs JSON to stdout; `Ctrl+C` stops it.

**CLI client** (`bin/tap-cli -addr <host:port>`). **Command Interface Choice: option 1**: what the user types is sent to the server *as-is*, in RFC syntax, and every line received is printed immediately, even while the user is typing (reading the socket runs in its own goroutine). This keeps the client usable with any RFC-compliant server. Example session:

```
OK hello proto=1
CONNECT jill
OK connected
QUEST rebecca chambers
OK {"quest_id":"find_item_box","name":"Safe Storage",...,"status":"active","progress":"0/1"}
```

Limitation: an event arriving while you type is printed on the same terminal line; this is acceptable for a plain-terminal client. `Ctrl+D` sends `QUIT`.

**GUI client** (`bin/tap-gui -addr <tcp host:port> -http <http host:port>`). <!-- TODO(lleriche): confirm and complete --> A web interface served by the GUI program, which connects to the server over TCP: room view (description, exits, items, NPCs, players), inventory with TAKE/DROP buttons, separate chat tabs (Global, Room, Group) and log view, action buttons for every command, and player counters.

## Testing

Run the server with the race detector (`go run -race ./src/server -addr 127.0.0.1:4242 -world data/world.yaml`) and exercise it with several clients, using the CLI or plain `nc 127.0.0.1 4242`. Static checks: `make lint`.

### Multiplayer

Open three terminals (Alice, Bob, Carol).

| Scenario | Expected |
|---|---|
| Alice and Bob `CONNECT` with different names | `OK connected`; Alice receives `EVT ROOM PRESENCE ENTER bob` |
| Bob `CONNECT alice` | `ERR 201 NAME_IN_USE` |
| Commands before `CONNECT` | `ERR 101 NOT_CONNECTED` |
| Bob `MOVE south`, then `LOOK` from Alice | Alice got `EVT ROOM PRESENCE LEAVE bob`; Bob is no longer in her `players` |
| `CHAT ROOM hi` from Alice | Alice (after `OK`) and Bob receive it; Carol, in another room, does not |
| `CHAT GLOBAL`, `CHAT GROUP` without a group | everybody receives it / `ERR 401 NOT_IN_GROUP` |
| Alice sends 6 chat messages in 10 s | the 6th gets `ERR 105 RATE_LIMITED`; a `WARN abuse.chat_flood` is logged |
| Group: Alice `GROUP CREATE`, `GROUP INVITE bob`; Bob `GROUP JOIN alice` | `OK group=grp.1`; Bob receives the invitation event; Alice receives `EVT GROUP JOIN bob` |
| Bob closes his terminal without `QUIT` | the others get the `LEAVE` events; his name can be reused immediately |
| Two clients `TAKE` the same single item at the same time | exactly one succeeds; the other gets `ERR 404 ITEM_NOT_FOUND` |
| A line of more than 1024 bytes | `ERR 104 LINE_TOO_LONG`, then the connection is closed |

### Items and NPCs

`TAKE first aid spray`, then `INVENTORY` (it is listed) and `LOOK` (it is gone); `DROP first_aid_spray` puts it back. `TALK rebecca chambers` returns one dialogue line; `TALK` to an NPC in another room returns `ERR 404 NPC_NOT_FOUND`.

### Combat

In `main_hall`, `ATTACK zombie` twice: the first answer is `{"attacker_hp":90,"target_hp":15,"damage":15,"status":"combat"}`, the second `{"attacker_hp":90,"target_hp":0,...,"status":"finished"}` (a dead enemy does not counter-attack); a third `ATTACK` returns `ERR 410 ENEMY_ALREADY_DEAD`, and `LOOK` no longer lists the zombie until it respawns after 30 seconds. A second connected player in the room receives `EVT ROOM COMBAT ...`. Entering the `laboratory` and attacking `nemesis` defeats the player (`"status":"defeated"`), who reappears in `main_hall` with 50 HP (`STATUS`).

### Quests

1. `QUEST rebecca chambers`: `find_item_box` is accepted, `"progress":"0/1"`.
2. `MOVE north`, `TALK item box`, then `QUESTS`: `"progress":"1/1"`.
3. `MOVE south`, `QUEST rebecca chambers`: `"status":"completed"`, and the Combat Knife is in `INVENTORY`; the same command now offers `clear_zombie`.
4. In `west_wing`, kill two zombies (`ATTACK zombie` four times); `QUESTS` shows `2/2`.
5. Back in `main_hall`, `QUEST rebecca chambers`: `"status":"completed"`, HP restored to 100 (`STATUS`); a further `QUEST` returns `ERR 406 NO_QUEST_AVAILABLE`.
6. Group credit: put two players in a group in the same room with the same active kill quest; when one kills a zombie, both see their progress increase. A group member in another room gets nothing.

### World validation

Break the YAML on purpose (an exit to a missing room, a quest with an unknown `target`): the server must refuse to start and name the faulty entry.
