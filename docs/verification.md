# Verification — 14 December 2026

All checks used this local checkout and disposable fixtures. Nothing was pushed,
published or deployed, and no existing stack, operator settings or volumes were
changed.

## Service

- `gofmt`, `go build ./...` and `go vet ./...` passed.
- Full ordinary suite passed with loopback PostgreSQL, installed Chromium and
  the locally built pinned Rapfi. The final full race suite passed **115
  tests/subtests, zero skips or failures**, including the retained-creation-draft
  regression and unique puzzle positions.
- PostgreSQL tests used a disposable `postgres:17-alpine` container bound only to
  loopback and random per-test schemas. They covered owner/guest/view isolation,
  generation revocation, stable timestamp/UUID pagination, retries and changed-payload conflicts, concurrent moves,
  human undo approval/rejection/pause, completed-game reopening, bot turn rollback,
  archive/resume/deletion, creation tombstones and owner-scoped puzzle completion.
  One-connection pools verified transaction connection discipline. Startup rejects
  modified published puzzle definitions.
- Rules tests cover all four board sizes/directions, overlines, occupied/out-of-
  bounds placements, terminal games and canonical replay. Every published puzzle
  has a verified solution and a unique initial board; malformed histories fail.
- Real Rapfi passed 24 cases: four board sizes × both turns × empty, unbalanced
  custom and immediate-winning positions. Returned moves were independently
  validated, and immediate wins were found. Fake-process tests reject illegal
  output, terminate stalled engines and enforce queue bounds.
- Copied Gateway verifier/broker discovery tests passed, including signed request
  binding, key refresh/expiry and cross-service wire fixtures. HTTP checks reject
  forged identity, wrong hosts/origins, public management access and oversized
  forms. Both language catalogs and strict CSP render successfully.

## Browser and images

Chromium (installed Brave) exercised production templates/CSP with real signed
assertions and PostgreSQL. English/Hungarian × light/dark × 390/768/1440 layouts
passed for editor, match, Sessions, Archive and Puzzles; an extra 320px case
covered the 19×19 creator. Geometry checked overflow, common edges, square boards,
control heights and account centerlines. Screenshots are in `docs/screenshots/`
and representative desktop/tablet/mobile, both-language/theme renders were
inspected visually.

Behavior checks covered editor painting/flipping, bot fields, stable-header HTMX
navigation, scrubbed guest fragments and explicit guest joining, remote moves,
persistent board DOM, undo approval, immediate bot undo and puzzle completion.
A deliberately lost committed-move response verified that retrying the original
payload returns the saved result without duplicating a move. Solved puzzle boards
lock and completion markers persist. No unexpected browser/CSP errors occurred.

The production and Air development images built locally. Rapfi's configuration
and NNUE evaluator loaded inside the actual development runtime. Both images
bundle the pinned source/weights/licenses; native real-engine tests used that
same built executable. The final production image was rebuilt after the last
application changes. Its platform is amd64; ARM64 build instructions are present
but were not exercised.

## Platform

- Parent `make test-localization` passed for all nine detected apps and configured
  landing cards.
- Local Compose validation passed for ordinary, storage-demo and legacy tokenless
  configurations. First-run helper fixtures passed; development-auth fixtures
  verified Gomoku's token exists before startup, private permissions and unchanged
  credentials on repeat preparation. Image-tag selection fixtures passed.
- Infra helper suite passed **135 tests/subtests**, including Gomoku token/CA
  mounts, nonroot ownership and both replica readiness probes. Offline `make
  config` passed with example environment and placeholder image tags; no Docker
  deployment command was run.
- Landing build/vet/full race suite passed (**88 tests/subtests**). A temporary
  production-template browser fixture verified the appended custom-icon card in
  public and signed-in Home: English/Hungarian, light/dark, 390/768/1440 (24
  layouts). It checked loaded SVGs, final card order, geometry and keyboard gold
  focus; screenshots were inspected. The fixture and temporary module override
  were removed; Landing gained no dependency on Gomoku.
- Parent, infra, Landing and Gomoku whitespace checks passed.

## Remaining external acceptance

The intended remote returned 404; publication and parent gitlink registration are
pending (see `release.md`). No real Gateway SSO/passkey flow, running Caddy route
generation, rolling Swarm restart or production DNS/TLS was exercised for Gomoku.
Browser identity used locally signed assertions through the real verifier.
Compose interpolation and source route inspection do not establish live ingress
acceptance. Production release/image selection remains separate from source
implementation.

## Local startup — 14 December 2026

After implementation verification, local startup was explicitly authorized.
The existing local Compose stack was running on the default Unix-socket Docker
endpoint. Development-auth preparation retained existing credentials and added
Gomoku's scoped token. The Gomoku development image built, the broker and landing
service restarted to load their new configuration, and the gateway was recreated
with Gomoku's allowed origin. Existing database/session volumes were retained.

Gomoku started healthy at `http://gomoku.localhost:8080`; migration and the Rapfi
startup smoke check completed. Broker, gateway and landing remained healthy.
Read-only ingress checks confirmed the landing card/custom icon, HTTP 200 on the
public guest page and static assets, HTTP 303 through Gateway for unauthenticated
protected requests (including forged identity headers), and HTTP 404 for public
management/probe routes. No signed-in live game, real passkey flow, remote
publication or production deployment was performed during this startup.

## Chess-aligned UI and harder puzzle edition — 14 December 2026

