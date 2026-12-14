package puzzleprep

import (
	"context"
	"github.com/razzie-cloud/gomoku/internal/puzzle"
	"testing"
)

func TestPreparedTacticsRequireTheirFullForcingSequence(t *testing.T) {
	for _, p := range puzzle.All {
		shorter, e := Solve(t.Context(), p.Initial, p.Turns-1, 2000000)
		if e != nil {
			t.Fatal(p.ID, e)
		}
		if shorter != nil {
			t.Fatal("shorter forcing solution", p.ID)
		}
		roots, e := RootMoves(t.Context(), p.Initial, p.Turns)
		if e != nil || len(roots) != 1 || roots[0] != p.Proof.Move {
			t.Fatal("ambiguous forcing start", p.ID, roots, e)
		}
	}
}
func TestPreparationBudgetAndCancellation(t *testing.T) {
	p := puzzle.All[0]
	if _, e := Solve(t.Context(), p.Initial, 6, 1); e != ErrBudget {
		t.Fatal("node cap ignored", e)
	}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if _, e := Solve(ctx, p.Initial, 6, 100); e != context.Canceled {
		t.Fatal("cancellation ignored", e)
	}
}
