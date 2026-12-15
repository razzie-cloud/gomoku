# Gomoku

Razzie Cloud's independent Go service for freestyle Gomoku. Connect five or more
stones horizontally, vertically or diagonally. Boards are 9×9, 13×13, 15×15 and
19×19. Black starts an empty game; the custom editor supports any unfinished
arrangement and an explicit next player, including unbalanced positions.

New game, Sessions, Archive and Puzzles follow Chess's layout and account header.
Play a human through a private guest link, or Rapfi at five relative difficulties.
Games, moves and access survive restarts and replica changes. Undo takes back
your last move and its reply: a human opponent approves/rejects, while a bot
accepts immediately. Completed games enter Archive; owners can also archive,
resume or permanently delete games. Sessions and Archive preview the saved board.

The current collection has 30 midgame puzzles on 15×15 boards, with
forcing wins in four to six attacking moves. Every position has a unique
continuous-four start at its advertised depth and no shorter continuous-four
solution. Derived branching proofs also accept quiet winning attacks, within a
bounded single-quiet-attack proof format. Distinct defensive lines open separate
boards, and every displayed line must be solved. Alternative winning last moves
stay on one board. Current puzzles never require more than three displayed boards.
Five one-stone replacements retain the original forcing solutions; the retired
versions remain accessible with their saved completions. All legal defenses are
independently checked. Only completion
is saved; restarting opens the original position. The
old introductory collection remains accessible by its original IDs, preserving
bookmarks and progress. See [the reference](docs/reference.md) and
[verification](docs/verification.md).

## Run and verify

The parent `make local-up` prepares database-broker credentials and builds this
app, including Rapfi and its matching weights. Open `gomoku.localhost:8080`;
`shared-gomoku.localhost:8080` admits only guest/view routes and static assets.
There is no app password, token volume, Redis or worker service.

For native execution, build the pinned engine with `tools/build-rapfi.sh` (Git,
CMake, C++17 compiler and make required), then set `RAPFI_PATH` to the resulting
`pbrain-rapfi`. Set `ORIGIN`, `SHARE_ORIGIN`, `ACCESS_GATEWAY_URL` and
`POSTGRES_URI` or `POSTGRES_URI_FROM`. `go run ./cmd/gomoku` runs the service.
See [configuration](docs/reference.md#configuration) for flags and password files.

```sh
go build ./...
go vet ./...
go test ./...
go test -race ./...
go run ./cmd/puzzleprep
```

Database tests require a **disposable loopback** `TEST_DATABASE_URL` and create
isolated random schemas. Set `CHROMIUM_EXECUTABLE_PATH` for production-CSP browser
checks and `TEST_RAPFI_PATH` for real-engine acceptance. The ordinary suite tests
rules, puzzle proofs, bounded engine behavior, identity, authorization and
localization even without those optional fixtures. Run the parent's
`make test-localization` for the cross-app catalog checks.

## Repository and release

This directory is an independent Git submodule on `master`, with origin
`https://github.com/razzie-cloud/gomoku.git`. The GitHub repository exists;
component commits and images still need publication. Publish the component commit
before the parent pin so fresh clones can recover it. See
[the publication handoff](docs/release.md). Local Compose can build this checkout.

Rapfi is a separate GPL executable with its license and corresponding source in
the image; its weights are CC0. See [third-party notices](THIRD_PARTY_NOTICES.md).
