package main

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

// quickFixture is closeFixture with origin, a local bare repository, set
// as main's upstream.
func quickFixture(t *testing.T) (*app, *fakeHost, *ui.Tester, string) {
	t.Helper()
	a, h, tt := closeFixture(t)
	dir := a.current().Path
	bare := filepath.Join(t.TempDir(), "origin.git")
	testGit(t, dir, "clone", "--bare", dir, bare)
	testGit(t, dir, "remote", "add", "origin", bare)
	testGit(t, dir, "fetch", "origin")
	testGit(t, dir, "branch", "--set-upstream-to=origin/main", "main")
	a.refresh()
	await(t, a, h)
	tt.Frame()
	return a, h, tt, bare
}

func editFile(t *testing.T, a *app, h *fakeHost, tt *ui.Tester, name string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(a.current().Path, name), []byte(name+"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	a.refresh()
	await(t, a, h)
	tt.Frame()
}

// KIZ-QA-001, KIZ-QA-002
func TestAddCloneAndCopyPathVisible(t *testing.T) {
	a, h, _ := closeFixture(t)
	for _, size := range [][2]int{{1280, 800}, {760, 520}} {
		tt := ui.NewTester(a.view, size[0], size[1])
		var boxes []ui.Rect
		for _, label := range []string{"Add repository", "Clone repository", "Copy path"} {
			b, ok := tt.Find(label)
			if !ok || b.X < 0 || b.Y < 0 || b.X+b.W > float32(size[0]) || b.Y+b.H > float32(size[1]) {
				t.Fatalf("%v: %s not visible: %+v", size, label, b)
			}
			for _, o := range boxes {
				if b.X < o.X+o.W && o.X < b.X+b.W && b.Y < o.Y+o.H && o.Y < b.Y+b.H {
					t.Fatalf("%v: %s overlaps %+v", size, label, o)
				}
			}
			boxes = append(boxes, b)
		}
		for _, word := range []string{"Add", "Clone", "Copy path"} {
			if !tt.HasText(word) {
				t.Errorf("%v: %q has no text", size, word)
			}
		}
		sel, _ := tt.Find("Repository selector")
		if pane := min(320, (float32(size[0])-72)/3); sel.X+sel.W < pane-1 || sel.X+sel.W > pane+1 {
			t.Errorf("%v: the repository section ends at %v, the sidebar at %v", size, sel.X+sel.W, pane)
		}
	}
	tt := ui.NewTester(a.view, 1180, 780)
	a.busy = true
	click(t, tt, "Clone repository")
	if a.cloning {
		t.Fatal("Clone opened while busy")
	}
	a.busy = false
	click(t, tt, "Clone repository")
	if !a.cloning {
		t.Fatal("Clone did not open its dialog in one click")
	}
	a.cloning = false
	h.folder = ""
}

// KIZ-QA-003, KIZ-QA-010, KIZ-QA-012
func TestCopyPathMark(t *testing.T) {
	a, h, tt := closeFixture(t)
	h.copyErr = errors.New("no clipboard")
	click(t, tt, "Copy path")
	if hasExact(tt, "Copied") {
		t.Fatal("Copied shown after a failed copy")
	}
	h.copyErr = nil
	click(t, tt, "Copy path")
	if !hasExact(tt, "Copied") || len(h.copied) != 1 || h.copied[0] != a.current().Path {
		t.Fatalf("copy: %q", h.copied)
	}
	tt.Advance(flashFor + 100*time.Millisecond)
	tt.Frame()
	if hasExact(tt, "Copied") {
		t.Fatal("Copied did not go")
	}
	tt.Advance(500 * time.Millisecond) // the color fades back
	if tt.FramePending() {
		t.Error("frames keep coming after the mark went")
	}
	click(t, tt, "Copy path")
	a.copyFlash.key = "another worktree" // as after switching worktrees
	tt.Frame()
	if hasExact(tt, "Copied") {
		t.Fatal("Copied shown for another worktree's path")
	}
}

// KIZ-QA-004, KIZ-QA-005, KIZ-QA-006, KIZ-QA-007, KIZ-QA-008
func TestPrimaryEnterCommitsThenOffersPush(t *testing.T) {
	a, h, tt, bare := quickFixture(t)
	before := strings.TrimSpace(testGit(t, bare, "rev-parse", "main"))
	editFile(t, a, h, tt, "a.txt")

	// No summary: nothing happens but the reason, and Summary takes focus.
	tt.Key(ui.Cmd, ui.KeyEnter)
	if a.busy || a.message != "Write a summary first" {
		t.Fatalf("empty summary: busy %v, %q", a.busy, a.message)
	}
	// Blocked while a dropdown, the palette or History is up.
	a.summary = "Add a"
	for i, block := range []func(bool){
		func(on bool) { a.repoMenu = on },
		func(on bool) { a.palette.Open = on },
		func(on bool) { a.history.shown = on },
		func(on bool) { a.sidebarHidden = on },
	} {
		block(true)
		tt.Frame()
		tt.Key(ui.Cmd, ui.KeyEnter)
		block(false)
		if a.busy {
			t.Fatalf("block %d: busy, op %q msg %q", i, a.operation, a.message)
		}
	}
	a.checked = map[string]bool{}
	tt.Frame()
	tt.Key(ui.Cmd, ui.KeyEnter)
	if a.busy || a.message != "Check at least one file" {
		t.Fatalf("nothing checked: %q", a.message)
	}
	a.checked["a.txt"] = true
	tt.Frame()

	// The cursor in Description: Primary+Enter commits, adds no line, and
	// pressing it again while Git runs makes no second commit.
	a.description = "body"
	summary, _ := tt.Find("Commit summary")
	summaryHeight := summary.H
	if err := tt.Click("Commit description"); err != nil {
		t.Fatal(err)
	}
	tt.Key(ui.Cmd, ui.KeyEnter)
	tt.Key(ui.Cmd, ui.KeyEnter)
	await(t, a, h)
	tt.Frame()
	log := testGit(t, a.current().Path, "log", "--format=%s%n%b", "-1")
	if !strings.HasPrefix(log, "Add a\nbody") {
		t.Fatalf("commit message %q", log)
	}
	if n := strings.TrimSpace(testGit(t, a.current().Path, "rev-list", "--count", "HEAD")); n != "2" {
		t.Fatalf("%s commits, want 2", n)
	}
	if got := strings.TrimSpace(testGit(t, bare, "rev-parse", "main")); got != before {
		t.Fatal("the commit pushed by itself")
	}
	// The card appears above the form without taking its focus or state.
	if !tt.Focused("Commit description") {
		t.Error("the card moved the focus out of Description")
	}
	tt.Advance(time.Second)
	tt.Frame()
	if r, _ := tt.Find("Commit summary"); r.H != summaryHeight {
		t.Errorf("Summary is %v tall after the commit, was %v", r.H, summaryHeight)
	}
	if a.card == nil || !tt.HasText("Committed") || !tt.HasText("Push origin") {
		t.Fatalf("no card with Push origin: %+v", a.card)
	}

	// Push from the card: the toolbar says Pushed and the card goes.
	if err := tt.Click("Push origin"); err != nil {
		t.Fatal(err)
	}
	await(t, a, h)
	tt.Frame()
	if got := strings.TrimSpace(testGit(t, bare, "rev-parse", "main")); got == before {
		t.Fatal("Push did not push")
	}
	if !tt.HasText("Pushed") || a.card != nil || tt.HasText("Committed") {
		t.Fatalf("after push: card %+v, Pushed %v", a.card, tt.HasText("Pushed"))
	}
}

// KIZ-QA-006, KIZ-QA-008, KIZ-QA-010: a hook that refuses keeps the
// message and shows no card.
func TestRefusedCommitKeepsMessage(t *testing.T) {
	a, h, tt, _ := quickFixture(t)
	dir := a.current().Path
	hooks := filepath.Join(t.TempDir(), "hooks")
	if err := os.MkdirAll(hooks, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(hooks, "pre-commit"), []byte("#!/bin/sh\necho no >&2\nexit 1\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	testGit(t, dir, "config", "core.hooksPath", hooks)
	editFile(t, a, h, tt, "b.txt")
	a.summary = "Add b"
	a.checked = map[string]bool{"b.txt": true}
	tt.Frame()
	tt.Key(ui.Cmd, ui.KeyEnter)
	await(t, a, h)
	tt.Frame()
	if !a.errorMessage || a.summary != "Add b" || a.card != nil || tt.HasText("Committed") {
		t.Fatalf("refused commit: error %v, summary %q, card %+v", a.errorMessage, a.summary, a.card)
	}
}

// KIZ-QA-009: a card belongs to one worktree.
func TestCardGoesWithItsWorktree(t *testing.T) {
	a, _, tt, _ := quickFixture(t)
	a.card = &commitCard{repo: a.repo.Path, tree: "/elsewhere", title: "x"}
	tt.Frame()
	if tt.HasText("Committed") {
		t.Fatal("a card of another worktree shown")
	}
	a.card = &commitCard{repo: a.repo.Path, tree: a.selected, title: "x"}
	a.selectTree(a.selected)
	if a.card != nil {
		t.Fatal("switching worktree kept the card")
	}
}

// KIZ-QA-011: no spinner while the desktop asks for less motion.
func TestReduceMotionHasNoSpinner(t *testing.T) {
	a, _, _ := closeFixture(t)
	tt := ui.NewTesterWith(a.view, 1180, 780, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	a.busy, a.operation = true, "Git push · origin…"
	tt.Frame()
	if !tt.HasText("Pushing…") {
		t.Fatal("no status text while pushing")
	}

	tt.Advance(300 * time.Millisecond)
	tt.Frame()
	if tt.FramePending() {
		t.Error("frames keep coming under ReduceMotion")
	}

}

// hasExact is HasText for a whole text: the status bar says "Copied <path>".
func hasExact(tt *ui.Tester, s string) bool {
	for _, t := range tt.Texts() {
		if t == s {
			return true
		}
	}
	return false
}

// KIZ-QA-005: holding Primary+Enter is one press, and its repeats after
// the commit do not complain about the now empty summary.
func TestHeldPrimaryEnterCommitsOnce(t *testing.T) {
	a, h, tt, _ := quickFixture(t)
	editFile(t, a, h, tt, "a.txt")
	a.summary = "Add a"
	tt.Frame()
	tt.Key(ui.Cmd, ui.KeyEnter)
	tt.KeyRepeat(ui.Cmd, ui.KeyEnter)
	await(t, a, h)
	tt.Frame()
	tt.KeyRepeat(ui.Cmd, ui.KeyEnter)
	if a.busy || a.errorMessage || a.card == nil {
		t.Fatalf("after holding: busy %v, %q, card %+v", a.busy, a.message, a.card)
	}
	if n := strings.TrimSpace(testGit(t, a.current().Path, "rev-list", "--count", "HEAD")); n != "2" {
		t.Fatalf("%s commits, want 2", n)
	}
}

// KIZ-QA-008, K4: a refresh (the window does one on focus) keeps the card
// while there is something to push, and drops it once there is not.
func TestCardFollowsRefresh(t *testing.T) {
	a, h, tt, bare := quickFixture(t)
	editFile(t, a, h, tt, "a.txt")
	a.summary = "Add a"
	tt.Frame()
	tt.Key(ui.Cmd, ui.KeyEnter)
	await(t, a, h)
	reload := func() {
		a.refresh()
		await(t, a, h)
		tt.Frame()
	}
	reload()
	if a.card == nil || !tt.HasText("Push origin") {
		t.Fatal("a refresh dropped the card")
	}
	testGit(t, a.current().Path, "push", bare, "main")
	testGit(t, a.current().Path, "fetch", "origin")
	reload()
	if a.card != nil {
		t.Fatal("the card stayed after a push from elsewhere")
	}
}

// KIZ-QA-008: the card's action in every state of the branch.
func TestCardAction(t *testing.T) {
	a, _, tt, _ := quickFixture(t)
	for _, tc := range []struct {
		name, remote, upstream string
		ahead, behind          int
		detached               bool
		action                 string
		kept                   bool
	}{
		{"ahead", "origin", "origin/main", 1, 0, false, "push", true},
		{"ahead and behind", "origin", "origin/main", 1, 2, false, "pull", true},
		{"no upstream", "origin", "", 0, 0, false, "push", true},
		{"no remote", "", "", 0, 0, false, "", true},
		{"detached", "origin", "", 0, 0, true, "", true},
		{"pushed", "origin", "origin/main", 0, 0, false, "", false},
		{"pushed, then behind", "origin", "origin/main", 0, 2, false, "pull", false},
	} {
		w := a.current()
		w.Upstream, w.Ahead, w.Behind, w.Detached = tc.upstream, tc.ahead, tc.behind, tc.detached
		a.remote = tc.remote
		a.card = &commitCard{repo: a.repo.Path, tree: a.selected, title: "x"}
		if got := a.cardAction(); got != tc.action {
			t.Errorf("%s: action %q, want %q", tc.name, got, tc.action)
		}
		a.syncCard()
		if (a.card != nil) != tc.kept {
			t.Errorf("%s: card kept %v, want %v", tc.name, a.card != nil, tc.kept)
		}
		if a.card == nil {
			continue
		}
		// Only a card without an action goes as the next message begins.
		a.description = ""
		tt.Frame()
		if err := tt.Click("Commit description"); err != nil {
			t.Fatal(err)
		}
		tt.Type("n")
		tt.Frame()
		if (a.card != nil) != (tc.action != "") {
			t.Errorf("%s: card %v after typing", tc.name, a.card != nil)
		}
	}
}

// KIZ-QA-003: of two Copy path buttons, only the clicked one says Copied.
func TestOnlyClickedCopyButtonIsMarked(t *testing.T) {
	a, _, tt := closeFixture(t)
	count := func() (n int) {
		for _, s := range tt.Texts() {
			if s == "Copied" {
				n++
			}
		}
		return n
	}
	for _, id := range []string{"empty", "status"} {
		a.copyMarked(id, a.current().Path)
		tt.Frame()
		if n := count(); n != 1 {
			t.Errorf("%s: %d buttons say Copied, want 1", id, n)
		}
	}
}

// KIZ-QA-011: a held button changes size only where motion is welcome.
func TestPressRespectsReduceMotion(t *testing.T) {
	for _, reduce := range []bool{false, true} {
		var pressed bool
		tt := ui.NewTesterWith(func(c *ui.Context) {
			b := ui.ButtonBase(c).Size(100, 40).Label("b").Background(ui.RGBA(255, 0, 0, 255))
			pressed = b.Pressed()
			pressable(c, b)
		}, 200, 100, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: reduce}})
		tt.Frame()
		r, _ := tt.Find("b")
		x, y := int(r.X), int(r.Y+r.H/2)
		before := tt.Image().RGBAAt(x, y)
		tt.Press(r.X+r.W/2, r.Y+r.H/2)
		tt.Frame()
		tt.Advance(300 * time.Millisecond)
		tt.Frame()
		if !pressed {
			t.Fatal("not pressed")
		}
		if same := tt.Image().RGBAAt(x, y) == before; same != reduce {
			t.Errorf("reduce motion %v: edge unchanged %v", reduce, same)
		}
	}
}
