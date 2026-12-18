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

## Branching puzzle alternatives — 15 December 2026

- Reused Chess's offline proof / decision replay / required branch completion
  pattern. Quiet attacks verify every legal defense; identical complete
  continuations share a representative board. Immediate winning alternatives
  remain on one board. Published definitions, IDs and saved completion rows are
  unchanged. The bounded single-quiet-attack format is documented in the reference.
- Deterministic `puzzleprep` regeneration/checks passed for all 30 puzzles. The
  compressed derived bundle contains 15,374 positions; quiet branching proofs
  occur in puzzles 3, 10, 14, 15, 18, 22 and 25. Budget/cancellation failures do
  not publish partial output. Startup checks remaining move budgets and rejects
  malformed, incomplete, duplicate or reordered proofs.
- Build, vet, full tests and the full race suite passed against a disposable
  `postgres:17-alpine` bound to loopback, with random test schemas. A final
  focused puzzle/preparation race run also covered the draw-boundary regression.
  Existing database definition/progress preservation checks passed.
- Independent tests prove the quiet first moves 3/F9, 14/D11, 18/F11, 22/K9 and
  25/D13 against every legal reply using production rules rather than compiler
  counts. An exhaustive two-turn oracle checks every attack, defense and final
  placement for both colors, including counter-wins. Additional tests cover
  missing/duplicate/forged defensive proofs, omitted lines, locked solved boards,
  terminal draws, alternative last moves and HTTP decision-size limits.
- Installed Brave passed both the existing bot/puzzle scenario and the new
  branching scenario. English/Hungarian × light/dark × 390/768/1440 layouts
  passed square-board, overflow and board/sidebar/status alignment checks. All
  displayed lines were solved through HTTP; completion/fireworks waited for all
  lines, solved boards stayed locked, and ordinary moves retained board/header
  DOM. No unexpected browser or CSP errors occurred. Screenshots were saved to
  `/tmp/gomoku-branch-screenshots`; desktop/tablet/mobile representatives were
  inspected visually. `make test-localization` passed.
- Images and real Rapfi acceptance were not rerun for this puzzle-only change.
  Nothing was committed, pushed, published or deployed. The isolated test
  database container was removed after verification.

## Similar replacements with at most three boards — 15 December 2026

- Replaced current slots 3, 14, 15, 22 and 25 under immutable IDs
  `forcing-v2-03`, `forcing-v2-14`, `forcing-v2-15`, `forcing-v2-22` and
  `forcing-v2-25`. Each differs from its original by exactly one added opposing
  stone: Black D9, Black C11, White H6, White L9 and Black B13 respectively.
  Every original stone, side to move, exact forcing proof and advertised move
  count is unchanged. All five replacements have one displayed board.
- `puzzleprep` now checks all 35 prepared definitions and enforces a three-board
  limit for the current 30-puzzle list. The checker explores every prepared
  winning choice and recursively sums representative defensive branches. It
  does not hide winning moves to meet the limit. The older five definitions and
  branching proofs remain available by their original links. Old completions
  stay attached to their old IDs; replacements have independent progress.
- Regression tests cover the minimal one-stone differences, unchanged tactics,
  current branch limits, retained old 4/6/7/5/5-board fixtures, unique seeds,
  old/new bookmark lookup and navigation. Disposable PostgreSQL tests simulate
  adding the replacements to a pre-replacement database and confirm that old
  definitions/completions survive unchanged. Old bookmarks offer the replacement
  when it is unfinished, then continue through the current collection.
- The puzzle navigation row has matching upper/lower dividers and equal vertical
  padding. English/Hungarian × light/dark × 390/768/1440 production templates
  passed geometry and screenshot checks. The maintained browser test verifies
  replacement cards, excludes retired cards and plays the current three-board
  puzzle 10 through completion. Screenshots are in
  `/tmp/gomoku-replacement-screenshots` and `/tmp/gomoku-divider-screenshots`;
  representative desktop/tablet/mobile captures were inspected visually.
