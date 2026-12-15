package puzzleprep

import (
	"encoding/json"
	"os"
	"testing"

	"github.com/razzie-cloud/gomoku/internal/game"
	"github.com/razzie-cloud/gomoku/internal/puzzle"
)

func TestAllAlternativeContinuations(t *testing.T) {
	raw, err := os.ReadFile("../puzzle/data/alternatives.json")
	if err != nil {
		t.Fatal(err)
	}
	var committed map[string]map[string][]*Node
	if err := json.Unmarshal(raw, &committed); err != nil {
		t.Fatal(err)
	}
	foundE7 := false
	for _, p := range puzzle.All {
		branches, err := Alternatives(t.Context(), p)
		if err != nil {
			t.Fatal(p.ID, err)
		}
		want, _ := json.Marshal(branches)
		got, _ := json.Marshal(committed[p.ID])
		if string(want) != string(got) {
			t.Fatal(p.ID, "stale alternatives")
		}
		var walk func([]int)
		walk = func(history []int) {
			pos, done, err := puzzle.Play(t.Context(), p, history)
			if err != nil {
				t.Fatal(p.ID, history, err)
			}
			if done {
				return
			}
			nodes := branches[pos.Cells]
			if len(nodes) == 0 {
				t.Fatal(p.ID, history, "no continuation")
			}
			allowed := map[int]bool{}
			for _, n := range nodes {
				allowed[n.Move] = true
				if p.Number == 6 && len(history) == 2 && game.Coordinate(pos.Size, n.Move) == "E7" {
					foundE7 = true
				}
				walk(append(append([]int{}, history...), n.Move))
			}
			for cell, c := range pos.Cells {
				if c != '.' || allowed[cell] {
					continue
				}
				if _, _, err := puzzle.Play(t.Context(), p, append(append([]int{}, history...), cell)); err == nil {
					t.Fatal(p.ID, history, cell, "unproved move accepted")
				}
			}
		}
		walk(nil)
	}
	if !foundE7 {
		t.Fatal("puzzle 6 third move E7 missing")
	}
}
