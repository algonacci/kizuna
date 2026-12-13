package main

import (
	"path/filepath"
	"reflect"
	"testing"
)

func TestExistingPathsDropsOnlyMissingFolders(t *testing.T) {
	kept := t.TempDir()
	gone := filepath.Join(t.TempDir(), "moved", ".git")
	input := []string{gone, kept}
	if got := existingPaths(input); !reflect.DeepEqual(got, []string{kept}) {
		t.Fatalf("existingPaths = %v", got)
	}
	if input[0] != gone {
		t.Fatal("existingPaths changed its input")
	}
	if got := existingPaths(nil); len(got) != 0 {
		t.Fatalf("existingPaths(nil) = %v", got)
	}
}

// A checkout that was moved away stays out of the picker, and the next
// successful open drops it from recent.json.
func TestLoadForgetsMovedRepositories(t *testing.T) {
	a, h := appFixture(t)
	repo := repoFixture(t)
	gone := filepath.Join(t.TempDir(), "gateway-worker", ".git")
	if err := writeRecent(a.configPath, []string{gone}); err != nil {
		t.Fatal(err)
	}
	if err := writeJSON(registeredPath(a.configPath), []string{filepath.Join(t.TempDir(), "old", ".git")}); err != nil {
		t.Fatal(err)
	}
	a.recent = existingPaths(readRecent(a.configPath))
	if len(a.repositoryPaths()) != 0 {
		t.Fatalf("missing paths listed: %v", a.repositoryPaths())
	}
	a.recent = []string{gone} // as an older build would have kept it
	a.openRepository(repo)
	await(t, a, h)
	if a.errorMessage {
		t.Fatal(a.message)
	}
	for _, path := range append(readRecent(a.configPath), a.repositoryPaths()...) {
		if path != a.repo.Path {
			t.Fatalf("moved repository kept: %v / %v", readRecent(a.configPath), a.repositoryPaths())
		}
	}
}
