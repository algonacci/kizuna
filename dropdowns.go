package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/egoist/mygo/ui"
)

const (
	treeTabBranches = 0
	treeTabPRs      = 1
)

type pullRequest struct {
	Number int    `json:"number"`
	Title  string `json:"title"`
	Branch string `json:"headRefName"`
	URL    string `json:"url"`
	Draft  bool   `json:"isDraft"`
	Author struct {
		Login string `json:"login"`
	} `json:"author"`
	UpdatedAt time.Time `json:"updatedAt"`
}

type prState struct {
	repoPath string
	items    []pullRequest
	loading  bool
	loaded   bool
	err      string
	gen      uint64
}

func isGitHubPage(page string) bool {
	if page == "" {
		return false
	}
	u, err := url.Parse(page)
	return err == nil && strings.EqualFold(u.Hostname(), "github.com")
}

func pullsPageURL(page string) string {
	if !isGitHubPage(page) {
		return ""
	}
	return strings.TrimRight(page, "/") + "/pulls"
}

func comparePRURL(page, branch string) string {
	if !isGitHubPage(page) || strings.TrimSpace(branch) == "" {
		return ""
	}
	parts := strings.Split(branch, "/")
	for i, part := range parts {
		parts[i] = url.PathEscape(part)
	}
	return strings.TrimRight(page, "/") + "/compare/" + strings.Join(parts, "/") + "?expand=1"
}

func repoWorkDir(r *repository) string {
	if r == nil {
		return ""
	}
	for _, t := range r.Trees {
		if !t.Bare && !t.Prunable && t.Path != "" {
			return t.Path
		}
	}
	if filepath.Base(r.Path) == ".git" {
		return filepath.Dir(r.Path)
	}
	return r.Path
}

func loadGitHubPRs(ctx context.Context, dir string) ([]pullRequest, error) {
	if _, err := exec.LookPath("gh"); err != nil {
		return nil, errors.New("Install GitHub CLI (gh) to list pull requests here")
	}
	ctx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()
	cmd := hideConsole(exec.CommandContext(ctx, "gh", "pr", "list",
		"--state", "open",
		"--limit", "50",
		"--json", "number,title,headRefName,url,isDraft,author,updatedAt",
	))
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "GH_PROMPT_DISABLED=1")
	out, err := cmd.Output()
	if err != nil {
		if ctx.Err() != nil {
			return nil, errors.New("Timed out loading pull requests")
		}
		var ee *exec.ExitError
		if errors.As(err, &ee) {
			msg := strings.TrimSpace(string(ee.Stderr))
			low := strings.ToLower(msg)
			if strings.Contains(low, "auth login") || strings.Contains(low, "not logged") {
				return nil, errors.New("Sign in with gh auth login to list pull requests")
			}
			if msg != "" {
				return nil, errors.New(msg)
			}
		}
		return nil, err
	}
	var prs []pullRequest
	if err := json.Unmarshal(out, &prs); err != nil {
		return nil, fmt.Errorf("Could not read pull requests: %w", err)
	}
	return prs, nil
}

func (a *app) loadPullRequests(force bool) {
	if a.repo == nil || a.fetchPRs == nil {
		return
	}
	if !isGitHubPage(a.remotePage()) {
		return
	}
	repoPath := a.repo.Path
	if !force && (a.prs.loading || (a.prs.loaded && a.prs.repoPath == repoPath)) {
		return
	}
	dir := repoWorkDir(a.repo)
	if dir == "" {
		return
	}
	a.prs.gen++
	gen := a.prs.gen
	a.prs.repoPath = repoPath
	a.prs.loading = true
	a.prs.err = ""
	fetch := a.fetchPRs
	go func() {
		items, err := fetch(a.ctx, dir)
		a.host.Update(func() {
			if a.repo == nil || a.repo.Path != repoPath || a.prs.gen != gen {
				return
			}
			a.prs.loading = false
			a.prs.loaded = true
			if err != nil {
				a.prs.err = err.Error()
				return
			}
			a.prs.items = items
			a.prs.err = ""
		})
	}()
}

