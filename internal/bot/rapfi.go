// Package bot communicates with the separately built Rapfi executable over its
// Gomocup protocol. The engine is killed and reaped on every exit path.
package bot

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/razzie-cloud/gomoku/internal/game"
)

var ErrUnavailable = errors.New("The bot is temporarily unavailable. Please retry.")

type Engine struct {
	Path          string
	active, queue chan struct{}
}

func New(path string) (*Engine, error) {
	p, e := exec.LookPath(path)
	if e != nil {
		return nil, ErrUnavailable
	}
	p, e = filepath.Abs(p)
	if e != nil {
		return nil, e
	}
	return &Engine{p, make(chan struct{}, 1), make(chan struct{}, 8)}, nil
}
func (e *Engine) Move(ctx context.Context, p game.Position, level int) (int, error) {
	if p.Validate() != nil || p.Winner() != "" || level < 1 || level > 5 {
		return 0, game.ErrInvalid
	}
	select {
	case e.queue <- struct{}{}:
		defer func() { <-e.queue }()
	default:
		return 0, ErrUnavailable
	}
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	select {
	case e.active <- struct{}{}:
		defer func() { <-e.active }()
	case <-ctx.Done():
		return 0, ErrUnavailable
	}
	cmd := exec.CommandContext(ctx, e.Path)
	cmd.Dir = filepath.Dir(e.Path)
	cmd.Stderr = io.Discard
	cmd.WaitDelay = time.Second
	input, err := cmd.StdinPipe()
	if err != nil {
		return 0, ErrUnavailable
	}
	output, err := cmd.StdoutPipe()
	if err != nil {
		return 0, ErrUnavailable
	}
	if cmd.Start() != nil {
		return 0, ErrUnavailable
	}
	defer func() { input.Close(); _ = cmd.Process.Kill(); _ = cmd.Wait() }()
	scanner := bufio.NewScanner(io.LimitReader(output, 1<<20))
	scanner.Buffer(make([]byte, 4096), 64<<10)
	fmt.Fprintf(input, "START %d\n", p.Size)
	for scanner.Scan() {
		line := scanner.Text()
		if line == "OK" {
			break
		}
		if strings.HasPrefix(line, "ERROR") {
			return 0, ErrUnavailable
		}
	}
	if scanner.Err() != nil {
		return 0, ErrUnavailable
	}
	strength := []int{0, 10, 30, 55, 80, 100}[level]
	millis := []int{0, 100, 200, 400, 800, 1500}[level]
	fmt.Fprintf(input, "INFO rule 0\nINFO thread_num 1\nINFO max_memory 134217728\nINFO pondering 0\nINFO strength %d\nINFO timeout_turn %d\n", strength, millis)
	if p.Cells == strings.Repeat(".", p.Size*p.Size) && p.Turn == "b" {
		fmt.Fprintln(input, "BEGIN")
	} else {
		fmt.Fprint(input, boardCommand(p))
	}
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if strings.HasPrefix(line, "ERROR") {
			return 0, ErrUnavailable
		}
		a, b, ok := strings.Cut(line, ",")
		if !ok {
			continue
		}
		x, ex := strconv.Atoi(a)
		y, ey := strconv.Atoi(b)
		if ex != nil || ey != nil {
			continue
		}
		if x < 0 || y < 0 || x >= p.Size || y >= p.Size {
			return 0, ErrUnavailable
		}
		cell := y*p.Size + x
		if p.Cells[cell] != '.' {
			return 0, ErrUnavailable
		}
		return cell, nil
	}
	return 0, ErrUnavailable
}

// BOARD flags are relative to the engine: 1=self, 2=opponent. Rapfi
// inserts passes for unbalanced custom positions. Anchor black first, then
// explicitly pass the final opponent turn when needed; never infer turn from counts.
func boardCommand(p game.Position) string {
	var b strings.Builder
	b.WriteString("BOARD\n")
	flag := func(c byte) int {
		if c == p.Turn[0] {
			return 1
		}
		return 2
	}
	last := byte(0)
	if !strings.Contains(p.Cells, "b") {
		fmt.Fprintf(&b, "-1,-1,%d\n", flag('b'))
		last = 'b'
	}
	for _, color := range []byte{'b', 'w'} {
		for i, c := range []byte(p.Cells) {
			if c == color {
				fmt.Fprintf(&b, "%d,%d,%d\n", i%p.Size, i/p.Size, flag(c))
				last = c
			}
		}
	}
	if last == p.Turn[0] {
		fmt.Fprintf(&b, "-1,-1,%d\n", flag(game.Other(p.Turn)[0]))
	}
	b.WriteString("DONE\n")
	return b.String()
}
