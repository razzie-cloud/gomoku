// Package puzzle replays immutable, server-owned tactical proofs. Solutions and
// defensive continuations never come from the browser.
package puzzle

import (
	"bytes"
	"compress/gzip"
	_ "embed"
	"encoding/json"
	"fmt"
	"io"

	"github.com/razzie-cloud/gomoku/internal/game"
)

type Node struct {
	Move, Defense int
	Next          *Node   `json:",omitempty"`
	Replies       []Reply `json:",omitempty"`
}

// Reply covers one legal defense to a quiet attack. Forcing moves keep the
// compact Defense/Next representation in the immutable published definitions.
type Reply struct {
	Move int
	Next *Node
}
type Puzzle struct {
	ID            string
	Number, Turns int
	Initial       game.Position
	Proof         *Node `json:",omitempty"`
}

//go:embed data/forcing-v1.json
var prepared []byte

//go:embed data/replacements.json
var replacementData []byte

var Legacy = buildLegacy()
var Original = load(prepared)
var Replacements = load(replacementData)
var All = current()

// current overlays replacements by their displayed number. Original definitions
// remain independently addressable and are never edited or reseeded under new IDs.
func current() []Puzzle {
	out := append([]Puzzle{}, Original...)
	usedIDs := map[string]bool{}
	for _, p := range Original {
		usedIDs[p.ID] = true
	}
	usedNumbers := map[int]bool{}
	for _, p := range Replacements {
		if usedIDs[p.ID] || usedNumbers[p.Number] {
			panic("duplicate replacement puzzle")
		}
		found := false
		for i, old := range out {
			if old.Number == p.Number {
				out[i] = p
				found = true
				break
			}
		}
		if !found {
			panic("replacement has no original puzzle")
		}
		usedIDs[p.ID] = true
		usedNumbers[p.Number] = true
	}
	return out
}

//go:embed data/alternatives.json.gz
var alternativesJSON []byte

// Alternatives are derived proofs, separate from immutable published definitions.
var alternatives = loadAlternatives()

func loadAlternatives() map[string]map[string][]*Node {
	var out map[string]map[string][]*Node
	reader, err := gzip.NewReader(bytes.NewReader(alternativesJSON))
	if err != nil {
		panic(err)
	}
	raw, err := io.ReadAll(io.LimitReader(reader, 64<<20))
	if err != nil {
		panic(err)
	}
	if err := reader.Close(); err != nil {
		panic(err)
	}
	if err := json.Unmarshal(raw, &out); err != nil {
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
			added := map[byte]int{}
			for i, c := range []byte(cells) {
				initial := p.Initial.Cells[i]
				if initial != '.' && initial != c {
					panic("alternative changed initial stones")
				}
				if initial == '.' && c != '.' {
					added[c]++
				}
			}
			if added['b'] != added['w'] {
				panic("invalid alternative turn")
			}
			remaining := p.Turns - added['b']
			if len(nodes) == 0 {
				panic("missing alternative continuation")
			}
			previous := -1
			for _, n := range nodes {
				if n == nil || n.Move <= previous {
					panic("unordered or duplicate alternative move")
				}
				previous = n.Move
				if err := VerifyContinuation(pos, n, remaining); err != nil {
					panic("invalid alternative proof: " + id)
				}
			}
		}
	}
	for _, p := range Definitions() {
		if p.Proof == nil {
			continue
		}
		if len(out[p.ID][p.Initial.Cells]) == 0 {
			panic("missing alternative puzzle: " + p.ID)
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

func load(raw []byte) []Puzzle {
	var out []Puzzle
	if e := json.Unmarshal(raw, &out); e != nil {
		panic(e)
	}
	for _, p := range out {
		if e := Verify(p); e != nil {
			panic(fmt.Sprintf("invalid prepared puzzle %s: %v", p.ID, e))
		}
	}
	return out
}
func Definitions() []Puzzle {
	out := append([]Puzzle{}, Legacy...)
	out = append(out, Original...)
	return append(out, Replacements...)
}
func Get(id string) (Puzzle, bool) {
	for _, p := range All {
		if p.ID == id {
			return p, true
		}
	}
	for _, p := range Original {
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
		if n.Next != nil || n.Defense != -1 || len(n.Replies) != 0 {
			return 0, game.ErrInvalid
		}
		return 1, nil
	}
	if len(n.Replies) > 0 {
		if n.Defense != -2 || n.Next != nil || budget < 2 {
			return 0, game.ErrInvalid
		}
		longest, index := 0, 0
		for reply, c := range q.Cells {
			if c != '.' {
				continue
			}
			if index >= len(n.Replies) || n.Replies[index].Move != reply {
				return 0, game.ErrInvalid
			}
			r, err := q.Play(reply)
			if err != nil || r.Winner() != "" {
				return 0, game.ErrInvalid
			}
			turns, err := verifyNode(r, n.Replies[index].Next, budget-1)
			if err != nil {
				return 0, err
			}
			if turns > longest {
				longest = turns
			}
			index++
		}
		if index != len(n.Replies) || longest+1 > budget {
			return 0, game.ErrInvalid
		}
		return longest + 1, nil
	}
	threats := game.WinningCells(q, color)
	if len(threats) == 0 || !contains(threats, n.Defense) {
		return 0, game.ErrInvalid
	}
	if len(threats) == 1 && n.Next == nil || len(threats) > 1 && n.Next != nil {
		return 0, game.ErrInvalid
	}

	// A defensive placement cannot alter the four occupied stones of an
	// immediate winning line. It can only occupy its one empty winning cell.
	// Enumerate all replies, rejecting counter-wins, and follow the unique block.
	counterWins := game.WinningCells(q, q.Turn)
	continuation := 1
	for reply, c := range q.Cells {
		if c != '.' {
			continue
		}
		if contains(counterWins, reply) {
			return 0, game.ErrInvalid
		}
		if reply == n.Defense && n.Next != nil {
			r, err := q.Play(reply)
			if err != nil {
				return 0, err
			}
			continuation, err = verifyNode(r, n.Next, budget-1)
			if err != nil {
				return 0, err
			}
		} else {
			covered := false
			for _, win := range threats {
				if win != reply {
					covered = true
					break
				}
			}
			if !covered {
				return 0, game.ErrInvalid
			}
		}
	}
	return 1 + continuation, nil
}