func (a *app) currentBranchPR() *pullRequest {
	w := a.current()
	if w == nil || w.Branch == "" || a.repo == nil || a.prs.repoPath != a.repo.Path {
		return nil
	}
	for i := range a.prs.items {
		if a.prs.items[i].Branch == w.Branch {
			return &a.prs.items[i]
		}
	}
	return nil
}

func (a *app) openExternalURL(raw string) {
	if raw == "" {
		return
	}
	go func() {
		if err := a.host.OpenURL(raw); err != nil {
			a.host.Update(func() { a.report(fmt.Errorf("Could not open the browser: %w", err)) })
		}
	}()
}

func (a *app) closeMenus() {
	a.repoMenu, a.treeMenu = false, false
	a.repoQuery, a.repoIndex = "", 0
	a.repoScroll.Y = 0
	a.treeQuery, a.treeIndex = "", 0
	a.treeScroll.Y = 0
}

func (a *app) openRepoMenu() {
	if a.repo == nil {
		return
	}
	a.treeMenu = false
	a.repoMenu = true
	a.repoQuery, a.repoIndex = "", 0
	a.repoScroll.Y = 0
}

func (a *app) openTreeMenu() {
	if a.repo == nil {
		return
	}
	a.repoMenu = false
	a.treeMenu = true
	a.treeTab = treeTabBranches
	a.treeQuery, a.treeIndex = "", 0
	a.treeScroll.Y = 0
	a.loadPullRequests(false)
}

func (a *app) switchToBranch(branch string, remote bool) {
	if a.busy || a.repo == nil {
		return
	}
	short := branch
	if remote {
		if _, rest, ok := strings.Cut(branch, "/"); ok {
			short = rest
		}
	}
	for _, t := range a.repo.Trees {
		if !t.Bare && !t.Prunable && t.Branch == short {
			a.selectTree(t.Path)
			return
		}
	}
	w := a.current()
	if w == nil || w.Bare || w.Prunable {
		a.report(errors.New("Select a working tree before switching branches"))
		return
	}
	dir := w.Path
	a.runMutation("Switching to "+branch+"…", dir, func() error {
		return switchBranch(a.ctx, dir, branch, remote)
	})
}

func matchesQuery(query string, fields ...string) bool {
	tokens := strings.Fields(strings.ToLower(strings.TrimSpace(query)))
	if len(tokens) == 0 {
		return true
	}
	haystack := strings.ToLower(strings.Join(fields, " "))
	for _, tok := range tokens {
		if !strings.Contains(haystack, tok) {
			return false
		}
	}
	return true
}

func clampIndex(idx, n int) int {
	if n <= 0 {
		return 0
	}
	if idx < 0 {
		return 0
	}
	if idx >= n {
		return n - 1
	}
	return idx
}

func ensureRowVisible(scroll *ui.ScrollState, index int, rowHeight, viewHeight float32) {
	if index < 0 || rowHeight <= 0 || viewHeight <= 0 {
		return
	}
	top := float32(index) * rowHeight
	bottom := top + rowHeight
	if top < scroll.Y {
		scroll.Y = top
	} else if bottom > scroll.Y+viewHeight {
		scroll.Y = bottom - viewHeight
	}
}

func (a *app) filteredRepositories() []string {
	var out []string
	for _, path := range a.repositoryPaths() {
		if matchesQuery(a.repoQuery, a.repositoryName(path), path) {
			out = append(out, path)
		}
	}
	return out
}

type branchEntry struct {
	kind   int // 0 = worktree, 1 = local branch, 2 = remote branch
	tree   worktree
	branch string
}

