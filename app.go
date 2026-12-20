package main

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/egoist/mygo/ui"
	cmdui "github.com/egoist/mygo/ui/command"
)

type host interface {
	Update(func())
	PickFolder() (string, error)
	PickCloneFolder(string) (string, error)
	OpenPath(string) error
	OpenTerminal(string) error
	OpenEditor(string) error
	CopyText(string) error
	// OpenURL opens a web page in the browser.
	OpenURL(string) error
	// ShowInFolder selects a file in the file manager.
	ShowInFolder(string)
	// AppNames are the terminal and editor the Open methods use now.
	AppNames() (terminal, editor string)
	// Quit closes the window once requestQuit found nothing to ask about.
	Quit()
	// SetTheme makes native menus and tooltips follow the chosen mode.
	SetTheme(mode string)
}
type app struct {
	keyboardHelp               bool
	host                       host
	ctx                        context.Context
	cancel                     context.CancelFunc
	repo                       *repository
	recent                     []string
	registered                 []string
	configPath                 string
	selected, search, message  string
	busy                       bool
	errorMessage               bool
	creating, removing         bool
	draft                      createRequest
	managing                   bool
	file, diff, remote         string
	diffLoading                bool
	diffGeneration             uint64
	diffCancel                 context.CancelFunc
	checked                    map[string]bool
	summary, description       string
	cloning                    bool
	cloneURL, clonePath        string
	cloneParent, cloneAutoPath string
	repoIdentities             map[string]string
	// operation labels a Git command in flight that quitting would cut off
	// (commit, fetch/pull/push, clone, worktree changes); reading a
	// repository or waiting on a folder picker is not one.
	operation string
	// confirmQuit shows the quit question; allowClose lets the window close.
	confirmQuit, allowClose bool
	// repoMenu and treeMenu open the top bar's two dropdowns.
	repoMenu, treeMenu bool
	repoMenuWasOpen    bool
	treeMenuWasOpen    bool
	repoQuery          string
	repoIndex          int
	repoScroll         ui.ScrollState
	treeQuery          string
	treeIndex          int
	treeTab            int // 0 = branches/worktrees, 1 = pull requests
	treeScroll         ui.ScrollState
	prs                prState
	fetchPRs           func(ctx context.Context, dir string) ([]pullRequest, error)
	// theme is the appearance mode: system, light or dark.
	theme        string
	summaryInput ui.Handle
	searchInput  ui.Handle
	// palette is the command palette's state (Primary+K).
	palette cmdui.State
	// errorText is the error banner's: it stays until dismissed, replaced,
	// or the user runs another Git action (UI-006).
	errorText string
	// errorDetails shows the whole of errorText in a dialog; the banner
	// itself keeps to one line, as Git's output can run long.
	errorDetails bool
	// sidebarHidden is Primary+B's.
	sidebarHidden bool
	history       historyState
	// terminalApp and editorApp name what opens, "" while unknown or none;
	// appsChanged rebuilds the native menu, which names them too.
	terminalApp, editorApp string
	appsChanged            func()
	// fullScreen enters or leaves full screen; main sets it.
	fullScreen func()
	// card follows a commit made here; remoteFlash and copyFlash are the
	// short success marks of the toolbar's remote action and Copy path.
	card                   *commitCard
	remoteFlash, copyFlash flash
	// repoGen counts a.repo's replacements, so that what a fetch read
	// before one is not shown after it.
	repoGen uint64
	// network is held by each fetch, pull and push while Git runs: two
	// never run at once.
	network    sync.Mutex
	syncRemote func(ctx context.Context, dir, action, remote string) error
	// fetching is the automatic fetch in flight; fetchFailed the last one
	// that failed, for the repository and remote of its key.
	fetching                  *autoFetch
	fetchFailed, fetchFailKey string
	// cloneStage is what the clone in flight does, clonePercent how far
	// that is (-1: unknown); cloneRun tells its reports from an older one's.
	cloneStage, cloneErr string
	clonePercent         int
	cloneRun             uint64
}

