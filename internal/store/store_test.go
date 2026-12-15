package store

import (
	"context"
	"errors"
	"github.com/google/uuid"
	"github.com/razzie-cloud/gomoku/internal/db"
	"github.com/razzie-cloud/gomoku/internal/game"
	"github.com/razzie-cloud/gomoku/internal/puzzle"
	"github.com/razzie-cloud/gomoku/tests/testdb"
	"strconv"
	"sync"
	"testing"
	"time"
)

func fixture(t *testing.T, conns int) (*Store, string, Created, Auth) {
	t.Helper()
	s := New(testdb.Open(t, conns))
	owner := uuid.NewString()
	out, e := s.Create(t.Context(), owner, uuid.NewString(), Setup{Name: "Guest", CreatorName: "Alice", Color: "b", Opponent: "guest", Initial: game.Empty(9)})
	if e != nil {
		t.Fatal(e)
	}
	return s, owner, out, Auth{Owner: owner}
}
func snapshot(t *testing.T, s *Store, id string, a Auth) Snapshot {
	t.Helper()
	m, e := s.Read(t.Context(), id, a)
	if e != nil {
		t.Fatal(e)
	}
	return m
}
func mutate(t *testing.T, s *Store, id string, a Auth, action, value string) Created {
	t.Helper()
	m := snapshot(t, s, id, a)
	out, e := s.Mutate(t.Context(), id, a, Mutation{uuid.NewString(), m.Revision, action, value})
	if e != nil {
		t.Fatal(action, e)
	}
	return out
}
func TestHumanLifecycleAndUndo(t *testing.T) {
	s, owner, out, auth := fixture(t, 1)
	ctx := t.Context()
	for _, a := range []Auth{{}, {Owner: uuid.NewString()}, {Session: Token()}, {View: Token()}} {
		if _, e := s.Read(ctx, out.ID, a); !errors.Is(e, ErrDenied) {
			t.Fatal("unauthorized read", e)
		}
	}
	if _, e := s.Read(ctx, out.ID, Auth{View: out.ViewToken}); e != nil {
		t.Fatal(e)
	}
	id, session, e := s.Exchange(ctx, out.PlayToken)
	if e != nil || id != out.ID {
		t.Fatal(e)
	}
	guest := Auth{Session: session}
	m := snapshot(t, s, id, auth)
	wrong := Mutation{uuid.NewString(), m.Revision, "moves", "40"}
	for _, a := range []Auth{guest, {View: out.ViewToken}} {
		if _, e := s.Mutate(ctx, id, a, wrong); e == nil {
			t.Fatal("opponent/viewer moved")
		}
	}
	if _, e = s.Mutate(ctx, id, auth, wrong); e != nil {
		t.Fatal(e)
	}
	if _, e = s.Mutate(ctx, id, auth, wrong); e != nil {
		t.Fatal("idempotent move", e)
	}
	wrong.Value = "41"
	if _, e = s.Mutate(ctx, id, auth, wrong); !errors.Is(e, ErrPayload) {
		t.Fatal(e)
	}
	mutate(t, s, id, guest, "moves", "41")
	mutate(t, s, id, auth, "undo", "")
	if _, e = s.Mutate(ctx, id, auth, Mutation{uuid.NewString(), snapshot(t, s, id, auth).Revision, "moves", "42"}); e == nil {
		t.Fatal("moved while undo pending")
	}
	if _, e = s.Mutate(ctx, id, auth, Mutation{uuid.NewString(), snapshot(t, s, id, auth).Revision, "undo-approve", ""}); e == nil {
		t.Fatal("self-approved undo")
	}
	mutate(t, s, id, guest, "undo-reject", "")
	if len(snapshot(t, s, id, auth).Moves) != 2 {
		t.Fatal("rejection changed history")
	}
	mutate(t, s, id, auth, "undo", "")
	mutate(t, s, id, guest, "undo-approve", "")
	m = snapshot(t, s, id, auth)
	if len(m.Moves) != 0 || m.Position.Turn != "b" || m.UndoApprovedAt == nil {
		t.Fatal("undo failed")
	}
	mutate(t, s, id, auth, "moves", "40")
	mutate(t, s, id, guest, "resign", "")
	if snapshot(t, s, id, auth).Result != "b" {
		t.Fatal("resign")
	}
	archive, e := s.List(ctx, owner, true, "")
	if e != nil || len(archive) != 1 {
		t.Fatal("archive", e)
	}
	mutate(t, s, id, auth, "undo", "")
	mutate(t, s, id, guest, "undo-approve", "")
	if snapshot(t, s, id, auth).Result != "" {
		t.Fatal("undo did not reopen finished game")
	}
	rotate := mutate(t, s, id, auth, "guest-link", "replace")
	if !ValidToken(rotate.PlayToken) {
		t.Fatal("rotation token")
	}
	if _, e = s.Read(ctx, id, guest); !errors.Is(e, ErrDenied) {
		t.Fatal("rotated session stayed valid")
	}
	if _, _, e = s.Exchange(ctx, out.PlayToken); !errors.Is(e, ErrDenied) {
		t.Fatal("old play link stayed valid")
	}
	mutate(t, s, id, auth, "view-link", "revoke")
	if _, e = s.ViewID(ctx, out.ViewToken); !errors.Is(e, ErrDenied) {
		t.Fatal("view revocation")
	}
	mutate(t, s, id, auth, "archive", "")
	active, e := s.List(ctx, owner, false, "")
	if e != nil || len(active) != 0 {
		t.Fatal("manual archive")
	}
	mutate(t, s, id, auth, "resume", "")
	active, e = s.List(ctx, owner, false, "")
	if e != nil || len(active) != 1 {
		t.Fatal("resume")
	}
	mutate(t, s, id, auth, "delete", "confirmed")
	if _, e = s.Read(ctx, id, auth); !errors.Is(e, ErrDenied) {
		t.Fatal("delete")
	}
}
func TestCreationReceiptsAndConcurrentMoves(t *testing.T) {
	s := New(testdb.Open(t, 8))
	owner, request := uuid.NewString(), uuid.NewString()
	setup := Setup{Name: "Bob", CreatorName: "Alice", Color: "b", Opponent: "guest", Initial: game.Empty(9)}
	ctx := t.Context()
	out, e := s.Create(ctx, owner, request, setup)
	if e != nil {
		t.Fatal(e)
	}
	retry, e := s.Create(ctx, owner, request, setup)
	if e != nil || !retry.Replay || retry.ID != out.ID || retry.PlayToken != "" {
		t.Fatal("create retry")
	}
	setup.Name = "Other"
	if _, e = s.Create(ctx, owner, request, setup); !errors.Is(e, ErrPayload) {
		t.Fatal("changed create accepted")
	}
	setup.Name = "Bob"
	_, _, e = s.Exchange(ctx, out.PlayToken)
	if e != nil {
		t.Fatal(e)
	}
	a := Auth{Owner: owner}
	rev := snapshot(t, s, out.ID, a).Revision
	var wg sync.WaitGroup
	results := make(chan error, 2)
	for _, cell := range []int{40, 41} {
		wg.Go(func() {
			_, e := s.Mutate(ctx, out.ID, a, Mutation{uuid.NewString(), rev, "moves", strconv.Itoa(cell)})
			results <- e
		})
	}
	wg.Wait()
	close(results)
	success := 0
	for e := range results {
		if e == nil {
			success++
		} else if !errors.Is(e, ErrConflict) {
			t.Fatal(e)
		}
	}
	if success != 1 || len(snapshot(t, s, out.ID, a).Moves) != 1 {
		t.Fatal("concurrent moves")
	}
	mutate(t, s, out.ID, a, "delete", "confirmed")
	retry, e = s.Create(ctx, owner, request, setup)
	if e != nil || !retry.Deleted {
		t.Fatal("deleted game recreated", e)
	}
}
func TestBotUndoAtomicityAndCompletion(t *testing.T) {
	s := New(testdb.Open(t, 1))
	s.Bot = func(ctx context.Context, p game.Position, level int) (int, error) {
		for i, c := range p.Cells {
			if c == '.' {
				return i, nil
			}
		}
		return 0, ErrInvalid
	}
	owner := uuid.NewString()
	out, e := s.Create(t.Context(), owner, uuid.NewString(), Setup{Name: "Rapfi", CreatorName: "Alice", Color: "w", Opponent: "bot", Level: 3, Initial: game.Empty(13)})
	if e != nil {
		t.Fatal(e)
	}
	a := Auth{Owner: owner}
	if out.PlayToken != "" || len(snapshot(t, s, out.ID, a).Moves) != 1 {
		t.Fatal("bot opener")
	}
	mutate(t, s, out.ID, a, "moves", "84")
	if len(snapshot(t, s, out.ID, a).Moves) != 3 {
		t.Fatal("bot reply")
	}
	mutate(t, s, out.ID, a, "undo", "")
	m := snapshot(t, s, out.ID, a)
	if len(m.Moves) != 1 || m.Position.Turn != "w" || m.UndoStatus != "" {
		t.Fatal("bot undo")
	}
	if _, e = s.Mutate(t.Context(), out.ID, a, Mutation{uuid.NewString(), m.Revision, "guest-link", "replace"}); !errors.Is(e, ErrDenied) {
		t.Fatal("bot got guest grant")
	}
	s.Bot = func(context.Context, game.Position, int) (int, error) { return 0, errors.New("offline") }
	if _, e = s.Mutate(t.Context(), out.ID, a, Mutation{uuid.NewString(), m.Revision, "moves", "84"}); e == nil {
		t.Fatal("missing bot committed")
	}
	if snapshot(t, s, out.ID, a).Revision != m.Revision {
		t.Fatal("bot failure did not roll back")
	}
	for i := 0; i < 2; i++ {
		if e = s.Complete(t.Context(), owner, "tactics-v1-01"); e != nil {
			t.Fatal(e)
		}
	}
	done, e := s.Completed(t.Context(), owner)
	if e != nil || len(done) != 1 {
		t.Fatal("completion", e)
	}
	other, e := s.Completed(t.Context(), uuid.NewString())
	if e != nil || len(other) != 0 {
		t.Fatal("cross-owner puzzle data")
	}
}

