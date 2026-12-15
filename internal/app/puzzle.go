package app

import (
	"strings"

	"github.com/razzie-cloud/gomoku/internal/game"
	"github.com/razzie-cloud/gomoku/internal/puzzle"
	"github.com/razzie-cloud/gomoku/internal/web"
)

type PuzzleBranch struct {
	web.Language
	puzzle.Board
	Base   string
	Moves  []puzzle.Decision
	Editor bool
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
	if len(b.Path) == 0 {
		return b.T("Starting position")
	}
	moves := []string{}
	for _, cell := range b.Path {
		moves = append(moves, game.Coordinate(b.Position.Size, cell))
	}
	return strings.Join(moves, " · ")
}
func (p Page) ActiveBoards() int {
	n := 0
	for _, b := range p.PuzzleState.Boards {
		if !b.Done {
			n++
		}
	}
	return n
}
func (p Page) CompletedLines() int { return len(p.PuzzleState.Boards) - p.ActiveBoards() }
