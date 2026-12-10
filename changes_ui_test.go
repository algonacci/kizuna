package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

func awaitDiff(t *testing.T, a *app, h *fakeHost) {
	t.Helper()
	timer := time.NewTimer(10 * time.Second)
	defer timer.Stop()
	for a.diffLoading {
		select {
		case fn := <-h.queue:
			fn()
		case <-timer.C:
			t.Fatal("diff timed out")
		}
	}
}

func TestCloneDestinationDefaultsAndPicker(t *testing.T) {
	a, h := appFixture(t)
	tt := ui.NewTester(a.view, 1180, 780)
	click(t, tt, "Clone repository")
	home, err := os.UserHomeDir()
	if err != nil {
		t.Fatal(err)
	}
	if a.cloneParent != filepath.Join(home, "Documents", "GitHub") {
		t.Fatal(a.cloneParent)
	}
	click(t, tt, "Input: REPOSITORY URL")
	tt.Type("https://github.com/yafiihakim/endpoint")
	tt.Frame()
	if a.clonePath != filepath.Join(a.cloneParent, "endpoint") {
		t.Fatal("URL did not update destination", a.clonePath)
	}
	h.folder = t.TempDir()
	click(t, tt, "Choose clone folder")
	await(t, a, h)
	if a.clonePath != filepath.Join(h.folder, "endpoint") {
		t.Fatal("picker did not set parent", a.clonePath)
	}
	before := a.clonePath
	h.folder = ""
	click(t, tt, "Choose clone folder")
	await(t, a, h)
	if a.clonePath != before {
		t.Fatal("cancel changed destination")
	}
	a.cloneURL = "git@github.com:Omniflow-id/another.git"
	a.updateClonePath()
	if a.clonePath != filepath.Join(a.cloneParent, "another") {
		t.Fatal("SSH URL inference", a.clonePath)
	}
	a.clonePath = filepath.Join(t.TempDir(), "custom-name")
	manual := a.clonePath
	a.cloneURL = "https://github.com/algonacci/kizuna.git"
	a.updateClonePath()
	if a.clonePath != manual {
		t.Fatal("URL change overwrote manual destination")
	}
}
func TestChangesSelectionCommitAndDiffUI(t *testing.T) {
	a, h := appFixture(t)
	root := repoFixture(t)
	writeFile(t, root, "hello.txt", "updated from UI\n")
	writeFile(t, root, "unchecked.txt", "keep me out\n")
	testGit(t, root, "add", "unchecked.txt")
	a.openRepository(root)
	await(t, a, h)
	awaitDiff(t, a, h)
	tt := ui.NewTester(a.view, 1180, 780)
	click(t, tt, "Change: hello.txt")
	awaitDiff(t, a, h)
	if !strings.Contains(a.diff, "+updated from UI") {
		t.Fatal(a.diff)
	}
	click(t, tt, "Include: unchecked.txt")
	if a.checked["unchecked.txt"] {
		t.Fatal("checkbox did not exclude file")
	}
	click(t, tt, "Commit summary")
	tt.Type("Commit from native UI")
	click(t, tt, a.commitLabel(a.current()))
	await(t, a, h)
	awaitDiff(t, a, h)
	if a.errorMessage {
		t.Fatal(a.message)
	}
	if a.summary != "" || len(a.current().Changes) != 1 || a.current().Changes[0].Path != "unchecked.txt" {
		t.Fatalf("post commit: %+v", a.current())
	}
	if got := strings.TrimSpace(testGit(t, root, "diff", "--cached", "--name-only")); got != "unchecked.txt" {
		t.Fatal(got)
	}
	if a.checked["unchecked.txt"] {
		t.Fatal("refresh lost unchecked selection")
	}
	// Queued previews for a previous file must not overwrite the latest selection.
	writeFile(t, root, "hello.txt", "one more edit\n")
	a.refresh()
	await(t, a, h)
	a.selectFile("hello.txt")
	a.selectFile("unchecked.txt")
	awaitDiff(t, a, h)
	if a.file != "unchecked.txt" || strings.Contains(a.diff, "one more edit") {
		t.Fatal("stale preview accepted")
	}
	for _, size := range [][2]int{{760, 520}, {1440, 900}, {1180, 780}} {
		tt.SetSize(size[0], size[1])
		tt.Frame()
		click(t, tt, "Change: unchecked.txt")
		awaitDiff(t, a, h)
		if a.file != "unchecked.txt" {
			t.Fatal("file action failed after resize")
		}
	}
}

func TestCloneAndRemoteActionsUI(t *testing.T) {
	source := repoFixture(t)
	remote := filepath.Join(t.TempDir(), "remote.git")
	testGit(t, source, "clone", "--bare", source, remote)
	a, h := appFixture(t)
	tt := ui.NewTester(a.view, 1180, 780)
	click(t, tt, "Clone repository")
	a.cloneURL = remote
	a.clonePath = filepath.Join(t.TempDir(), "cloned")
	tt.Frame()
	tt.Key(0, ui.KeyEnter) // the URL field has focus: Enter clones
	await(t, a, h)
	if a.repo == nil || a.cloning || a.errorMessage {
		t.Fatal("clone UI", a.message)
	}
	root := a.current().Path
	testGit(t, root, "config", "user.name", "Test")
	testGit(t, root, "config", "user.email", "test@example.invalid")
	testGit(t, root, "config", "commit.gpgsign", "false")
	writeFile(t, root, "hello.txt", "native push\n")
	a.refresh()
	await(t, a, h)
	awaitDiff(t, a, h)
	a.summary = "Commit before push"
	a.commitSelected()
	await(t, a, h)
	tt.Frame()
	click(t, tt, "Push origin")
	await(t, a, h)
	if a.errorMessage {
		t.Fatal(a.message)
	}
	if testGit(t, root, "rev-parse", "HEAD") != testGit(t, remote, "rev-parse", "main") {
		t.Fatal("push button did not push")
	}
	click(t, tt, "Fetch origin")
	await(t, a, h)
	if a.errorMessage {
		t.Fatal(a.message)
	}
	tt.Key(ui.Cmd|ui.Shift, ui.KeyP) // Pull has a shortcut and a menu item
	await(t, a, h)
	if a.errorMessage {
		t.Fatal(a.message)
	}
	// Add another repository then use the dropdown to switch back.
	h.folder = source
	menu(t, tt, "Repository selector", "Add repository")
	await(t, a, h)
	tt.Frame()
	if err := tt.Click("Repository selector"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if len(a.recent) != 2 {
		t.Fatalf("recent: %v", a.recent)
	}
	previous := a.recent[1]
	if err := tt.Click(a.repositoryLabel(previous)); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	await(t, a, h)
	if a.repo.Path != previous {
		t.Fatal("repository dropdown did not switch", a.repo.Path)
	}
	if _, err := os.Stat(filepath.Join(root, "hello.txt")); err != nil {
		t.Fatal(err)
	}
}
