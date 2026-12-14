// Package puzzleprep proves continuous-four tactics offline. It is not imported by the HTTP service.
package puzzleprep

import (
	"context"
	"errors"
	"github.com/razzie-cloud/gomoku/internal/game"
	"github.com/razzie-cloud/gomoku/internal/puzzle"
	"sort"
)

type Node = puzzle.Node

var ErrBudget = errors.New("tactical preparation budget exceeded")

type board struct {
	size    int
	cells   []byte
	windows [][]int
}

func newBoard(p game.Position) *board {
	b := &board{size: p.Size, cells: []byte(p.Cells)}
	for y := 0; y < p.Size; y++ {
		for x := 0; x < p.Size; x++ {
			for _, d := range game.Directions {
				ex, ey := x+4*d[0], y+4*d[1]
				if ex < 0 || ey < 0 || ex >= p.Size || ey >= p.Size {
					continue
				}
				line := []int{}
				for k := 0; k < 5; k++ {
					line = append(line, (y+k*d[1])*p.Size+x+k*d[0])
				}
				b.windows = append(b.windows, line)
			}
		}
	}
	return b
}
func (b *board) points(color byte, count int) []int {
	seen := make([]bool, len(b.cells))
	out := []int{}
	for _, line := range b.windows {
		stones := 0
		empty := [5]int{}
		n := 0
		valid := true
		for _, i := range line {
			c := b.cells[i]
			if c == color {
				stones++
			} else if c == '.' {
				empty[n] = i
				n++
			} else {
				valid = false
				break
			}
		}
		if valid && stones == count {
			for _, i := range empty[:n] {
				if !seen[i] {
					seen[i] = true
					out = append(out, i)
				}
			}
		}
	}
	return out
}
func other(c byte) byte {
	if c == 'b' {
		return 'w'
	}
	return 'b'
}

type solver struct {
	ctx          context.Context
	b            *board
	color        byte
	nodes, limit int
	failed       map[string]bool
	exhausted    bool
}

func (s *solver) solve(depth int) *Node {
	s.nodes++
	if s.nodes > s.limit {
		s.exhausted = true
		return nil
	}
	if depth < 1 || s.ctx.Err() != nil {
		return nil
	}
	own := s.b.points(s.color, 4)
	if len(own) > 0 {
		return &Node{Move: own[0], Defense: -1}
	}
	if depth == 1 {
		return nil
	}
	key := string(s.b.cells) + string(rune(depth))
	if s.failed[key] {
		return nil
	}
	enemy := s.b.points(other(s.color), 4)
	if len(enemy) > 1 {
		return nil
	}
	moves := s.b.points(s.color, 3)
	sort.Ints(moves)
	for _, move := range moves {
		if len(enemy) == 1 && move != enemy[0] {
			continue
		}
		s.b.cells[move] = s.color
		if len(s.b.points(other(s.color), 4)) > 0 {
			s.b.cells[move] = '.'
			continue
		}
		threats := s.b.points(s.color, 4)
		if len(threats) > 1 {
			s.b.cells[move] = '.'
			return &Node{Move: move, Defense: threats[0]}
		}
		if len(threats) == 1 {
			reply := threats[0]
			s.b.cells[reply] = other(s.color)
			next := s.solve(depth - 1)
			s.b.cells[reply] = '.'
			if next != nil {
				s.b.cells[move] = '.'
				return &Node{Move: move, Defense: reply, Next: next}
			}
		}
		s.b.cells[move] = '.'
	}
	s.failed[key] = true
	return nil
}
func Solve(ctx context.Context, p game.Position, depth, limit int) (*Node, error) {
	if p.Validate() != nil || p.Winner() != "" || depth < 1 || depth > 8 || limit < 1 {
		return nil, game.ErrInvalid
	}
	s := solver{ctx: ctx, b: newBoard(p), color: p.Turn[0], limit: limit, failed: map[string]bool{}}
	node := s.solve(depth)
	if ctx.Err() != nil {
		return nil, ctx.Err()
	}
	if s.exhausted {
		return nil, ErrBudget
	}
	return node, nil
}
func RootMoves(ctx context.Context, p game.Position, depth int) ([]int, error) {
	b := newBoard(p)
	color := p.Turn[0]
	out := []int{}
	for _, move := range b.points(color, 3) {
		b.cells[move] = color
		if len(b.points(other(color), 4)) == 0 {
			threats := b.points(color, 4)
			if len(threats) > 1 {
				out = append(out, move)
			} else if len(threats) == 1 {
				reply := threats[0]
				b.cells[reply] = other(color)
				q := game.Position{Size: p.Size, Cells: string(b.cells), Turn: p.Turn}
				next, e := Solve(ctx, q, depth-1, 2000000)
				if e != nil {
					return nil, e
				}
				if next != nil {
					out = append(out, move)
				}
				b.cells[reply] = '.'
			}
		}
		b.cells[move] = '.'
		if len(out) > 1 {
			return out, nil
		}
	}
	return out, nil
}
func Depth(n *Node) int {
	if n.Next != nil {
		return 1 + Depth(n.Next)
	}
	if n.Defense < 0 {
		return 1
	}
	return 2
}