func (a *app) filteredBranchEntries() (trees []worktree, locals []string, remotes []string, flat []branchEntry) {
	if a.repo == nil {
		return nil, nil, nil, nil
	}
	checkedOut := make(map[string]bool, len(a.repo.Trees))
	for _, t := range a.repo.Trees {
		if t.Branch != "" && !t.Bare && !t.Prunable {
			checkedOut[t.Branch] = true
		}
		if matchesQuery(a.treeQuery, branchLabel(t), t.Path) {
			trees = append(trees, t)
			flat = append(flat, branchEntry{kind: 0, tree: t})
		}
	}
	localSet := make(map[string]bool, len(a.repo.Branches))
	for _, b := range a.repo.Branches {
		localSet[b] = true
		if checkedOut[b] {
			continue
		}
		if matchesQuery(a.treeQuery, b) {
			locals = append(locals, b)
			flat = append(flat, branchEntry{kind: 1, branch: b})
		}
	}
	for _, rb := range a.repo.RemoteBranches {
		_, short, ok := strings.Cut(rb, "/")
		if !ok || short == "" || localSet[short] || checkedOut[short] {
			continue
		}
		if matchesQuery(a.treeQuery, rb, short) {
			remotes = append(remotes, rb)
			flat = append(flat, branchEntry{kind: 2, branch: rb})
		}
	}
	return trees, locals, remotes, flat
}

func (a *app) filteredPRs() []pullRequest {
	if a.repo == nil || a.prs.repoPath != a.repo.Path {
		return nil
	}
	var out []pullRequest
	for _, pr := range a.prs.items {
		num := strconv.Itoa(pr.Number)
		state := ""
		if pr.Draft {
			state = "draft"
		}
		if matchesQuery(a.treeQuery, "#"+num, num, pr.Title, pr.Branch, pr.Author.Login, state) {
			out = append(out, pr)
		}
	}
	return out
}

func (a *app) repositoryButton(c *ui.Context, width float32) {
	if a.repoMenu && !a.repoMenuWasOpen {
		a.repoQuery, a.repoIndex = "", 0
		a.repoScroll.Y = 0
	} else if !a.repoMenu && a.repoMenuWasOpen {
		a.repoQuery, a.repoIndex = "", 0
		a.repoScroll.Y = 0
	}
	a.repoMenuWasOpen = a.repoMenu

	b := barButton(c, icRepo, "Current repository", a.repositoryName(a.repo.Path), "Repository selector", width, a.repoMenu, true, true)
	b.OnClick(func() {
		if a.repoMenu {
			a.closeMenus()
		} else {
			a.openRepoMenu()
		}
	})
	ui.PopoverBase(c, b, &a.repoMenu, func(p ui.Element) {
		popoverPanel(p, 400)
		_, winHeight := c.Size()
		listHeight := min(float32(300), max(float32(120), float32(winHeight)-260))

		filtered := a.filteredRepositories()
		a.repoIndex = clampIndex(a.repoIndex, len(filtered))

		ui.Column(c).FillWidth().Padding(4, 4, 4, 4).Children(func() {
			in := ui.TextInput(c, &a.repoQuery).Placeholder("Filter repositories…").Label("Filter repositories").FillWidth().AutoFocus().OnChange(func() {
				a.repoIndex = 0
				a.repoScroll.Y = 0
			})
			switch {
			case in.Shortcut(0, ui.KeyDown) && len(filtered) > 0:
				a.repoIndex = min(a.repoIndex+1, len(filtered)-1)
				ensureRowVisible(&a.repoScroll, a.repoIndex, 46, listHeight)
			case in.Shortcut(0, ui.KeyUp) && len(filtered) > 0:
				a.repoIndex = max(a.repoIndex-1, 0)
				ensureRowVisible(&a.repoScroll, a.repoIndex, 46, listHeight)
			}
			if in.Submitted() && len(filtered) > 0 && !a.busy {
				chosen := filtered[a.repoIndex]
				a.closeMenus()
				if chosen != a.repo.Path {
					a.openRepository(chosen)
				}
			}
		})

		menuCaption(c, "REPOSITORIES")
		ui.Scroll(c).FillWidth().MaxHeight(listHeight).TrackScroll(&a.repoScroll).Children(func() {
			ui.Column(c).FillWidth().Gap(2).Children(func() {
				if len(filtered) == 0 {
					ui.Text(c, "No matching repositories").FontSize(12).TextColor(faint).Padding(10, 10)
				}
				for i, path := range filtered {
					c.Key("repo:" + path)
					highlight := i == a.repoIndex && (strings.TrimSpace(a.repoQuery) != "" || a.repoIndex > 0)
					menuRowOption(c, icRepo, nil, a.repositoryName(path), filepath.Dir(path), "", a.repositoryLabel(path), path == a.repo.Path, highlight, !a.busy, muted, func() {
						a.closeMenus()
						if path != a.repo.Path {
							a.openRepository(path)
						}
					})
				}
				if len(a.repo.Remotes) > 1 && strings.TrimSpace(a.repoQuery) == "" {
					menuSeparator(c)
					menuCaption(c, "REMOTE FOR FETCH, PULL AND PUSH")
					for _, r := range a.repo.Remotes {
						c.Key("remote:" + r)
						menuRow(c, icRemote, r, redact(a.repo.RemoteURLs[r]), "", "Remote: "+r, r == a.remote, !a.busy, func() {
							a.remote = r
							a.dropForeignFetch()
							a.prs = prState{}
							a.closeMenus()
						})
					}
				}
			})
		})
		menuSeparator(c)
		menuRow(c, icFolder, "Add repository…", "", ui.ShortcutText(ui.Cmd, ui.KeyO), "Add repository", false, !a.busy, func() { a.closeMenus(); a.pickRepository() })
		menuRow(c, icClone, "Clone repository…", "", "", "Clone repository", false, !a.busy, func() { a.closeMenus(); a.startClone() })
		menuRow(c, icRefresh, "Refresh", "", ui.ShortcutText(ui.Cmd, ui.KeyR), "Refresh", false, !a.busy, func() { a.closeMenus(); a.refresh() })
	})
}

