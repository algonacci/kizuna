package main

import (
	"bytes"
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestCLIRegisterAndRefreshRepositoryPicker(t *testing.T) {
	a, host := appFixture(t)
	path := repoFixture(t)
	other := repoFixture(t)
	a.openRepository(path)
	await(t, a, host)

	parent := filepath.Dir(other)
	linked := filepath.Join(parent, "worktree")
	testGit(t, other, "worktree", "add", "-b", "feature", linked)
	plain := filepath.Join(parent, "ordinary folder")
	if err := os.Mkdir(plain, 0700); err != nil {
		t.Fatal(err)
	}
	run := func(wantExit int, args ...string) cliResult {
		t.Helper()
		var stdout, stderr bytes.Buffer
		handled, code := runCLI(context.Background(), args, &stdout, &stderr, func() (string, error) {
			return a.configPath, nil
		})
		if !handled || code != wantExit || stderr.Len() != 0 {
			t.Fatalf("%v: handled=%t code=%d stdout=%s stderr=%s", args, handled, code, &stdout, &stderr)
		}
		var result cliResult
		if err := json.Unmarshal(stdout.Bytes(), &result); err != nil {
			t.Fatalf("%v: %v: %s", args, err, &stdout)
		}
		return result
	}
	result := run(1, "repo", "add", "--json", "--scan", parent, plain)
	if result.Results == nil {
		t.Fatalf("missing add results: %+v", result)
	}
	items := *result.Results
	if len(items) != 3 || items[0].Status != "error" || items[1].Status != "added" ||
		items[2].Status != "already_registered" || items[1].GitDir != items[2].GitDir {
		t.Fatalf("unexpected add results: %+v", items)
	}
	common := items[1].GitDir
	result = run(0, "repo", "list", "--json")
	if result.Repositories == nil || !slices.Equal(*result.Repositories, []string{a.repo.Path, common}) {
		t.Fatalf("unexpected repository list: %+v", result)
	}

	a.refresh()
	await(t, a, host)
	if !slices.Contains(a.repositoryPaths(), common) {
		t.Fatalf("registration didn't appear after refresh: %v", a.repositoryPaths())
	}
	tt := ui.NewTester(a.view, 1180, 780)
	menu(t, tt, "Repository selector", a.repositoryLabel(common))
	await(t, a, host)
	if a.repo.Path != common {
		t.Fatalf("picker opened %q, want %q", a.repo.Path, common)
	}
}

func TestConcurrentRepositoryRegistrations(t *testing.T) {
	path := filepath.Join(t.TempDir(), "registered.json")
	shared := filepath.Join(t.TempDir(), "shared")
	left, right := filepath.Join(t.TempDir(), "left"), filepath.Join(t.TempDir(), "right")
	type registration struct {
		added []bool
		err   error
	}
	results := make(chan registration, 2)
	for _, dir := range []string{left, right} {
		go func() {
			added, err := registerRepositories(path, []string{shared, dir})
			results <- registration{added, err}
		}()
	}
	first, second := <-results, <-results
	if first.err != nil || second.err != nil {
		t.Fatalf("concurrent add: %v, %v", first.err, second.err)
	}
	if first.added[0] == second.added[0] || !first.added[1] || !second.added[1] {
		t.Fatalf("unexpected concurrent results: %v, %v", first.added, second.added)
	}
	registered, err := readPaths(path)
	slices.Sort(registered)
	want := []string{shared, left, right}
	slices.Sort(want)
	if err != nil || !slices.Equal(registered, want) {
		t.Fatalf("registered %v, want %v, err %v", registered, want, err)
	}
}
