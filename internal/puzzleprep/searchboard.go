package puzzleprep

import "github.com/razzie-cloud/gomoku/internal/game"

// Search keeps window counts incrementally; verification uses game.Position.
type searchBoard struct {
	cells   []byte
	windows [][]int
	member  [][]int
	counts  [][2]int
}

func newSearchBoard(p game.Position) *searchBoard {
	base := newBoard(p)
	b := &searchBoard{cells: base.cells, windows: base.windows, member: make([][]int, len(base.cells)), counts: make([][2]int, len(base.windows))}
	for k, line := range b.windows {
		for _, i := range line {
			b.member[i] = append(b.member[i], k)
			if b.cells[i] == 'b' {
				b.counts[k][0]++
			}
			if b.cells[i] == 'w' {
				b.counts[k][1]++
			}
		}
	}
	return b
}
func colorIndex(c byte) int {
	if c == 'w' {
		return 1
	}
	return 0
}
func (b *searchBoard) put(i int, c byte) {
	if old := b.cells[i]; old != '.' {
		for _, k := range b.member[i] {
			b.counts[k][colorIndex(old)]--
		}
	}
	b.cells[i] = c
	if c != '.' {
		for _, k := range b.member[i] {
			b.counts[k][colorIndex(c)]++
		}
	}
}
func (b *searchBoard) points(color byte, count int) []int {
	c := colorIndex(color)
	seen := [361]bool{}
	out := []int{}
	for k, line := range b.windows {
		if b.counts[k][c] != count || b.counts[k][1-c] != 0 {
			continue
		}
		for _, i := range line {
			if b.cells[i] == '.' && !seen[i] {
				out = append(out, i)
				seen[i] = true
			}
		}
	}
	return out
}