func (a *app) worktreeButton(c *ui.Context, width float32) {
	if a.treeMenu && !a.treeMenuWasOpen {
		a.treeQuery, a.treeIndex = "", 0
		a.treeScroll.Y = 0
		a.loadPullRequests(false)
	} else if !a.treeMenu && a.treeMenuWasOpen {
		a.treeQuery, a.treeIndex = "", 0
		a.treeScroll.Y = 0
	}
	a.treeMenuWasOpen = a.treeMenu

	w := a.current()
	title := "No worktree"
	if w != nil {
		title = branchLabel(*w)
	}
	b := barButton(c, icBranch, "Current worktree", title, "Worktree selector", width, a.treeMenu, true, true).Shrink(1).MinWidth(96)
	b.OnClick(func() {
		if a.treeMenu {
			a.closeMenus()
		} else {
			a.openTreeMenu()
		}
	})
	ui.PopoverBase(c, b, &a.treeMenu, func(p ui.Element) {
		popoverPanel(p, 420)
		_, winHeight := c.Size()
		listHeight := min(float32(280), max(float32(120), float32(winHeight)-330))
		page := a.remotePage()
		ghRepo := isGitHubPage(page)

		// Tab bar: Branches | Pull Requests
		prCount := 0
		if a.prs.repoPath == a.repo.Path {
			prCount = len(a.prs.items)
		}
		ui.Row(c).FillWidth().Height(34).BorderWidth(0, 0, 1, 0).BorderColor(softLine).AlignItems(ui.Stretch).Children(func() {
			for _, tab := range []struct {
				id    int
				label string
				count int
			}{
				{treeTabBranches, "Branches", 0},
				{treeTabPRs, "Pull Requests", prCount},
			} {
				c.Key("tree-tab:" + tab.label)
				active := a.treeTab == tab.id
				tb := ui.ButtonBase(c).Grow(1).Basis(0).Gap(6).Center().Label(tab.label).Transition(hoverFade).
					BorderWidth(0, 0, 2, 0).BorderColor(ui.RGBA(0, 0, 0, 0))
				if active {
					tb.BorderColor(accent).TextColor(text)
				} else if tb.Hovered() {
					tb.TextColor(text)
				} else {
					tb.TextColor(muted)
				}
				tb.OnClick(func() {
					if a.treeTab != tab.id {
						a.treeTab = tab.id
						a.treeQuery, a.treeIndex = "", 0
						a.treeScroll.Y = 0
						if tab.id == treeTabPRs {
							a.loadPullRequests(false)
						}
					}
				}).Children(func() {
					ui.Text(c, tab.label).FontSize(12).FontWeight(600)
					if tab.count > 0 {
						ui.Text(c, strconv.Itoa(tab.count)).FontSize(10).TextColor(muted).Padding(1, 6).Radius(8).Background(raised)
					}
				})
			}
		})

		if a.treeTab == treeTabBranches {
			a.worktreeBranchesTab(c, w, page, ghRepo, listHeight)
		} else {
			a.worktreePRsTab(c, w, page, ghRepo, listHeight)
		}
	})
}

