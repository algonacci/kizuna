package main

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
)

func recentConfigPath() (string, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "kizuna", "recent.json"), nil
}

func readRecent(path string) []string {
	recent, _ := readPaths(path)
	return recent
}

func readPaths(path string) ([]string, error) {
	if path == "" {
		return nil, nil
	}
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var paths []string
	if err := json.Unmarshal(data, &paths); err != nil {
		return nil, err
	}
	return paths, nil
}

// existingPaths drops repositories whose folder is gone, so that a moved or
// deleted checkout neither opens at launch nor stays in the picker. Only a
// definite "not exist" drops a path: an unreachable drive keeps its entries.
func existingPaths(paths []string) []string {
	kept := paths[:0:0]
	for _, path := range paths {
		if _, err := os.Stat(path); !errors.Is(err, os.ErrNotExist) {
			kept = append(kept, path)
		}
	}
	return kept
}

func writeRecent(path string, recent []string) error {
	return writeJSON(path, recent)
}

// settings are preferences kept apart from recent.json, whose format (a
// bare list of paths) stays as it is.
type settings struct {
	Theme         string `json:"theme,omitempty"`
	SidebarHidden bool   `json:"sidebarHidden,omitempty"`
}

func settingsPath(recentPath string) string {
	if recentPath == "" {
		return ""
	}
	return filepath.Join(filepath.Dir(recentPath), "settings.json")
}

func readSettings(path string) settings {
	var s settings
	if data, err := os.ReadFile(path); err == nil {
		_ = json.Unmarshal(data, &s)
	}
	switch s.Theme {
	case themeLight, themeDark:
	default:
		s.Theme = themeSystem
	}
	return s
}

func writeSettings(path string, s settings) error { return writeJSON(path, s) }

// writeJSON replaces path atomically.
func writeJSON(path string, value any) error {
	if path == "" {
		return nil
	}
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		return err
	}
	data, err := json.MarshalIndent(value, "", "  ")
	if err != nil {
		return err
	}
	f, err := os.CreateTemp(filepath.Dir(path), "."+filepath.Base(path)+"-*")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	if _, err = f.Write(data); err != nil {
		f.Close()
		return err
	}
	if err = f.Close(); err != nil {
		return err
	}
	return os.Rename(f.Name(), path)
}

const maxRecentRepos = 50

func remember(recent []string, path string) []string {
	result := []string{path}
	for _, p := range recent {
		if p != path && len(result) < maxRecentRepos {
			result = append(result, p)
		}
	}
	return result
}
