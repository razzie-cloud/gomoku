# Service reference

## Configuration

| Environment | Flag | Meaning |
| --- | --- | --- |
| SERVICE_PORT | --port | HTTP port, default 8080 |
| ORIGIN | --origin | Exact protected HTTP(S) origin, required |
| SHARE_ORIGIN | --share-origin | Exact guest/view origin on a different hostname, required |
| LANDING_ORIGIN | --landing-origin | Cloud-home link |
| ACCESS_GATEWAY_URL | --access-gateway-url | Required trusted key-discovery origin |
| POSTGRES_URI | --postgres-uri | Direct database URI, takes precedence over discovery |
| POSTGRES_URI_FROM | --postgres-uri-from | Scoped broker URI discovery |
| POSTGRES_PASSWORD_FILE | --postgres-password-file | Optional direct database password file |
| BROKER_TOKEN_FILE | --broker-token-file | Scoped discovery credential |
| BROKER_CA_FILE | --broker-ca-file | Verified discovery TLS CA |
| RAPFI_PATH | --rapfi-path | Executable, default /opt/rapfi/pbrain-rapfi |
| LOG_LEVEL | --log-level | DEBUG, INFO, WARN or ERROR; default INFO |

Startup applies Goose migrations under a PostgreSQL session lock, checks immutable
puzzle seeds, discovers Gateway public keys and makes a Rapfi smoke move before
accepting HTTP traffic. Readiness is cached, expires after 30 seconds and checks
only PostgreSQL. Exact GET/HEAD probes are private; neither public host exposes
health or readiness. Back up the entire database, including capabilities and
puzzle completions. No compatibility migration from another game is needed.

Bundled puzzle definitions and branching proofs are decoded at startup without
replaying their solutions. Exhaustive verification of every published and retired
proof runs in tests and offline preparation. The `healthcheck` subcommand only
requests the cached local readiness endpoint; it does not verify puzzle proofs.

## Routes and authorization

The protected host serves `/matches/new`, `/create`, `/matches`,
`/matches/archive`, `/matches/{id}` and `/puzzles[/id]`. Each requires a current,
request-bound v4.public assertion and matching verified UUID/name. Gateway owns
SSO and sign-out. Owner SQL scopes use UUIDs, never names or role claims.

The public host admits `/g`, `/guest-sessions`, `/play/{id}`,
`/watch/{token}` and their state/move/undo routes only. Both hosts expose bundled
GET/HEAD `/static/*`. Incoming identity never authorizes public access. A UUID
alone grants no access. Guests cannot manage links/archive/delete; viewers
cannot mutate. Public probes and protected management paths return 404.

A random 256-bit playing token is returned once in a `/g#token` link. The early
script scrubs the fragment immediately; Continue explicitly exchanges it for a
host-only HttpOnly SameSite=Strict, 30-day per-match cookie. PostgreSQL stores
only token/session digests. Session authorization rechecks generation and expiry
on every operation. Replacing/revoking the playing link invalidates all existing
guest sessions. Viewing uses an independent, read-only random capability whose
digest is checked on every read. Links do not expire automatically. Save their
one-time outputs, or explicitly replace them. Link replacements never happen
implicitly on request retry. Bot matches never receive guest playing grants.

All POSTs require the exact configured Origin and have a 16 KiB body limit.
Same-origin referrer policy preserves native form Origin headers without sending
capabilities across origins. Personal/capability pages are no-store; only packaged
assets have short public caching. Strict CSP permits local scripts/styles and
Pico's image data URLs, with no inline scripts or handlers.

## Game state, retries and undo

One JSONB document stores the starting position, current board, explicit turn,
canonical placed stones, status, undo state and revision. At most 361 moves can
exist on the largest board. The store locks this match before authorization,
receipt lookup, revision validation and writes. Bounded owner lists use 25-item
pages. Identical authorized mutation retries return the committed result;
changed payloads under the same request ID conflict. A stale revision conflicts.
Creation tombstones prevent retries from resurrecting deleted games.

A custom setup may have unequal stone counts and either next player; it must
contain only empty/black/white intersections and have no existing winner or full
board. Freestyle has no forbidden moves, captures, swap or Renju opening rules.
Black starts a new empty setup. Both colors win with five or more contiguous
stones. Full boards without a winner draw. Completed games automatically appear
in Archive; manual archiving is a list preference, and does not revoke a guest.

