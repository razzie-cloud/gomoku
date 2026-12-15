// puzzleprep independently verifies the committed tactical bundle offline.
package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"github.com/razzie-cloud/gomoku/internal/puzzle"
	"github.com/razzie-cloud/gomoku/internal/puzzleprep"
	"os"
	"time"
)

func run() error {
	input := flag.String("input", "internal/puzzle/data/forcing-v1.json", "prepared bundle")
	output := flag.String("output", "", "write all verified alternative continuations to this JSON file")
	flag.Parse()
	raw, e := os.ReadFile(*input)
	if e != nil {
		return e
	}
	var definitions []puzzle.Puzzle
	if e = json.Unmarshal(raw, &definitions); e != nil {
		return e
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	seen := map[string]bool{}
	alternatives := map[string]map[string][]*puzzle.Node{}
	for _, p := range definitions {
		if seen[p.ID] {
			return fmt.Errorf("duplicate ID: %s", p.ID)
		}
		seen[p.ID] = true
		if e = puzzle.Verify(p); e != nil {
			return fmt.Errorf("invalid proof %s: %w", p.ID, e)
		}
		shorter, e := puzzleprep.Solve(ctx, p.Initial, p.Turns-1, 2000000)
		if e != nil {
			return e
		}
		if shorter != nil {
			return fmt.Errorf("shorter forcing solution: %s", p.ID)
		}
		roots, e := puzzleprep.RootMoves(ctx, p.Initial, p.Turns)
		if e != nil {
			return e
		}
		if len(roots) != 1 || roots[0] != p.Proof.Move {
			return fmt.Errorf("ambiguous forcing start: %s", p.ID)
		}
		branches, err := puzzleprep.Alternatives(ctx, p)
		if err != nil {
			return err
		}
		alternatives[p.ID] = branches
	}
	rawAlternatives, err := json.MarshalIndent(alternatives, "", "  ")
	if err != nil {
		return err
	}
	rawAlternatives = append(rawAlternatives, '\n')
	if *output != "" {
		if err := os.WriteFile(*output, rawAlternatives, 0644); err != nil {
			return err
		}
	} else {
		committed, err := os.ReadFile("internal/puzzle/data/alternatives.json")
		if err != nil {
			return err
		}
		if string(committed) != string(rawAlternatives) {
			return fmt.Errorf("alternative proofs are stale; regenerate with -output internal/puzzle/data/alternatives.json")
		}
	}
	fmt.Printf("Verified %d unique forcing puzzles against every legal defense.\n", len(definitions))
	return nil
}
func main() {
	if e := run(); e != nil {
		fmt.Fprintln(os.Stderr, e)
		os.Exit(1)
	}
}