func newApp(h host) *app {
	ctx, cancel := context.WithCancel(context.Background())
	return &app{host: h, ctx: ctx, cancel: cancel, checked: make(map[string]bool), repoIdentities: make(map[string]string), message: "Open a repository to get started", theme: themeSystem, syncRemote: syncRemote, fetchPRs: loadGitHubPRs,
		palette: cmdui.State{Label: "Search commands", Placeholder: "Search commands", EmptyText: "No matching commands", Width: formWidth}}
}
func (a *app) current() *worktree {
	if a.repo != nil {
		for i := range a.repo.Trees {
			if a.repo.Trees[i].Path == a.selected {
				return &a.repo.Trees[i]
			}
		}
	}
	return nil
}
func (a *app) report(err error) {
	if err != nil {
		a.message = err.Error()
		a.errorMessage = true
		a.errorText = a.message
	}
}

func (a *app) pickRepository() {
	if a.busy {
		return
	}
	a.busy = true
	go func() {
		path, err := a.host.PickFolder()
		a.host.Update(func() {
			a.busy = false
			a.report(err)
			if err == nil && path != "" {
				a.openRepository(path)
			}
		})
	}()
}

// What a load is for decides whether it fetches afterwards.
const (
	loadRefresh = iota
	loadOpened
	loadCloned
)

// openRepository shows a repository, and fetches it once when its last
// fetch is old.
func (a *app) openRepository(path string) { a.load(path, loadOpened) }

func (a *app) setRepo(r *repository) {
	a.repo = r
	a.repoGen++
}

func (a *app) load(path string, reason int) {
	if a.busy {
		return
	}
	a.busy = true
	a.errorMessage = false
	a.message = "Reading worktrees…"
	recent := append([]string(nil), a.recent...)
	config := a.configPath
	go func() {
		r, err := loadRepository(a.ctx, path)
		terminal, editor := a.host.AppNames()
		registered, registryErr := readPaths(registeredPath(config))
		registered = existingPaths(registered)
		recent = existingPaths(recent)
		var saveErr error
		if err == nil {
			recent = remember(recent, r.Path)
			saveErr = writeRecent(config, recent)
		}
		a.host.Update(func() {
			a.busy = false
			a.setApps(terminal, editor)
			if reason == loadCloned {
				a.endClone()
			}
			if registryErr == nil {
				a.registered = registered
			}
			if err != nil {
				a.recent = recent
				a.loadRepositoryIdentities()
				a.report(err)
				return
			}
			same := a.repo != nil && a.repo.Path == r.Path
			a.setRepo(r)
			if !same {
				a.prs = prState{}
			} else if a.prs.loaded {
				a.loadPullRequests(true)
			}
			a.repoIdentities[r.Path] = r.identity("origin")
			a.recent = recent
			if !same || a.current() == nil {
				a.selected = r.Trees[0].Path
			}
			a.creating = false
			a.removing = false
			a.cloning = false
			a.message = plural(len(r.Trees), "worktree") + " · up to date"
			a.errorMessage = false
			a.report(saveErr)
			a.syncChanges(!same)
			a.loadRepositoryIdentities()
			if reason == loadCloned || reason == loadOpened && fetchDue(r.Fetched, time.Now()) {
				a.startAutoFetch()
			}
		})
	}()
}

func (a *app) repositoryPaths() []string {
	return mergeRepositoryPaths(a.recent, a.registered)
}