Undo restores the position before the requester's last actual move, including
any opponent reply. Starting stones remain untouched. Human requests persist,
pause moves and require the other player to approve/reject. Approved/rejected
state survives restarts; approval notices expire after 30 seconds. Undo also
reopens completed games with history. Bot approvals are immediate. Resignation
and playing-link replacement/revocation reject pending undo requests.

JS updates the existing board and swaps only sidebar state. Waiting polls run
roughly every 1.2 seconds, player-turn polls every five seconds; hidden tabs pause.
Unchanged authorized polls return 204. Revision and match-ID guards reject late
states. Uncertain mutations retain the original request payload for explicit
retry and pause polling. Setup forms retain validation/backend-error drafts.
HTMX navigation keeps the header, updates URLs and reloads fresh state on history
restoration; draft confirmation guards leaving a custom setup.

## Rapfi

The image builds source `1387d11312190ec66665d361ff07a7c70221b78a` and network
revision `7eeb19b55219a48138756293f92211a1539bab4d`. Rapfi uses its matching
classical weights and freestyle NNUE configuration. Source is unmodified and
ships alongside the binary; see THIRD_PARTY_NOTICES.md. Builds target SSE4.1 on
amd64 or NEON on arm64, without native CPU flags. Publication currently follows
the platform's amd64 workflow.

Gomocup START/BOARD/BEGIN reconstruct each position, including explicit pass
anchors for unbalanced custom positions. Flags are relative to the engine; turn
is never inferred from stone counts. Every returned intersection is independently
checked for bounds, occupancy, turn and outcome. Engine output is bounded to
1 MiB and lines to 64 KiB. Processes are killed and reaped on success, malformed
output, cancellation or deadline. No shell is invoked for engine commands.

| Difficulty | Rapfi strength | Turn budget |
| --- | ---: | ---: |
| Easiest | 10 | 100 ms |
| Easy | 30 | 200 ms |
| Medium | 55 | 400 ms |
| Hard | 80 | 800 ms |
| Hardest | 100 | 1500 ms |

Each app replica accepts at most eight bot requests and runs one search at a
time, using one thread and a 128 MiB engine memory target. The process/queue has
a ten-second deadline. Compose/Swarm cap each app replica at 1.25 CPU and 512 MiB;
Swarm uses two replicas. A human move and bot reply commit in the same locked
transaction. A restart/failure rolls back the turn, and an identical retry is
safe. This differs from Chess's long-running external worker: searches are short
and bounded, so Gomoku needs no durable jobs, callbacks or engine credentials.

## Interface

The shared brand group, logo box, service-name divider, account control,
left-aligned navigation and native popover menus use Chess's markup and layout.
New game opens Normal game / Custom game. Creators fill the content container with a square board and adjacent settings.
CSS Grid allocates the space left by the actual shell, and the board fits its
available width and height. Narrow containers stack the board and settings;
longer forms scroll with the page. Color radios and a labelled five-stop
difficulty slider retain their shared styling. Match
menus stay beside the heading and remain mounted across state updates; move
history is collapsible. Controls share a common outer height. The board's light
and dark surface, grid and frame colors follow Sudoku's theme palette.

Winning players see the same fireworks animation as Chess and Sudoku after a
game win against a bot or guest, including an opponent's resignation. Completing
a puzzle also plays the effect. Losses, draws, spectators and reopened games do
not trigger it. Reduced-motion preferences suppress the animation; it never
blocks controls and stops on navigation or undo.

New game opens the editable creator with an empty board; `/create` remains an alias
for existing links. There is no separate normal-game creator. The page heading is New game.
The new-game creator places Board size and Board style directly under Match details.
Match and puzzle headers have pictogram buttons for board style.
Puzzle headers show both player symbols and highlight the side to move.
The green Done badge replaces the turn indicator after all lines are won.
Overview pages omit the selector. It switches between traditional stones at intersections
and O/X pieces centered in boxes (Black is X; White is O). It also applies to
previews and turn indicators. Style and the selected new-game board size are
saved in local browser storage, scoped by verified user UUID on the protected
host; public guests/viewers share a browser-local preference on the public host.
Preferences do not synchronize across browsers or hosts. Explicit size links and
retained validation drafts take precedence over the saved default. Changing the
style never changes a match's rules or position. O/X puzzle overview thumbnails
use larger marks, quieter grid lines and a square crop of empty outer rows/columns
(minimum 9 × 9), retaining every piece and its relative position. Playable boards
always retain their full size.

