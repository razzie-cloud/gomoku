// Package game implements freestyle Gomoku on variable-size boards.
package game

import (
	"context"
	"errors"
	"fmt"
	"sort"
	"strconv"
	"strings"
)

var ErrInvalid = errors.New("Invalid position or move.")
var Directions = [][2]int{{1, 0}, {0, 1}, {1, 1}, {1, -1}}

type Position struct {
	Size  int    `json:"size"`
	Cells string `json:"cells"`
	Turn  string `json:"turn"`
}
type Move struct {
	Cell  int    `json:"cell"`
	Color string `json:"color"`
}

func ValidSize(n int) bool { return n == 9 || n == 13 || n == 15 || n == 19 }
func Other(c string) string {
	if c == "b" {
		return "w"
	}
	return "b"
}
func Empty(n int) Position { return Position{n, strings.Repeat(".", n*n), "b"} }
func (p Position) Validate() error {
	if !ValidSize(p.Size) || len(p.Cells) != p.Size*p.Size || (p.Turn != "b" && p.Turn != "w") {
		return ErrInvalid
	}
	for _, c := range p.Cells {
		if c != '.' && c != 'b' && c != 'w' {
			return ErrInvalid
		}
	}
	return nil
}
func (p Position) At(x, y int) byte {
	if x < 0 || y < 0 || x >= p.Size || y >= p.Size {
		return 0
	}
	return p.Cells[y*p.Size+x]
}

// WinningLine returns the first five connected cells in board scan order.
// Use the same five for adjudication and display, including on overlines.
func (p Position) WinningLine() []int {
	for i, c := range []byte(p.Cells) {
		if c == '.' {
			continue
		}
		for _, d := range Directions {
			count := 1
			for k := 1; k < 5; k++ {
				if p.At(i%p.Size+k*d[0], i/p.Size+k*d[1]) != c {
					break
				}
				count++
			}
			if count == 5 {
				step := d[0] + p.Size*d[1]
				return []int{i, i + step, i + 2*step, i + 3*step, i + 4*step}
			}
		}
	}
	return nil
}

func (p Position) Winner() string {
	if line := p.WinningLine(); line != nil {
		return string(p.Cells[line[0]])
	}
	if !strings.Contains(p.Cells, ".") {
		return "draw"
	}
	return ""
}
func (p Position) Play(cell int) (Position, error) {
	if p.Validate() != nil || cell < 0 || cell >= len(p.Cells) || p.Cells[cell] != '.' || p.Winner() != "" {
		return p, ErrInvalid
	}
	b := []byte(p.Cells)
	b[cell] = p.Turn[0]
	p.Cells = string(b)
	p.Turn = Other(p.Turn)
	return p, nil
}
func Replay(initial Position, moves []Move) (Position, error) {
	if initial.Validate() != nil || len(moves) > initial.Size*initial.Size {
		return Position{}, ErrInvalid
	}
	p := initial
	for _, m := range moves {
		if m.Color != p.Turn {
			return p, ErrInvalid
		}
		var e error
		p, e = p.Play(m.Cell)
		if e != nil {
			return p, e
		}
	}
	return p, nil
}
func Coordinate(n, i int) string { return fmt.Sprintf("%c%d", 'A'+i%n, n-i/n) }
func ParseCell(n int, s string) (int, error) {
	i, e := strconv.Atoi(s)
	if e != nil || i < 0 || i >= n*n {
		return 0, ErrInvalid
	}
	return i, nil
}

// Candidate scores include every empty intersection. Five-cell windows also
// detect broken threats. Tactical wins and compulsory blocks precede difficulty.
type candidate struct{ cell, score int }

func (p Position) score(cell int, color string) int {
	weights := []int{0, 2, 18, 240, 6000, 10000000}
	score := 0
	for _, d := range Directions {
		for offset := 0; offset < 5; offset++ {
			count, blocked := 1, false
			for k := 0; k < 5; k++ {
				if k == offset {
					continue
				}
				c := p.At(cell%p.Size+(k-offset)*d[0], cell/p.Size+(k-offset)*d[1])
				if c == 0 || c != '.' && c != color[0] {
					blocked = true
					break
				}
				if c == color[0] {
					count++
				}
			}
			if !blocked {
				score += weights[count]
			}
		}
	}
	return score
}
func (p Position) candidates() []candidate {
	list := make([]candidate, 0, len(p.Cells))
	for i, c := range p.Cells {
		if c != '.' {
			continue
		}
		attack := p.score(i, p.Turn)
		defense := p.score(i, Other(p.Turn))
		score := attack*2 + defense
		if attack >= 10000000 {
			score = 1000000000 + attack
		} else if defense >= 10000000 {
			score = 500000000 + defense
		}
		// Prefer central intersections when pattern scores are equal.
		x, y := i%p.Size-p.Size/2, i/p.Size-p.Size/2
		score = score*1000 - x*x - y*y
		list = append(list, candidate{i, score})
	}
	sort.SliceStable(list, func(i, j int) bool { return list[i].score > list[j].score })
	return list
}

// TacticalReply selects a deterministic defense for puzzle playback. Match
// opponents use Rapfi; this helper does not define game difficulty.
func TacticalReply(ctx context.Context, p Position) (int, error) {
	if p.Validate() != nil || p.Winner() != "" {
		return 0, ErrInvalid
	}
	if err := ctx.Err(); err != nil {
		return 0, err
	}
	list := p.candidates()
	if len(list) == 0 {
		return 0, ErrInvalid
	}
	return list[0].cell, nil
}

// WinningCells lists legal intersections that would immediately win for color.
// It checks both halves of each line and includes freestyle overlines.
func WinningCells(p Position, color string) []int {
	if p.Validate() != nil || (color != "b" && color != "w") {
		return nil
	}
	out := []int{}
	for i, c := range p.Cells {
		if c != '.' {
			continue
		}
		for _, d := range Directions {
			count := 1
			for _, sign := range []int{-1, 1} {
				for k := 1; k < 5; k++ {
					if p.At(i%p.Size+k*d[0]*sign, i/p.Size+k*d[1]*sign) != color[0] {
						break
					}
					count++
				}
			}
			if count >= 5 {
				out = append(out, i)
				break
			}
		}
	}
	return out
}
