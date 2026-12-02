package main

import (
	"fmt"
	"strings"
	"time"

	"github.com/egoist/mygo/ui"
)

// The colours and words of the next step (specification/visual-feedback/):
// blue commits, green pushes, amber pulls.

var (
	fadeIn = ui.ElementTransition{Duration: 140 * time.Millisecond, Enter: &ui.Motion{}}
	// popoverEnter only moves and fades: the rows can be clicked at once.
	popoverEnter = ui.ElementTransition{Colors: true, Duration: 120 * time.Millisecond, Enter: &ui.Motion{Y: -6}}
)

func plural(n int, unit string) string {
	if n == 1 {
		return "1 " + unit
	}
	return fmt.Sprintf("%d %ss", n, unit)
}

// toneOf is the colour of a remote action; a fetch, or none, is neutral.
func toneOf(action string) (t tone, colored bool) {
	switch action {
	case "push":
		return pushTone, true
	case "pull":
		return pullTone, true
	}
	return tone{}, false
}

// remoteResult is the success mark of a remote action, counted from what
// the button shows as it starts. Ahead and behind are counted against the
// upstream, so they say nothing about another remote.
func remoteResult(w worktree, remote, action string) string {
	counted := w.Upstream != "" && w.Remote == remote
	switch {
	case action == "push" && w.Upstream == "":
		return "Published"
	case action == "push" && counted && w.Ahead > 0:
		return "Pushed " + plural(w.Ahead, "commit")
	case action == "pull" && counted && w.Behind > 0:
		return "Pulled " + plural(w.Behind, "commit")
	}
	return remoteDone[action]
}

// cardShown reports whether the commit card shows a remote action now.
func (a *app) cardShown() bool {
	return a.card != nil && a.repo != nil && a.card.repo == a.repo.Path && a.card.tree == a.selected &&
		!a.managing && !a.history.shown && !a.sidebarHidden && a.cardAction() != ""
}

// remoteTone is the action the toolbar's remote section is coloured for,
// "" for neutral, and whether it is solid: of it and the card's button,
// only one is (KIZ-VF-001, KIZ-VF-003).
func (a *app) remoteTone(flashing bool) (action string, solid bool) {
	_, _, _, action, _ = a.remoteState()
	if running := a.runningRemote(); running != "" {
		action = running
	} else if flashing {
		return "", false
	}
	if _, colored := toneOf(action); !colored {
		return "", false
	}
	return action, !a.cardShown()
}

func (a *app) remoteButton(c *ui.Context, width float32) {
	ic, title, detail, action, enabled := a.remoteState()
	label, shown := title, ic
	running := a.runningRemote()
	flashing := running == "" && showing(c, &a.remoteFlash, a.currentKey())
	kind, solid := a.remoteTone(flashing)
	look, _ := toneOf(kind)
	ink, captionInk, iconInk := text, muted, muted
	switch {
	case kind != "" && solid:
		ink, captionInk, iconInk = look.ink, look.ink, look.ink
	case kind != "":
		ink, captionInk, iconInk = look.tintInk, look.tintInk, look.tintInk
	}
	spinning := running != ""
	switch {
	case running != "":
		title = remoteDoing[running]
		switch running {
		case "push":
			shown = icPush
		case "pull":
			shown = icPull
		default:
			shown = icFetch
		}
	case flashing:
		title, shown, iconInk = a.remoteFlash.text, icCheck, green
	case a.fetching != nil && action == "fetch":
		title, spinning = remoteDoing["fetch"], true
	case a.fetching != nil:
		// The button still pushes or pulls: its name stays.
		detail += " · " + remoteDoing["fetch"]
	}

	b := ui.ButtonBase(c).Width(width).Shrink(1).MinWidth(96).FillHeight().Padding(0, 14).Gap(10).Justify(ui.Start).
		Label(label).Tooltip(a.remoteTooltip(title)).Disabled(!enabled).DimDisabled(false).TextColor(ink).Transition(hoverFade).BorderWidth(0, 1, 0, 0).BorderColor(softLine)
	hovered, held := enabled && b.Hovered(), enabled && b.Pressed()
	switch {
	case kind != "" && solid && held:
		b.Background(look.press)
	case kind != "" && solid && hovered:
		b.Background(look.hover)
	case kind != "" && solid:
		b.Background(look.bg)
	case kind != "" && hovered:
		b.Background(look.tintHover)
	case kind != "":
		b.Background(look.tint)
	case hovered:
		b.Background(softLine)
	}
	// Reading the repository again takes a moment, on every focus: dimming
	// for it would only flicker.
	if !enabled && running == "" && (a.operation != "" || action == "") {
		b.Opacity(0.45)
	}
	pressable(c, b)
	b.OnClick(func() { a.remoteAction(action) }).Children(func() {
		c.Key("remote-icon:" + title)
		ui.Box(c).Shrink(0).Transition(fadeIn).Children(func() {
			if spinning {
				busyIcon(c, shown, 16, iconInk)
			} else {
				ui.Icon(c, shown).FontSize(16).TextColor(iconInk)
			}
		})
		c.Key("remote-text:" + title)
		ui.Column(c).Grow(1).Basis(0).MinWidth(0).Gap(2).Transition(fadeIn).Children(func() {
			ui.Text(c, detail).FontSize(10.5).TextColor(captionInk).SingleLine().FillWidth()
			ui.Text(c, title).FontSize(13).FontWeight(600).SingleLine().FillWidth()
		})
	})
}

