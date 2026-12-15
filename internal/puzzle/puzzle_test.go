package puzzle

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/razzie-cloud/gomoku/internal/game"
)

func TestEveryPublishedPuzzleHasVerifiedSolution(t *testing.T) {
	seen, positions := map[string]bool{}, map[string]bool{}
	for _, p := range All {
		if seen[p.ID] || positions[canonicalPosition(p.Initial)] {
			t.Fatal("duplicate puzzle", p.ID)
		}
		seen[p.ID] = true
		positions[canonicalPosition(p.Initial)] = true
		if e := Verify(p); e != nil {
			t.Fatal(p.ID, e)
		}
		if p.Turns < 4 || p.Initial.Size != 15 {
			t.Fatal("advanced puzzle too short", p.ID)
		}
		if len(game.WinningCells(p.Initial, "b")) > 0 || len(game.WinningCells(p.Initial, "w")) > 0 {
			t.Fatal("initial position has a one-move tactic", p.ID)
		}
		history := []int{}
		for {
			pos, done, e := playLine(t.Context(), p, history)
			if e != nil {
				t.Fatal(p.ID, e)
			}
			if done {
				if len(history) != p.Turns {
					t.Fatal("wrong advertised length")
				}
				break
			}
			n := p.Proof
			for i := 0; i < len(history) && n != nil; i++ {
				n = n.Next
			}
			cell := -1
			if n != nil {
				cell = n.Move
			} else {
				wins := game.WinningCells(pos, p.Initial.Turn)
				if len(wins) > 0 {
					cell = wins[0]
				}
			}
			if cell < 0 {
				t.Fatal("no continuation")
			}
			history = append(history, cell)
		}
	}
}
func TestPuzzleRejectsForgedHistoryAndProofs(t *testing.T) {
	p := All[0]
	for _, h := range [][]int{{-1}, {1000}, {0, 1, 2, 3, 4, 5, 6, 7, 8}} {
		if _, _, e := playLine(t.Context(), p, h); e == nil {
			t.Fatal("accepted history", h)
		}
	}
	for _, mutate := range []func(*Puzzle){func(p *Puzzle) { p.Proof.Defense = p.Proof.Move }, func(p *Puzzle) { p.Proof.Next = nil }, func(p *Puzzle) { p.Turns++ }} {
		raw, _ := json.Marshal(p)
		var bad Puzzle
		_ = json.Unmarshal(raw, &bad)
		mutate(&bad)
		if Verify(bad) == nil {
			t.Fatal("forged proof accepted")
		}
	}
}
func TestLegacyBookmarksAndDefinitionsSurvive(t *testing.T) {
	if len(Legacy) != 32 {
		t.Fatal("legacy count")
	}
	p, ok := Get("tactics-v1-01")
	if !ok || p.Proof != nil {
		t.Fatal("legacy lookup")
	}
	raw, _ := json.Marshal(p)
	var fields map[string]any
	_ = json.Unmarshal(raw, &fields)
	if len(fields) != 4 {
		t.Fatal("legacy persisted definition changed", string(raw))
	}
	found := false
	for i, c := range p.Initial.Cells {
		if c == '.' {
			_, done, e := playLine(t.Context(), p, []int{i})
			if e == nil && done {
				found = true
				break
			}
		}
	}
	if !found {
		t.Fatal("legacy replay")
	}
}

// Treat rotations, reflections and color swaps as the same puzzle layout.
func canonicalPosition(p game.Position) string {
	best := ""
	for transform := 0; transform < 8; transform++ {
		for swap := 0; swap < 2; swap++ {
			cells := make([]byte, len(p.Cells))
			for i, c := range []byte(p.Cells) {
				x, y := i%p.Size, i/p.Size
				if transform >= 4 {
					x = p.Size - 1 - x
				}
				for rotation := 0; rotation < transform%4; rotation++ {
					x, y = p.Size-1-y, x
				}
				if swap == 1 {
					if c == 'b' {
						c = 'w'
					} else if c == 'w' {
						c = 'b'
					}
				}
				cells[y*p.Size+x] = c
			}
			if candidate := string(cells); best == "" || candidate < best {
				best = candidate
			}
		}
	}
	return best
}

// Canonical and legacy fixtures follow one board. Multi-board behavior is tested
// through Replay/Advance directly in play_test.go.
func playLine(ctx context.Context, p Puzzle, history []int) (game.Position, bool, error) {
	moves := []Decision{}
	for _, cell := range history {
		moves = append(moves, Decision{Branch: "b0", Cell: cell})
	}
	state, err := Replay(ctx, p, moves)
	if err != nil {
		return game.Position{}, false, err
	}
	return state.Boards[0].Position, state.Done(), nil
}
