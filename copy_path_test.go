package main

import (
	"errors"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestCopyPath(t *testing.T) {
	a, h, tt := closeFixture(t)
	want := a.current().Path
	click(t, tt, "Copy path") // the status bar's, always shown
	menu(t, tt, "Worktree selector", "Copy worktree path")
	a.showWorktrees()
	tt.Frame()
	click(t, tt, "Copy this worktree's path")
	tt.Key(ui.Cmd, ui.KeyK)
	tt.Type("copy path")
	tt.Key(0, ui.KeyEnter)
	if len(h.copied) != 4 {
		t.Fatalf("copied %d times, want 4: %q", len(h.copied), h.copied)
	}
	for _, got := range h.copied {
		if got != want {
			t.Errorf("copied %q, want %q", got, want)
		}
	}
	if a.message != "Copied "+want || a.errorMessage {
		t.Errorf("status %q", a.message)
	}
	// Still available while Git runs.
	a.busy = true
	a.execute("copy-path")
	a.busy = false
	if len(h.copied) != 5 {
		t.Error("not available while busy")
	}
	h.copyErr = errors.New("no clipboard")
	a.copyPath()
	if !a.errorMessage || !strings.Contains(a.message, "no clipboard") {
		t.Errorf("a failed copy said %q", a.message)
	}
}
