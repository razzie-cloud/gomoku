package puzzle

import (
	"context"
	"fmt"

	"github.com/razzie-cloud/gomoku/internal/game"
)

const MaxDecisions = 384
const MaxBoards = 64

type Decision struct {
	Branch string `json:"branch"`
	Cell   int    `json:"cell"`
}
type Board struct {
	ID        string        `json:"id"`
	Position  game.Position `json:"position"`
	Remaining int           `json:"remaining"`
	Path      []int         `json:"path"`
	Done      bool          `json:"done"`
	proof     *Node
}
type State struct {
	Moves  []Decision `json:"moves"`
	Boards []Board    `json:"boards"`
	nextID int
}

func InitialState(p Puzzle) State {
	return State{Moves: []Decision{}, Boards: []Board{{ID: "b0", Position: p.Initial, Remaining: p.Turns, Path: []int{}, proof: p.Proof}}, nextID: 1}
}
func (s State) Done() bool {
	if len(s.Boards) == 0 {
		return false
	}
	for _, b := range s.Boards {
		if !b.Done {
			return false
		}
	}
	return true
}

// Replay accepts decisions only. Positions, paths, branch membership, remaining
// moves and completion are reconstructed from server-owned definitions/proofs.
func Replay(ctx context.Context, p Puzzle, moves []Decision) (State, error) {
	if len(moves) > MaxDecisions {
		return State{}, game.ErrInvalid
	}
	state := InitialState(p)
	for _, d := range moves {
		var err error
		state, err = Advance(ctx, p, state, d)
		if err != nil {
			return State{}, err
		}
	}
	return state, nil
}
func Advance(ctx context.Context, p Puzzle, s State, d Decision) (State, error) {
	if err := ctx.Err(); err != nil {
		return State{}, err
	}
	if len(s.Moves) >= MaxDecisions {
		return State{}, game.ErrInvalid
	}
	index := -1
	for i, b := range s.Boards {
		if b.ID == d.Branch {
			index = i
			break
		}
	}
	if index < 0 {
		return State{}, game.ErrInvalid
	}
	b := s.Boards[index]
	if b.Done || b.Remaining < 1 {
		return State{}, game.ErrInvalid
	}
	after, err := b.Position.Play(d.Cell)
	if err != nil {
		return State{}, err
	}
	path := append(append([]int{}, b.Path...), d.Cell)
	var next []Board
	if after.Winner() == p.Initial.Turn {
		b.Position = after
		b.Remaining--
		b.Done = true
		b.Path = path
		b.proof = nil
		next = []Board{b}
	} else if p.Proof == nil {
		if b.Remaining < 2 || !forced(after, p.Initial.Turn) {
			return State{}, game.ErrInvalid
		}
		reply, err := game.TacticalReply(ctx, after)
		if err != nil {
			return State{}, err
		}
		pos, err := after.Play(reply)
		if err != nil {
			return State{}, err
		}
		next = []Board{{ID: b.ID, Position: pos, Remaining: b.Remaining - 1, Path: append(path, reply)}}
	} else {
		var n *Node
		if b.proof != nil && b.proof.Move == d.Cell {
			n = b.proof
		}
		for _, candidate := range alternatives[p.ID][b.Position.Cells] {
			if candidate.Move == d.Cell {
				n = candidate
				break
			}
		}
		if n == nil || b.Remaining < 2 {
			return State{}, game.ErrInvalid
		}
		replies := DisplayReplies(after, n)
		if len(replies) == 0 {
			return State{}, game.ErrInvalid
		}
		for _, r := range replies {
			pos, err := after.Play(r.Move)
			if err != nil {
				return State{}, err
			}
			id := b.ID
			if len(replies) > 1 {
				id = fmt.Sprintf("b%d", s.nextID)
				s.nextID++
			}
			next = append(next, Board{ID: id, Position: pos, Remaining: b.Remaining - 1, Path: append(append([]int{}, path...), r.Move), proof: r.Next})
		}
	}
	boards := append([]Board{}, s.Boards[:index]...)
	boards = append(boards, next...)
	boards = append(boards, s.Boards[index+1:]...)
	if len(boards) > MaxBoards {
		return State{}, game.ErrInvalid
	}
	return State{Moves: append(append([]Decision{}, s.Moves...), d), Boards: boards, nextID: s.nextID}, nil
}
