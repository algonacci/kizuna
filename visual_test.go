package main

import (
	"math"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

func contrast(a, b ui.Color) float64 {
	lum := func(c ui.Color) float64 {
		f := func(v uint8) float64 {
			x := float64(v) / 255
			if x <= 0.04045 {
				return x / 12.92
			}
			return math.Pow((x+0.055)/1.055, 2.4)
		}
		return 0.2126*f(c.R) + 0.7152*f(c.G) + 0.0722*f(c.B)
	}
	x, y := lum(a), lum(b)
	return (max(x, y) + 0.05) / (min(x, y) + 0.05)
}

// KIZ-VF-002: every text colour on every background it is drawn on.
func TestContrast(t *testing.T) {
	t.Cleanup(func() { usePalette(darkPalette) })
	for name, p := range map[string]palette{"dark": darkPalette, "light": lightPalette} {
		usePalette(p)
		check := func(what string, ink ui.Color, on ...ui.Color) {
			t.Helper()
			for i, bg := range on {
				if got := contrast(ink.Over(bg), bg); got < 4.5 {
					t.Errorf("%s: %s on background %d: %.2f", name, what, i, got)
				}
			}
		}
		rows := []ui.Color{panel, surface, canvas, raised, softLine, chosen.Over(panel), chosen.Over(surface)}
		check("text", text, append(rows, addBg, delBg, pressed)...)
		check("muted", muted, append(rows, addBg, delBg, hunkBg, pressed)...)
		check("faint", faint, panel, surface, canvas)
		check("accentInk", accentInk, append(rows, hunkBg)...)
		check("green", green, append(rows, addBg)...)
		check("amber", amber, rows...)
		check("red", red, append(rows, delBg, pressed)...)
		check("accentText", accentText, accent, accentHover, accentPress)
		for _, look := range []tone{pushTone, pullTone} {
			check("solid", look.ink, look.bg, look.hover, look.press)
			check("tint", look.tintInk, look.tint, look.tintHover)
		}
	}
}

// KIZ-VF-001, KIZ-VF-003: the colour goes with the action, and only one of
// the toolbar and the card is solid.
func TestRemoteTone(t *testing.T) {
	a, _, tt, _ := quickFixture(t)
	w := a.current()
	for _, tc := range []struct {
		name, upstream string
		ahead, behind  int
		detached       bool
		remote, kind   string
	}{
		{"push", "origin/main", 2, 0, false, "origin", "push"},
		{"publish", "", 0, 0, false, "origin", "push"},
		{"pull", "origin/main", 0, 3, false, "origin", "pull"},
		{"diverged", "origin/main", 1, 3, false, "origin", "pull"},
		{"up to date", "origin/main", 0, 0, false, "origin", ""},
		{"detached", "", 0, 0, true, "origin", ""},
		{"no remote", "", 0, 0, false, "", ""},
	} {
		w.Upstream, w.Ahead, w.Behind, w.Detached, a.remote = tc.upstream, tc.ahead, tc.behind, tc.detached, tc.remote
		a.card = nil
		if kind, solid := a.remoteTone(false); kind != tc.kind || solid != (tc.kind != "") {
			t.Errorf("%s: %q solid %v", tc.name, kind, solid)
		}
		if kind, _ := a.remoteTone(true); kind != "" {
			t.Errorf("%s: coloured %q under its success mark", tc.name, kind)
		}
		a.card = &commitCard{repo: a.repo.Path, tree: a.selected, title: "x"}
		if kind, solid := a.remoteTone(false); kind != tc.kind || solid {
			t.Errorf("%s with the card: %q solid %v", tc.name, kind, solid)
		}
		// A card that is not on screen leaves the toolbar solid.
		a.history.shown = true
		if _, solid := a.remoteTone(false); solid != (tc.kind != "") {
			t.Errorf("%s with the card hidden: solid %v", tc.name, solid)
		}
		a.history.shown = false
	}
	a.card = nil
	w.Upstream, w.Ahead, w.Behind, w.Detached, a.remote = "origin/main", 0, 2, false, "origin"
	a.busy, a.operation = true, "Git push · origin…"
	if kind, solid := a.remoteTone(true); kind != "push" || !solid {
		t.Errorf("while pushing: %q solid %v", kind, solid)
	}
	a.busy, a.operation = false, ""

	// The pixels follow: the toolbar's background is the tone's.
	a.theme = themeDark
	bg := func() ui.Color {
		tt.Frame()
		tt.Advance(time.Second)
		tt.Frame()
		r, ok := tt.Find("Pull origin")
		if !ok {
			t.Fatal("no remote button")
		}
		px := tt.Image().RGBAAt(int(r.X+r.W-8), int(r.Y+4))
		return ui.RGB(px.R, px.G, px.B)
	}
	if got := bg(); got != pullTone.bg {
		t.Errorf("solid background %v, want %v", got, pullTone.bg)
	}
	// Neither running nor a moment's reading fades it, though both
	// disable it.
	for _, operation := range []string{"Git pull · origin…", ""} {
		a.busy, a.operation = true, operation
		if got := bg(); got != pullTone.bg {
			t.Errorf("busy with %q: background %v, want %v", operation, got, pullTone.bg)
		}
	}
	a.busy, a.operation = false, ""
}

// KIZ-VF-009
func TestRemoteWords(t *testing.T) {
	for _, tc := range []struct {
		w            worktree
		remote, what string
		want         string
	}{
		{worktree{Upstream: "o/m", Remote: "o", Ahead: 1}, "o", "push", "Pushed 1 commit"},
		{worktree{Upstream: "o/m", Remote: "o", Ahead: 2}, "o", "push", "Pushed 2 commits"},
		{worktree{Upstream: "o/m", Remote: "o"}, "o", "push", "Pushed"},
		{worktree{Upstream: "o/m", Remote: "o", Ahead: 2}, "other", "push", "Pushed"},
		{worktree{}, "o", "push", "Published"},
		{worktree{Upstream: "o/m", Remote: "o", Behind: 1}, "o", "pull", "Pulled 1 commit"},
		{worktree{Upstream: "o/m", Remote: "o", Behind: 3}, "o", "pull", "Pulled 3 commits"},
		{worktree{Upstream: "o/m", Remote: "o"}, "o", "pull", "Pulled"},
		{worktree{Upstream: "o/m", Remote: "o", Behind: 3}, "o", "fetch", "Fetched"},
	} {
		if got := remoteResult(tc.w, tc.remote, tc.what); got != tc.want {
			t.Errorf("%+v %s %s: %q want %q", tc.w, tc.remote, tc.what, got, tc.want)
		}
	}
	a, _, _, _ := quickFixture(t)
	if a.message != "1 worktree · up to date" {
		t.Errorf("status %q", a.message)
	}
	w := a.current()
	for _, tc := range []struct {
		ahead, behind int
		want          string
	}{{1, 0, "1 commit to push"}, {2, 0, "2 commits to push"}, {0, 1, "1 commit behind"}, {1, 3, "3 commits behind · 1 ahead"}} {
		w.Ahead, w.Behind = tc.ahead, tc.behind
		if _, _, detail, _, _ := a.remoteState(); detail != tc.want {
			t.Errorf("detail %q want %q", detail, tc.want)
		}
	}
}

func TestCommitButtonSaysWhatIsMissing(t *testing.T) {
	a, h, tt, _ := quickFixture(t)
	if !hasExact(tt, "Nothing to commit") {
		t.Fatalf("no changes: %q", tt.Texts())
	}
	editFile(t, a, h, tt, "a.txt")
	if !hasExact(tt, "Write a summary to commit") {
		t.Fatalf("no summary: %q", tt.Texts())
	}
	// A click explains, and goes to the summary, without committing.
	click(t, tt, "Commit to main")
	if a.busy || a.message != "Write a summary first" || !tt.Focused("Commit summary") {
		t.Fatalf("busy %v message %q", a.busy, a.message)
	}
	a.summary, a.checked = "Add", map[string]bool{}
	tt.Frame()
	if !hasExact(tt, "Check a file to commit") {
		t.Fatalf("no file: %q", tt.Texts())
	}
	click(t, tt, "Commit to main")
	if a.busy || a.message != "Check at least one file" {
		t.Fatalf("busy %v message %q", a.busy, a.message)
	}
	a.checked["a.txt"] = true
	tt.Frame()
	if !hasExact(tt, "Commit 1 file") || !hasExact(tt, "to main") {
		t.Fatalf("ready: %q", tt.Texts())
	}
	editFile(t, a, h, tt, "b.txt")
	if !hasExact(tt, "Commit 2 files") {
		t.Fatalf("two files: %q", tt.Texts())
	}

	// In the smallest window a long branch gives way, the count does not.
	a.current().Branch = strings.Repeat("long-", 8)
	small := ui.NewTester(a.view, 760, 520)
	small.Frame()
	count, ok := small.Find("Commit 2 files")
	button, found := small.Find(a.commitLabel(a.current()))
	if ok && found && (count.X < button.X || count.X+count.W > button.X+button.W) {
		t.Errorf("count %+v leaves the button %+v", count, button)
	}
	if !hasExact(small, "Commit 2 files") {
		t.Error("the count is not shown")
	}
}

// KIZ-QA-011, KIZ-QA-012: nothing keeps moving once a change has settled.
func TestNewFeedbackSettles(t *testing.T) {
	for _, reduce := range []bool{false, true} {
		a, _, _, _ := quickFixture(t)
		tt := ui.NewTesterWith(a.view, 1180, 780, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: reduce}})
		tt.Frame()
		for _, change := range []func(){
			func() { a.current().Ahead = 2 },
			func() { a.card = &commitCard{repo: a.repo.Path, tree: a.selected, title: "x"} },
			func() { a.showHistory() },
			func() { a.showChanges(); a.repoMenu = true },
			func() { a.repoMenu = false; a.startClone(); a.cloneStage, a.clonePercent = "Connecting…", -1 },
			func() { a.cloneStage, a.clonePercent = "Receiving objects", 42 },
			func() { a.cloneStage, a.cloneErr = "", "failed" },
		} {
			change()
			tt.Frame()
			tt.Advance(time.Second)
			tt.Frame()
			tt.Advance(time.Second)
			tt.Frame()
			// The focused input's caret blinks: it is not ours.
			if tt.FramePending() && !a.cloning && !a.repoMenu && !a.treeMenu {
				t.Errorf("reduce %v: frames keep coming", reduce)
			}
		}
	}
}
