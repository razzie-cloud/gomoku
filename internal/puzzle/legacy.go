// Legacy definitions remain available by ID so saved progress and bookmarks survive.
package puzzle

import (
	"fmt"
	"github.com/razzie-cloud/gomoku/internal/game"
)

func buildLegacy() []Puzzle {
	out := []Puzzle{}
	for turns := 1; turns <= 2; turns++ {
		for direction := 0; direction < 4; direction++ {
			for offset := 0; offset < 4; offset++ {
				p := game.Empty(9)
				b := []byte(p.Cells)
				dx, dy := game.Directions[direction][0], game.Directions[direction][1]
				x, y := 2, 1+offset
				if dy < 0 {
					y = 7 - offset
				}
				if dx == 0 {
					x = 2 + offset
				}
				indices := []int{0, 1, 3, 4}
				if turns == 2 {
					indices = []int{1, 2, 3}
				}
				for _, k := range indices {
					b[(y+k*dy)*9+x+k*dx] = 'b'
				}
				// Distractors stay clear of each tactical line and cannot form a win.
				for _, i := range []int{0, 8, 72} {
					if b[i] == '.' {
						b[i] = 'w'
					}
				}
				p.Cells = string(b)
				n := len(out) + 1
				out = append(out, Puzzle{ID: fmt.Sprintf("tactics-v1-%02d", n), Number: n, Turns: turns, Initial: p})
			}
		}
	}
	return out
}
func wins(p game.Position) []int {
	out := []int{}
	for i, c := range p.Cells {
		if c != '.' {
			continue
		}
		q, e := p.Play(i)
		if e == nil && q.Winner() == p.Turn {
			out = append(out, i)
		}
	}
	return out
}
func forced(p game.Position, color string) bool {
	for i, c := range p.Cells {
		if c != '.' {
			continue
		}
		q, e := p.Play(i)
		if e != nil {
			continue
		}
		if q.Winner() != "" || q.Turn != color || len(wins(q)) == 0 {
			return false
		}
	}
	return true
}
