package bot

import (
	"github.com/razzie-cloud/gomoku/internal/game"
	"os"
	"strings"
	"testing"
	"time"
)

func TestRapfiAllSizesCustomTurnsAndTactics(t *testing.T) {
	path := os.Getenv("TEST_RAPFI_PATH")
	if path == "" {
		t.Skip("set TEST_RAPFI_PATH to a disposable local Rapfi build")
	}
	engine, e := New(path)
	if e != nil {
		t.Fatal(e)
	}
	for _, n := range []int{9, 13, 15, 19} {
		for _, turn := range []string{"b", "w"} {
			for _, layout := range []string{"empty", "unbalanced", "tactical"} {
				t.Run(strings.Join([]string{string(rune('A' + n)), turn, layout}, "/"), func(t *testing.T) {
					p := game.Empty(n)
					p.Turn = turn
					b := []byte(p.Cells)
					switch layout {
					case "unbalanced":
						b[n+1] = 'w'
						b[n+3] = 'w'
						b[n+5] = 'w'
					case "tactical":
						for k := 0; k < 4; k++ {
							b[2*n+k] = turn[0]
						}
					}
					p.Cells = string(b)
					start := time.Now()
					cell, e := engine.Move(t.Context(), p, 3)
					if e != nil {
						t.Fatal(e)
					}
					q, e := p.Play(cell)
					if e != nil {
						t.Fatal("illegal result", cell, e)
					}
					if layout == "tactical" && q.Winner() != turn {
						t.Fatal("missed immediate win", cell)
					}
					if time.Since(start) > 10*time.Second {
						t.Fatal("search deadline exceeded")
					}
				})
			}
		}
	}
}
