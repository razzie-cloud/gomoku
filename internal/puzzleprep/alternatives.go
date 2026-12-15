package puzzleprep

import (
	"context"

	"github.com/razzie-cloud/gomoku/internal/puzzle"
)

// Alternatives enumerates the winning decisions supported by the single-quiet-
// attack proof format. Every legal defense is covered, including quiet replies.
func Alternatives(ctx context.Context, p puzzle.Puzzle) (map[string][]*Node, error) {
	return BranchingAlternatives(ctx, p, 10000000)
}