func TestPuzzleDefinitionsCannotChange(t *testing.T) {
	s := New(testdb.Open(t, 1))
	ctx := t.Context()
	var count int
	if e := s.DB.QueryRowContext(ctx, `SELECT count(*) FROM puzzle_definitions`).Scan(&count); e != nil || count != len(puzzle.Definitions()) {
		t.Fatal("puzzle seeds", count, e)
	}
	if _, e := s.DB.ExecContext(ctx, `UPDATE puzzle_definitions SET definition='{}' WHERE id='tactics-v1-01'`); e != nil {
		t.Fatal(e)
	}
	if e := db.Migrate(ctx, s.DB); e == nil {
		t.Fatal("modified published definition accepted")
	}
}

func TestOwnerPaginationUsesThePersistedTimestamp(t *testing.T) {
	s := New(testdb.Open(t, 1))
	owner := uuid.NewString()
	ctx := t.Context()
	for i := 0; i < 30; i++ {
		out, e := s.Create(ctx, owner, uuid.NewString(), Setup{Name: "Guest", CreatorName: "Alice", Color: "b", Opponent: "guest", Initial: game.Empty(9)})
		if e != nil {
			t.Fatal(e)
		}
		m := snapshot(t, s, out.ID, Auth{Owner: owner})
		var stamp time.Time
		if e = s.DB.QueryRowContext(ctx, `SELECT updated_at FROM matches WHERE id=$1`, out.ID).Scan(&stamp); e != nil || !stamp.Equal(m.UpdatedAt) {
			t.Fatal("cursor/document timestamp differs", e)
		}
	}
	first, e := s.List(ctx, owner, false, "")
	if e != nil || len(first) != 25 {
		t.Fatal("first page", len(first), e)
	}
	last := first[len(first)-1]
	next, e := s.List(ctx, owner, false, last.UpdatedAt.Format(time.RFC3339Nano)+"|"+last.ID)
	if e != nil || len(next) != 5 {
		t.Fatal("second page", len(next), e)
	}
	seen := map[string]bool{}
	for _, m := range append(first, next...) {
		if seen[m.ID] {
			t.Fatal("duplicate across pages")
		}
		seen[m.ID] = true
	}
	other, e := s.List(ctx, uuid.NewString(), false, "")
	if e != nil || len(other) != 0 {
		t.Fatal("cross-owner list", e)
	}
}

