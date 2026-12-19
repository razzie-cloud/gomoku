package app

import (
	"math/rand/v2"
	"slices"
	"strings"

	"github.com/razzie-cloud/gomoku/internal/game"
	"github.com/razzie-cloud/gomoku/internal/puzzle"
	"github.com/razzie-cloud/gomoku/internal/web"
)

type PuzzleBranch struct {
	web.Language
	puzzle.Board
	Base, Defense string
	Moves         []puzzle.Decision
	Editor        bool
}

func (b PuzzleBranch) CanPlay() bool { return !b.Done }
func (b PuzzleBranch) LastCell() int {
	if len(b.Path) == 0 {
		return -1
	}
	return b.Path[len(b.Path)-1]
}
func (b PuzzleBranch) Color(c string) string { return (Page{Language: b.Language}).Color(c) }
func (b PuzzleBranch) PlayerText(source, color string) PlayerText {
	return (Page{Language: b.Language}).PlayerText(source, color)
}
func (b PuzzleBranch) Label() string {
	moves := []string{}
	for _, cell := range b.Path {
		moves = append(moves, game.Coordinate(b.Position.Size, cell))
	}
	return strings.Join(moves, " · ")
}
func (p Page) CompletedLines() int {
	n := 0
	for _, b := range p.PuzzleState.Boards {
		if b.Done {
			n++
		}
	}
	return n
}

// Use the defense that distinguishes this line from its closest sibling.
// Later forced replies must not rename an existing choice.
func defense(b puzzle.Board, boards []puzzle.Board) string {
	depth := -1
	for _, other := range boards {
		for i := 1; i < len(b.Path) && i < len(other.Path); i += 2 {
			if b.Path[i] != other.Path[i] {
				depth = max(depth, i)
				break
			}
		}
	}
	if depth < 0 {
		return ""
	}
	return game.Coordinate(b.Position.Size, b.Path[depth])
}

func (p Page) RandomPuzzleURL() string {
	current := slices.IndexFunc(puzzle.All, func(item puzzle.Puzzle) bool { return item.ID == p.Puzzle.ID })
	n := len(puzzle.All)
	if current >= 0 {
		n--
	}
	i := rand.IntN(n)
	if current >= 0 && i >= current {
		i++
	}
	return "/puzzles/" + puzzle.All[i].ID
}
