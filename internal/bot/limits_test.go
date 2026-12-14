package bot

import (
	"context"
	"github.com/razzie-cloud/gomoku/internal/game"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func fakeEngine(t *testing.T, reply string) *Engine {
	t.Helper()
	path := filepath.Join(t.TempDir(), "engine")
	script := "#!/bin/sh\nread command\necho OK\n" + reply + "\n"
	if e := os.WriteFile(path, []byte(script), 0700); e != nil {
		t.Fatal(e)
	}
	e, err := New(path)
	if err != nil {
		t.Fatal(err)
	}
	return e
}
func TestProtocolRejectsIllegalOutputAndKillsStalledProcesses(t *testing.T) {
	for _, reply := range []string{"echo '99,99'", "echo '0,0'", "echo ERROR"} {
		e := fakeEngine(t, reply)
		p := game.Empty(9)
		b := []byte(p.Cells)
		b[0] = 'b'
		p.Cells = string(b)
		p.Turn = "w"
		if _, err := e.Move(t.Context(), p, 3); err == nil {
			t.Fatal("illegal output accepted")
		}
	}
	e := fakeEngine(t, `while read command; do :; done`)
	ctx, cancel := context.WithTimeout(t.Context(), 100*time.Millisecond)
	defer cancel()
	start := time.Now()
	if _, err := e.Move(ctx, game.Empty(9), 3); err == nil {
		t.Fatal("stalled engine accepted")
	}
	if time.Since(start) > 2*time.Second {
		t.Fatal("engine was not terminated")
	}
	for i := 0; i < cap(e.queue); i++ {
		e.queue <- struct{}{}
	}
	if _, err := e.Move(t.Context(), game.Empty(9), 3); err == nil {
		t.Fatal("queue bound ignored")
	}
}
