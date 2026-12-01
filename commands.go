package main

import (
	"runtime"
	"strings"

	"github.com/egoist/mygo/ui"
)

// command is one action. The palette, the native menu, the keyboard and the
// help all read the same catalog, so each guard lives in one place.
type command struct {
	id, label, hint string
	mods            ui.Modifiers
	key             ui.Key // 0: no shortcut in the view
	enabled         bool
	run             func()
}

func (a *app) commands() []command {
	k := primaryKey()
	w := a.current()
	idle, repo := !a.busy, a.repo != nil
	remote := idle && w != nil && a.remote != ""
	usable := idle && w != nil && !w.Prunable
	fullScreenKey := ui.KeyF11
	if runtime.GOOS == "darwin" {
		fullScreenKey = 0 // the View menu's role has the key
	}
	return []command{
		{"add", "Add repository", k + "O", ui.Cmd, ui.KeyO, idle, a.pickRepository},
		{"clone", "Clone repository", "", 0, 0, idle, a.startClone},
		{"create", "New worktree", k + "N", ui.Cmd, ui.KeyN, idle && repo, a.startCreate},
		// execute closes the dropdowns before running a command; commit must not
		// run through one (KIZ-QA-004), so it checks them here.
		{"commit", "Commit selected files", commitHint(), ui.Cmd, ui.KeyEnter, w != nil && idle && !a.repoMenu && !a.treeMenu, a.commitSelected},
		{"refresh", "Refresh", k + "R", ui.Cmd, ui.KeyR, idle && repo, a.refresh},
		{"fetch", "Fetch", k + "Shift+T", ui.Cmd | ui.Shift, ui.KeyT, remote, func() { a.remoteAction("fetch") }},
		{"pull", "Pull", k + "Shift+P", ui.Cmd | ui.Shift, ui.KeyP, remote, func() { a.remoteAction("pull") }},
		{"push", "Push", k + "P", ui.Cmd, ui.KeyP, remote, func() { a.remoteAction("push") }},
		{"changes", "Show changes", "", 0, 0, repo, a.showChanges},
		{"history", "Show history", "", 0, 0, repo, a.showHistory},
		{"worktrees", "Manage worktrees", "", 0, 0, repo, a.showWorktrees},
		{"copy-path", "Copy path", "", 0, 0, w != nil, a.copyPath},
		{"view-remote", "View on remote", "", 0, 0, a.remotePage() != "", a.viewRemote},
		{"folder", "Open folder", "", 0, 0, usable, func() { a.openSelected(openFolder) }},
		{"terminal", openLabel(a.terminalApp, "terminal"), "", 0, 0, usable && !w.Bare, func() { a.openSelected(openTerminal) }},
		{"editor", openLabel(a.editorApp, "editor"), "", 0, 0, usable && !w.Bare, func() { a.openSelected(openEditor) }},
		{"find", "Filter worktrees", k + "F", ui.Cmd, ui.KeyF, a.canFilter(), func() { a.searchInput.Focus() }},
		{"sidebar", "Show or hide the sidebar", k + "B", ui.Cmd, ui.KeyB, repo, func() { a.sidebarHidden = !a.sidebarHidden }},
		{"fullscreen", "Enter or exit full screen", fullScreenHint(), 0, fullScreenKey, true, a.toggleFullScreen},
		{"help", "Keyboard shortcuts", k + "/", ui.Cmd, ui.KeySlash, true, func() { a.keyboardHelp = true }},
		{"close", "Close Kizuna", k + "W", 0, 0, true, a.requestQuit},
	}
}

func fullScreenHint() string {
	if runtime.GOOS == "darwin" {
		return "⌃⌘F"
	}
	return "F11"
}

func (a *app) toggleFullScreen() {
	if a.fullScreen != nil {
		a.fullScreen()
	}
}

// canFilter reports whether the worktree filter is on screen.
func (a *app) canFilter() bool {
	return a.repo != nil && a.managing && !a.sidebarHidden && (len(a.repo.Trees) > 6 || a.search != "")
}

// modal reports whether a dialog is open: commands wait until it closes.
func (a *app) modal() bool {
	return a.palette || a.keyboardHelp || a.confirmQuit || a.allowClose || a.cloning || a.creating || a.removing && a.managing
}

func (a *app) execute(id string) {
	if a.modal() {
		return
	}
	for _, cmd := range a.commands() {
		if cmd.id == id && cmd.enabled {
			a.repoMenu, a.treeMenu = false, false
			cmd.run()
			return
		}
	}
}

func (a *app) openCommands() {
	if a.modal() {
		return
	}
	a.repoMenu, a.treeMenu = false, false
	a.query, a.choice, a.palette = "", 0, true
}

func (a *app) matchingCommands() []command {
	var result []command
	query := strings.ToLower(strings.TrimSpace(a.query))
	for _, cmd := range a.commands() {
		if cmd.enabled && strings.Contains(strings.ToLower(cmd.label), query) {
			result = append(result, cmd)
		}
	}
	return result
}

func (a *app) shortcuts(c *ui.Context) {
	c.OnShortcut(ui.Cmd, ui.KeyK, a.openCommands)
	c.OnShortcut(ui.Cmd, ui.KeyW, a.closeInner)
	for _, cmd := range a.commands() {
		if cmd.key != 0 {
			c.OnShortcut(cmd.mods, cmd.key, func() {
				// Holding Primary+Enter is one press (KIZ-QA-005).
				if cmd.id == "commit" && c.ShortcutRepeated() {
					return
				}
				a.execute(cmd.id)
			})
		}
	}
}

func (a *app) paletteDialog(c *ui.Context) {
	dialog(c, &a.palette, 520, false, func() {
		input := ui.TextInput(c, &a.query).Label("Search commands").Placeholder("Search commands").FillWidth().AutoFocus()
		if input.Changed() {
			a.choice = 0
		}
		matches := a.matchingCommands()
		a.choice = min(a.choice, max(0, len(matches)-1))
		choose := func(id string) { a.palette = false; a.execute(id) }
		input.OnTextKey(func(k ui.TextKey) bool {
			if k.Mods != 0 {
				return false
			}
			switch k.Key {
			case ui.KeyDown:
				a.choice, a.choiceMoved = min(a.choice+1, max(0, len(matches)-1)), true
			case ui.KeyUp:
				a.choice, a.choiceMoved = max(0, a.choice-1), true
			case ui.KeyEnter:
				if len(matches) > 0 {
					choose(matches[a.choice].id)
				}
			default:
				return false
			}
			return true
		})
		_, height := c.Size()
		ui.Scroll(c).FillWidth().MaxHeight(min(380, float32(height)-190)).Children(func() {
			ui.Column(c).FillWidth().Gap(2).Children(func() {
				for i, cmd := range matches {
					c.Key(cmd.id)
					row := ui.Box(c).FillWidth().Radius(6)
					if i == a.choice {
						row.Background(chosen)
						if a.choiceMoved {
							row.ScrollIntoView()
							a.choiceMoved = false
						}
					}
					row.Children(func() {
						menuRow(c, nil, cmd.label, "", cmd.hint, "Run: "+cmd.label, false, true, func() { choose(cmd.id) })
					})
				}
				if len(matches) == 0 {
					ui.Text(c, "No matching commands").FontSize(12).TextColor(muted).Padding(10)
				}
			})
		})
		ui.Text(c, "↑↓ select · Enter run · Esc close").FontSize(11.5).TextColor(faint)
	})
}