## Puzzles

Edition `forcing-v1` contains 30 original midgame positions on 15×15 boards:
twenty-three wins in four moves, five wins in five, and two wins in six. The
first 18 were prepared from local Rapfi games with quiet deviations; the next 12
were prepared from deterministic, locally generated midgame arrangements. All
were independently proved using continuous-four threat search. These are
multi-move attacks with one verified forcing start at the advertised depth and no shorter continuous-four
solution. This does not claim exhaustive uniqueness among all possible quiet
(non-forcing) Gomoku strategies.

The current list replaces slots 3, 14, 15, 22 and 25 with new immutable
`forcing-v2` IDs from `internal/puzzle/data/replacements.json`. Other slots keep
their original IDs. Each replacement adds exactly one opposing stone and keeps
every original stone, side to move, exact forcing proof and advertised move count.

| Slot | Added stone | Original maximum boards | Current maximum boards |
| --- | --- | ---: | ---: |
| 3 | Black D9 | 4 | 1 |
| 14 | Black C11 | 6 | 1 |
| 15 | White H6 | 7 | 1 |
| 22 | White L9 | 5 | 1 |
| 25 | Black B13 | 5 | 1 |

Preparation and regression tests enforce **at most three displayed boards** for
every possible prepared winning path in the current collection. The check sums
all representative child branches recursively, rather than counting only the
largest individual split. It never hides winning moves to meet the limit. The
original versions remain accessible by their original links and retain their
completion rows. Their Next unsolved links follow the current collection.
New versions have independent completion; previous completions are not copied.

Published proofs retain their original forcing chain. A separate compressed
bundle extends them with alternative attacking moves and branching proofs for
quiet attacks. Every legal defensive placement must have a verified winning
continuation; missing, duplicate, reordered, counter-winning or over-budget
replies are rejected. The independent verifier uses the game rules rather than
the preparation search's incremental window counts.

As in Chess, play expands distinct defensive continuations into separate boards.
When a fork appears, buttons above the visible board identify each defense by
coordinate and show completion progress. Winning a line switches to an
unfinished one. Completed lines remain available for review.
Every displayed line must reach an actual win before completion is persisted;
finished boards remain locked. Defenses with an identical complete prepared
continuation share one representative board, chosen near the attacking move.
All defenses are verified even when only their representative is displayed.
Multiple immediate winning last moves are accepted on one board, without another
split. The browser submits branch IDs and attacking decisions only. The server
reconstructs positions, branches, remaining moves and completion from those
decisions; client boards or completion flags are never accepted. Ordinary moves
retain mounted boards and the shared header.

In matches and puzzles, a win highlights the five cells identified by the
rules engine in green. Longer or intersecting runs show the first winning
five in board scan order. The gold marker still identifies the last move.
Draws and resignations have no winning line.

Run `go run ./cmd/puzzleprep` to check all 35 published forcing definitions,
reproduce the branching bundle, and enforce the three-board limit on the current
30-puzzle list. Regenerate with
`go run ./cmd/puzzleprep -output internal/puzzle/data/alternatives.json.gz`.
The output is deterministic compressed JSON, separate from immutable published
definitions and saved completions. No search runs during HTTP puzzle play.

Preparation uses a bounded proof format, analogous to Chess's single-fork limit:
a prepared strategy may contain one quiet branching attack on each complete
line, with continuous-four continuations, within the advertised attacking-move
budget. All legal attacking intersections are examined in that format, rather
than only four-creating moves. The retained original `forcing-v1` definitions also keep the independently
verified quiet first moves 3/F9, 14/D11, 18/F11, 22/K9 and 25/D13. It does not claim exhaustive
classification of strategies requiring multiple quiet attacks. Resource budget
exhaustion or cancellation fails preparation without publishing partial results.

The approach extends the existing
[threat-space search](https://renju.se/rif/proof/Go-Moku.pdf) model without a new
runtime dependency or external puzzle dataset.

Published definitions remain immutable. The 32 introductory `tactics-v1` puzzles
are retained in storage and remain accessible by their original links, including
saved completions. New navigation lists only the harder edition. Startup adds
new IDs and refuses edits to existing definitions; no tables or progress are
cleared. New content editions must use new IDs.