func (a *app) loadRepositoryIdentities() {
	var missing []string
	for _, path := range a.repositoryPaths() {
		if a.repoIdentities[path] == "" {
			missing = append(missing, path)
		}
	}
	if len(missing) == 0 {
		return
	}
	go func() {
		identities := make(map[string]string)
		for _, path := range missing {
			url, err := git(a.ctx, path, "remote", "get-url", "origin")
			if err == nil {
				identities[path] = remoteIdentity(strings.TrimSpace(url))
			}
			if identities[path] == "" {
				remotes, _ := git(a.ctx, path, "remote")
				for _, remote := range strings.Fields(remotes) {
					url, e := git(a.ctx, path, "remote", "get-url", remote)
					if e == nil {
						if id := remoteIdentity(strings.TrimSpace(url)); id != "" {
							identities[path] = id
							break
						}
					}
				}
			}
		}
		a.host.Update(func() {
			for path, id := range identities {
				if id != "" {
					a.repoIdentities[path] = id
				}
			}
		})
	}()
}
func (a *app) refresh() {
	if a.busy || a.creating || a.removing || a.cloning {
		return
	}
	if a.repo != nil {
		a.load(a.repo.Path, loadRefresh)
		return
	}
	if a.configPath != "" {
		path := registeredPath(a.configPath)
		go func() {
			registered, err := readPaths(path)
			registered = existingPaths(registered)
			a.host.Update(func() {
				if err == nil && a.repo == nil && !a.busy {
					a.registered = registered
					a.loadRepositoryIdentities()
				}
			})
		}()
	}
}
func (a *app) selectTree(path string) {
	if a.busy {
		return
	}
	a.selected = path
	a.card = nil
	a.creating = false
	a.removing = false
	a.managing = false
	a.summary, a.description = "", ""
	a.syncChanges(true)
}

// cycleTheme steps System → Light → Dark and remembers the choice.
func (a *app) cycleTheme() { a.setTheme(nextTheme(a.theme)) }

// setTheme applies an appearance to the view and the native menus and
// dialogs, and keeps it for the next launch (UI-002).
func (a *app) setTheme(mode string) {
	a.theme = mode
	a.host.SetTheme(a.theme)
	a.saveSettings()
}

// toggleSidebar is Primary+B's; the choice survives a restart (UI-012).
func (a *app) toggleSidebar() {
	a.sidebarHidden = !a.sidebarHidden
	a.saveSettings()
}

// saveSettings writes a few bytes, so it runs on the UI thread, in order.
func (a *app) saveSettings() {
	s := settings{Theme: a.theme, SidebarHidden: a.sidebarHidden}
	if err := writeSettings(settingsPath(a.configPath), s); err != nil {
		a.report(fmt.Errorf("Could not save settings: %w", err))
	}
}

// showChanges and showWorktrees switch the sidebar tab.
func (a *app) showChanges() { a.managing, a.removing, a.history.shown = false, false, false }
func (a *app) showWorktrees() {
	if a.repo != nil {
		a.managing, a.history.shown = true, false
	}
}
func (a *app) startCreate() {
	if a.busy || a.repo == nil {
		return
	}
	a.repoMenu, a.treeMenu = false, false
	base := "HEAD"
	parent := filepath.Dir(a.repo.Trees[0].Path)
	if w := a.current(); w != nil && w.Head != "" {
		base = w.Head
	}
	a.draft = createRequest{Mode: "New branch", Base: base, Path: filepath.Join(parent, repoName(a.repo)+"-worktree")}
	a.creating = true
	a.cloning = false
	a.removing = false
}
func repoName(r *repository) string {
	if r == nil {
		return ""
	}
	if filepath.Base(r.Path) == ".git" {
		return filepath.Base(filepath.Dir(r.Path))
	}
	return filepath.Base(r.Path)
}
func (a *app) create() {
	if a.busy || a.repo == nil {
		return
	}
	req := a.draft
	req.Branch = strings.TrimSpace(req.Branch)
	req.Base = strings.TrimSpace(req.Base)
	repo := a.repo.Path
	a.runMutation("Creating worktree…", req.Path, func() error { return createWorktree(a.ctx, repo, req) })
}
func (a *app) mutate(action string) {
	w := a.current()
	if a.busy || w == nil {
		return
	}
	repo, path := a.repo.Path, w.Path
	a.runMutation("Running git worktree "+action+"…", path, func() error { return changeWorktree(a.ctx, repo, path, action) })
}
func (a *app) runMutation(label, selected string, fn func() error) {
	a.busy = true
	a.operation = label
	a.errorText = ""
	a.message = label
	a.errorMessage = false
	repo := a.repo.Path
	go func() {
		err := fn()
		var r *repository
		var reloadErr error
		if err == nil {
			r, reloadErr = loadRepository(a.ctx, repo)
		}
		a.host.Update(func() {
			a.busy = false
			a.operation = ""
			if err != nil {
				a.report(err)
				return
			}
			a.creating = false
			a.removing = false
			a.message = "Worktrees updated"
			a.errorMessage = false
			if reloadErr != nil {
				a.report(fmt.Errorf("Action completed, but refresh failed: %w", reloadErr))
				return
			}
			a.setRepo(r)
			a.selected = selected
			if a.current() == nil {
				a.selected = r.Trees[0].Path
			}
			a.syncChanges(false)
		})
	}()
}

