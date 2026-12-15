package puzzleprep

import (
	"testing"

	"github.com/razzie-cloud/gomoku/internal/game"
	"github.com/razzie-cloud/gomoku/internal/puzzle"
)

// This oracle does not call the compiler, its window counts or proof verifier.
// A win in two requires a winning placement now or a fork that allows no
// opponent counter-win. The latter is checked with production board rules.
func independentWinInTwo(pos game.Position) bool {
	if len(game.WinningCells(pos, pos.Turn)) > 0 {
		return true
	}
	for cell, c := range pos.Cells {
		if c != '.' {
			continue
		}
		after, err := pos.Play(cell)
		if err != nil {
			continue
		}
		if len(game.WinningCells(after, pos.Turn)) >= 2 && len(game.WinningCells(after, after.Turn)) == 0 {
			return true
		}
	}
	return false
}
func TestQuietRegressionsWinAgainstEveryLegalReplyIndependently(t *testing.T) {
	for _, tc := range []struct{ number, x, y int }{{3, 5, 9}, {14, 3, 11}, {18, 5, 11}, {22, 10, 9}, {25, 3, 13}} {
		p := puzzle.Original[tc.number-1]
		cell := (15-tc.y)*15 + tc.x
		after, err := p.Initial.Play(cell)
		if err != nil {
			t.Fatal(err)
		}
		if len(game.WinningCells(after, p.Initial.Turn)) != 0 {
			t.Fatal("fixture must start with a quiet move")
		}
		for reply, c := range after.Cells {
			if c != '.' {
				continue
			}
			pos, err := after.Play(reply)
			if err != nil || pos.Winner() != "" || !independentWinInTwo(pos) {
				t.Fatal(p.ID, "quiet move not proven", reply, err)
			}
		}
		state, err := puzzle.Advance(t.Context(), p, puzzle.InitialState(p), puzzle.Decision{Branch: "b0", Cell: cell})
		if err != nil || len(state.Boards) < 2 {
			t.Fatal(p.ID, "proven quiet win rejected", err)
		}
	}
}

// Brute force checks EVERY empty attacking intersection, EVERY defense, and
// EVERY finishing move on a small tactical board, including counter-wins.
func bruteTwo(pos game.Position) []int {
	out := []int{}
	for cell, c := range pos.Cells {
		if c != '.' {
			continue
		}
		q, err := pos.Play(cell)
		if err != nil {
			continue
		}
		if q.Winner() == pos.Turn {
			out = append(out, cell)
			continue
		}
		won := true
		for reply, d := range q.Cells {
			if d != '.' {
				continue
			}
			r, err := q.Play(reply)
			if err != nil || r.Winner() != "" {
				won = false
				break
			}
			finish := false
			for last, e := range r.Cells {
				if e != '.' {
					continue
				}
				end, err := r.Play(last)
				if err == nil && end.Winner() == pos.Turn {
					finish = true
					break
				}
			}
			if !finish {
				won = false
				break
			}
		}
		if won {
			out = append(out, cell)
		}
	}
	return out
}
func TestSearchMatchesIndependentTwoTurnEnumeration(t *testing.T) {
	for _, color := range []string{"b", "w"} {
		for _, counter := range []bool{false, true} {
			p := game.Empty(9)
			cells := []byte(p.Cells)
			p.Turn = color
			for _, cell := range []int{39, 40, 41} {
				cells[cell] = color[0]
			}
			if counter {
				for _, cell := range []int{0, 1, 2, 3} {
					cells[cell] = game.Other(color)[0]
				}
			}
			p.Cells = string(cells)
			expected := bruteTwo(p)
			want := map[int]bool{}
			for _, m := range expected {
				want[m] = true
			}
			s := &branchSearch{ctx: t.Context(), b: newSearchBoard(p), color: color[0], limit: 100000, memo: map[string]*Node{}}
			wins := game.WinningCells(p, color)
			for move, c := range p.Cells {
				if c != '.' {
					continue
				}
				immediate := false
				for _, win := range wins {
					if win == move {
						immediate = true
					}
				}
				got := immediate
				if !got {
					n, err := s.move(move, 2, 0)
					if err != nil {
						t.Fatal(err)
					}
					got = n != nil
				}
				if got != want[move] {
					t.Fatalf("color=%s counter=%v move=%s got=%v want=%v", color, counter, game.Coordinate(9, move), got, want[move])
				}
			}
		}
	}
}

func TestLastEmptyIntersectionDrawDoesNotProduceAProof(t *testing.T) {
	pos := game.Empty(9)
	cells := []byte(pos.Cells)
	for i := range cells {
		if (i%9+2*(i/9))%4 < 2 {
			cells[i] = 'b'
		} else {
			cells[i] = 'w'
		}
	}
	cells[80] = '.'
	pos.Cells = string(cells)
	if pos.Winner() != "" {
		t.Fatal("fixture must be unfinished")
	}
	after, err := pos.Play(80)
	if err != nil || after.Winner() != "draw" {
		t.Fatal("fixture must end in a draw", err)
	}
	out, err := BranchingAlternatives(t.Context(), puzzle.Puzzle{ID: "draw-fixture", Initial: pos, Turns: 4}, 100)
	if err != nil || len(out[pos.Cells]) != 0 {
		t.Fatal("draw prepared as a winning proof", err)
	}
}
