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

func TestReplacementNavigationUsesCurrentIDsAndRetainsOldLinks(t *testing.T) {
	for _, replacement := range puzzle.Replacements {
		original := puzzle.Original[replacement.Number-1]
		previous := puzzle.All[(replacement.Number+len(puzzle.All)-2)%len(puzzle.All)]
		if got := nextPuzzle(previous.ID, nil); got != "/puzzles/"+replacement.ID {
			t.Fatal("current navigation offered retired puzzle", got)
		}
		if got := nextPuzzle(original.ID, nil); got != "/puzzles/"+replacement.ID {
			t.Fatal("retired bookmark did not offer new replacement", got)
		}
		expected := puzzle.All[replacement.Number%len(puzzle.All)]
		if got := nextPuzzle(original.ID, map[string]bool{replacement.ID: true}); got != "/puzzles/"+expected.ID {
			t.Fatal("retired bookmark did not follow current collection navigation", got)
		}
	}
}