func (a *app) remoteTooltip(title string) string {
	tip := title
	if w := a.current(); w != nil && w.Upstream != "" {
		tip = fmt.Sprintf("%s · ↑%d ↓%d", w.Upstream, w.Ahead, w.Behind)
	}
	if err := a.fetchError(); err != "" {
		tip += "\nCouldn't fetch: " + err
	}
	return tip
}

// commitWords is what the Commit button says: the step that is missing, or
// the commit it makes, whose branch is cut before its file count.
func (a *app) commitWords(w *worktree, selected int) (main, branch string, ready bool) {
	switch {
	case w.Bare || w.Prunable || w.StatusError != "":
		return a.commitLabel(w), "", false
	case len(w.Changes) == 0:
		return "Nothing to commit", "", false
	case strings.TrimSpace(a.summary) == "":
		return "Write a summary to commit", "", false
	case selected == 0:
		return "Check a file to commit", "", false
	}
	return "Commit " + plural(selected, "file"), strings.TrimPrefix(a.commitLabel(w), "Commit "), true
}

// commitButton is blue only once there is a commit to make. Short of that
// a click tells what is missing, as Primary+Enter does (commitBlock).
func (a *app) commitButton(c *ui.Context, w *worktree, selected int) {
	words, branch, ready := a.commitWords(w, selected)
	committing := a.operation == "Committing selected files…"
	off := a.busy || w.Bare || w.Prunable || w.StatusError != "" || len(w.Changes) == 0
	b := ui.ButtonBase(c).FillWidth().Height(controlHeight).Shrink(0).Padding(0, 10).Radius(radius).Gap(8).Center().
		Label(a.commitLabel(w)).Disabled(off).DimDisabled(false).Transition(hoverFade)
	hovered, held := !off && b.Hovered(), !off && b.Pressed()
	switch {
	case ready || committing:
		b.Background(accent).TextColor(accentText)
		if held {
			b.Background(accentPress)
		} else if hovered {
			b.Background(accentHover)
		}
		if a.operation != "" && !committing {
			b.Opacity(0.45)
		}
	default:
		b.Background(raised).TextColor(muted)
		if hovered {
			b.TextColor(text)
		}
	}
	pressable(c, b).OnClick(a.commitSelected).Children(func() {
		if committing {
			busyIcon(c, icCheck, 13, accentText)
			ui.Text(c, "Committing…").FontWeight(600).SingleLine()
			return
		}
		ui.Row(c).Shrink(1).MinWidth(0).Gap(4).Children(func() {
			c.Key("commit-words:" + words)
			ui.Text(c, words).Transition(countChange).FontWeight(600).SingleLine().Shrink(0)
			if branch != "" {
				c.Key("commit-branch")
				ui.Text(c, branch).FontWeight(600).SingleLine().Shrink(1).MinWidth(0)
			}
		})
		if ready {
			ui.Text(c, ui.ShortcutText(ui.Cmd, ui.KeyEnter)).FontSize(11).SingleLine().Shrink(0)
		}
	})
}
