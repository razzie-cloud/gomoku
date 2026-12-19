package game

import (
	"context"
	"testing"
)

func TestRules(t *testing.T) {
	for _, n := range []int{9, 13, 15, 19} {
		for _, d := range Directions {
			p := Empty(n)
			b := []byte(p.Cells)
			x, y := 1, 1
			if d[1] < 0 {
				y = 6
			}
			for k := 0; k < 6; k++ {
				b[(y+k*d[1])*n+x+k*d[0]] = 'b'
			}
			p.Cells = string(b)
			line := p.WinningLine()
			if len(line) != 5 {
				t.Fatalf("expected five highlighted cells, got %v", line)
			}
			for k, cell := range line {
				if p.Cells[cell] != 'b' || cell != line[0]+k*(d[0]+n*d[1]) {
					t.Fatalf("wrong winning line %v for size %d direction %v", line, n, d)
				}
			}
			if p.Winner() != "b" {
				t.Fatal("missed line", n, d)
			}
		}
	}
	p := Empty(9)
	for _, i := range []int{0, 80, 1, 79, 2, 78, 3, 77, 4} {
		var e error
		p, e = p.Play(i)
		if e != nil {
			t.Fatal(e)
		}
	}
	if p.Winner() != "b" {
		t.Fatal("win")
	}
	if _, e := p.Play(40); e == nil {
		t.Fatal("move after win")
	}
	for _, p := range []Position{{8, "", "b"}, {9, ".", "b"}, {9, Empty(9).Cells, "x"}, {9, "z" + Empty(9).Cells[1:], "b"}} {
		if p.Validate() == nil {
			t.Fatal("invalid position accepted")
		}
	}
	p = Empty(9)
	if _, e := p.Play(-1); e == nil {
		t.Fatal("negative cell")
	}
	if _, e := p.Play(81); e == nil {
		t.Fatal("overflow cell")
	}
	p, _ = p.Play(40)
	if _, e := p.Play(40); e == nil {
		t.Fatal("occupied cell")
	}
}
func TestReplayAndBotTactics(t *testing.T) {
	p := Empty(9)
	b := []byte(p.Cells)
	for _, i := range []int{36, 37, 38, 39} {
		b[i] = 'b'
	}
	p.Cells = string(b)
	{
		cell, e := TacticalReply(context.Background(), p)
		if e != nil || cell != 40 {
			t.Fatal("missed forced win", cell, e)
		}
		q := p
		q.Turn = "w"
		cell, e = TacticalReply(context.Background(), q)
		if e != nil || cell != 40 {
			t.Fatal("missed forced block", cell, e)
		}
	}
	if _, e := Replay(Empty(9), []Move{{0, "w"}}); e == nil {
		t.Fatal("wrong color")
	}
}