The shell now reuses Chess's brand group, logo placement, service-name divider,
account control, left-aligned navigation, native popover menus and creator
layout. New game has Normal game / Custom game entries; the match menu sits
beside its heading and stays mounted across updates. Guest wording matches
Chess, colors use radios and difficulty uses the same labelled five-stop range
control. Board surfaces/grid/frame follow Sudoku's theme palette; black stones
retain a visible outline in dark mode.

The new `forcing-v1` collection has 18 distinct 15×15 midgame puzzles: thirteen
four-move, four five-move and one six-move forcing wins. Offline verification
checked a unique continuous-four start at the advertised depth and no shorter
continuous-four solution. Every legal defensive placement was independently
replayed against the prepared proof. Runtime follows that proof rather than
running the search. All original `tactics-v1` definitions, bookmarks and saved
completions remain intact; an isolated database upgrade regression verifies it.

Build, vet, ordinary/race suites and `go run ./cmd/puzzleprep` passed. The full
ordinary and race suites each passed 119 tests/subtests with zero skips,
including the real Rapfi fixture. Parent `make test-localization` also passed.
The final production image built successfully; no image was published.

Production-CSP browser checks covered English/Hungarian, light/dark and
390/768/1440 widths, plus the 320px creator/navigation case. Header, logo,
service-name and navigation geometry were compared directly with rendered
Chess templates when the sibling checkout was available. Checks covered
submenu anchoring, persistent header/menu DOM, normal/custom switching,
slider output/accessible value, control heights, board palette, overflow,
game-menu placement, moves/undo, retries, and completion of a four-move puzzle.
Updated screenshots include both creators, game menus and the harder library;
representative renders were inspected visually. No unexpected browser or CSP
errors occurred.

The already-running local Air service reloaded the changes and remained healthy.
Read-only checks through Caddy confirmed the normal asset URLs serve byte-for-byte
current CSS and JS. No local account or game data was reset, and no gateway or
broker configuration changed for this revision. Remote publication/submodule
registration and production deployment remain outside this change.

## Win fireworks — 14 December 2026

Gomoku now embeds the identical fireworks script used by Chess and Sudoku.
An accepted transition from an unfinished game to a win celebrates only for the
winning owner or guest, including wins received by polling after resignation.
A verified puzzle completion also plays the effect. Losses, draws, viewers,
unchanged polls and reopened games do not celebrate. Undo and navigation remove
the effect; reduced-motion preferences suppress it.

Validation passed: build, vet, full tests, full race tests (130 tests/subtests,
zero test skips or failures), parent `make test-localization`, offline puzzle
proof verification and source whitespace checks. Tests used a disposable
loopback PostgreSQL container, installed Chromium and the pinned local Rapfi.
Browser regressions cover both colors against bots, owner/guest wins, remote
resignation, bot/human losses, draws, viewers, uncertain-response retry, undo and
winning again, partial/complete puzzles, navigation cleanup and reduced motion.
The script is byte-identical to both existing apps' copies. No new UI copy or
catalog entries were needed.

English/Hungarian × light/dark × 390/768/1440 layouts verified viewport-sized
canvases, unchanged board geometry, aligned menu edges, retained focus, no
horizontal overflow and no CSP/browser errors. Effect screenshots are saved as
`docs/screenshots/fireworks-*.png`; representative mobile, tablet and desktop
screenshots were inspected visually. No live stack restart, push, publication
or deployment was performed for this change.

## Submodule registration — 14 December 2026

Registered the existing independent repository as the parent's `gomoku/`
submodule, using `https://github.com/razzie-cloud/gomoku.git`. The user confirmed
that the GitHub repository exists. The local component and platform integration
are committed; remote publication remains separate from registration.

Build, vet, the race suite and offline verification of all 18 forcing puzzles
passed again. Optional database/browser/real-engine fixtures were not configured
for this registration check. Parent localization, startup, development-auth and
image-tag fixtures passed; Landing build, vet and race tests also passed.
No application behavior changed during registration, and nothing was pushed or
deployed.

## Responsive creator follow-up — 15 December 2026

- Removed the creator's inner width caps. The shell uses intrinsic Grid rows,
  while Flexbox and size containers constrain the square board to the remaining
  width and height. Settings stay adjacent above the container breakpoint;
  narrow containers stack and use document scrolling.
- A temporary production-template Chromium fixture passed 112 combinations:
  English/Hungarian, light/dark, normal/custom, guest/bot, and 320×700,
  390×844, 768×1024, 1024×768, 1440×900, 1920×1080 and 1440×600 viewports.
  Geometry checks covered square boards, horizontal overflow and adjacent columns.
  Additional checks changed header height, narrowed the parent independently of
  the viewport, and switched to a 19×19 board. Mobile, tablet and desktop
  screenshots were inspected in both themes. The fixture was removed afterward.
- Build, vet, ordinary tests, race tests, puzzle preparation and parent
  `make test-localization` passed. Database and real-engine acceptance were not
  enabled for this CSS-only change; browser rendering used local template fixtures.
  Nothing was committed, pushed or deployed.


## Twelve additional forcing puzzles — 15 December 2026

Appended immutable IDs `forcing-v1-19` through `forcing-v1-30`, numbered 19–30.
The original 18 definitions remain unchanged. The additions are locally generated
15×15 arrangements with ten four-move, one five-move and one six-move forcing
wins. Each has one continuous-four start at its advertised depth, no shorter
continuous-four solution, and a proof checked against every legal defense.
The collection now contains 30 puzzles. Duplicate-position tests also reject
rotations, reflections and color-swapped copies.

Build, vet, ordinary tests, race tests and `go run ./cmd/puzzleprep` passed.
HTTP fixture tests required execution outside the restricted listener sandbox.
No templates, interface strings or persistence behavior changed.
