package main

import (
	"context"
	"errors"
	"fmt"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

func TestRememberKeepsUpTo50Repos(t *testing.T) {
	var recent []string
	for i := 0; i < 60; i++ {
		recent = remember(recent, fmt.Sprintf("/repos/repo-%02d", i))
	}
	if len(recent) != maxRecentRepos {
		t.Fatalf("len(recent) = %d, want %d", len(recent), maxRecentRepos)
	}
	if recent[0] != "/repos/repo-59" {
		t.Fatalf("most recent = %q, want /repos/repo-59", recent[0])
	}
}

func TestSearchableRepositoryDropdown(t *testing.T) {
	repoA := repoFixture(t)
	repoB := repoFixture(t)
	a, h := appFixture(t)
	a.openRepository(repoA)
	await(t, a, h)
	a.openRepository(repoB)
	await(t, a, h)
	a.repoIdentities[a.recent[0]] = "Omniflow-id/Omniflow-ACP"
	a.repoIdentities[a.recent[1]] = "Omniflow-id/Omniflow-Core"
	targetPath := a.recent[1]

	tt := ui.NewTester(a.view, 1180, 780)
	tt.Key(ui.Cmd, ui.KeyT)
	tt.Frame()
	if !a.repoMenu || !tt.Focused("Filter repositories") {
		t.Fatalf("Cmd+T did not open and focus repository filter: open=%v", a.repoMenu)
	}

	tt.Type("no-such-repo")
	tt.Frame()
	if !tt.HasText("No matching repositories") {
		t.Fatalf("expected empty state, got: %v", tt.Texts())
	}
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	if a.repoMenu || a.repoQuery != "" {
		t.Fatalf("Esc did not close and reset query: open=%v query=%q", a.repoMenu, a.repoQuery)
	}

	tt.Key(ui.Cmd, ui.KeyT)
	tt.Frame()
	tt.Type("omni core")
	tt.Frame()
	if !tt.HasText(a.repositoryLabel(a.recent[1])) || tt.HasText(a.repositoryLabel(a.recent[0])) {
		t.Fatalf("multi-token filter failed: %v", tt.Texts())
	}
	tt.Key(0, ui.KeyEnter)
	await(t, a, h)
	if a.repoMenu || a.repo.Path != targetPath {
		t.Fatalf("Enter did not switch repository: open=%v repo=%q want=%q", a.repoMenu, a.repo.Path, targetPath)
	}
}

func mustGit(t *testing.T, dir string, args ...string) {
	t.Helper()
	if _, err := git(context.Background(), dir, args...); err != nil {
		t.Fatalf("git %v: %v", args, err)
	}
}

func TestSearchableBranchesAndSwitch(t *testing.T) {
	path := repoFixture(t)
	mustGit(t, path, "branch", "feat/search-ui")
	mustGit(t, path, "branch", "fix/other-branch")

	a, h := appFixture(t)
	a.fetchPRs = func(context.Context, string) ([]pullRequest, error) { return nil, nil }
	a.openRepository(path)
	await(t, a, h)

	tt := ui.NewTester(a.view, 1180, 780)
	tt.Key(ui.Cmd|ui.Shift, ui.KeyB)
	tt.Frame()
	if !a.treeMenu || !tt.Focused("Filter branches") {
		t.Fatalf("Cmd+Shift+B did not open and focus branch filter: open=%v", a.treeMenu)
	}
	if !tt.HasText("LOCAL BRANCHES") || !tt.HasText("feat/search-ui") {
		t.Fatalf("local branches not listed: %v", tt.Texts())
	}

	tt.Type("search-ui")
	tt.Frame()
	if tt.HasText("fix/other-branch") || !tt.HasText("feat/search-ui") {
		t.Fatalf("branch filter did not narrow list: %v", tt.Texts())
	}
	tt.Key(0, ui.KeyEnter)
	await(t, a, h)
	if a.errorMessage || a.current().Branch != "feat/search-ui" {
		t.Fatalf("branch switch failed: err=%v msg=%q branch=%q", a.errorMessage, a.message, a.current().Branch)
	}
}

func TestSwitchBranchInOtherWorktreeSelectsIt(t *testing.T) {
	path := repoFixture(t)
	linked := filepath.Join(t.TempDir(), "linked")
	mustGit(t, path, "worktree", "add", "-b", "feat/linked", linked)

	a, h := appFixture(t)
	a.fetchPRs = func(context.Context, string) ([]pullRequest, error) { return nil, nil }
	a.openRepository(path)
	await(t, a, h)

	a.switchToBranch("feat/linked", false)
	if a.current().Branch != "feat/linked" {
		t.Fatalf("expected to select existing worktree, got branch %q", a.current().Branch)
	}
}

func TestPullRequestsTabAndGitHubLinks(t *testing.T) {
	path := repoFixture(t)
	mustGit(t, path, "remote", "add", "origin", "https://github.com/Omniflow-id/Omniflow-ACP.git")
	mustGit(t, path, "checkout", "-b", "feat/mcp")

	a, h := appFixture(t)
	pr1 := pullRequest{Number: 42, Title: "Add MCP server", Branch: "feat/mcp", URL: "https://github.com/Omniflow-id/Omniflow-ACP/pull/42"}
	pr1.Author.Login = "algonacci"
	pr2 := pullRequest{Number: 43, Title: "Polish dropdown UI", Branch: "fix/ui", URL: "https://github.com/Omniflow-id/Omniflow-ACP/pull/43", Draft: true}
	pr2.Author.Login = "bot"
	a.fetchPRs = func(context.Context, string) ([]pullRequest, error) {
		return []pullRequest{pr1, pr2}, nil
	}
	a.openRepository(path)
	await(t, a, h)

	tt := ui.NewTester(a.view, 1180, 780)
	click(t, tt, "Worktree selector")
	awaitPRs(t, a, h)
	tt.Frame()

	// Current branch PR quick-link on Branches tab
	if !tt.HasText("Open PR #42 on GitHub") {
		t.Fatalf("expected active branch PR shortcut, got: %v", tt.Texts())
	}

	// Switch to Pull Requests tab
	click(t, tt, "Pull Requests")
	tt.Frame()
	if !tt.HasText("Add MCP server") || !tt.HasText("Polish dropdown UI") {
		t.Fatalf("PR list not rendered: %v", tt.Texts())
	}

	// Filter PRs and open via Enter
	tt.Type("draft")
	tt.Frame()
	if tt.HasText("Add MCP server") || !tt.HasText("Polish dropdown UI") {
		t.Fatalf("PR filter failed: %v", tt.Texts())
	}
	tt.Key(0, ui.KeyEnter)
	awaitURL(t, h, "https://github.com/Omniflow-id/Omniflow-ACP/pull/43")
	if a.treeMenu {
		t.Fatal("dropdown stayed open after opening PR")
	}

	// Error fallback still shows GitHub /pulls link
	a.fetchPRs = func(context.Context, string) ([]pullRequest, error) {
		return nil, errors.New("Install GitHub CLI (gh) to list pull requests here")
	}
	a.prs = prState{}
	click(t, tt, "Worktree selector")
	awaitPRs(t, a, h)
	click(t, tt, "Pull Requests")
	tt.Frame()
	if !tt.HasText("Install GitHub CLI (gh) to list pull requests here") || !tt.HasText("View all pull requests on GitHub") {
		t.Fatalf("missing fallback message or link: %v", tt.Texts())
	}
	click(t, tt, "View pull requests on GitHub")
	awaitURL(t, h, "https://github.com/Omniflow-id/Omniflow-ACP/pulls")
}

func TestComparePRURL(t *testing.T) {
	got := comparePRURL("https://github.com/Omniflow-id/Omniflow-ACP", "feat/mcp-serve/v2")
	want := "https://github.com/Omniflow-id/Omniflow-ACP/compare/feat/mcp-serve/v2?expand=1"
	if got != want {
		t.Fatalf("comparePRURL = %q, want %q", got, want)
	}
	if strings.Contains(comparePRURL("https://gitlab.com/a/b", "main"), "compare") {
		t.Fatal("non-GitHub host should not return GitHub compare URL")
	}
}

func awaitPRs(t *testing.T, a *app, h *fakeHost) {
	t.Helper()
	timer := time.NewTimer(5 * time.Second)
	defer timer.Stop()
	for a.prs.loading || !a.prs.loaded {
		select {
		case fn := <-h.queue:
			fn()
		case <-timer.C:
			t.Fatalf("timed out waiting for PRs to load: %+v", a.prs)
		}
	}
}

func awaitURL(t *testing.T, h *fakeHost, want string) {
	t.Helper()
	timer := time.NewTimer(5 * time.Second)
	defer timer.Stop()
	for {
		select {
		case got := <-h.opened:
			if got == "url:"+want {
				return
			}
			t.Fatalf("opened %q, want %q", got, "url:"+want)
		case <-timer.C:
			t.Fatalf("timed out waiting for OpenURL(%q)", want)
		}
	}
}