func (a *app) worktreeBranchesTab(c *ui.Context, w *worktree, page string, ghRepo bool, listHeight float32) {
	trees, locals, remotes, flat := a.filteredBranchEntries()
	a.treeIndex = clampIndex(a.treeIndex, len(flat))

	ui.Column(c).FillWidth().Padding(6, 4, 4, 4).Children(func() {
		c.Key("filter-branches")
		in := ui.TextInput(c, &a.treeQuery).Placeholder("Filter worktrees and branches…").Label("Filter branches").FillWidth().AutoFocus().OnChange(func() {
			a.treeIndex = 0
			a.treeScroll.Y = 0
		})
		switch {
		case in.Shortcut(0, ui.KeyDown) && len(flat) > 0:
			a.treeIndex = min(a.treeIndex+1, len(flat)-1)
			ensureRowVisible(&a.treeScroll, a.treeIndex, 46, listHeight)
		case in.Shortcut(0, ui.KeyUp) && len(flat) > 0:
			a.treeIndex = max(a.treeIndex-1, 0)
			ensureRowVisible(&a.treeScroll, a.treeIndex, 46, listHeight)
		}
		if in.Submitted() && len(flat) > 0 && !a.busy {
			entry := flat[a.treeIndex]
			a.closeMenus()
			switch entry.kind {
			case 0:
				a.selectTree(entry.tree.Path)
			case 1:
				a.switchToBranch(entry.branch, false)
			case 2:
				a.switchToBranch(entry.branch, true)
			}
		}
	})

	ui.Scroll(c).FillWidth().MaxHeight(listHeight).TrackScroll(&a.treeScroll).Children(func() {
		ui.Column(c).FillWidth().Gap(2).Children(func() {
			if len(flat) == 0 {
				ui.Text(c, "No matching worktrees or branches").FontSize(12).TextColor(faint).Padding(10, 10)
				return
			}
			idx := 0
			showHighlight := strings.TrimSpace(a.treeQuery) != "" || a.treeIndex > 0
			if len(trees) > 0 {
				menuCaption(c, "WORKTREES")
				for _, t := range trees {
					c.Key("tree:" + t.Path)
					label, _ := statusLabel(t)
					menuRowOption(c, icBranch, nil, branchLabel(t), filepath.Base(t.Path)+"  ·  "+label, "", branchLabel(t)+"  ·  "+t.Path, t.Path == a.selected, idx == a.treeIndex && showHighlight, !a.busy, muted, func() {
						a.closeMenus()
						a.selectTree(t.Path)
					})
					idx++
				}
			}
			if len(locals) > 0 {
				if len(trees) > 0 {
					menuSeparator(c)
				}
				menuCaption(c, "LOCAL BRANCHES")
				for _, br := range locals {
					c.Key("local-branch:" + br)
					menuRowOption(c, icBranch, nil, br, "Switch in current worktree", "", "Branch: "+br, false, idx == a.treeIndex && showHighlight, !a.busy && w != nil && !w.Bare && !w.Prunable, muted, func() {
						a.closeMenus()
						a.switchToBranch(br, false)
					})
					idx++
				}
			}
			if len(remotes) > 0 {
				if len(trees) > 0 || len(locals) > 0 {
					menuSeparator(c)
				}
				menuCaption(c, "REMOTE BRANCHES")
				for _, rb := range remotes {
					c.Key("remote-branch:" + rb)
					menuRowOption(c, icRemote, nil, rb, "Track and switch in current worktree", "", "Remote branch: "+rb, false, idx == a.treeIndex && showHighlight, !a.busy && w != nil && !w.Bare && !w.Prunable, muted, func() {
						a.closeMenus()
						a.switchToBranch(rb, true)
					})
					idx++
				}
			}
		})
	})

	menuSeparator(c)
	if pr := a.currentBranchPR(); pr != nil && pr.URL != "" {
		menuRowOption(c, icPR, icExternal, fmt.Sprintf("Open PR #%d on GitHub", pr.Number), pr.Title, "", fmt.Sprintf("Open PR #%d", pr.Number), false, false, true, green, func() {
			a.closeMenus()
			a.openExternalURL(pr.URL)
		})
	} else if ghRepo && w != nil && w.Branch != "" && w.Upstream != "" && w.Branch != "main" && w.Branch != "master" {
		if cmpURL := comparePRURL(page, w.Branch); cmpURL != "" {
			menuRowOption(c, icPR, icExternal, "Create pull request…", w.Branch, "", "Create pull request", false, false, true, accentInk, func() {
				a.closeMenus()
				a.openExternalURL(cmpURL)
			})
		}
	}
	usable := !a.busy && w != nil && !w.Prunable
	menuRow(c, icPlus, "New worktree…", "", ui.ShortcutText(ui.Cmd, ui.KeyN), "New worktree", false, !a.busy, func() { a.closeMenus(); a.startCreate() })
	menuRow(c, icTree, "Manage worktrees", "", "", "Manage worktrees", false, true, func() { a.closeMenus(); a.showWorktrees() })
	menuRow(c, icClone, "Copy path", "", "", "Copy worktree path", false, w != nil, func() { a.closeMenus(); a.copyPath() })
	menuRow(c, icFolder, "Open folder", "", "", "Open folder", false, usable, func() { a.closeMenus(); a.openSelected(openFolder) })
	menuRow(c, icTerminal, openLabel(a.terminalApp, "terminal"), "", "", openLabel(a.terminalApp, "terminal"), false, usable && !w.Bare, func() { a.closeMenus(); a.openSelected(openTerminal) })
	menuRow(c, icCode, openLabel(a.editorApp, "editor"), "", "", openLabel(a.editorApp, "editor"), false, usable && !w.Bare, func() { a.closeMenus(); a.openSelected(openEditor) })
}

