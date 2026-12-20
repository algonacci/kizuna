package main

import (
	"errors"
	"go/scanner"
	"go/token"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

// UI-008: the structure tokens are the starter's; colours stay Kizuna's.
func TestSharedTokens(t *testing.T) {
	if radius != 8 || dialogRadius != 12 || controlHeight != 32 || iconButtonSize != 28 ||
		fontSize != 13 || hintFontSize != 12 || dialogPad != 20 || confirmWidth != 420 || formWidth != 520 {
		t.Fatal("tokens differ from go-mygo-starter's theme.go")
	}
	if darkPalette.backdrop.A != ui.RGBA(0, 0, 0, 0.5).A || lightPalette.backdrop.A != ui.RGBA(0, 0, 0, 0.32).A {
		t.Fatalf("backdrop %v / %v", darkPalette.backdrop.A, lightPalette.backdrop.A)
	}
	usePalette(darkPalette)
	if th := appTheme(); th.Radius != radius || th.FontSize != fontSize {
		t.Fatalf("theme radius %v, font %v", th.Radius, th.FontSize)
	}
}

// UI-012: Primary+B's choice is saved and comes back after a restart,
// beside the appearance in settings.json.
func TestSidebarStatePersists(t *testing.T) {
	a, _, tt := closeFixture(t)
	tt.Key(ui.Cmd, ui.KeyB)
	tt.Frame()
	s := readSettings(settingsPath(a.configPath))
	if !a.sidebarHidden || !s.SidebarHidden || s.Theme != themeSystem {
		t.Fatalf("hidden %v, saved %+v", a.sidebarHidden, s)
	}
	tt.Key(ui.Cmd, ui.KeyB)
	tt.Frame()
	if readSettings(settingsPath(a.configPath)).SidebarHidden {
		t.Fatal("shown again, but saved hidden")
	}
}

// UI-002: an appearance chosen in the palette reaches the native menus and
// is saved.
func TestAppearanceFromPalette(t *testing.T) {
	a, h, tt := closeFixture(t)
	tt.Key(ui.Cmd, ui.KeyK)
	tt.Type("appearance dark")
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if a.theme != themeDark || h.themes[len(h.themes)-1] != themeDark || readSettings(settingsPath(a.configPath)).Theme != themeDark {
		t.Fatalf("theme %q, host %v", a.theme, h.themes)
	}
}

// UI-005: Enter in the quit and remove questions is Cancel's.
func TestConfirmationsDefaultToCancel(t *testing.T) {
	a, h, tt := closeFixture(t)
	a.summary = "typed, not committed"
	a.requestQuit()
	tt.Frame()
	if !a.confirmQuit || !tt.HasText("Quit Kizuna") {
		t.Fatal("no quit question")
	}
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if h.quit || a.confirmQuit {
		t.Fatalf("Enter: quit %v, still asking %v", h.quit, a.confirmQuit)
	}

	trees := len(a.repo.Trees)
	a.managing, a.removing = true, true
	tt.Frame()
	if !tt.HasText("Remove worktree") {
		t.Fatal("no remove question")
	}
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if a.removing || a.busy || len(a.repo.Trees) != trees {
		t.Fatalf("Enter: removing %v, busy %v", a.removing, a.busy)
	}
}

// UI-006: an error stays on screen until dismissed, through time and a
// refresh that rewrites the status bar.
func TestErrorStaysUntilDismissed(t *testing.T) {
	a, h, tt := closeFixture(t)
	a.report(errors.New("remote rejected the push"))
	tt.Frame()
	tt.Advance(11 * time.Second)
	a.refresh()
	await(t, a, h)
	tt.Frame()
	if !tt.HasText("remote rejected the push") {
		t.Fatalf("the error went by itself: %v", tt.Texts())
	}
	click(t, tt, "Dismiss")
	if a.errorText != "" || tt.HasText("remote rejected the push") {
		t.Fatal("Dismiss left the error")
	}
}

// UI-004, UI-011: every keyed command is in the shortcut list with this
// OS's key name, and keyed menu items take the catalog's key.
func TestCatalogDrivesHelpAndMenu(t *testing.T) {
	a, _, tt := closeFixture(t)
	tt.Key(ui.Cmd, ui.KeySlash)
	texts := strings.Join(tt.Texts(), "\n")
	for _, cmd := range a.commands() {
		if cmd.key != 0 && !strings.Contains(texts, ui.ShortcutText(cmd.mods, cmd.key)) {
			t.Errorf("help does not list %s (%s)", cmd.id, cmd.hint())
		}
	}
	for id, want := range map[string]string{"add": "CmdOrCtrl+O", "fetch": "CmdOrCtrl+Shift+T", "pull": "CmdOrCtrl+Shift+P", "push": "CmdOrCtrl+P", "help": "CmdOrCtrl+/"} {
		if got := a.accelerator(id); got != want {
			t.Errorf("%s: accelerator %q, want %q", id, got, want)
		}
	}
}

// UI-009, header: the Commands button is a named icon with its key in the
// tooltip, and opens the palette.
func TestCommandsButton(t *testing.T) {
	a, _, tt := closeFixture(t)
	click(t, tt, "Commands")
	if !a.palette.Open || !tt.Focused("Search commands") {
		t.Fatal("the Commands button did not open the palette")
	}
}

// UI-013: key names come from ui.ShortcutText, never a hand-written Mac
// glyph or "Cmd" that Linux and Windows would show as is.
func TestNoHandWrittenMacKeyNames(t *testing.T) {
	files, _ := filepath.Glob("*.go")
	for _, name := range files {
		if strings.HasSuffix(name, "_test.go") {
			continue
		}
		src, err := os.ReadFile(name)
		if err != nil {
			t.Fatal(err)
		}
		fset := token.NewFileSet()
		var s scanner.Scanner
		s.Init(fset.AddFile(name, -1, len(src)), src, nil, 0)
		for {
			pos, tok, lit := s.Scan()
			if tok == token.EOF {
				break
			}
			if tok == token.STRING && (strings.ContainsAny(lit, "⌘⌃⌥⇧") || strings.Contains(lit, "Cmd+")) {
				t.Errorf("%s: hand-written key name %s", fset.Position(pos), lit)
			}
		}
	}
}

// A long Git error keeps the banner to its first line; Details shows the
// whole of it and Close puts it away without dismissing the error.
func TestLongErrorInDetails(t *testing.T) {
	a, _, tt := closeFixture(t)
	a.report(errors.New("git push: remote rejected main\nerror: failed to push some refs\nhint: pull first"))
	tt.Frame()
	if !tt.HasText("git push: remote rejected main") || tt.HasText("hint: pull first") {
		t.Fatalf("the banner is not one line: %v", tt.Texts())
	}
	click(t, tt, "Details")
	if !tt.HasText("Error details") || !strings.Contains(strings.Join(tt.Texts(), "\n"), "hint: pull first") {
		t.Fatalf("Details does not show the whole error: %v", tt.Texts())
	}
	click(t, tt, "Close")
	if tt.HasText("Error details") || a.errorText == "" {
		t.Fatal("Close did not just close the dialog")
	}
	if _, more := errorSummary("short"); more {
		t.Fatal("a one-line error offers Details")
	}
}
