// puzzleprep independently verifies the committed tactical bundle offline.
package main

import (
	"bytes"
	"compress/gzip"
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/razzie-cloud/gomoku/internal/puzzle"
	"github.com/razzie-cloud/gomoku/internal/puzzleprep"
)

func run() error {
	input := flag.String("input", "", "optional prepared bundle; default verifies every published definition")
	output := flag.String("output", "", "write verified alternative continuations as gzip-compressed JSON")
	flag.Parse()

	var definitions []puzzle.Puzzle
	if *input != "" {
		raw, err := os.ReadFile(*input)
		if err != nil {
			return err
		}
		if err := json.Unmarshal(raw, &definitions); err != nil {
			return err
		}
	} else {
		for _, p := range puzzle.Definitions() {
			if p.Proof != nil {
				definitions = append(definitions, p)
			}
		}
	}
	currentIDs := map[string]bool{}
	for _, p := range puzzle.All {
		currentIDs[p.ID] = true
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()
	seen := map[string]bool{}
	alternatives := map[string]map[string][]*puzzle.Node{}
	for _, p := range definitions {
		if seen[p.ID] {
			return fmt.Errorf("duplicate ID: %s", p.ID)
		}
		seen[p.ID] = true
		if e := puzzle.Verify(p); e != nil {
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
		maximum, err := puzzleprep.MaximumBoards(p, branches)
		if err != nil {
			return err
		}
		if currentIDs[p.ID] && maximum > puzzleprep.MaxCollectionBoards {
			return fmt.Errorf("%s: %d displayed branches exceeds collection limit %d", p.ID, maximum, puzzleprep.MaxCollectionBoards)
		}
		alternatives[p.ID] = branches
	}
	rawAlternatives, err := json.MarshalIndent(alternatives, "", "  ")
	if err != nil {
		return err
	}
	rawAlternatives = append(rawAlternatives, '\n')
	var compressed bytes.Buffer
	writer := gzip.NewWriter(&compressed)
	if _, err := writer.Write(rawAlternatives); err != nil {
		return err
	}
	if err := writer.Close(); err != nil {
		return err
	}
	rawAlternatives = compressed.Bytes()
	if *output != "" {
		file, err := os.CreateTemp(filepath.Dir(*output), ".puzzleprep-*.gz")
		if err != nil {
			return err
		}
		defer os.Remove(file.Name())
		if _, err := file.Write(rawAlternatives); err != nil {
			file.Close()
			return err
		}
		if err := file.Chmod(0644); err != nil {
			file.Close()
			return err
		}
		if err := file.Close(); err != nil {
			return err
		}
		if err := os.Rename(file.Name(), *output); err != nil {
			return err
		}
	} else {
		committed, err := os.ReadFile("internal/puzzle/data/alternatives.json.gz")
		if err != nil {
			return err
		}
		if string(committed) != string(rawAlternatives) {
			return fmt.Errorf("alternative proofs are stale; regenerate with -output internal/puzzle/data/alternatives.json.gz")
		}
	}
	fmt.Printf("Verified %d puzzles and their branching alternatives against every legal defense.\n", len(definitions))
	return nil
}
func main() {
	if e := run(); e != nil {
		fmt.Fprintln(os.Stderr, e)
		os.Exit(1)
	}
}
