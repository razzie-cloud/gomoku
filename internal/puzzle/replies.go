package puzzle

import (
	"encoding/json"

	"github.com/razzie-cloud/gomoku/internal/game"
)

// DisplayReplies retains one representative of each identical proven strategy.
// Verification still checks every legal defense. Final forks stay on one board:
// all immediate winning placements are accepted on that board.
func DisplayReplies(after game.Position, n *Node) []Reply {
	if len(n.Replies) == 0 {
		if n.Defense < 0 {
			return nil
		}
		return []Reply{{Move: n.Defense, Next: n.Next}}
	}
	seen := map[string]int{}
	distance := func(cell int) int {
		x, y := cell%after.Size-n.Move%after.Size, cell/after.Size-n.Move/after.Size
		if x < 0 {
			x = -x
		}
		if y < 0 {
			y = -y
		}
		return x + y
	}
	out := []Reply{}
	for _, r := range n.Replies {
		raw, _ := json.Marshal(r.Next)
		key := string(raw)
		if index, ok := seen[key]; ok {
			if distance(r.Move) < distance(out[index].Move) {
				out[index] = r
			}
			continue
		}
		seen[key] = len(out)
		out = append(out, r)
	}
	return out
}
