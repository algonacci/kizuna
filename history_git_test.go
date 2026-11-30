package main

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func writeRepoFile(t *testing.T, dir, name, text string) {
	t.Helper()
	path := filepath.Join(dir, name)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestHistoryReadsRealGit(t *testing.T) {
	ctx := context.Background()
	dir := repoFixture(t)
	remote := filepath.Join(t.TempDir(), "remote.git")
	testGit(t, dir, "init", "--bare", remote)
	testGit(t, dir, "remote", "add", "origin", remote)

	// No upstream: nothing is marked.
	list, err := loadHistory(ctx, dir, "", historyPage)
	if err != nil || len(list.Commits) != 1 || list.Commits[0].Unpushed || list.More {
		t.Fatalf("no upstream: %+v, %v", list, err)
	}
	testGit(t, dir, "push", "-u", "origin", "main")
	writeRepoFile(t, dir, "catatan baru ü.txt", "satu\n")
	testGit(t, dir, "add", ".")
	testGit(t, dir, "commit", "-m", "Add notes", "-m", "Body line.")
	testGit(t, dir, "mv", "hello.txt", "renamed.txt")
	testGit(t, dir, "commit", "-m", "Rename")
	list, err = loadHistory(ctx, dir, "origin/main", historyPage)
	if err != nil || len(list.Commits) != 3 {
		t.Fatalf("%+v, %v", list, err)
	}
	for i, want := range []struct {
		subject  string
		unpushed bool
	}{{"Rename", true}, {"Add notes", true}, {"Initial commit", false}} {
		c := list.Commits[i]
		if c.Subject != want.subject || c.Unpushed != want.unpushed || c.Author != "Kizuna Test" || len(c.Hash) < 40 || time.Since(c.Time) > time.Hour {
			t.Errorf("commit %d: %+v", i, c)
		}
	}

	d, err := loadCommit(ctx, dir, list.Commits[0].Hash)
	if err != nil || len(d.Files) != 1 || d.Files[0] != (change{"R", "renamed.txt", "hello.txt"}) {
		t.Fatalf("rename: %+v, %v", d, err)
	}
	d, err = loadCommit(ctx, dir, list.Commits[1].Hash)
	if err != nil || d.Message != "Add notes\n\nBody line." || len(d.Files) != 1 || d.Files[0].Path != "catatan baru ü.txt" || d.Files[0].Code != "A" {
		t.Fatalf("notes: %+v, %v", d, err)
	}
	if diff, err := commitFileDiff(ctx, dir, d.Parent, list.Commits[1].Hash, d.Files[0]); err != nil || !strings.Contains(diff, "+satu") {
		t.Fatalf("diff %q, %v", diff, err)
	}
	root := list.Commits[2].Hash
	if d, err = loadCommit(ctx, dir, root); err != nil || len(d.Files) != 1 || d.Files[0].Code != "A" {
		t.Fatalf("root: %+v, %v", d, err)
	}
	if diff, err := commitFileDiff(ctx, dir, d.Parent, root, d.Files[0]); err != nil || !strings.Contains(diff, "+hello") {
		t.Fatalf("root diff %q, %v", diff, err)
	}

	// Paging.
	if list, err = loadHistory(ctx, dir, "origin/main", 2); err != nil || len(list.Commits) != 2 || !list.More {
		t.Fatalf("page: %+v, %v", list, err)
	}
}

// A merge is compared with its first parent: what it brought in.
func TestHistoryMergeUsesFirstParent(t *testing.T) {
	ctx := context.Background()
	dir := repoFixture(t)
	testGit(t, dir, "checkout", "-b", "side")
	writeRepoFile(t, dir, "side.txt", "side\n")
	testGit(t, dir, "add", ".")
	testGit(t, dir, "commit", "-m", "Side")
	testGit(t, dir, "checkout", "main")
	writeRepoFile(t, dir, "main.txt", "main\n")
	testGit(t, dir, "add", ".")
	testGit(t, dir, "commit", "-m", "Main")
	testGit(t, dir, "merge", "--no-ff", "-m", "Merge side", "side")
	list, err := loadHistory(ctx, dir, "", historyPage)
	if err != nil || list.Commits[0].Subject != "Merge side" {
		t.Fatalf("%+v, %v", list, err)
	}
	d, err := loadCommit(ctx, dir, list.Commits[0].Hash)
	if err != nil || len(d.Files) != 1 || d.Files[0].Path != "side.txt" {
		t.Fatalf("%+v, %v", d, err)
	}
}

func TestHistoryWithoutCommitsAndBroken(t *testing.T) {
	ctx := context.Background()
	dir := t.TempDir()
	testGit(t, dir, "init", "-b", "main")
	if list, err := loadHistory(ctx, dir, "", historyPage); err != nil || len(list.Commits) != 0 {
		t.Fatalf("no commits: %+v, %v", list, err)
	}
	if _, err := loadHistory(ctx, t.TempDir(), "", historyPage); err == nil {
		t.Fatal("not a repository, yet no error")
	}
}

// KIZ-GHD-001: reading history leaves the repository as it was.
func TestHistoryChangesNothing(t *testing.T) {
	ctx := context.Background()
	dir := repoFixture(t)
	writeRepoFile(t, dir, "staged.txt", "staged\n")
	testGit(t, dir, "add", "staged.txt")
	writeRepoFile(t, dir, "hello.txt", "changed\n")
	writeRepoFile(t, dir, "new.txt", "untracked\n")
	state := func() string {
		index, err := os.ReadFile(filepath.Join(dir, ".git", "index"))
		if err != nil {
			t.Fatal(err)
		}
		config, _ := os.ReadFile(filepath.Join(dir, ".git", "config"))
		return fmt.Sprintf("%x|%s|%s|%s", index, config, testGit(t, dir, "--no-optional-locks", "status", "--porcelain"), testGit(t, dir, "for-each-ref"))
	}
	before := state()
	list, err := loadHistory(ctx, dir, "", historyPage)
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range list.Commits {
		d, err := loadCommit(ctx, dir, c.Hash)
		if err != nil {
			t.Fatal(err)
		}
		for _, f := range d.Files {
			if _, err := commitFileDiff(ctx, dir, d.Parent, c.Hash, f); err != nil {
				t.Fatal(err)
			}
		}
	}
	lastFetched(filepath.Join(dir, ".git"))
	if after := state(); after != before {
		t.Fatalf("history changed the repository:\n%s\n%s", before, after)
	}
}

func TestLastFetchedAcrossWorktrees(t *testing.T) {
	common := filepath.Join(t.TempDir(), "odd [name]", ".git")
	now := time.Now().Truncate(time.Second)
	if !lastFetched(common).IsZero() || fetchedLabel(time.Time{}, now) != "Never fetched" {
		t.Fatal("never fetched")
	}
	set := func(name, text string, at time.Time) {
		writeRepoFile(t, common, name, text)
		if err := os.Chtimes(filepath.Join(common, name), at, at); err != nil {
			t.Fatal(err)
		}
	}
	set("FETCH_HEAD", "x", now.Add(-time.Hour))
	set("worktrees/a/FETCH_HEAD", "x", now.Add(-5*time.Minute))
	set("worktrees/b/FETCH_HEAD", "", now) // a failed fetch
	if got := lastFetched(common); !got.Equal(now.Add(-5 * time.Minute)) {
		t.Fatalf("%v", got)
	}
	for ago, want := range map[time.Duration]string{0: "just now", time.Minute: "1 minute ago", 5 * time.Minute: "5 minutes ago", 3 * time.Hour: "3 hours ago", 48 * time.Hour: "2 days ago"} {
		if got := fetchedLabel(now.Add(-ago), now); got != "Last fetched "+want {
			t.Errorf("%v: %q", ago, got)
		}
	}
}
