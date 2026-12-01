package main

import (
	"runtime"
	"strings"
	"time"

	"github.com/egoist/mygo/ui"
)

// Quick actions and their feedback (specification/quick-actions/).

var remoteDone = map[string]string{"fetch": "Fetched", "pull": "Pulled", "push": "Pushed"}
var remoteDoing = map[string]string{"fetch": "Fetching…", "pull": "Pulling…", "push": "Pushing…"}

// runningRemote is the remote action in flight, from its operation label.
func (a *app) runningRemote() string {
	if f := strings.Fields(a.operation); len(f) > 1 && f[0] == "Git" {
		return f[1]
	}
	return ""
}

// flashFor is how long a success mark ("Copied", "Pushed") stays.
const flashFor = 1500 * time.Millisecond

// flash is a success mark bound to what it is about: key names the repo,
// worktree and, for a copy, the path copied. at is stamped by the first
// frame that shows it, so it lasts flashFor on the view's clock.
type flash struct {
	key, text string
	at        time.Time
}

// commitCard follows a commit made in Kizuna, in one repo and worktree.
type commitCard struct {
	repo, tree, title string
}

// cardAction is the card's remote action: the toolbar's, unless that only
// fetches, which a commit does not need.
func (a *app) cardAction() string {
	if _, _, _, action, _ := a.remoteState(); action != "fetch" {
		return action
	}
	return ""
}

// syncCard drops the card after a reload once its worktree is no longer
// shown, or has nothing left to push (K4). A refresh alone keeps it: the
// window refreshes whenever it regains focus.
func (a *app) syncCard() {
	if a.card == nil {
		return
	}
	w := a.current()
	if w == nil || a.card.repo != a.repo.Path || a.card.tree != a.selected ||
		a.remote != "" && !w.Detached && w.Upstream != "" && w.Ahead == 0 {
		a.card = nil
	}
}

// messageTyped ends a card without an action: the next message has begun.
func (a *app) messageTyped() {
	if a.card != nil && a.cardAction() == "" {
		a.card = nil
	}
}

func treeKey(repo, tree string) string { return repo + "\x00" + tree }

func (a *app) currentKey() string {
	if a.repo == nil {
		return ""
	}
	return treeKey(a.repo.Path, a.selected)
}

// showing reports whether f is shown now, and asks for the frame that
// hides it.
func showing(c *ui.Context, f *flash, key string) bool {
	if f.text == "" || f.key != key {
		return false
	}
	now := c.Now()
	if f.at.IsZero() {
		f.at = now
	}
	left := flashFor - now.Sub(f.at)
	if left <= 0 {
		*f = flash{}
		return false
	}
	c.After(left)
	return true
}

// commitBlock is the one check behind the Commit button, Primary+Enter,
// the native menu and the palette. reason is shown to the owner; it is ""
// when the form is not there to commit from at all (KIZ-QA-004).
func (a *app) commitBlock() (ok bool, reason string) {
	w := a.current()
	if w == nil || a.busy || a.managing || a.history.shown || a.sidebarHidden ||
		a.modal() || a.repoMenu || a.treeMenu {
		return false, ""
	}
	if w.Bare || w.Prunable || w.StatusError != "" {
		return false, ""
	}
	if strings.TrimSpace(a.summary) == "" {
		return false, "Write a summary first"
	}
	if len(a.selectedChanges()) == 0 {
		return false, "Check at least one file"
	}
	return true, ""
}

func commitHint() string {
	if runtime.GOOS == "darwin" {
		return "⌘↵"
	}
	return "Ctrl+Enter"
}

// pressable shrinks a button a little while it is held (K5), and not at
// all when the desktop asks for less motion.
func pressable(c *ui.Context, b ui.Element) ui.Element {
	if c.Preferences().ReduceMotion {
		return b
	}
	target := float32(1)
	if b.Pressed() {
		target = 0.97
	}
	s := b.Animate("press", target, 100*time.Millisecond)
	return b.Scale(s, s)
}

// busyIcon is a spinner, or a still icon when the desktop asks for less
// motion: ui.Spinner keeps turning then (MyGo v0.10.0).
func busyIcon(c *ui.Context, still *ui.SVG, size float32, color ui.Color) {
	if c.Preferences().ReduceMotion {
		ui.Icon(c, still).FontSize(size).TextColor(color).Shrink(0)
		return
	}
	ui.Spinner(c).Size(size, size).TextColor(color).Shrink(0)
}

var cardEnter = ui.ElementTransition{Duration: 180 * time.Millisecond, Enter: &ui.Motion{Y: 6}, Exit: &ui.Motion{Y: -4}}

// rowExit lets a committed file leave the list softly; its colors fade
// as hoverFade's.
var rowExit = ui.ElementTransition{Colors: true, Duration: 160 * time.Millisecond, Exit: &ui.Motion{Collapse: true}}

// countChange fades a tab's new count in.
var countChange = ui.ElementTransition{Duration: 150 * time.Millisecond, Enter: &ui.Motion{Y: -3}}
