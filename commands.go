package main

import (
	"runtime"

	"github.com/egoist/mygo/ui"
	cmdui "github.com/egoist/mygo/ui/command"
)

// command is one action. The palette, the native menu, the keyboard and the
// help all read the same catalog, so each guard lives in one place.
type command struct {
	id, label string
	mods      ui.Modifiers
	key       ui.Key // 0: no shortcut
	enabled   bool
	run       func()
}

// hint is the command's key as this OS writes it ("⌘P", "Ctrl+P").
func (cmd command) hint() string {
	if cmd.key == 0 {
		return ""
	}
	return ui.ShortcutText(cmd.mods, cmd.key)
}

func (a *app) commands() []command {
	w := a.current()
	idle, repo := !a.busy, a.repo != nil
	remote := idle && w != nil && a.remote != ""
	usable := idle && w != nil && !w.Prunable
	fsMods, fsKey := fullScreenKey()
	return []command{
		{"switch-repo", "Switch repository", ui.Cmd, ui.KeyT, repo, a.openRepoMenu},
		{"switch-branch", "Switch branch or worktree", ui.Cmd | ui.Shift, ui.KeyB, repo, a.openTreeMenu},
		{"add", "Add repository", ui.Cmd, ui.KeyO, idle, a.pickRepository},
		{"clone", "Clone repository", 0, 0, idle, a.startClone},
		{"create", "New worktree", ui.Cmd, ui.KeyN, idle && repo, a.startCreate},
		// execute closes the dropdowns before running a command; commit must not
		// run through one (KIZ-QA-004), so it checks them here.
		{"commit", "Commit selected files", ui.Cmd, ui.KeyEnter, w != nil && idle && !a.repoMenu && !a.treeMenu, a.commitSelected},
		{"refresh", "Refresh", ui.Cmd, ui.KeyR, idle && (repo || a.configPath != ""), a.refresh},
		{"fetch", "Fetch", ui.Cmd | ui.Shift, ui.KeyT, remote, func() { a.remoteAction("fetch") }},
		{"pull", "Pull", ui.Cmd | ui.Shift, ui.KeyP, remote, func() { a.remoteAction("pull") }},
		{"push", "Push", ui.Cmd, ui.KeyP, remote, func() { a.remoteAction("push") }},
		{"changes", "Show changes", 0, 0, repo, a.showChanges},
		{"history", "Show history", 0, 0, repo, a.showHistory},
		{"worktrees", "Manage worktrees", 0, 0, repo, a.showWorktrees},
		{"copy-path", "Copy path", 0, 0, w != nil, a.copyPath},
		{"view-remote", "View on remote", 0, 0, a.remotePage() != "", a.viewRemote},
		{"folder", "Open folder", 0, 0, usable, func() { a.openSelected(openFolder) }},
		{"terminal", openLabel(a.terminalApp, "terminal"), 0, 0, usable && !w.Bare, func() { a.openSelected(openTerminal) }},
		{"editor", openLabel(a.editorApp, "editor"), 0, 0, usable && !w.Bare, func() { a.openSelected(openEditor) }},
		{"find", "Filter worktrees", ui.Cmd, ui.KeyF, a.canFilter(), func() { a.searchInput.Focus() }},
		{"sidebar", "Show or hide the sidebar", ui.Cmd, ui.KeyB, repo, a.toggleSidebar},
		{"fullscreen", "Enter or exit full screen", fsMods, fsKey, true, a.toggleFullScreen},
		{"help", "Keyboard shortcuts", ui.Cmd, ui.KeySlash, true, func() { a.keyboardHelp = true }},
		// Primary+W is closeInner's (close.go); this is the palette's way out.
		{"close", "Close Kizuna", ui.Cmd, ui.KeyW, true, a.requestQuit},
		{"theme.system", "Appearance: System", 0, 0, a.theme != themeSystem, func() { a.setTheme(themeSystem) }},
		{"theme.light", "Appearance: Light", 0, 0, a.theme != themeLight, func() { a.setTheme(themeLight) }},
		{"theme.dark", "Appearance: Dark", 0, 0, a.theme != themeDark, func() { a.setTheme(themeDark) }},
	}
}

// fullScreenKey is the native role's key: Ctrl+Cmd+F on a Mac, F11 elsewhere.
func fullScreenKey() (ui.Modifiers, ui.Key) {
	if runtime.GOOS == "darwin" {
		return ui.Ctrl | ui.Cmd, ui.KeyF
	}
	return 0, ui.KeyF11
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
	return a.palette.Open || a.keyboardHelp || a.confirmQuit || a.allowClose || a.cloning || a.creating || a.removing && a.managing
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
	a.palette.Open = true
}

func (a *app) shortcuts(c *ui.Context) {
	c.OnShortcut(ui.Cmd, ui.KeyK, a.openCommands)
	c.OnShortcut(ui.Cmd, ui.KeyW, a.closeInner)
	for _, cmd := range a.commands() {
		// Primary+W is bound above. On macOS the menu's full screen role
		// has its key; elsewhere the view takes F11.
		if cmd.key == 0 || cmd.id == "close" || (cmd.id == "fullscreen" && runtime.GOOS == "darwin") {
			continue
		}
		c.OnShortcut(cmd.mods, cmd.key, func() {
			// Holding Primary+Enter is one press (KIZ-QA-005).
			if cmd.id == "commit" && c.ShortcutRepeated() {
				return
			}
			a.execute(cmd.id)
		})
	}
}

// paletteDialog is MyGo's command palette over the catalog (UI-003):
// disabled commands stay visible, and the choice runs through execute.
func (a *app) paletteDialog(c *ui.Context) {
	var items []cmdui.Item
	for _, cmd := range a.commands() {
		items = append(items, cmdui.Item{ID: cmd.id, Title: cmd.label,
			Shortcut: cmdui.Shortcut{Mods: cmd.mods, Key: cmd.key}, Disabled: !cmd.enabled})
	}
	if id, ok := cmdui.Palette(c, &a.palette, items); ok {
		a.execute(id)
	}
}

// accelerator is a keyed command's native menu key, "CmdOrCtrl+Shift+P".
func (a *app) accelerator(id string) string {
	for _, cmd := range a.commands() {
		if cmd.id != id || cmd.key == 0 {
			continue
		}
		var name string
		switch {
		case cmd.key >= ui.KeyA && cmd.key <= ui.KeyZ:
			name = string(rune('A' + cmd.key - ui.KeyA))
		case cmd.key == ui.KeySlash:
			name = "/"
		default:
			panic("menu: no accelerator name for " + id)
		}
		s := ""
		if cmd.mods&ui.Cmd != 0 {
			s += "CmdOrCtrl+"
		}
		if cmd.mods&ui.Shift != 0 {
			s += "Shift+"
		}
		return s + name
	}
	panic("menu: " + id + " has no key")
}
