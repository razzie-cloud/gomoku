package puzzleprep

import (
	"context"
	"fmt"
	"sort"

	"github.com/razzie-cloud/gomoku/internal/game"
	"github.com/razzie-cloud/gomoku/internal/puzzle"
)

// branchSearch extends continuous-four proofs with a quiet move whose EVERY
// legal defense has a winning continuation. Like Chess's single-fork compiler,
// preparation has a structural bound: one quiet branching attack per line.
// Exhausted resource budgets return errors, never a partial publishable bundle.
type branchSearch struct {
	ctx          context.Context
	b            *searchBoard
	color        byte
	nodes, limit int
	memo         map[string]*Node
}

func (s *branchSearch) tick() error {
	if err := s.ctx.Err(); err != nil {
		return err
	}
	s.nodes++
	if s.nodes > s.limit {
		return ErrBudget
	}
	return nil
}
func (s *branchSearch) key(depth, quiet int) string {
	return string(s.b.cells) + string([]byte{byte(depth), byte(quiet)})
}
func (s *branchSearch) solve(depth, quiet int) (*Node, error) {
	if err := s.tick(); err != nil {
		return nil, err
	}
	if depth < 1 {
		return nil, nil
	}
	key := s.key(depth, quiet)
	if n, ok := s.memo[key]; ok {
		return n, nil
	}
	wins := s.b.points(s.color, 4)
	if len(wins) > 0 {
		n := &Node{Move: wins[0], Defense: -1}
		s.memo[key] = n
		return n, nil
	}
	if depth == 1 {
		s.memo[key] = nil
		return nil, nil
	}
	moves := s.b.points(s.color, 3)
	sort.Ints(moves)
	// Prove forcing moves before the more expensive quiet attacks.
	for _, move := range moves {
		n, err := s.move(move, depth, quiet)
		if err != nil {
			return nil, err
		}
		if n != nil {
			s.memo[key] = n
			return n, nil
		}
	}
	if quiet > 0 && depth >= 3 {
		forced := map[int]bool{}
		for _, m := range moves {
			forced[m] = true
		}
		for move, c := range s.b.cells {
			if c != '.' || forced[move] {
				continue
			}
			n, err := s.move(move, depth, quiet)
			if err != nil {
				return nil, err
			}
			if n != nil {
				s.memo[key] = n
				return n, nil
			}
		}
	}
	s.memo[key] = nil
	return nil, nil
}
func (s *branchSearch) move(move, depth, quiet int) (*Node, error) {
	if err := s.tick(); err != nil {
		return nil, err
	}
	s.b.put(move, s.color)
	defer func() { s.b.put(move, '.') }()
	if len(s.b.points(other(s.color), 4)) > 0 {
		return nil, nil
	}
	threats := s.b.points(s.color, 4)
	sort.Ints(threats)
	if len(threats) > 1 {
		return &Node{Move: move, Defense: threats[0]}, nil
	}
	if len(threats) == 1 {
		reply := threats[0]
		s.b.put(reply, other(s.color))
		next, err := s.solve(depth-1, quiet)
		s.b.put(reply, '.')
		if err != nil {
			return nil, err
		}
		if next == nil {
			return nil, nil
		}
		return &Node{Move: move, Defense: reply, Next: next}, nil
	}
	if quiet == 0 || depth < 3 {
		return nil, nil
	}
	n := &Node{Move: move, Defense: -2}
	for reply, c := range s.b.cells {
		if c != '.' {
			continue
		}
		s.b.put(reply, other(s.color))
		next, err := s.solve(depth-1, quiet-1)
		s.b.put(reply, '.')
		if err != nil {
			return nil, err
		}
		if next == nil {
			return nil, nil
		}
		n.Replies = append(n.Replies, puzzle.Reply{Move: reply, Next: next})
	}
	if len(n.Replies) == 0 {
		return nil, nil
	}
	return n, nil
}

// BranchingAlternatives prepares every winning move supported by the bounded
// single-quiet-attack proof format at each displayed board. Other legal defenses
// are still proved, even when equivalent continuations share one displayed board.
func BranchingAlternatives(ctx context.Context, p puzzle.Puzzle, limit int) (map[string][]*Node, error) {
	if p.Initial.Validate() != nil || p.Initial.Winner() != "" || p.Turns < 1 || p.Turns > 8 || limit < 1 {
		return nil, game.ErrInvalid
	}
	out := map[string][]*Node{}
	visited := map[string]int{}
	s := &branchSearch{ctx: ctx, b: newSearchBoard(p.Initial), color: p.Initial.Turn[0], limit: limit, memo: map[string]*Node{}}
	var visit func(game.Position, int, int) error
	visit = func(pos game.Position, depth, quiet int) error {
		if previous, ok := visited[pos.Cells]; ok && previous >= quiet {
			return nil
		}
		visited[pos.Cells] = quiet
		s.b = newSearchBoard(pos)
		wins := s.b.points(s.color, 4)
		winning := map[int]bool{}
		for _, m := range wins {
			winning[m] = true
		}
		nodes := []*Node{}
		for move, c := range pos.Cells {
			if c != '.' {
				continue
			}
			var n *Node
			if winning[move] {
				n = &Node{Move: move, Defense: -1}
			} else if depth > 1 {
				var err error
				n, err = s.move(move, depth, quiet)
				if err != nil {
					return err
				}
			}
			if n != nil {
				if err := puzzle.VerifyContinuation(pos, n, depth); err != nil {
					return fmt.Errorf("%s %s: %w", p.ID, game.Coordinate(pos.Size, move), err)
				}
				nodes = append(nodes, n)
			}
		}
		out[pos.Cells] = nodes
		for _, n := range nodes {
			if n.Defense == -1 {
				continue
			}
			after, err := pos.Play(n.Move)
			if err != nil {
				return err
			}
			nextQuiet := quiet
			if len(n.Replies) > 0 {
				nextQuiet--
			}
			for _, reply := range puzzle.DisplayReplies(after, n) {
				r, err := after.Play(reply.Move)
				if err != nil {
					return err
				}
				if err := visit(r, depth-1, nextQuiet); err != nil {
					return err
				}
			}
		}
		return nil
	}
	err := visit(p.Initial, p.Turns, 1)
	return out, err
}