func (a *app) syncChanges(reset bool) {
	a.syncHistory()
	if reset {
		a.checked = make(map[string]bool)
		a.file = ""
		a.summary, a.description = "", ""
		a.remote = ""
	}
	defer func() { // once the remote is chosen below
		a.syncCard()
		a.dropForeignFetch()
	}()
	w := a.current()
	if w == nil {
		a.selectFile("")
		return
	}
	next := make(map[string]bool)
	found := false
	for _, ch := range w.Changes {
		value, exists := a.checked[ch.Path]
		if !exists {
			value = true
		}
		next[ch.Path] = value
		if ch.Path == a.file {
			found = true
		}
	}
	a.checked = next
	if !found {
		a.file = ""
		if len(w.Changes) > 0 {
			a.file = w.Changes[0].Path
		}
	}
	valid := false
	for _, r := range a.repo.Remotes {
		if r == a.remote {
			valid = true
		}
	}
	if !valid {
		a.remote = ""
		for _, r := range a.repo.Remotes {
			if r == w.Remote {
				a.remote = r
				break
			}
		}
		if a.remote == "" {
			for _, r := range a.repo.Remotes {
				if r == "origin" {
					a.remote = r
					break
				}
			}
		}
		if a.remote == "" && len(a.repo.Remotes) > 0 {
			a.remote = a.repo.Remotes[0]
		}
	}
	a.selectFile(a.file)
}

func (a *app) selectFile(path string) {
	if a.diffCancel != nil {
		a.diffCancel()
	}
	a.diffGeneration++
	a.file, a.diff, a.diffLoading = path, "", false
	w := a.current()
	if w == nil || path == "" {
		return
	}
	var selected *change
	for _, ch := range w.Changes {
		if ch.Path == path {
			copy := ch
			selected = &copy
			break
		}
	}
	if selected == nil {
		return
	}
	ctx, cancel := context.WithCancel(a.ctx)
	a.diffCancel = cancel
	gen, dir, ch := a.diffGeneration, w.Path, *selected
	a.diffLoading = true
	go func() {
		preview, err := fileDiff(ctx, dir, ch)
		a.host.Update(func() {
			if gen != a.diffGeneration {
				return
			}
			a.diffLoading = false
			if err != nil {
				a.diff = "Could not load diff: " + err.Error()
			} else {
				a.diff = preview
			}
		})
	}()
}

func (a *app) selectedChanges() []change {
	var changes []change
	if w := a.current(); w != nil {
		for _, ch := range w.Changes {
			if a.checked[ch.Path] {
				changes = append(changes, ch)
			}
		}
	}
	return changes
}

