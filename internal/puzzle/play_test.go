package puzzle

import (
	"encoding/json"
	"net/url"
	"reflect"
	"testing"

	"github.com/razzie-cloud/gomoku/internal/game"
)

func TestQuietMovesBranchAndRequireEveryLine(t *testing.T) {
	for _, tc := range []struct{ number, x, y int }{{3, 5, 9}, {14, 3, 11}, {18, 5, 11}, {22, 10, 9}, {25, 3, 13}} {
		t.Run(Original[tc.number-1].ID, func(t *testing.T) {
			p := Original[tc.number-1]
			s, err := Advance(t.Context(), p, InitialState(p), Decision{Branch: "b0", Cell: (15-tc.y)*15 + tc.x})
			if err != nil {
				t.Fatal(err)
			}
			if len(s.Boards) < 2 || s.Done() {
				t.Fatal("quiet move did not branch", len(s.Boards))
			}
			for !s.Done() {
				var b Board
				for _, candidate := range s.Boards {
					if !candidate.Done {
						b = candidate
						break
					}
				}
				options := alternatives[p.ID][b.Position.Cells]
				if len(options) == 0 {
					t.Fatal("missing prepared continuation", b.ID)
				}
				before := s
				s, err = Advance(t.Context(), p, s, Decision{Branch: b.ID, Cell: options[0].Move})
				if err != nil {
					t.Fatal(err)
				}
				replay, err := Replay(t.Context(), p, s.Moves)
				if err != nil || !reflect.DeepEqual(s, replay) {
					t.Fatal("replay mismatch", err)
				}
				if len(s.Boards) > MaxBoards {
					t.Fatal("too many branches")
				}
				for _, done := range s.Boards {
					if done.Done {
						if _, err := Advance(t.Context(), p, s, Decision{Branch: done.ID, Cell: 0}); err == nil {
							t.Fatal("solved board unlocked")
						}
					}
				}
				if len(before.Moves) == len(s.Moves) {
					t.Fatal("no progress")
				}
			}
			if len(s.Boards) < 2 {
				t.Fatal("required branches lost")
			}
			if _, err := Replay(t.Context(), p, append(s.Moves, Decision{Branch: "forged", Cell: 0})); err == nil {
				t.Fatal("forged branch accepted")
			}
			// Removing the final decision reconstructs an unfinished puzzle; a client
			// cannot submit fewer branches and claim completion.
			omitted, err := Replay(t.Context(), p, s.Moves[:len(s.Moves)-1])
			if err != nil || omitted.Done() {
				t.Fatal("omitted line solved puzzle", err)
			}
		})
	}
}
func TestBranchingProofRejectsMissingDuplicateOrCounterwinningDefenses(t *testing.T) {
	p := Original[2]
	move := (15-9)*15 + 5
	var n *Node
	for _, candidate := range alternatives[p.ID][p.Initial.Cells] {
		if candidate.Move == move {
			n = candidate
			break
		}
	}
	if n == nil || len(n.Replies) < 2 {
		t.Fatal("quiet fixture missing")
	}
	for _, mutate := range []func(*Node){
		func(n *Node) { n.Replies = n.Replies[:len(n.Replies)-1] },
		func(n *Node) { n.Replies[1] = n.Replies[0] },
		func(n *Node) { n.Replies[0].Next.Move = n.Replies[0].Move },
		func(n *Node) { n.Defense = 0 },
	} {
		raw, _ := json.Marshal(n)
		var forged Node
		json.Unmarshal(raw, &forged)
		mutate(&forged)
		if VerifyContinuation(p.Initial, &forged, p.Turns) == nil {
			t.Fatal("forged quiet proof accepted")
		}
	}
	if VerifyContinuation(p.Initial, n, 2) == nil {
		t.Fatal("quiet proof exceeded remaining budget")
	}
}

func TestImmediateWinningAlternativesStayOnOneBoard(t *testing.T) {
	for _, color := range []string{"b", "w"} {
		pos := game.Empty(9)
		pos.Turn = color
		cells := []byte(pos.Cells)
		for _, i := range []int{38, 39, 40, 41} {
			cells[i] = color[0]
		}
		pos.Cells = string(cells)
		p := Puzzle{ID: "immediate-fixture", Turns: 1, Initial: pos, Proof: &Node{Move: 37, Defense: -1}}
		wins := game.WinningCells(pos, color)
		if len(wins) != 2 {
			t.Fatal("fixture needs two winning ends")
		}
		for _, move := range wins {
			state, err := Advance(t.Context(), p, InitialState(p), Decision{Branch: "b0", Cell: move})
			if err != nil || !state.Done() || len(state.Boards) != 1 {
				t.Fatal("alternate winning last move branched or failed", move, err)
			}
		}
	}
}

func TestEveryPreparedQuietBranchFitsReplayAndRequestLimits(t *testing.T) {
	for _, p := range All {
		for cells, nodes := range alternatives[p.ID] {
			added := 0
			for i, c := range cells {
				if c != '.' && p.Initial.Cells[i] == '.' {
					added++
				}
			}
			remaining := p.Turns - added/2
			for _, n := range nodes {
				if len(n.Replies) == 0 {
					continue
				}
				state := State{Moves: []Decision{}, Boards: []Board{{ID: "b0", Position: game.Position{Size: p.Initial.Size, Cells: cells, Turn: p.Initial.Turn}, Remaining: remaining, proof: n}}, nextID: 1}
				state, err := Advance(t.Context(), p, state, Decision{Branch: "b0", Cell: n.Move})
				if err != nil {
					t.Fatal(p.ID, err)
				}
				for !state.Done() {
					var b Board
					for _, candidate := range state.Boards {
						if !candidate.Done {
							b = candidate
							break
						}
					}
					choices := alternatives[p.ID][b.Position.Cells]
					if len(choices) == 0 {
						t.Fatal(p.ID, "missing displayed alternatives")
					}
					state, err = Advance(t.Context(), p, state, Decision{Branch: b.ID, Cell: choices[0].Move})
					if err != nil {
						t.Fatal(p.ID, err)
					}
				}
				raw, _ := json.Marshal(state.Moves)
				form := url.Values{"decisions": {string(raw)}, "branch": {"b0"}, "cell": {"224"}}.Encode()
				if len(form) > 16<<10 {
					t.Fatal(p.ID, "branch decisions exceed the HTTP body limit", len(form))
				}
			}
		}
	}
}
