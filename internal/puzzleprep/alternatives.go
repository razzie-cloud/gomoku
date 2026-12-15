package puzzleprep

import (
	"context"
	"fmt"
	"sort"

	"github.com/razzie-cloud/gomoku/internal/game"
	"github.com/razzie-cloud/gomoku/internal/puzzle"
)

// Alternatives enumerates every continuous-four winning placement at every
// reachable attacking position, including both ends of a finishing fork.
// Each result carries a proof checked independently against every legal defense.
func Alternatives(ctx context.Context, p puzzle.Puzzle) (map[string][]*Node, error) {
	out := map[string][]*Node{}
	var visit func(game.Position, int) error
	visit = func(pos game.Position, depth int) error {
		if err := ctx.Err(); err != nil {
			return err
		}
		if _, ok := out[pos.Cells]; ok {
			return nil
		}
		b := newBoard(pos)
		moves := append(b.points(pos.Turn[0], 4), b.points(pos.Turn[0], 3)...)
		sort.Ints(moves)
		nodes := []*Node{}
		last := -1
		for _, move := range moves {
			if move == last {
				continue
			}
			last = move
			q, err := pos.Play(move)
			if err != nil {
				return err
			}
			var n *Node
			if q.Winner() == pos.Turn {
				n = &Node{Move: move, Defense: -1}
			} else if depth > 1 && len(game.WinningCells(q, q.Turn)) == 0 {
				threats := game.WinningCells(q, pos.Turn)
				if len(threats) > 1 {
					n = &Node{Move: move, Defense: threats[0]}
				} else if len(threats) == 1 {
					r, err := q.Play(threats[0])
					if err != nil {
						return err
					}
					next, err := Solve(ctx, r, depth-1, 2000000)
					if err != nil {
						return err
					}
					if next != nil {
						n = &Node{Move: move, Defense: threats[0], Next: next}
					}
				}
			}
			if n == nil {
				continue
			}
			if err := puzzle.VerifyContinuation(pos, n, depth); err != nil {
				return fmt.Errorf("%s move %d: %w", p.ID, move, err)
			}
			nodes = append(nodes, n)
		}
		out[pos.Cells] = nodes
		for _, n := range nodes {
			if n.Defense < 0 {
				continue
			}
			q, _ := pos.Play(n.Move)
			r, err := q.Play(n.Defense)
			if err != nil {
				return err
			}
			if err := visit(r, depth-1); err != nil {
				return err
			}
		}
		return nil
	}
	return out, visit(p.Initial, p.Turns)
}