// Refresh after failures too: hooks, transport errors and pulls can change disk state.
// done runs on the UI thread only when fn and the refresh both succeeded.
func (a *app) runGitAction(label string, clearCommit bool, fn func() error, done func()) {
	if a.busy || a.repo == nil {
		return
	}
	a.busy = true
	a.operation = label
	a.errorText = ""
	a.message = label
	a.errorMessage = false
	repo := a.repo.Path
	go func() {
		err := fn()
		r, reloadErr := loadRepository(a.ctx, repo)
		a.host.Update(func() {
			a.busy = false
			a.operation = ""
			if err == nil && clearCommit {
				a.summary, a.description = "", ""
			}
			if reloadErr == nil {
				a.setRepo(r)
				a.syncChanges(false)
			}
			a.message = "Done · repository refreshed"
			a.errorMessage = false
			if err != nil {
				a.report(err)
			} else if reloadErr != nil {
				a.report(fmt.Errorf("Action completed; refresh failed: %w", reloadErr))
			} else if done != nil {
				done()
			}
		})
	}()
}
func (a *app) commitSelected() {
	if ok, reason := a.commitBlock(); !ok {
		if reason != "" {
			a.message, a.errorMessage, a.errorText = reason, true, reason
			if strings.TrimSpace(a.summary) == "" {
				a.summaryInput.Focus()
			}
		}
		return
	}
	w := a.current()
	key := a.currentKey()
	repo, tree := a.repo.Path, a.selected
	dir, summary, description, changes := w.Path, a.summary, a.description, a.selectedChanges()
	a.card = nil
	a.runGitAction("Committing selected files…", true, func() error { return commitFiles(a.ctx, dir, summary, description, changes) }, func() {
		if a.currentKey() == key {
			a.card = &commitCard{repo: repo, tree: tree, title: strings.TrimSpace(summary)}
		}
	})
}
func (a *app) remoteAction(action string) {
	w := a.current()
	if a.busy || w == nil || action == "" || a.remote == "" {
		return
	}
	dir, remote, key, done := w.Path, a.remote, a.currentKey(), remoteResult(*w, a.remote, action)
	a.remoteFlash = flash{}
	a.cancelAutoFetch()
	a.fetchFailed = ""
	a.runGitAction("Git "+action+" · "+remote+"…", false, func() error {
		a.network.Lock() // an automatic fetch may still be ending
		defer a.network.Unlock()
		return a.syncRemote(a.ctx, dir, action, remote)
	}, func() {
		a.remoteFlash = flash{key: key, text: done}
	})
}

func (a *app) startClone() {
	if a.busy {
		return
	}
	a.repoMenu, a.treeMenu = false, false
	a.cloning, a.cloneErr = true, ""
	a.creating = false
	a.removing = false
	if a.cloneParent == "" {
		if home, err := os.UserHomeDir(); err == nil {
			a.cloneParent = filepath.Join(home, "Documents", "GitHub")
		} else {
			a.report(err)
		}
	}
	a.updateClonePath()
}

func (a *app) updateClonePath() {
	if a.clonePath != "" && a.clonePath != a.cloneAutoPath {
		return
	}
	name := cloneFolderName(a.cloneURL)
	a.clonePath = ""
	if name != "" && a.cloneParent != "" {
		a.clonePath = filepath.Join(a.cloneParent, name)
	}
	a.cloneAutoPath = a.clonePath
}

func (a *app) chooseCloneFolder() {
	if a.busy {
		return
	}
	a.busy = true
	parent := a.cloneParent
	go func() {
		path, err := a.host.PickCloneFolder(parent)
		a.host.Update(func() {
			a.busy = false
			a.report(err)
			if err != nil || path == "" {
				return
			}
			a.cloneParent = path
			a.clonePath = ""
			a.cloneAutoPath = ""
			a.updateClonePath()
		})
	}()
}
func (a *app) cloneRepository() {
	if a.busy {
		return
	}
	url, destination := strings.TrimSpace(a.cloneURL), a.clonePath
	a.busy = true
	a.errorMessage = false
	a.message = "Cloning repository…"
	a.operation = a.message
	a.errorText = ""
	a.cloneRun++
	run := a.cloneRun
	a.cloneStage, a.clonePercent, a.cloneErr = "Connecting…", -1, ""
	go func() {
		err := cloneRepository(a.ctx, url, destination, func(stage string, percent int) {
			a.host.Update(func() { a.cloneProgress(run, stage, percent) })
		})
		a.host.Update(func() {
			a.busy = false
			a.operation = ""
			a.cloneRun++ // reports still queued are late
			if err != nil {
				a.cloneStage, a.cloneErr = "", err.Error()
				a.report(err)
				return
			}
			a.cloneStage, a.clonePercent = "Opening…", 100
			a.load(destination, loadCloned)
		})
	}()
}