- Build, vet, full tests/race, deterministic preparation and parent localization
  checks passed. The old-bookmark navigation refinement also passed focused race
  checks. The test database was isolated on loopback and removed afterwards.
  No images or real Rapfi acceptance were rerun, and nothing was committed,
  pushed or deployed.


## Puzzle startup and healthcheck cost — 15 December 2026

- Moved exhaustive published-definition and branching-proof verification out of
  package initialization into `TestEveryBundledProofIsValid`. The test includes
  retired definitions, every legal defense, unchanged initial stones, turn
  counts, ordered moves and complete alternative coverage. Runtime only decodes
  the embedded JSON/gzip; database seed immutability checks remain unchanged.
- Build, vet, full tests (104 passing), race tests and `go run ./cmd/puzzleprep`
  passed. Offline preparation verified all 35 prepared definitions and branching
  alternatives. Optional database, browser and real Rapfi fixtures were not set
  up for this startup-only change.
- Measured the published v1.2.0 image in disposable containers on the production
  server, without network, secrets or volumes. Go initialization tracing showed
  8,878 ms in the puzzle package before the change, exceeding the live three-second
  healthcheck timeout. With the final statically built binary copied into a
  disposable container from the same image, decoding took 321 ms and the process
  finished in under a second. Its exit code was correctly nonzero because the
  isolated container had no listening HTTP server. Diagnostic containers were
  removed; the fixed binary was not installed into live service containers.
- No commit or image was published. Production requires a release containing
  this change before a deployment can use it.
- The authorized parent `make deploy-latest` selected the existing v1.2.0
  image and stopped during consumer rollout with `gomoku (0/2 ready)` after
  exhausting convergence. The operator environment sets `DEPLOY_TIMEOUT=900`;
  preparation and sequential remote inspections add to that 15-minute wait.

## Board style and size preferences (2026-12-15)

Added the Stones / O / X selector, box-centered SVG pieces, matching preview and
turn symbols, and browser-local style/size preferences scoped to the signed-in
UUID (public-host visitors use a separate guest preference). Explicit size URLs
and retained error drafts override the saved size; canceled resize keeps both the
position and preference. No rules or storage schema changes.

Passed build, vet, full tests, race tests, parent `make test-localization`, and
`go run ./cmd/puzzleprep` (35 definitions and their branching alternatives).
`TestBrowserBoardPreferences` runs production templates/assets with production CSP
without PostgreSQL: saved choices/reloads, user isolation, retained drafts,
HTMX navigation with mounted header, every supported board size, keyboard use,
canceled resize, and unavailable storage. Chromium checked English/Hungarian,
light/dark and 390/768/1440 layouts; icon centers, selector heights, overflow,
contrast and CSP passed. All twelve `board-ox-*` screenshots were visually
inspected. Database/real-Rapfi acceptance remained skipped because those optional
fixtures were not configured. Nothing was published or deployed.


### Selector placement and puzzle thumbnail follow-up

Moved the selector from the page header to the bottom of the creator, match and
puzzle sidebars. Sessions, Archive and the puzzle overview omit it. The match
selector remains outside the polling fragment; puzzle responses reapply the
saved choice after replacing their fragment. Creator selectors share the final
button's edges and the other selectors' height.

O/X puzzle thumbnails use 90% cell-sized symbols, less prominent grid lines and
trim empty outer rows/columns to a supported square size, at least 9 × 9.
Browser regression checks compare all 30 published puzzle positions with their
thumbnails, including every piece's relative coordinates. Playable boards and
stone previews remain full size.

Build, vet, full tests, race tests and parent localization checks passed.
Expanded Chromium acceptance covered creator, match, puzzle and overview pages
in English/Hungarian, both themes, and 390/768/1440 layouts (48 screenshots),
including selector ordering, shared edges/heights, no overview selector, retained
style after puzzle responses, overflow and CSP. Screenshots were visually
reviewed. Database and real-engine fixtures remain unconfigured.


