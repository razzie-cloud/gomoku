package puzzleprep

import (
	"fmt"

	"github.com/razzie-cloud/gomoku/internal/game"
	"github.com/razzie-cloud/gomoku/internal/puzzle"
)

// MaxCollectionBoards caps current collection content; archived immutable
// definitions remain playable with their original proofs and branch counts.
const MaxCollectionBoards = 3

// MaximumBoards explores every prepared winning choice, sums all representative
// defenses and reports the largest complete set of displayed boards. Counting
// only the largest individual split would miss later splits on existing boards.
func MaximumBoards(p puzzle.Puzzle, alternatives map[string][]*Node) (int, error) {
	memo := map[string]int{}
	var visit func(game.Position, int) (int, error)
	visit = func(pos game.Position, remaining int) (int, error) {
		if remaining < 1 {
			return 0, game.ErrInvalid
		}
		if count, ok := memo[pos.Cells]; ok {
			return count, nil
		}
		nodes := alternatives[pos.Cells]
		if len(nodes) == 0 {
			return 0, fmt.Errorf("%s: missing displayed continuation", p.ID)
		}
		best := 1
		for _, n := range nodes {
			after, err := pos.Play(n.Move)
			if err != nil {
				return 0, err
			}
			if after.Winner() == p.Initial.Turn {
				continue
			}
			replies := puzzle.DisplayReplies(after, n)
			if len(replies) == 0 {
				return 0, game.ErrInvalid
			}
			count := 0
			for _, reply := range replies {
				next, err := after.Play(reply.Move)
				if err != nil {
					return 0, err
				}
				child, err := visit(next, remaining-1)
				if err != nil {
					return 0, err
				}
				count += child
			}
			if count > best {
				best = count
			}
		}
		memo[pos.Cells] = best
		return best, nil
	}
	return visit(p.Initial, p.Turns)
}