func TestNewPuzzleEditionPreservesLegacyDefinitionsAndProgress(t *testing.T) {
	s := New(testdb.Open(t, 1))
	ctx := t.Context()
	owner := uuid.NewString()
	if _, e := s.DB.ExecContext(ctx, `DELETE FROM puzzle_definitions WHERE id LIKE 'forcing-v1-%'`); e != nil {
		t.Fatal(e)
	}
	if e := s.Complete(ctx, owner, "tactics-v1-01"); e != nil {
		t.Fatal(e)
	}
	var before, after []byte
	if e := s.DB.QueryRowContext(ctx, `SELECT definition FROM puzzle_definitions WHERE id='tactics-v1-01'`).Scan(&before); e != nil {
		t.Fatal(e)
	}
	if e := db.Migrate(ctx, s.DB); e != nil {
		t.Fatal(e)
	}
	if e := s.DB.QueryRowContext(ctx, `SELECT definition FROM puzzle_definitions WHERE id='tactics-v1-01'`).Scan(&after); e != nil || string(before) != string(after) {
		t.Fatal("legacy definition changed", e)
	}
	done, e := s.Completed(ctx, owner)
	if e != nil || !done["tactics-v1-01"] {
		t.Fatal("legacy completion lost", e)
	}
	var count int
	if e = s.DB.QueryRowContext(ctx, `SELECT count(*) FROM puzzle_definitions WHERE id LIKE 'forcing-v1-%'`).Scan(&count); e != nil || count != len(puzzle.Original) {
		t.Fatal("new edition not added", count, e)
	}
}

