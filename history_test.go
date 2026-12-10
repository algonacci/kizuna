package main

import (
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

// pumpUntil runs queued updates until cond holds.
func pumpUntil(t *testing.T, h *fakeHost, tt *ui.Tester, what string, cond func() bool) {
	t.Helper()
	timer := time.NewTimer(20 * time.Second)
	defer timer.Stop()
	for !cond() {
		select {
		case fn := <-h.queue:
			fn()
		case <-timer.C:
			t.Fatal("timed out waiting for " + what)
		}
	}
	tt.Frame()
}

func rightClick(t *testing.T, tt *ui.Tester, label, item string) {
	t.Helper()
	tt.Frame()
	if err := tt.RightClick(label); err != nil {
		t.Fatalf("right-click %q: %v; have %q", label, err, tt.Texts())
	}
	if err := tt.ChooseMenuItem(item); err != nil {
		t.Fatalf("%q › %q: %v; menu %q", label, item, err, tt.Menu())
	}
	tt.Frame()
}

func TestHistoryTabKeepsCommitAndShowsDiffs(t *testing.T) {
	a, h, tt := closeFixture(t)
	dir := a.current().Path
	writeRepoFile(t, dir, "hello.txt", "hello again\n")
	testGit(t, dir, "commit", "-am", "Second commit", "-m", "Why it changed.")
	writeRepoFile(t, dir, "one.txt", "1\n")
	writeRepoFile(t, dir, "two.txt", "2\n")
	a.refresh()
	await(t, a, h)
	a.summary, a.description, a.checked["two.txt"] = "Draft summary", "Draft body", false

	click(t, tt, "History")
	pumpUntil(t, h, tt, "the diff", func() bool { return strings.Contains(a.history.diff, "+hello again") })
	texts := strings.Join(tt.Texts(), "\n")
	for _, s := range []string{"Second commit", "Why it changed.", "Initial commit", "Kizuna Test", "Not published"} {
		if !strings.Contains(texts, s) {
			t.Errorf("history does not show %q", s)
		}
	}
	// Copying acts on the commit clicked, not the one selected.
	initial := a.history.list.Commits[1]
	if a.history.selected == initial.Hash {
		t.Fatal("the newest commit is not selected")
	}
	rightClick(t, tt, "Commit "+initial.Short+": Initial commit", "Copy SHA")
	if got := h.copied[len(h.copied)-1]; got != initial.Hash {
		t.Errorf("copied %q, want %q", got, initial.Hash)
	}
	click(t, tt, "Commit "+initial.Short+": Initial commit")
	pumpUntil(t, h, tt, "the first commit's diff", func() bool { return strings.Contains(a.history.diff, "+hello\n") })

	// A refresh keeps the commit chosen.
	a.refresh()
	await(t, a, h)
	pumpUntil(t, h, tt, "the refreshed history", func() bool { return !a.history.loading })
	if a.history.selected != initial.Hash || a.history.detail == nil {
		t.Error("a refresh lost the selected commit")
	}
	click(t, tt, "Changes")
	if a.history.shown || a.summary != "Draft summary" || a.description != "Draft body" || a.checked["two.txt"] || !a.checked["one.txt"] {
		t.Errorf("the draft changed: %q %q %v", a.summary, a.description, a.checked)
	}
}

// TestStaleHistoryIsDropped: results for another worktree or commit that
// arrive late never show.
func TestStaleHistoryIsDropped(t *testing.T) {
	a, h, tt := closeFixture(t)
	dir := a.current().Path
	other := filepath.Join(filepath.Dir(dir), "other tree")
	testGit(t, dir, "worktree", "add", "-b", "other", other)
	writeRepoFile(t, other, "other.txt", "other\n")
	testGit(t, other, "add", ".")
	testGit(t, other, "commit", "-m", "Only in other")
	a.refresh()
	await(t, a, h)

	a.showHistory()
	late := <-h.queue // the first worktree's history, not yet applied
	a.selectTree(other)
	late()
	if a.history.loaded || len(a.history.list.Commits) != 0 || a.history.dir != other {
		t.Fatalf("stale history shown: %+v", a.history.list)
	}
	pumpUntil(t, h, tt, "the other history", func() bool { return a.history.loaded })
	if a.history.list.Commits[0].Subject != "Only in other" {
		t.Fatalf("%+v", a.history.list)
	}
	pumpUntil(t, h, tt, "the first detail", func() bool { return a.history.detail != nil && !a.history.diffLoading })

	a.selectCommit(a.history.list.Commits[1].Hash)
	late = <-h.queue // its detail, not yet applied
	a.selectCommit(a.history.list.Commits[0].Hash)
	late()
	if a.history.detail != nil {
		t.Fatal("stale commit detail shown")
	}
	pumpUntil(t, h, tt, "the right detail", func() bool { return a.history.detail != nil })
	if a.history.detail.Files[0].Path != "other.txt" {
		t.Fatalf("%+v", a.history.detail)
	}
}

func TestHistoryLoadsMoreAndMarksUnpushed(t *testing.T) {
	a, h, tt := closeFixture(t)
	dir := a.current().Path
	remote := filepath.Join(t.TempDir(), "remote.git")
	testGit(t, dir, "init", "--bare", remote)
	testGit(t, dir, "remote", "add", "origin", remote)
	testGit(t, dir, "push", "-u", "origin", "main")
	for range historyPage + 5 {
		testGit(t, dir, "commit", "--allow-empty", "-m", "Empty")
	}
	a.refresh()
	await(t, a, h)
	a.showHistory()
	pumpUntil(t, h, tt, "the history", func() bool { return a.history.loaded && a.history.detail != nil })
	if n := len(a.history.list.Commits); n != historyPage || !a.history.list.More {
		t.Fatalf("%d commits, more %v", n, a.history.list.More)
	}
	if !tt.HasText("This commit changes no files.") {
		t.Error("an empty commit is not explained")
	}
	a.loadMoreHistory()
	pumpUntil(t, h, tt, "more history", func() bool { return !a.history.loading })
	commits := a.history.list.Commits
	if len(commits) != historyPage+6 || a.history.list.More {
		t.Fatalf("%d commits, more %v", len(commits), a.history.list.More)
	}
	for i, c := range commits {
		if c.Unpushed != (i < len(commits)-1) {
			t.Fatalf("commit %d (%s) unpushed: %v", i, c.Subject, c.Unpushed)
		}
	}
}

func TestContextMenusActOnWhatWasClicked(t *testing.T) {
	a, h, tt := closeFixture(t)
	h.terminal, h.editor = "Tomori", "Recode"
	rebuilt := 0
	a.appsChanged = func() { rebuilt++ }
	dir := a.current().Path
	other := filepath.Join(filepath.Dir(dir), "pohon ü lain")
	testGit(t, dir, "worktree", "add", "-b", "other", other)
	writeRepoFile(t, dir, "a.txt", "a\n")
	writeRepoFile(t, dir, "sub dir/ü.txt", "u\n")
	testGit(t, dir, "rm", "hello.txt")
	a.refresh()
	await(t, a, h)
	if rebuilt != 1 || a.terminalApp != "Tomori" || a.editorApp != "Recode" {
		t.Fatalf("apps %q %q, menu rebuilt %d times", a.terminalApp, a.editorApp, rebuilt)
	}
	a.selectFile("a.txt")
	row := "Change: sub dir/ü.txt"
	file := filepath.Join(dir, "sub dir", "ü.txt")
	rightClick(t, tt, row, "Copy file path")
	rightClick(t, tt, row, "Copy relative path")
	if len(h.copied) != 2 || h.copied[0] != file || h.copied[1] != "sub dir/ü.txt" || a.file != "a.txt" {
		t.Fatalf("copied %q, selected %q", h.copied, a.file)
	}
	rightClick(t, tt, row, "Open in Recode")
	if got := <-h.opened; got != "editor:"+file {
		t.Errorf("opened %q", got)
	}
	click(t, tt, "Open file in Recode") // the diff header's
	if got := <-h.opened; got != "editor:"+filepath.Join(dir, "a.txt") {
		t.Errorf("diff opened %q", got)
	}
	click(t, tt, "Open worktree in Recode") // the status bar's
	if got := <-h.opened; got != "editor:"+dir {
		t.Errorf("status bar opened %q", got)
	}
	rightClick(t, tt, row, "Show in file manager")
	if got := <-h.opened; got != "reveal:"+file {
		t.Errorf("revealed %q", got)
	}
	// A deleted file can be copied, not opened.
	rightClick(t, tt, "Change: hello.txt", "Copy file path")
	if err := tt.RightClick("Change: hello.txt"); err != nil {
		t.Fatal(err)
	}
	if err := tt.ChooseMenuItem("Open in Recode"); err == nil {
		t.Error("a deleted file can be opened")
	}
	tt.CloseMenu()
	a.selectFile("hello.txt")
	tt.Frame()
	if b, ok := tt.Access("Open file in Recode"); !ok || !b.Disabled {
		t.Error("a deleted file can be opened from the diff")
	}

	a.showWorktrees()
	rightClick(t, tt, "Worktree: "+other, "Copy path")
	if got := h.copied[len(h.copied)-1]; got != other || a.selected == other {
		t.Errorf("copied %q, selected %q", got, a.selected)
	}
	rightClick(t, tt, "Worktree: "+other, "Open in Tomori")
	if got := <-h.opened; got != "terminal:"+other {
		t.Errorf("opened %q", got)
	}

	// The buttons name whatever opens now.
	h.terminal, h.editor = "Terminal", ""
	a.refresh()
	await(t, a, h)
	if openLabel(a.terminalApp, "terminal") != "Open in Terminal" || openLabel(a.editorApp, "editor") != "Open in editor" || rebuilt != 2 {
		t.Errorf("apps %q %q, rebuilt %d", a.terminalApp, a.editorApp, rebuilt)
	}
}
