package main

import (
	"context"
	"log"
	"os"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/transfer"
	"github.com/egoist/mygo/ui"
)

type desktop struct{ win *mygo.Window }

func (d *desktop) Update(fn func()) { d.win.Update(fn) }
func (d *desktop) PickFolder() (string, error) {
	paths, err := mygo.Dialog.Open(mygo.OpenDialogOptions{Parent: d.win, Title: "Open Git Repository", Directory: true, ShowHiddenFiles: true})
	if len(paths) == 0 {
		return "", err
	}
	return paths[0], err
}
func (d *desktop) Quit()                      { d.win.Close() }
func (d *desktop) SetTheme(mode string)       { mygo.Theme.SetSource(mygo.ThemeSource(mode)) }
func (d *desktop) OpenPath(path string) error { return mygo.Shell.OpenPath(path) }
func (d *desktop) OpenURL(url string) error   { return mygo.Shell.OpenExternal(url) }
func (d *desktop) ShowInFolder(path string)   { mygo.Shell.ShowItemInFolder(path) }
func (d *desktop) CopyText(text string) error {
	return mygo.Clipboard.Write(transfer.TextData(text))
}
func (d *desktop) PickCloneFolder(defaultPath string) (string, error) {
	paths, err := mygo.Dialog.Open(mygo.OpenDialogOptions{Parent: d.win, Title: "Choose Parent Folder for Clone", Directory: true, DefaultPath: defaultPath, ShowHiddenFiles: true})
	if len(paths) == 0 {
		return "", err
	}
	return paths[0], err
}
func (a *app) installMenu() {
	item := func(label, key string, fn func()) *mygo.MenuItem {
		return &mygo.MenuItem{Label: label, Accelerator: key, Click: func(*mygo.MenuItem, *mygo.Window) { a.host.Update(fn) }}
	}
	// Menu items run the catalog's commands, guards included; keyed ones
	// take their accelerator from the catalog too (UI-004).
	cmd := func(label, id string, keyed bool) *mygo.MenuItem {
		m := item(label, "", func() { a.execute(id) })
		if keyed {
			m.Accelerator = a.accelerator(id)
		}
		return m
	}
	mygo.App.SetMenu(mygo.NewMenu([]*mygo.MenuItem{
		{Role: mygo.RoleAppMenu},
		{Label: "File", Submenu: []*mygo.MenuItem{
			cmd("Add Repository…", "add", true),
			cmd("Clone Repository…", "clone", false),
			cmd("New Worktree…", "create", true),
			cmd("Refresh", "refresh", true),
			item("Close", "CmdOrCtrl+W", a.closeInner),
		}},
		{Label: "Repository", Submenu: []*mygo.MenuItem{
			cmd("Commit Selected Files", "commit", false),
			{Type: mygo.MenuItemSeparator},
			cmd("Fetch", "fetch", true),
			cmd("Pull", "pull", true),
			cmd("Push", "push", true),
			{Type: mygo.MenuItemSeparator},
			cmd("Show Changes", "changes", false),
			cmd("Show History", "history", false),
			cmd("Manage Worktrees", "worktrees", false),
			cmd("Copy Path", "copy-path", false),
			cmd("View on Remote", "view-remote", false),
			cmd("Open Folder", "folder", false),
			cmd(openLabel(a.terminalApp, "Terminal"), "terminal", false),
			cmd(openLabel(a.editorApp, "Editor"), "editor", false),
		}},
		{Role: mygo.RoleEditMenu},
		// Not RoleViewMenu: its Reload would take Cmd+R from Refresh. The
		// items without a key have theirs in the view; Commands… shows
		// Primary+K (UI-011), and a second open is a no-op behind the palette.
		{Label: "View", Submenu: []*mygo.MenuItem{
			item("Commands…", "CmdOrCtrl+K", a.openCommands),
			cmd("Filter Worktrees", "find", false),
			cmd("Show or Hide Sidebar", "sidebar", false),
			{Type: mygo.MenuItemSeparator},
			{Role: mygo.RoleToggleFullScreen},
		}},
		{Role: mygo.RoleWindowMenu},
		{Label: "Help", Submenu: []*mygo.MenuItem{cmd("Keyboard Shortcuts", "help", true)}},
	}))
}
func main() {
	if handled, code := runCLI(context.Background(), os.Args[1:], os.Stdout, os.Stderr, recentConfigPath); handled {
		os.Exit(code)
	}
	d := &desktop{}
	a := newApp(d)
	if path, err := recentConfigPath(); err == nil {
		a.configPath = path
		a.recent = existingPaths(readRecent(a.configPath))
		registered, _ := readPaths(registeredPath(a.configPath))
		a.registered = existingPaths(registered)
		s := readSettings(settingsPath(a.configPath))
		a.theme, a.sidebarHidden = s.Theme, s.SidebarHidden
	}
	d.SetTheme(a.theme)
	mygo.App.WhenReady(func() {
		// The toolbar is the title bar on every OS (UI-010, UI-014); the
		// window keeps its size and place between launches.
		d.win = mygo.NewWindow(mygo.WindowOptions{Title: "Kizuna", Width: 1180, Height: 780, MinWidth: 760, MinHeight: 520, TitleBarStyle: mygo.TitleBarHidden, TitleBarHeight: headerHeight, TrafficLightPosition: trafficLights, StateKey: "main", Content: ui.View(a.view)})
		a.installMenu()
		a.appsChanged = a.installMenu
		a.fullScreen = d.win.ToggleFullScreen
		// Every way of closing the window (Cmd/Ctrl+W, its button, Cmd+Q,
		// the window manager) is held here and decided by requestQuit on the
		// UI thread. A session ending cannot be held, so Git commands are
		// cancelled once the window is gone.
		d.win.OnClose(func(e *mygo.CloseEvent) {
			if !a.allowClose {
				e.PreventDefault()
				d.Update(a.requestQuit)
			}
		})
		d.win.OnClosed(func() { a.cancel(); mygo.App.Quit() })
		d.win.OnFocus(func() { d.Update(a.refresh) })
		if len(os.Args) > 1 {
			a.openRepository(os.Args[1])
		} else if paths := a.repositoryPaths(); len(paths) > 0 {
			a.openRepository(paths[0])
		}
	})
	err := mygo.App.Run()
	// Let a cancelled Git remove its lock files: it has at most a few
	// seconds to (stopGently).
	a.cancel()
	a.network.Lock()
	if err != nil {
		log.Fatal(err)
	}
}