### Consistent thumbnail circles

The uneven tiny rings reproduced as a screenshot regression: adjacent O icons
had different raster pixels despite matching CSS widths, and their percentage
width/height boxes were slightly rectangular (7.8125 × 7.921875 CSS pixels in one
390px case). Fractional grid spacing also put each mask at a different pixel
phase. O/X puzzle previews now use centered whole-pixel grid tracks and square
icon boxes. No game rules, positions, translations or preference behavior changed.

The regression compares actual screenshot pixels for repeated O icons in puzzle
2, as well as square/equal icon bounds. It failed before the fix and passed for
English/Hungarian, light/dark, and 390/768/1440 layouts after the fix. Updated
screenshots were visually reviewed. Build, vet, full tests, race tests and parent
localization checks passed; database/real-engine fixtures remain unconfigured.

### Custom setup side-to-move labels

The custom creator's Side to move options now show X/O in O/X board style and
localized Black/White in Stones style. Labels update on initial preference
restoration and style changes; selected values and submitted `b`/`w` identifiers
stay unchanged. Browser acceptance verifies both directions in English/Hungarian,
both themes and mobile/tablet/desktop layouts, with refreshed screenshots reviewed
for alignment. Build, vet, full tests, race tests and parent localization checks
passed. Database/real-engine fixtures remain unconfigured.

## Single New game creator — 2026-12-15

New game now opens the editable empty-board creator directly. Removed the creator
choice popover, normal/custom heading and switching links. `/create` remains an
alias; failed creation always retains the editable form.

Build, vet, full tests, race tests, puzzle preparation (35 definitions) and parent
localization checks passed. The handler regression verifies both creator URLs.
The production-template browser fixture passed English/Hungarian, light/dark and
390/768/1440 layouts, editing and HTMX navigation; refreshed `board-ox-*` screenshots
include the simplified creator. Desktop light, tablet dark and Hungarian mobile
dark screenshots were visually inspected. Database/real-engine acceptance was
not run for this change; the browser fixture uses no database.

## Player labels follow board style — 15 December 2026

Sessions and Archive now show X/O in turn, winner and personal-side messages when
that style is saved. The same presentation covers match and puzzle turns, match
side labels, move history, creator choices, cell tooltips and accessible names.
Polling, puzzle responses and HTMX navigation reapply it. Stones retain localized
Black/White names. Setup uses neutral piece/side wording in English and Hungarian;
the redundant Black/White conversion legend was removed. Names and submitted
`b`/`w` values remain unchanged.

Build, vet, ordinary tests, race tests, parent `make test-localization` and offline
preparation of all 35 puzzles passed. Expanded `TestBrowserBoardPreferences` uses
production templates/assets and CSP without PostgreSQL. It checks both styles,
English/Hungarian, light/dark and 390/768/1440 layouts, including Sessions/Archive
states, style switching, cell labels, move history, polled turns/winners,
guest/viewer labels and preserved names. Geometry and representative screenshots
were checked for control edges/heights, status icon/text alignment and overflow.
Screenshot artifacts are in `/tmp/gomoku-player-labels-screenshots`. Chromium ran
with extensions disabled after an injected Brave extension caused unrelated
script errors. Database and real-engine fixtures were not configured. Nothing
was pushed, published or deployed.

## Board cell spacing

The browser regression reproduced a gap at the first cell boundary in Stones
mode. PicoCSS applied a negative margin to subsequent buttons in a group.
After overriding that margin on the board, the browser verified equal widths
and contiguous horizontal boundaries for both styles. Reviewed the refreshed
X/O creator screenshots in English and Hungarian at 390, 768 and 1440 pixels
in both themes. Puzzle preparation verified 35 current and legacy puzzles.
