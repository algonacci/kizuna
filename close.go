package main

import (
	"strings"

	"github.com/egoist/mygo/ui"
)

// closeInner is Primary+W (and File > Close): it closes the innermost open
// thing — the Clone or New worktree dialog, an open dropdown, the remove
// prompt — as their Cancel buttons (or Esc) do, and otherwise asks to quit. Behind a dialog it
// does nothing; Esc closes dialogs.
func (a *app) closeInner() {
	if a.palette.Open || a.keyboardHelp || a.confirmQuit || a.allowClose {
		return
	}
	switch {
	case a.cloning:
		if !a.busy {
			a.cloning = false
		}
	case a.creating:
		if !a.busy {
			a.creating = false
		}
	case a.repoMenu || a.treeMenu:
		a.repoMenu, a.treeMenu = false, false
	case a.removing && a.managing:
		if !a.busy {
			a.removing = false
		}
	default:
		a.requestQuit()
	}
}

// quitReasons says what quitting now would lose: a Git operation cut off
// mid-way, or a commit message not yet committed.
func (a *app) quitReasons() []string {
	var reasons []string
	if a.operation != "" {
		reasons = append(reasons, "A Git operation is running ("+strings.TrimSuffix(a.operation, "…")+"). Quitting cancels it mid-way; a cancelled commit, push or clone can leave the repository partly changed.")
	}
	if a.repo != nil && strings.TrimSpace(a.summary+a.description) != "" {
		reasons = append(reasons, "The commit message you typed has not been committed and will be lost.")
	}
	return reasons
}

// requestQuit is every way of closing the window (Primary+W with nothing
// left open, the window's close button, Cmd+Q, the window manager): it asks
// first when something would be lost.
func (a *app) requestQuit() {
	if a.allowClose || a.confirmQuit {
		return
	}
	if len(a.quitReasons()) == 0 {
		a.quit()
		return
	}
	a.palette.Open, a.keyboardHelp = false, false
	a.confirmQuit = true
}

// cancelQuit dismisses the quit question and gives the keyboard back to
// the commit message, when that is what was asked about and it is on
// screen; otherwise the focus goes back where the dialog found it.
func (a *app) cancelQuit() {
	a.confirmQuit = false
	if a.repo != nil && !a.managing && !a.history.shown && !a.sidebarHidden && !a.creating && !a.cloning && strings.TrimSpace(a.summary+a.description) != "" {
		a.summaryInput.Focus()
	}
}

// quit closes the window, now that nothing needs asking.
func (a *app) quit() {
	a.confirmQuit = false
	a.allowClose = true
	a.host.Quit()
}

// quitDialog asks with MyGo's alert (UI-005): Cancel holds the focus and
// Enter; quitting is the destructive choice.
func (a *app) quitDialog(c *ui.Context) {
	reasons := a.quitReasons()
	if len(reasons) == 0 {
		reasons = []string{"Nothing is running any more."}
	}
	switch ui.AlertDialogWith(c, &a.confirmQuit, "Quit Kizuna?", strings.Join(reasons, " "),
		ui.AlertButton{Label: "Cancel"}, ui.AlertButton{Label: "Quit Kizuna", Destructive: true}) {
	case 0, ui.AlertDismissed:
		a.cancelQuit()
	case 1:
		a.quit()
	}
}