func (a *app) cloneProgress(run uint64, stage string, percent int) {
	if run != a.cloneRun || stage == a.cloneStage && percent <= a.clonePercent {
		return
	}
	a.cloneStage, a.clonePercent = stage, percent
}

// endClone closes the dialog once the clone is open, or cannot be.
func (a *app) endClone() {
	a.cloneURL, a.clonePath, a.cloneAutoPath, a.cloneStage = "", "", "", ""
	a.cloning = false
}

const (
	openFolder = iota
	openTerminal
	openEditor
	openReveal // select a file in the file manager
)

// copyPath copies the selected worktree's folder. Copying reads and
// changes nothing, so it also works while Git runs or when it is missing.
func (a *app) copyPath() {
	if w := a.current(); w != nil {
		a.copyText(w.Path)
	}
}

// copyMarked is copyText for a copy button, named by id: that button
// alone also shows a success mark, for s only.
func (a *app) copyMarked(id, s string) {
	a.copyFlash = flash{}
	if a.copyText(s) {
		a.copyFlash = flash{key: a.copyKey(id, s), text: "Copied"}
	}
}

func (a *app) copyKey(id, s string) string { return id + "\x00" + a.currentKey() + "\x00" + s }

func (a *app) copyText(s string) bool {
	if err := a.host.CopyText(s); err != nil {
		a.report(fmt.Errorf("Could not copy: %w", err))
		return false
	}
	a.message, a.errorMessage = "Copied "+s, false
	return true
}

func (a *app) setApps(terminal, editor string) {
	if terminal == a.terminalApp && editor == a.editorApp {
		return
	}
	a.terminalApp, a.editorApp = terminal, editor
	if a.appsChanged != nil {
		a.appsChanged()
	}
}

func (a *app) openSelected(target int) {
	if w := a.current(); w != nil {
		a.openAt(target, w.Path)
	}
}

// openAt opens a worktree's folder or one of its files.
func (a *app) openAt(target int, path string) {
	if a.busy {
		return
	}
	go func() {
		var err error
		switch target {
		case openTerminal:
			err = a.host.OpenTerminal(path)
		case openEditor:
			err = a.host.OpenEditor(path)
		case openReveal:
			a.host.ShowInFolder(path)
		default:
			err = a.host.OpenPath(path)
		}
		if err != nil {
			a.host.Update(func() { a.report(err) })
		}
	}()
}

// fileMenu acts on the changed file it was opened on, selected or not.
func (a *app) fileMenu(m *ui.Menu, w *worktree, ch change) {
	path := filepath.Join(w.Path, filepath.FromSlash(ch.Path))
	gone := strings.Contains(ch.Code, "D")
	if m.Item("Copy file path").Chosen() {
		a.copyText(path)
	}
	if m.Item("Copy relative path").Chosen() {
		a.copyText(ch.Path)
	}
	m.Separator()
	if m.Item(openLabel(a.editorApp, "editor")).Disabled(a.busy || gone).Chosen() {
		a.openAt(openEditor, path)
	}
	if m.Item("Show in file manager").Disabled(a.busy || gone).Chosen() {
		a.openAt(openReveal, path)
	}
}

func (a *app) worktreeMenu(m *ui.Menu, w worktree) {
	if m.Item("Copy path").Chosen() {
		a.copyText(w.Path)
	}
	m.Separator()
	if m.Item(openLabel(a.terminalApp, "terminal")).Disabled(a.busy || w.Prunable || w.Bare).Chosen() {
		a.openAt(openTerminal, w.Path)
	}
	if m.Item(openLabel(a.editorApp, "editor")).Disabled(a.busy || w.Prunable || w.Bare).Chosen() {
		a.openAt(openEditor, w.Path)
	}
	if m.Item("Open folder").Disabled(a.busy || w.Prunable).Chosen() {
		a.openAt(openFolder, w.Path)
	}
}
