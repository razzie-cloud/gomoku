package app

import (
	"testing"

	"github.com/razzie-cloud/gomoku/internal/puzzle"
)

func TestNextPuzzle(t *testing.T) {
	for _, collection := range [][]puzzle.Puzzle{puzzle.All, puzzle.Legacy} {
		completed := map[string]bool{collection[1].ID: true}
		if got := nextPuzzle(collection[0].ID, completed); got != "/puzzles/"+collection[2].ID {
			t.Fatalf("skip completed: %q", got)
		}
		if got := nextPuzzle(collection[len(collection)-1].ID, completed); got != "/puzzles/"+collection[0].ID {
			t.Fatalf("wrap: %q", got)
		}
		for _, p := range collection {
			completed[p.ID] = true
		}
		delete(completed, collection[0].ID)
		if got := nextPuzzle(collection[0].ID, completed); got != "" {
			t.Fatalf("current puzzle offered: %q", got)
		}
		completed[collection[0].ID] = true
		if got := nextPuzzle(collection[0].ID, completed); got != "" {
			t.Fatalf("completed collection: %q", got)
		}
	}
}
