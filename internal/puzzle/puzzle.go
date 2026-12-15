// Package puzzle replays immutable, server-owned tactical proofs. Solutions and
// defensive continuations never come from the browser.
package puzzle

import (
	"context"
	_ "embed"
	"encoding/json"
	"fmt"
	"github.com/razzie-cloud/gomoku/internal/game"
)

type Node struct {
	Move, Defense int
	Next          *Node `json:",omitempty"`
}
type Puzzle struct {
	ID            string
	Number, Turns int
	Initial       game.Position
	Proof         *Node `json:",omitempty"`
}

//go:embed data/forcing-v1.json
var prepared []byte
var Legacy = buildLegacy()
var All = load()

//go:embed data/alternatives.json
var alternativesJSON []byte

// Alternatives are derived proofs, separate from immutable published definitions.
var alternatives = loadAlternatives()

func loadAlternatives() map[string]map[string][]*Node {
	var out map[string]map[string][]*Node
	if err := json.Unmarshal(alternativesJSON, &out); err != nil {
		panic(err)
	}
	for id, positions := range out {
		p, ok := Get(id)
		if !ok {
			panic("unknown alternative puzzle: " + id)
		}
		for cells, nodes := range positions {
			pos := game.Position{Size: p.Initial.Size, Cells: cells, Turn: p.Initial.Turn}
			if pos.Validate() != nil || pos.Winner() != "" {
				panic("invalid alternative position")
			}
			for _, n := range nodes {
				if err := VerifyContinuation(pos, n, p.Turns); err != nil {
					panic("invalid alternative proof: " + id)
				}
			}
		}
	}
	return out
}

// VerifyContinuation independently checks a derived proof against every defense.
func VerifyContinuation(pos game.Position, n *Node, budget int) error {
	turns, err := verifyNode(pos, n, budget)
	if err == nil && turns > budget {
		return game.ErrInvalid
	}
	return err
}

func load() []Puzzle {
	var out []Puzzle
	if e := json.Unmarshal(prepared, &out); e != nil {
		panic(e)
	}
	for _, p := range out {
		if e := Verify(p); e != nil {
			panic(fmt.Sprintf("invalid prepared puzzle %s: %v", p.ID, e))
		}
	}
	return out
}
func Definitions() []Puzzle { return append(append([]Puzzle{}, Legacy...), All...) }
func Get(id string) (Puzzle, bool) {
	for _, p := range All {
		if p.ID == id {
			return p, true
		}
	}
	for _, p := range Legacy {
		if p.ID == id {
			return p, true
		}
	}
	return Puzzle{}, false
}
func contains(cells []int, cell int) bool {
	for _, i := range cells {
		if cell == i {
			return true
		}
	}
	return false
}

// Verify independently replays every legal defensive placement at each node.
// Only the mandatory block needs a deeper continuation. Every other defense
// must lose to an actual legal winning placement on the following turn.
func Verify(p Puzzle) error {
	if p.Initial.Validate() != nil || p.Initial.Winner() != "" || p.Proof == nil || p.Turns < 4 || p.Turns > 8 {
		return game.ErrInvalid
	}
	turns, e := verifyNode(p.Initial, p.Proof, 8)
	if e != nil || turns != p.Turns {
		return game.ErrInvalid
	}
	return nil
}
func verifyNode(pos game.Position, n *Node, budget int) (int, error) {
	if n == nil || budget < 1 {
		return 0, game.ErrInvalid
	}
	color := pos.Turn
	q, e := pos.Play(n.Move)
	if e != nil {
		return 0, e
	}
	if q.Winner() == color {
		if n.Next != nil || n.Defense != -1 {
			return 0, game.ErrInvalid
		}
		return 1, nil
	}
	threats := game.WinningCells(q, color)
	if len(threats) == 0 || !contains(threats, n.Defense) {
		return 0, game.ErrInvalid
	}
	if len(threats) == 1 && n.Next == nil || len(threats) > 1 && n.Next != nil {
		return 0, game.ErrInvalid
	}
	continuation := 1
	for reply, c := range q.Cells {
		if c != '.' {
			continue
		}
		r, e := q.Play(reply)
		if e != nil || r.Winner() != "" {
			return 0, game.ErrInvalid
		}
		if reply == n.Defense && n.Next != nil {
			continuation, e = verifyNode(r, n.Next, budget-1)
			if e != nil {
				return 0, e
			}
		} else {
			wins := game.WinningCells(r, color)
			if len(wins) == 0 {
				return 0, game.ErrInvalid
			}
			won, e := r.Play(wins[0])
			if e != nil || won.Winner() != color {
				return 0, game.ErrInvalid
			}
		}
	}
	return 1 + continuation, nil
}
func Play(ctx context.Context, p Puzzle, history []int) (game.Position, bool, error) {
	if p.Proof == nil {
		return playLegacy(ctx, p, history)
	}
	pos := p.Initial
	n := p.Proof
	if len(history) > p.Turns {
		return pos, false, game.ErrInvalid
	}
	for i, cell := range history {
		if e := ctx.Err(); e != nil {
			return pos, false, e
		}
		selected := n
		if selected == nil || selected.Move != cell {
			selected = nil
			for _, candidate := range alternatives[p.ID][pos.Cells] {
				if candidate.Move == cell {
					selected = candidate
					break
				}
			}
		}
		q, e := pos.Play(cell)
		if e != nil {
			return pos, false, e
		}
		if q.Winner() == p.Initial.Turn {
			if i != len(history)-1 {
				return pos, false, game.ErrInvalid
			}
			return q, true, nil
		}
		n = selected
		if n == nil || i+1 >= p.Turns {
			return pos, false, game.ErrInvalid
		}
		pos, e = q.Play(n.Defense)
		if e != nil {
			return pos, false, e
		}
		n = n.Next
	}
	return pos, false, nil
}
