package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
)

// launcher is an app Kizuna can open a worktree in. Tomori and Recode are
// the owner's own MyGo apps and are preferred when installed; they take the
// folder as their first argument, like the editors after them.
type launcher struct {
	command string // Linux and Windows executable name
	bundle  string // macOS application name; the Windows folder and .exe of own apps
	own     bool   // a MyGo app: look where its installers put it first
}

var tomori = []launcher{{"tomori", "Tomori", true}}

// linuxTerminals start in the folder they are run from; they take no folder
// argument. x-terminal-emulator is the Debian/Ubuntu default terminal.
var linuxTerminals = []string{"x-terminal-emulator", "gnome-terminal", "ptyxis", "kgx", "konsole", "xfce4-terminal", "xterm"}

var linuxTerminalNames = map[string]string{
	"x-terminal-emulator": "Terminal", "gnome-terminal": "GNOME Terminal", "ptyxis": "Ptyxis", "kgx": "Console",
	"konsole": "Konsole", "xfce4-terminal": "Xfce Terminal", "xterm": "XTerm",
}

var editors = []launcher{
	{"recode", "Recode", true},
	{"code", "Visual Studio Code", false},
	{"cursor", "Cursor", false},
	{"antigravity", "Antigravity", false},
	{"windsurf", "Windsurf", false},
	{"zed", "Zed", false},
	{"zeditor", "", false},
	{"subl", "Sublime Text", false},
}

// AppNames are the terminal and editor that would be opened now, "" when
// there is none. They are found as OpenTerminal and OpenEditor find them.
func (d *desktop) AppNames() (terminal, editor string) {
	if l, _, ok := firstInstalled(tomori); ok {
		terminal = l.name()
	} else {
		switch runtime.GOOS {
		case "darwin":
			terminal = "Terminal"
		case "windows":
			terminal = "PowerShell"
		default:
			for _, name := range linuxTerminals {
				if _, err := exec.LookPath(name); err == nil {
					terminal = linuxTerminalNames[name]
					break
				}
			}
		}
	}
	if l, _, ok := firstInstalled(editors); ok {
		editor = l.name()
	}
	return terminal, editor
}

// openLabel names the app a button opens, or what kind it is.
func openLabel(app, kind string) string {
	if app == "" {
		app = kind
	}
	return "Open in " + app
}

func (l launcher) name() string {
	if l.bundle == "" {
		return "Zed" // zeditor
	}
	return l.bundle
}

// locate is the launcher's app bundle (macOS) or executable, or "".
func locate(l launcher) string {
	if runtime.GOOS == "darwin" {
		if l.bundle == "" {
			return ""
		}
		return macApp(l.bundle)
	}
	home, _ := os.UserHomeDir()
	return findLauncher(l, runtime.GOOS, home, os.Getenv("LOCALAPPDATA"), exec.LookPath)
}

func firstInstalled(list []launcher) (launcher, string, bool) {
	for _, l := range list {
		if app := locate(l); app != "" {
			return l, app, true
		}
	}
	return launcher{}, "", false
}

func (d *desktop) OpenTerminal(path string) error {
	if openWith(tomori, path) {
		return nil
	}
	switch runtime.GOOS {
	case "darwin":
		return exec.Command("/usr/bin/open", "-a", "Terminal", path).Run()
	case "windows":
		return start(exec.Command("powershell.exe", "-NoExit"), path)
	}
	for _, name := range linuxTerminals {
		if binary, err := exec.LookPath(name); err == nil {
			return start(exec.Command(binary), path)
		}
	}
	return fmt.Errorf("No supported terminal found")
}

func (d *desktop) OpenEditor(path string) error {
	if openWith(editors, path) {
		return nil
	}
	return fmt.Errorf("No code editor found: install Recode, VS Code, Cursor or another editor")
}

