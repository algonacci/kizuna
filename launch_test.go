package main

import (
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

func TestOwnAppsComeFirst(t *testing.T) {
	if tomori[0].command != "tomori" || !tomori[0].own || editors[0].command != "recode" || !editors[0].own {
		t.Fatal("Tomori and Recode are not first")
	}
	// Built with "/" so the fake Linux PATH looks the same on every host.
	onPath := func(name string) (string, error) { return "/usr/bin/" + name, nil }
	offPath := func(string) (string, error) { return "", errors.New("not found") }
	install := func(path string, mode os.FileMode) string {
		t.Helper()
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte("x"), mode); err != nil {
			t.Fatal(err)
		}
		return path
	}
	for _, l := range []launcher{tomori[0], editors[0]} {
		home, local := t.TempDir(), t.TempDir()
		linux := install(filepath.Join(home, ".local", l.command+".app", l.command), 0o755)
		// No executable bits, as on Windows.
		windows := install(filepath.Join(local, "Programs", l.bundle, l.bundle+".exe"), 0o644)
		// NTFS has no executable bits, so a Linux install cannot be faked here.
		if got := findLauncher(l, "linux", home, "", onPath); runtime.GOOS != "windows" && got != linux {
			t.Errorf("%s on Linux: %q, want %q", l.command, got, linux)
		}
		if got := findLauncher(l, "windows", home, local, offPath); got != windows {
			t.Errorf("%s on Windows off PATH: %q, want %q", l.command, got, windows)
		}
		if got := findLauncher(l, "windows", home, local, onPath); got != windows {
			t.Errorf("%s on Windows: %q, want %q", l.command, got, windows)
		}
		if got := findLauncher(l, "windows", home, t.TempDir(), offPath); got != "" {
			t.Errorf("%s is not installed, got %q", l.command, got)
		}
	}
	// Elsewhere on PATH: Tomori is ours, but recode may be GNU's. An empty
	// LOCALAPPDATA must not become a relative path.
	missing := launcher{"tomori-not-installed", "TomoriNotInstalled", true}
	if got := findLauncher(missing, "linux", t.TempDir(), "", onPath); got != "/usr/bin/tomori-not-installed" {
		t.Errorf("PATH fallback: %q", got)
	}
	if _, err := os.Stat("/opt/recode/recode"); err != nil {
		if got := findLauncher(editors[0], "linux", t.TempDir(), "", onPath); got != "" {
			t.Errorf("GNU recode taken as Recode: %q", got)
		}
	}
	if paths := installedPaths(tomori[0], "windows", "", ""); len(paths) != 0 {
		t.Errorf("paths without LOCALAPPDATA: %v", paths)
	}
	// Other editors still come from PATH.
	if got := findLauncher(editors[1], "linux", t.TempDir(), "", onPath); got != "/usr/bin/code" {
		t.Errorf("code: %q", got)
	}
}

func TestBatchShimPrefersRealExe(t *testing.T) {
	root := t.TempDir()
	bin := filepath.Join(root, "bin")
	if err := os.MkdirAll(bin, 0o755); err != nil {
		t.Fatal(err)
	}
	shim := filepath.Join(bin, "code.cmd")
	exe := filepath.Join(root, "Code.exe")
	for _, p := range []string{shim, exe} {
		if err := os.WriteFile(p, nil, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	cmd, err := launchCommand(shim, `C:\a & calc`)
	if err != nil || cmd.Path != exe {
		t.Fatalf("got %v %v, want the exe next to the shim", cmd, err)
	}
	if err := os.Remove(exe); err != nil {
		t.Fatal(err)
	}
	if _, err := launchCommand(shim, `C:\a & calc`); err == nil {
		t.Fatal("a shim must not get a path cmd.exe would split")
	}
	if cmd, err := launchCommand(shim, `C:\plain dir`); err != nil || cmd.Path != shim {
		t.Fatalf("plain path: %v %v", cmd, err)
	}
}