package app

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"github.com/razzie-cloud/gomoku/internal/puzzle"
	"github.com/razzie-cloud/gomoku/internal/store"
	"github.com/razzie-cloud/gomoku/tests/testdb"
)

func TestBrowserPuzzleBranches(t *testing.T) {
	s := store.New(testdb.Open(t, 4))
	f := newHTTPFixture(t, s)
	b := browserFixture(t, f)
	b.Navigate(f.cfg.Origin + "/puzzles")
	for _, replacement := range puzzle.Replacements {
		old := puzzle.Original[replacement.Number-1]
		b.Run(`assert(!!document.querySelector('a.puzzle-card[href="/puzzles/` + replacement.ID + `"]'),'replacement card missing');assert(!document.querySelector('a.puzzle-card[href="/puzzles/` + old.ID + `"]'),'retired card still listed');`)
	}
	for _, language := range []string{"en", "hu"} {
		b.Call("Network.enable", nil)
		b.Call("Network.setExtraHTTPHeaders", map[string]any{"headers": map[string]string{"Accept-Language": language}})
		for _, theme := range []string{"light", "dark"} {
			b.Call("Emulation.setEmulatedMedia", map[string]any{"features": []map[string]string{{"name": "prefers-color-scheme", "value": theme}}})
			for _, width := range []int{390, 768, 1440} {
				b.Viewport(width, 1000)
				b.Navigate(f.cfg.Origin + "/puzzles/" + puzzle.All[9].ID)
				b.Run(`window.branchHeader=el('header');document.querySelector('[data-cell="129"]').click();await wait(()=>document.querySelectorAll('.puzzle-branch').length>1);assert(el('header')===branchHeader,'branching replaced header');assert(!document.querySelector('.fireworks'),'unfinished branches celebrated');assert(document.documentElement.scrollWidth<=innerWidth,'branch overflow');for(const branch of document.querySelectorAll('.puzzle-branch')){const board=branch.querySelector('.board').getBoundingClientRect(),side=branch.querySelector('aside').getBoundingClientRect();assert(board.left>=0&&board.right<=innerWidth,'board bounds');assert(Math.abs(board.width-board.height)<2,'nonsquare board');if(innerWidth>700){assert(Math.abs(board.top-side.top)<2,'board/sidebar top alignment');const first=branch.querySelector('aside > :first-child').getBoundingClientRect();assert(Math.abs(board.top-first.top)<2,'branch status top alignment');}}assert(window.cspErrors.length===0,JSON.stringify(cspErrors));`)
				dir := os.Getenv("GOMOKU_SCREENSHOT_DIR")
				if dir == "" {
					dir = t.TempDir()
				}
				var result struct {
					Data string `json:"data"`
				}
				if err := json.Unmarshal(b.Call("Page.captureScreenshot", map[string]any{"format": "png"}), &result); err != nil {
					t.Fatal(err)
				}
				image, err := base64.StdEncoding.DecodeString(result.Data)
				if err != nil {
					t.Fatal(err)
				}
				if err := os.MkdirAll(dir, 0755); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(filepath.Join(dir, fmt.Sprintf("branches-%s-%s-%d.png", language, theme, width)), image, 0644); err != nil {
					t.Fatal(err)
				}
			}
		}
	}
	// Finish every branch through the same HTTP/browser path. Solving one cannot
	// persist puzzle completion or celebrate while any other board is unfinished.
	p := puzzle.All[9]
	state, err := puzzle.Replay(t.Context(), p, []puzzle.Decision{{Branch: "b0", Cell: 129}})
	if err != nil {
		t.Fatal(err)
	}
	firstBoard := state.Boards[0].ID
	for !state.Done() {
		var current puzzle.Board
		for _, board := range state.Boards {
			if !board.Done {
				current = board
				break
			}
		}
		// The committed proof's next move is not exposed to the browser. Find a
		// server-accepted move only in this test, then click its intersection.
		move := -1
		var advanced puzzle.State
		for cell, c := range current.Position.Cells {
			if c != '.' {
				continue
			}
			candidate, e := puzzle.Advance(t.Context(), p, state, puzzle.Decision{Branch: current.ID, Cell: cell})
			if e == nil {
				move = cell
				advanced = candidate
				break
			}
		}
		if move < 0 {
			t.Fatal("no winning continuation")
		}
		before := len(state.Moves)
		b.Run(`window.retainedBoard=document.querySelector('#puzzle-` + current.ID + ` .board');document.querySelector('#puzzle-` + current.ID + ` [data-cell="` + fmt.Sprint(move) + `"]').click();await wait(()=>JSON.parse(el('#puzzle-form').dataset.decisions).length===` + fmt.Sprint(before+1) + `);if(document.querySelector('#puzzle-` + current.ID + ` .board'))assert(document.querySelector('#puzzle-` + current.ID + ` .board')===retainedBoard,'ordinary move replaced board');assert(!!document.querySelector('.fireworks')===(el('#puzzle-form').dataset.solved==='true'),'celebrated before every line completed');for(const branch of document.querySelectorAll('.puzzle-branch[data-done=true]'))assert([...branch.querySelectorAll('.cell')].every(c=>c.disabled),'solved branch unlocked');`)
		state = advanced
		if !state.Done() {
			completed, err := s.Completed(t.Context(), f.owner)
			if err != nil || completed[p.ID] {
				t.Fatal("premature completion", err)
			}
		}
	}
	completed, err := s.Completed(t.Context(), f.owner)
	if err != nil || !completed[p.ID] {
		t.Fatal("completion not saved", err)
	}
	b.Run(`assert(!document.querySelector('#puzzle-` + firstBoard + ` .cell:not(:disabled)'),'finished first branch unlocked');assert(el('header')===branchHeader,'puzzle moves replaced header');`)
	b.AssertNoErrors()
}