func (a *app) worktreePRsTab(c *ui.Context, w *worktree, page string, ghRepo bool, listHeight float32) {
	prs := a.filteredPRs()
	a.treeIndex = clampIndex(a.treeIndex, len(prs))

	ui.Row(c).FillWidth().Padding(6, 4, 4, 4).Gap(6).AlignItems(ui.Center).Children(func() {
		c.Key("filter-prs")
		in := ui.TextInput(c, &a.treeQuery).Placeholder("Filter pull requests…").Label("Filter pull requests").Grow(1).Basis(0).MinWidth(0).AutoFocus().OnChange(func() {
			a.treeIndex = 0
			a.treeScroll.Y = 0
		})
		switch {
		case in.Shortcut(0, ui.KeyDown) && len(prs) > 0:
			a.treeIndex = min(a.treeIndex+1, len(prs)-1)
			ensureRowVisible(&a.treeScroll, a.treeIndex, 48, listHeight)
		case in.Shortcut(0, ui.KeyUp) && len(prs) > 0:
			a.treeIndex = max(a.treeIndex-1, 0)
			ensureRowVisible(&a.treeScroll, a.treeIndex, 48, listHeight)
		}
		if in.Submitted() && len(prs) > 0 {
			chosen := prs[a.treeIndex]
			a.closeMenus()
			a.openExternalURL(chosen.URL)
		}
		if ghRepo {
			rb := ui.ButtonBase(c).Size(iconButtonSize, iconButtonSize).Radius(smallRadius).Center().Shrink(0).
				Label("Refresh pull requests").Tooltip("Refresh pull requests").Disabled(a.prs.loading).TextColor(muted).Transition(hoverFade)
			if a.prs.loading {
				rb.Opacity(0.45)
			} else if rb.Hovered() {
				rb.Background(raised).TextColor(text)
			}
			rb.OnClick(func() { a.loadPullRequests(true) }).Children(func() {
				ui.Icon(c, icRefresh).FontSize(13)
			})
		}
	})

	ui.Scroll(c).FillWidth().MaxHeight(listHeight).TrackScroll(&a.treeScroll).Children(func() {
		ui.Column(c).FillWidth().Gap(2).Children(func() {
			switch {
			case !ghRepo:
				ui.Text(c, "Pull request listing is available for GitHub remotes.").FontSize(12).TextColor(faint).Wrap().Padding(12, 10)
			case a.prs.loading && !a.prs.loaded:
				ui.Row(c).FillWidth().Padding(12, 10).Gap(8).AlignItems(ui.Center).Children(func() {
					busyIcon(c, icRefresh, 14, accent)
					ui.Text(c, "Loading pull requests…").FontSize(12).TextColor(muted)
				})
			case a.prs.err != "":
				ui.Text(c, a.prs.err).FontSize(12).TextColor(faint).Wrap().Padding(10, 10)
			case len(a.prs.items) == 0:
				ui.Text(c, "No open pull requests").FontSize(12).TextColor(faint).Padding(12, 10)
			case len(prs) == 0:
				ui.Text(c, "No matching pull requests").FontSize(12).TextColor(faint).Padding(12, 10)
			default:
				menuCaption(c, "OPEN PULL REQUESTS")
				showHighlight := strings.TrimSpace(a.treeQuery) != "" || a.treeIndex > 0
				for i, pr := range prs {
					c.Key(fmt.Sprintf("pr:%d", pr.Number))
					detail := fmt.Sprintf("#%d  ·  %s", pr.Number, pr.Branch)
					if pr.Author.Login != "" {
						detail += "  ·  @" + pr.Author.Login
					}
					icColor := green
					if pr.Draft {
						detail += "  ·  Draft"
						icColor = amber
					}
					current := w != nil && w.Branch != "" && w.Branch == pr.Branch
					menuRowOption(c, icPR, icExternal, pr.Title, detail, "", fmt.Sprintf("PR #%d: %s", pr.Number, pr.Title), current, i == a.treeIndex && showHighlight, pr.URL != "", icColor, func() {
						a.closeMenus()
						a.openExternalURL(pr.URL)
					})
				}
			}
		})
	})

	if ghRepo {
		menuSeparator(c)
		if w != nil && w.Branch != "" {
			if cmpURL := comparePRURL(page, w.Branch); cmpURL != "" {
				menuRowOption(c, icPR, icExternal, "Create pull request…", w.Branch, "", "Create pull request", false, false, true, accentInk, func() {
					a.closeMenus()
					a.openExternalURL(cmpURL)
				})
			}
		}
		if pullsURL := pullsPageURL(page); pullsURL != "" {
			menuRowOption(c, icExternal, nil, "View all pull requests on GitHub", pullsURL, "", "View pull requests on GitHub", false, false, true, muted, func() {
				a.closeMenus()
				a.openExternalURL(pullsURL)
			})
		}
	} else if page != "" {
		menuSeparator(c)
		menuRowOption(c, icExternal, nil, viewRemoteLabel(page), page, "", viewRemoteLabel(page), false, false, true, muted, func() {
			a.closeMenus()
			a.openExternalURL(page)
		})
	}
}
