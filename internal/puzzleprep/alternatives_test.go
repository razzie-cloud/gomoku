package puzzleprep

import (
	"bytes"
	"compress/gzip"
	"context"
	"encoding/json"
	"io"
	"os"
	"testing"

	"github.com/razzie-cloud/gomoku/internal/game"
	"github.com/razzie-cloud/gomoku/internal/puzzle"
)

func TestPreparedBranchingAlternativesAreCurrent(t *testing.T) {
	raw, err := os.ReadFile("../puzzle/data/alternatives.json.gz")
	if err != nil {
		t.Fatal(err)
	}
	r, err := gzip.NewReader(bytes.NewReader(raw))
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	raw, err = io.ReadAll(r)
	if err != nil {
		t.Fatal(err)
	}
	var committed map[string]map[string][]*Node
	if err := json.Unmarshal(raw, &committed); err != nil {
		t.Fatal(err)
	}
	for _, p := range puzzle.Definitions() {
		if p.Proof == nil {
			continue
		}
		branches, err := Alternatives(t.Context(), p)
		if err != nil {
			t.Fatal(p.ID, err)
		}
		want, _ := json.Marshal(branches)
		got, _ := json.Marshal(committed[p.ID])
		if string(want) != string(got) {
			t.Fatal(p.ID, "stale alternatives")
		}
	}
}
func TestThirdMoveE7InPuzzle6(t *testing.T) {
	p := puzzle.All[5]
	s := puzzle.InitialState(p)
	for _, move := range []int{p.Proof.Move, p.Proof.Next.Move, (15-7)*15 + 4} {
		var err error
		s, err = puzzle.Advance(t.Context(), p, s, puzzle.Decision{Branch: s.Boards[0].ID, Cell: move})
		if err != nil {
			t.Fatal(err)
		}
	}
	if len(s.Boards) != 1 {
		t.Fatal("finishing alternatives should not branch")
	}
	for _, win := range game.WinningCells(s.Boards[0].Position, p.Initial.Turn) {
		end, err := puzzle.Advance(t.Context(), p, s, puzzle.Decision{Branch: s.Boards[0].ID, Cell: win})
		if err != nil || !end.Done() {
			t.Fatal("winning last move rejected", err)
		}
	}
}
func TestBranchingPreparationBudgetAndCancellation(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if _, err := BranchingAlternatives(ctx, puzzle.All[0], 100); err != context.Canceled {
		t.Fatal("cancellation ignored", err)
	}
	if _, err := BranchingAlternatives(t.Context(), puzzle.All[0], 1); err != ErrBudget {
		t.Fatal(err)
	}
}

func TestCurrentCollectionNeverExceedsThreeDisplayedBoards(t *testing.T) {
	raw, err := os.ReadFile("../puzzle/data/alternatives.json.gz")
	if err != nil {
		t.Fatal(err)
	}
	r, err := gzip.NewReader(bytes.NewReader(raw))
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	raw, err = io.ReadAll(r)
	if err != nil {
		t.Fatal(err)
	}
	var committed map[string]map[string][]*Node
	if err := json.Unmarshal(raw, &committed); err != nil {
		t.Fatal(err)
	}
	expectedOld := map[int]int{3: 4, 14: 6, 15: 7, 22: 5, 25: 5}
	for _, p := range puzzle.All {
		maximum, err := MaximumBoards(p, committed[p.ID])
		if err != nil {
			t.Fatal(p.ID, err)
		}
		if maximum > MaxCollectionBoards {
			t.Fatalf("puzzle %d has %d boards, limit %d", p.Number, maximum, MaxCollectionBoards)
		}
		if _, replaced := expectedOld[p.Number]; replaced && maximum != 1 {
			t.Fatal("replacement branch regression", p.Number, maximum)
		}
	}
	for number, expected := range expectedOld {
		p := puzzle.Original[number-1]
		maximum, err := MaximumBoards(p, committed[p.ID])
		if err != nil || maximum != expected {
			t.Fatal("old branch fixture changed", p.ID, maximum, err)
		}
	}
}