func TestPuzzleReplacementsPreserveOriginalDefinitionsAndCompletions(t *testing.T) {
	s := New(testdb.Open(t, 1))
	ctx := t.Context()
	owner := uuid.NewString()
	before := map[string]string{}
	for _, replacement := range puzzle.Replacements {
		original := puzzle.Original[replacement.Number-1]
		if err := s.Complete(ctx, owner, original.ID); err != nil {
			t.Fatal(err)
		}
		var raw []byte
		if err := s.DB.QueryRowContext(ctx, `SELECT definition FROM puzzle_definitions WHERE id=$1`, original.ID).Scan(&raw); err != nil {
			t.Fatal(err)
		}
		before[original.ID] = string(raw)
	}
	if _, err := s.DB.ExecContext(ctx, `DELETE FROM puzzle_definitions WHERE id LIKE 'forcing-v2-%'`); err != nil {
		t.Fatal(err)
	}
	if err := db.Migrate(ctx, s.DB); err != nil {
		t.Fatal(err)
	}
	for _, replacement := range puzzle.Replacements {
		original := puzzle.Original[replacement.Number-1]
		var raw []byte
		if err := s.DB.QueryRowContext(ctx, `SELECT definition FROM puzzle_definitions WHERE id=$1`, original.ID).Scan(&raw); err != nil || string(raw) != before[original.ID] {
			t.Fatal("published definition changed", original.ID, err)
		}
		var exists bool
		if err := s.DB.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM puzzle_definitions WHERE id=$1)`, replacement.ID).Scan(&exists); err != nil || !exists {
			t.Fatal("replacement not seeded", replacement.ID, err)
		}
	}
	completed, err := s.Completed(ctx, owner)
	if err != nil {
		t.Fatal(err)
	}
	for _, replacement := range puzzle.Replacements {
		old := puzzle.Original[replacement.Number-1]
		if !completed[old.ID] || completed[replacement.ID] {
			t.Fatal("replacement overwrote progress identity", old.ID)
		}
	}
}
