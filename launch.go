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
	bundle  string // macOS application name
}

var tomori = []launcher{{"tomori", "Tomori"}}

// linuxTerminals start in the folder they are run from; they take no folder
// argument. x-terminal-emulator is the Debian/Ubuntu default terminal.
var linuxTerminals = []string{"x-terminal-emulator", "gnome-terminal", "ptyxis", "kgx", "konsole", "xfce4-terminal", "xterm"}

var editors = []launcher{
	{"recode", "Recode"},
	{"code", "Visual Studio Code"},
	{"cursor", "Cursor"},
	{"antigravity", "Antigravity"},
	{"windsurf", "Windsurf"},
	{"zed", "Zed"},
	{"zeditor", ""},
	{"subl", "Sublime Text"},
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
		if binary := findCommand(l.command); binary != "" && start(exec.Command(binary, path), path) == nil {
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

// findCommand also looks in the per-user MyGo install folder, since a
// session started from the desktop may lack ~/.local/bin on its PATH.
func findCommand(name string) string {
	if binary, err := exec.LookPath(name); err == nil {
		return binary
	}
	if runtime.GOOS == "linux" {
		home, _ := os.UserHomeDir()
		if binary := filepath.Join(home, ".local", name+".app", name); isExecutable(binary) {
			return binary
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

func isExecutable(path string) bool {
	info, err := os.Stat(path)
	return err == nil && !info.IsDir() && info.Mode()&0o111 != 0
}