// openWith starts the first installed launcher on path, a folder or a
// file, and reports whether one started.
func openWith(list []launcher, path string) bool {
	dir := path
	if !isDir(path) {
		dir = filepath.Dir(path)
	}
	for _, l := range list {
		app := locate(l)
		if app == "" {
			continue
		}
		if runtime.GOOS == "darwin" {
			// -n with --args hands the path to a fresh process, which
			// Tomori and Recode read from their arguments.
			if exec.Command("/usr/bin/open", "-na", app, "--args", path).Run() == nil {
				return true
			}
		} else if cmd, err := launchCommand(app, path); err == nil && start(cmd, dir) == nil {
			return true
		}
	}
	return false
}

func macApp(name string) string {
	home, _ := os.UserHomeDir()
	for _, dir := range []string{"/Applications", filepath.Join(home, "Applications")} {
		if app := filepath.Join(dir, name+".app"); isDir(app) {
			return app
		}
	}
	return ""
}

// installedPaths are where MyGo's installers put an own app: a desktop
// session may lack ~/.local/bin on its PATH, and the Windows installer adds
// nothing to it.
func installedPaths(l launcher, goos, home, localAppData string) []string {
	switch {
	case goos == "linux":
		paths := []string{filepath.Join("/opt", l.command, l.command)}
		if home != "" {
			paths = append([]string{filepath.Join(home, ".local", l.command+".app", l.command)}, paths...)
		}
		return paths
	case goos == "windows" && localAppData != "":
		return []string{filepath.Join(localAppData, "Programs", l.bundle, l.bundle+".exe")}
	}
	return nil
}

func findLauncher(l launcher, goos, home, localAppData string, lookPath func(string) (string, error)) string {
	if l.own {
		for _, path := range installedPaths(l, goos, home, localAppData) {
			if isExecutable(path, goos) {
				return path
			}
		}
		if goos == "linux" && l.command == "recode" {
			return "" // on PATH it can be GNU recode, the charset converter
		}
	}
	if binary, err := lookPath(l.command); err == nil {
		return binary
	}
	return ""
}

// launchCommand runs app on path. On Windows, editors found on PATH are
// often batch shims (VS Code's bin\code.cmd) that cmd.exe would show in a
// console window; the shim starts the GUI editor and exits, so the window
// is only noise.
//
// A shim also hands path to cmd.exe, which parses & | < > ^ % ! itself, so
// the real editor exe next to the shim is preferred, and a path cmd.exe
// would misread is refused rather than run.
func launchCommand(app, path string) (*exec.Cmd, error) {
	ext := strings.ToLower(filepath.Ext(app))
	if ext != ".cmd" && ext != ".bat" {
		return exec.Command(app, path), nil
	}
	if exe := shimTarget(app); exe != "" {
		return exec.Command(exe, path), nil
	}
	if strings.ContainsAny(path, "&|<>^%!\"") {
		return nil, fmt.Errorf("%s cannot open %q: cmd.exe would misread its special characters", filepath.Base(app), path)
	}
	return hideConsole(exec.Command(app, path)), nil
}

// shimTarget finds the GUI exe a batch shim stands for, named like the shim
// in one of its parent folders (VS Code: bin\code.cmd -> ..\Code.exe).
func shimTarget(shim string) string {
	name := strings.TrimSuffix(filepath.Base(shim), filepath.Ext(shim))
	dir := filepath.Dir(shim)
	for range 3 {
		dir = filepath.Dir(dir)
		entries, err := os.ReadDir(dir)
		if err != nil {
			return ""
		}
		for _, e := range entries {
			if !e.IsDir() && strings.EqualFold(e.Name(), name+".exe") {
				return filepath.Join(dir, e.Name())
			}
		}
	}
	return ""
}

func start(cmd *exec.Cmd, dir string) error {
	cmd.Dir = dir
	if err := cmd.Start(); err != nil {
		return err
	}
	go cmd.Wait()
	return nil
}

func isDir(path string) bool {
	info, err := os.Stat(path)
	return err == nil && info.IsDir()
}

// isExecutable: Windows files have no executable bits.
func isExecutable(path, goos string) bool {
	info, err := os.Stat(path)
	return err == nil && info.Mode().IsRegular() && (goos == "windows" || info.Mode()&0o111 != 0)
}
