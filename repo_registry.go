package main

import (
	"fmt"
	"os"
	"path/filepath"
)

func registeredPath(recentPath string) string {
	if recentPath == "" {
		return ""
	}
	return filepath.Join(filepath.Dir(recentPath), "registered.json")
}

func mergeRepositoryPaths(recent, registered []string) []string {
	paths := make([]string, 0, len(recent)+len(registered))
	seen := make(map[string]bool, cap(paths))
	for _, group := range [][]string{recent, registered} {
		for _, path := range group {
			key := filepath.Clean(path)
			if !seen[key] {
				seen[key] = true
				paths = append(paths, path)
			}
		}
	}
	return paths
}

func registerRepositories(path string, paths []string) ([]bool, error) {
	added := make([]bool, len(paths))
	if len(paths) == 0 {
		return added, nil
	}
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		return nil, err
	}
	// The lock stays beside the registry because replacing the registry changes its inode.
	lock, err := os.OpenFile(path+".lock", os.O_CREATE|os.O_RDWR, 0600)
	if err != nil {
		return nil, err
	}
	defer lock.Close()
	if err := lockRegistry(lock); err != nil {
		return nil, err
	}
	registered, err := readPaths(path)
	if err != nil {
		return nil, fmt.Errorf("read %s: %w", path, err)
	}
	seen := make(map[string]bool, len(registered)+len(paths))
	for _, existing := range registered {
		seen[filepath.Clean(existing)] = true
	}
	before := len(registered)
	for i, path := range paths {
		key := filepath.Clean(path)
		if !seen[key] {
			registered = append(registered, path)
			seen[key], added[i] = true, true
		}
	}
	if len(registered) != before {
		if err := writeJSON(path, registered); err != nil {
			return nil, fmt.Errorf("write %s: %w", path, err)
		}
	}
	return added, nil
}
