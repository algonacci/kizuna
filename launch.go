package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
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

// openWith starts the first installed launcher on path and reports whether
// one started.
func openWith(list []launcher, path string) bool {
	home, _ := os.UserHomeDir()
	for _, l := range list {
		if runtime.GOOS == "darwin" {
			if l.bundle == "" {
				continue
			}
			if app := macApp(l.bundle); app != "" {
				// -n with --args hands the folder to a fresh process, which
				// Tomori and Recode read from their arguments.
				if exec.Command("/usr/bin/open", "-na", app, "--args", path).Run() == nil {
					return true
				}
			}
			continue
		}
		if binary := findLauncher(l, runtime.GOOS, home, os.Getenv("LOCALAPPDATA"), exec.LookPath); binary != "" && start(exec.Command(binary, path), path) == nil {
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
