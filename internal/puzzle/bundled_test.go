package puzzle

import (
	"testing"

	"github.com/razzie-cloud/gomoku/internal/game"
)

// Exhaustive verification belongs in tests and offline preparation, never in
// service or healthcheck startup. Include retired definitions to preserve links.
func TestEveryBundledProofIsValid(t *testing.T) {
	for _, p := range Definitions() {
		if p.Proof != nil {
			if err := Verify(p); err != nil {
				t.Fatalf("invalid prepared puzzle %s: %v", p.ID, err)
			}
		}
	}
	for id, positions := range alternatives {
		p, ok := Get(id)
		if !ok {
			t.Fatal("unknown alternative puzzle: " + id)
		}
		for cells, nodes := range positions {
			pos := game.Position{Size: p.Initial.Size, Cells: cells, Turn: p.Initial.Turn}
			if pos.Validate() != nil || pos.Winner() != "" {
				t.Fatal("invalid alternative position")
			}
			added := map[byte]int{}
			for i, c := range []byte(cells) {
				initial := p.Initial.Cells[i]
				if initial != '.' && initial != c {
					t.Fatal("alternative changed initial stones")
				}
				if initial == '.' && c != '.' {
					added[c]++
				}
			}
			if added['b'] != added['w'] {
				t.Fatal("invalid alternative turn")
			}
			remaining := p.Turns - added['b']
			if len(nodes) == 0 {
				t.Fatal("missing alternative continuation")
			}
			previous := -1
			for _, n := range nodes {
				if n == nil || n.Move <= previous {
					t.Fatal("unordered or duplicate alternative move")
				}
				previous = n.Move
				if err := VerifyContinuation(pos, n, remaining); err != nil {
					t.Fatal("invalid alternative proof: " + id)
				}
			}
		}
	}
	for _, p := range Definitions() {
		if p.Proof == nil {
			continue
		}
		if len(alternatives[p.ID][p.Initial.Cells]) == 0 {
			t.Fatal("missing alternative puzzle: " + p.ID)
		}
	}
}
