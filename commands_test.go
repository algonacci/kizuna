package main

import (
	"runtime"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestPaletteRunsGuardedCommands(t *testing.T) {
	a, h, tt := closeFixture(t)
	tt.Key(ui.Cmd, ui.KeyK)
	if !a.palette || !tt.Focused("Search commands") {
		t.Fatal("palette did not take the keyboard")
	}
	// Nothing runs behind the palette, from the keyboard or the menu.
	tt.Key(ui.Cmd, ui.KeyN)
	a.execute("create")
	pressW(tt)
	a.closeInner()
	if a.creating || h.quit || !a.palette {
		t.Fatal("acted behind the palette")
	}
	tt.Type("no such command")
	tt.Key(0, ui.KeyEnter)
	if !a.palette || !tt.HasText("No matching commands") {
		t.Fatal("empty results ran something")
	}
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	if a.palette {
		t.Fatal("Escape left the palette open")
	}
	tt.Key(ui.Cmd, ui.KeyK)
	tt.Type("new work")
	tt.Key(0, ui.KeyEnter)
	if a.palette || !a.creating {
		t.Fatal("Enter did not run the chosen command")
	}
	// The menu's commands wait for a dialog too.
	a.execute("help")
	a.execute("sidebar")
	if a.keyboardHelp || a.sidebarHidden {
		t.Fatal("a menu command ran behind a dialog")
	}
}

func TestPaletteOffersOnlyAvailableCommands(t *testing.T) {
	a, _ := appFixture(t)
	for _, cmd := range a.matchingCommands() {
		switch cmd.id {
		case "push", "create", "sidebar", "find":
			t.Fatalf("%s is offered without a repository", cmd.id)
		}
	}
}

func TestSidebarAndFilterKeys(t *testing.T) {
	a, _, tt := closeFixture(t)
	selected := a.selected
	tt.Key(ui.Cmd, ui.KeyB)
	if !a.sidebarHidden || tt.HasText("Worktrees") {
		t.Fatal("sidebar still shown")
	}
	tt.Key(ui.Cmd, ui.KeyB)
	if a.sidebarHidden || !tt.HasText("Worktrees") || a.selected != selected {
		t.Fatal("sidebar did not come back as it was")
	}
	tt.Key(ui.Cmd, ui.KeyF)
	if a.managing {
		t.Fatal("find switched tabs")
	}
	a.managing, a.search = true, "a"
	tt.Frame()
	tt.Key(ui.Cmd, ui.KeyF)
	tt.Frame()
	if !tt.Focused("Filter worktrees") {
		t.Fatal("find did not focus the filter")
	}
	tt.Key(ui.Cmd, ui.KeyK)
	tt.Type("filter")
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if !tt.Focused("Filter worktrees") {
		t.Fatal("find from the palette did not focus the filter")
	}
}

func TestFullScreenKeyAndHelp(t *testing.T) {
	a, _, tt := closeFixture(t)
	n := 0
	a.fullScreen = func() { n++ }
	tt.Key(0, ui.KeyF11)
	want := 1
	if runtime.GOOS == "darwin" {
		want = 0 // the native menu's role has the key
	}
	if n != want {
		t.Fatalf("F11 toggled full screen %d times, want %d", n, want)
	}
	a.execute("fullscreen")
	if n != want+1 {
		t.Fatal("the command did not toggle full screen")
	}
	tt.Key(ui.Cmd, ui.KeySlash)
	texts := strings.Join(tt.Texts(), "\n")
	for _, s := range []string{primaryKey() + "K", primaryKey() + "B", primaryKey() + "F", primaryKey() + "/", primaryKey() + "W", fullScreenHint(), "Esc"} {
		if !strings.Contains(texts, s) {
			t.Errorf("help does not list %s", s)
		}
	}
}
