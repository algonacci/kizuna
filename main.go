package main

import (
	"log"
	"os"
	"path/filepath"
	"runtime"

	"github.com/egoist/mygo"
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
	mygo.App.SetMenu(mygo.NewMenu([]*mygo.MenuItem{
		{Role: mygo.RoleAppMenu},
		{Label: "File", Submenu: []*mygo.MenuItem{
			item("Add Repository…", "CmdOrCtrl+O", a.pickRepository),
			item("Clone Repository…", "", a.startClone),
			item("New Worktree…", "CmdOrCtrl+N", a.startCreate),
			item("Refresh", "CmdOrCtrl+R", a.refresh),
			item("Close", "CmdOrCtrl+W", a.closeInner),
		}},
		{Label: "Repository", Submenu: []*mygo.MenuItem{
			item("Fetch", "CmdOrCtrl+Shift+T", func() { a.remoteAction("fetch") }),
			item("Pull", "CmdOrCtrl+Shift+P", func() { a.remoteAction("pull") }),
			item("Push", "CmdOrCtrl+P", func() { a.remoteAction("push") }),
			{Type: mygo.MenuItemSeparator},
			item("Show Changes", "", a.showChanges),
			item("Manage Worktrees", "", a.showWorktrees),
			item("Open Folder", "", func() { a.openSelected(openFolder) }),
			item("Open Terminal", "", func() { a.openSelected(openTerminal) }),
			item("Open in Editor", "", func() { a.openSelected(openEditor) }),
		}},
		{Role: mygo.RoleEditMenu},
		// Not RoleViewMenu: its Reload would take Cmd+R from Refresh.
		{Label: "View", Submenu: []*mygo.MenuItem{{Role: mygo.RoleToggleFullScreen}}},
		{Role: mygo.RoleWindowMenu},
		{Label: "Help", Submenu: []*mygo.MenuItem{item("Keyboard Shortcuts", "CmdOrCtrl+/", func() { a.keyboardHelp = true })}},
	}))
}
func main() {
	d := &desktop{}
	a := newApp(d)
	if dir, err := os.UserConfigDir(); err == nil {
		a.configPath = filepath.Join(dir, "kizuna", "recent.json")
		a.recent = readRecent(a.configPath)
		a.theme = readSettings(settingsPath(a.configPath)).Theme
	}
	d.SetTheme(a.theme)
	mygo.App.WhenReady(func() {
		style := mygo.TitleBarDefault
		if runtime.GOOS == "darwin" {
			style = mygo.TitleBarHidden
		}
		d.win = mygo.NewWindow(mygo.WindowOptions{Title: "Kizuna", Width: 1180, Height: 780, MinWidth: 760, MinHeight: 520, TitleBarStyle: style, TitleBarHeight: 52, Content: ui.View(a.view)})
		a.installMenu()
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
		} else if len(a.recent) > 0 {
			a.openRepository(a.recent[0])
		}
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
