# Gomoku development

Independent Go 1.27 module `github.com/razzie-cloud/gomoku`. Parent instructions
apply. Keep service source here, parent coordination in the parent and Swarm in
infra. Read README.md and docs/reference.md before changes.

PostgreSQL is the only game/session/progress authority. Match mutations lock the
match row before authorization, revision and retry checks. Use that transaction's
connection throughout; tests cover one-connection pools. Canonical positions and
history commit together. Creation receipts survive deletion as minimal tombstones.
Owner-scoped lists are bounded and use timestamp/UUID cursors. No game expiration.

Signed Gateway assertions are mandatory on the protected host. Keep independent
brokerdiscovery, gatewayidentity, health and logging copies synchronized with
Chess/Files/Notes. Public host routes ignore forwarded identity and admit only
/g, /guest-sessions, /play/*, /watch/* and public GET/HEAD assets. Verify exact
hosts and POST Origins, bound forms and never log credentials/capability URLs.
Playing links use scrubbed fragments, hash-only storage and explicit exchange;
revocation invalidates every guest session through the durable generation.

Rapfi runs as an independent, bounded subprocess. One search and eight accepted
requests per replica; one thread, 128 MiB engine memory target, ten-second process
and queue deadline. Revalidate returned moves with game.Position.Play. A human
move and bot reply commit atomically; failures roll back both. No engine state or
jobs survive a request. Engine pins, matching weights, architecture flags,
licenses and complete corresponding source must stay aligned in both images.
Never fall back silently to the tactical puzzle helper as a match opponent.

Puzzle decisions are untrusted. Replay immutable definitions and verify all legal
defenses before persisting completion. Store no client-provided boards or partial
attempts. New content editions need new IDs. Startup rejects edits to published
IDs. Preserve completion on repeated startup.

Use local PicoCSS/HTMX, escaped Go templates, external JS and the shared account
header CSS unchanged. The shell, menus and creators mirror Chess; boards use
Sudoku's theme palette. The current 30-puzzle forcing edition is prepared offline
with four-to-six-move proof chains. Current content overlays five one-stone
`forcing-v2` replacements on the original slots; keep all old definitions, links
and completions. Preparation/tests cap every possible displayed winning path in
current puzzles at three boards (sum branches, not just individual forks).
Derived alternatives add one quiet branching
attack per prepared strategy, followed by verified forcing continuations. Every
legal defense is verified; equivalent complete continuations share a displayed
board. Replay all branch decisions and require every displayed line to win before
completion. Multiple winning last moves stay on one board. Keep legacy definitions/progress accessible
by their old IDs when introducing a new edition. Keep the board mounted on moves/polls, reject stale states,
keep uncertain request IDs for retries, guard unsaved setup drafts and retain form
values on errors. Public shells omit cloud identity. Check edges/centerlines,
control sizes, keyboard behavior and screenshots in both languages and themes at
mobile/tablet/desktop widths. Every UI string needs English source and Hungarian
catalog coverage. New catalog files join negotiation and browser messages.

Run gofmt, build, vet, full tests and race tests, plus go run ./cmd/puzzleprep. Database/browser/real-engine
checks use disposable local fixtures only (see README). Run the parent
make test-localization and helper fixtures after platform integration changes.
Never create/push a remote, publish images or deploy without explicit permission.
