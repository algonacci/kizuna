package main

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

// pump runs queued updates until ready.
func pump(t *testing.T, h *fakeHost, ready func() bool) {
	t.Helper()
	timer := time.NewTimer(20 * time.Second)
	defer timer.Stop()
	for !ready() {
		select {
		case fn := <-h.queue:
			fn()
		case <-timer.C:
			t.Fatal("timed out")
		}
	}
}

// heldSync records remote actions. A fetch waits for release, or, once
// cancelled, for ended, as a Git that takes a moment to end does.
type heldSync struct {
	mu             sync.Mutex
	calls          []string
	running, most  int32
	started        chan struct{}
	release, ended chan struct{}
}

func holdSync(a *app) *heldSync {
	s := &heldSync{started: make(chan struct{}, 8), release: make(chan struct{}), ended: make(chan struct{})}
	a.syncRemote = func(ctx context.Context, dir, action, remote string) error {
		n := atomic.AddInt32(&s.running, 1)
		defer atomic.AddInt32(&s.running, -1)
		s.mu.Lock()
		s.calls = append(s.calls, action)
		first := len(s.calls) == 1
		s.most = max(s.most, n)
		s.mu.Unlock()
		s.started <- struct{}{}
		if first {
			select {
			case <-s.release:
			case <-ctx.Done():
				<-s.ended
				return ctx.Err()
			}
		}
		return syncRemote(ctx, dir, action, remote)
	}
	return s
}

func (s *heldSync) list() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return strings.Join(s.calls, " ")
}

func TestFetchDue(t *testing.T) {
	now := time.Now()
	for _, tc := range []struct {
		last time.Time
		want bool
	}{{time.Time{}, true}, {now.Add(-2 * time.Minute), false}, {now.Add(-fetchAge), false}, {now.Add(-fetchAge - time.Second), true}} {
		if got := fetchDue(tc.last, now); got != tc.want {
			t.Errorf("%v: %v", now.Sub(tc.last), got)
		}
	}
}

// KIZ-VF-004, KIZ-VF-010: a clone of a real (file://) remote.
func TestCloneFetchesOnce(t *testing.T) {
	source := repoFixture(t)
	bare := filepath.Join(t.TempDir(), "remote.git")
	testGit(t, source, "clone", "--bare", source, bare)
	for _, empty := range []bool{false, true} {
		if empty {
			bare = filepath.Join(t.TempDir(), "empty.git")
			testGit(t, source, "init", "--bare", bare)
		}
		a, h := appFixture(t)
		var calls int32
		a.syncRemote = func(ctx context.Context, dir, action, remote string) error {
			atomic.AddInt32(&calls, 1)
			return syncRemote(ctx, dir, action, remote)
		}
		tt := ui.NewTester(a.view, 1180, 780)
		a.startClone()
		a.cloneURL, a.clonePath = "file://"+filepath.ToSlash(bare), filepath.Join(t.TempDir(), "cloned")
		if !strings.HasPrefix(filepath.ToSlash(bare), "/") {
			a.cloneURL = "file:///" + filepath.ToSlash(bare)
		}
		a.cloneRepository()
		tt.Frame()
		if !hasExact(tt, "Connecting…") {
			t.Errorf("no stage while cloning: %q", tt.Texts())
		}
		pump(t, h, func() bool { return a.repo != nil || a.errorMessage })
		if a.errorMessage || a.cloning || a.cloneURL != "" {
			t.Fatalf("empty %v: %s", empty, a.message)
		}
		pump(t, h, func() bool { return a.fetching == nil })
		if n := atomic.LoadInt32(&calls); n != 1 || a.fetchError() != "" {
			t.Fatalf("empty %v: %d fetches, error %q", empty, n, a.fetchError())
		}
		if _, err := os.Stat(filepath.Join(a.repo.Path, "FETCH_HEAD")); err != nil {
			t.Fatal(err)
		}
		if !empty {
			tt.Frame()
			if a.repo.Fetched.IsZero() || !hasExact(tt, "Fetched") {
				t.Fatalf("fetched %v, %q", a.repo.Fetched, tt.Texts())
			}
		}
		// Nothing else fetches: refreshes, worktrees, and a fresh reopen.
		a.refresh()
		await(t, a, h)
		a.selectTree(a.selected)
		if !empty {
			a.openRepository(a.repo.Path)
			await(t, a, h)
		}
		if n := atomic.LoadInt32(&calls); n != 1 || a.fetching != nil {
			t.Fatalf("empty %v: %d fetches afterwards", empty, n)
		}
	}
}

// KIZ-VF-004: an old fetch makes opening fetch, once.
func TestOpenFetchesWhenOld(t *testing.T) {
	a, h, _, _ := quickFixture(t)
	s := holdSync(a)
	a.openRepository(a.repo.Path)
	await(t, a, h)
	if a.fetching != nil {
		t.Fatal("fetched a fresh repository")
	}
	old := time.Now().Add(-time.Hour)
	if err := os.Chtimes(filepath.Join(a.repo.Path, "FETCH_HEAD"), old, old); err != nil {
		t.Fatal(err)
	}
	for range 2 {
		a.openRepository(a.repo.Path)
		await(t, a, h)
	}
	<-s.started
	close(s.release)
	pump(t, h, func() bool { return a.fetching == nil })
	if s.list() != "fetch" {
		t.Fatalf("calls %q", s.list())
	}
}

// KIZ-VF-005, KIZ-VF-007: typing, checking and committing go on, and the
// fetch's older reading does not undo the commit.
func TestAutoFetchLeavesWorkAlone(t *testing.T) {
	a, h, tt, bare := quickFixture(t)
	editFile(t, a, h, tt, "a.txt")
	editFile(t, a, h, tt, "b.txt")
	awaitDiff(t, a, h)
	// Someone else pushes.
	other := filepath.Join(t.TempDir(), "other")
	testGit(t, a.current().Path, "clone", bare, other)
	testGit(t, other, "-c", "user.name=x", "-c", "user.email=x@example.invalid", "commit", "--allow-empty", "-m", "theirs")
	testGit(t, other, "push", "origin", "HEAD:main")

	s := holdSync(a)
	a.startAutoFetch()
	<-s.started
	message, diff, gen := a.message, a.diff, a.diffGeneration
	if a.busy || a.operation != "" || len(a.quitReasons()) != 0 {
		t.Fatal("an automatic fetch made Kizuna busy")
	}
	tt.Frame()
	if !hasExact(tt, "Fetching…") {
		t.Fatalf("no sign of the fetch: %q", tt.Texts())
	}
	if err := tt.Click("Commit summary"); err != nil {
		t.Fatal(err)
	}
	tt.Type("mine")
	if err := tt.Click("Include: b.txt"); err != nil {
		t.Fatal(err)
	}
	if err := tt.Click("Commit summary"); err != nil {
		t.Fatal(err)
	}
	close(s.release)
	pump(t, h, func() bool { return a.fetching == nil })
	tt.Frame()
	if a.summary != "mine" || a.checked["b.txt"] || !a.checked["a.txt"] || !tt.Focused("Commit summary") {
		t.Fatalf("summary %q checked %v focused %v", a.summary, a.checked, tt.Focused("Commit summary"))
	}
	if a.message != message || a.diff != diff || a.diffGeneration != gen {
		t.Fatal("the fetch touched the status or the diff")
	}
	if a.current().Behind != 1 {
		t.Fatalf("behind %d after the fetch", a.current().Behind)
	}
	if _, _, _, action, _ := a.remoteState(); action != "pull" || hasExact(tt, "Fetched") {
		t.Fatalf("action %q; the mark must not cover Pull", action)
	}

	// Commit while a fetch has read the repository but not shown it.
	f := &autoFetch{repo: a.repo.Path, remote: a.remote}
	f.ctx, f.cancel = context.WithCancel(a.ctx)
	a.fetching = f
	a.applyAutoFetch(f)
	a.commitSelected()
	await(t, a, h)
	head := a.current().Head
	pump(t, h, func() bool { return a.fetching == nil })
	if w := a.current(); w.Head != head || w.Ahead != 1 || w.Behind != 1 || len(w.Changes) != 1 || a.card == nil {
		t.Fatalf("after the commit: %+v card %v", w, a.card)
	}
}

// KIZ-VF-006: the owner's action runs once, after the fetch has ended.
func TestOwnerActionWaitsForAutoFetch(t *testing.T) {
	for _, action := range []string{"push", "pull", "fetch"} {
		t.Run(action, func(t *testing.T) {
			a, h, _, _ := quickFixture(t)
			s := holdSync(a)
			a.startAutoFetch()
			<-s.started
			a.remoteAction(action)
			a.remoteAction(action)
			if a.fetching != nil || !a.busy {
				t.Fatal("the fetch was not cancelled for the action")
			}
			select {
			case <-s.started:
				t.Fatal("the action began while the fetch was ending")
			case <-time.After(150 * time.Millisecond):
			}
			close(s.ended)
			await(t, a, h)
			if s.list() != "fetch "+action || s.most != 1 || a.errorMessage || a.fetchError() != "" {
				t.Fatalf("calls %q, at once %d, %q, %q", s.list(), s.most, a.message, a.fetchError())
			}
		})
	}
}

// KIZ-VF-007: a late result of another repository or remote is dropped.
func TestAutoFetchEndsWithItsRepositoryAndRemote(t *testing.T) {
	a, h, _, _ := quickFixture(t)
	other := repoFixture(t)
	s := holdSync(a)
	a.startAutoFetch()
	<-s.started
	f := a.fetching
	a.openRepository(other)
	await(t, a, h)
	if a.fetching != nil || f.ctx.Err() == nil {
		t.Fatal("the fetch outlived its repository")
	}
	close(s.ended)
	a.network.Lock() // it has ended
	a.network.Unlock()
	time.Sleep(20 * time.Millisecond)
	for len(h.queue) > 0 {
		(<-h.queue)()
	}
	if !a.repo.Fetched.IsZero() || a.fetchError() != "" || a.remoteFlash.text != "" {
		t.Fatal("a late fetch changed another repository")
	}

	f = &autoFetch{repo: a.repo.Path, remote: "origin"}
	f.ctx, f.cancel = context.WithCancel(a.ctx)
	a.fetching, a.remote = f, "fork"
	a.dropForeignFetch()
	if a.fetching != nil || f.ctx.Err() == nil {
		t.Fatal("the fetch outlived its remote")
	}
}

// KIZ-VF-008
func TestAutoFetchFailure(t *testing.T) {
	a, h, tt, _ := quickFixture(t)
	message := a.message
	calls := 0
	fail := errors.New("no network")
	a.syncRemote = func(context.Context, string, string, string) error { calls++; return fail }
	a.startAutoFetch()
	pump(t, h, func() bool { return a.fetching == nil })
	tt.Frame()
	if !hasExact(tt, "Couldn't fetch · click to retry") || tt.HasText("Fetched") || a.message != message || a.errorMessage {
		t.Fatalf("failure: %q, status %q", tt.Texts(), a.message)
	}
	if !strings.Contains(a.remoteTooltip("x"), "no network") {
		t.Fatal("the tooltip has no reason")
	}
	// With something to push, the count matters more than the failure.
	a.current().Ahead = 1
	if _, _, detail, _, _ := a.remoteState(); detail != "1 commit to push" {
		t.Fatalf("detail %q", detail)
	}
	a.current().Ahead = 0
	a.refresh()
	await(t, a, h)
	if calls != 1 {
		t.Fatalf("retried by itself: %d calls", calls)
	}
	fail = nil
	a.syncRemote = syncRemote
	tt.Frame()
	click(t, tt, "Fetch origin")
	await(t, a, h)
	tt.Frame()
	if a.fetchError() != "" || !hasExact(tt, "Fetched") {
		t.Fatalf("retry: %q %q", a.fetchError(), tt.Texts())
	}

	a.syncRemote = func(context.Context, string, string, string) error { return context.DeadlineExceeded }
	a.startAutoFetch()
	pump(t, h, func() bool { return a.fetching == nil })
	if a.fetchError() != "The fetch timed out" {
		t.Fatalf("timeout: %q", a.fetchError())
	}

	// Quitting asks nothing and cancels it.
	s := holdSync(a)
	a.startAutoFetch()
	<-s.started
	f := a.fetching
	a.requestQuit()
	if a.confirmQuit || !h.quit {
		t.Fatal("the automatic fetch held the window open")
	}
	a.cancel()
	if f.ctx.Err() == nil {
		t.Fatal("quitting did not cancel the fetch")
	}
	close(s.ended)
}

// KIZ-VF-010
func TestProgressReader(t *testing.T) {
	out := "Cloning into 'x'...\nremote: Enumerating objects: 9, done.        \n" +
		"remote: Counting objects:  50% (1/2)\rremote: Counting objects: 100% (2/2), done.\n" +
		"Receiving objects:   0% (0/9)\rReceiving objects:  42% (4/9), 1.2 MiB | 3 MiB/s\rReceiving objects: 999% (9/9)\r" +
		"Receiving objects: 100% (9/9), done.\nResolving deltas:  80% (4/5)\r" + strings.Repeat("z", 5000) +
		"\nfatal: it broke: 7% (of it)\nResolving deltas: 100% (5/5), done."
	want := "Receiving objects 0|Receiving objects 42|Receiving objects 100|Resolving deltas 80|Resolving deltas 100"
	for _, size := range []int{1, 7, len(out)} {
		var got []string
		var rest cappedOutput
		p := &progressReader{rest: &rest, report: func(stage string, percent int) {
			got = append(got, stage+" "+strconv.Itoa(percent))
		}}
		for b := []byte(out); len(b) > 0; {
			n := min(size, len(b))
			if w, err := p.Write(b[:n]); w != n || err != nil {
				t.Fatal(w, err)
			}
			b = b[n:]
		}
		p.flush()
		if strings.Join(got, "|") != want {
			t.Errorf("size %d: %q", size, got)
		}
		if s := rest.String(); !strings.Contains(s, "fatal: it broke: 7% (of it)") || strings.Contains(s, "Receiving") || strings.Contains(s, "Counting") {
			t.Errorf("size %d: rest %q", size, strings.ReplaceAll(s, "z", ""))
		}
	}
}

func TestCloneProgressNeverGoesBack(t *testing.T) {
	a, _ := appFixture(t)
	a.cloneRun, a.cloneStage, a.clonePercent = 2, "Connecting…", -1
	for _, tc := range []struct {
		run     uint64
		stage   string
		percent int
		want    int
	}{
		{2, "Receiving objects", 40, 40}, {2, "Receiving objects", 30, 40}, {1, "Receiving objects", 90, 40},
		{2, "Resolving deltas", 10, 10}, {1, "Receiving objects", 100, 10},
	} {
		a.cloneProgress(tc.run, tc.stage, tc.percent)
		if a.clonePercent != tc.want {
			t.Errorf("%+v: %d", tc, a.clonePercent)
		}
	}
}

func TestCloneFailureStaysInItsDialog(t *testing.T) {
	a, h := appFixture(t)
	tt := ui.NewTester(a.view, 760, 520)
	a.startClone()
	a.cloneURL = "file:///no/such/repository.git"
	a.clonePath = filepath.Join(t.TempDir(), "x")
	url, path := a.cloneURL, a.clonePath
	a.cloneRepository()
	await(t, a, h)
	tt.Frame()
	if !a.cloning || a.cloneErr == "" || a.cloneStage != "" || a.cloneURL != url || a.clonePath != path || !tt.HasText("Clone and open") {
		t.Fatalf("cloning %v err %q url %q path %q", a.cloning, a.cloneErr, a.cloneURL, a.clonePath)
	}
	if b, ok := tt.Find("Clone and open"); !ok || b.Y+b.H > 520 {
		t.Fatalf("the button left the window: %+v", b)
	}
}

func TestRedact(t *testing.T) {
	for in, want := range map[string]string{
		"unable to access 'https://me:s3cret@host/x.git/'": "unable to access 'https://host/x.git/'",
		"https://ghp_token@github.com/o/r":                 "https://github.com/o/r",
		"HTTP://u:p@ss@h/r":                                "HTTP://h/r",
		"ssh://git:pw@host/r":                              "ssh://git@host/r",
		"ssh://git@host/r":                                 "ssh://git@host/r",
		"git@github.com:o/r.git":                           "git@github.com:o/r.git",
		"https://github.com/o/r and a@b.c":                 "https://github.com/o/r and a@b.c",
	} {
		if got := redact(in); got != want {
			t.Errorf("%q: %q want %q", in, got, want)
		}
	}
	if err := redactError(context.Canceled); err != context.Canceled {
		t.Fatal("lost the cancellation")
	}
}

// KIZ-VF-007: a tree that moved meanwhile, as by a commit in a terminal,
// keeps its counts until the next refresh reads all of it.
func TestAdoptRemoteStateSkipsMovedTrees(t *testing.T) {
	a, _, _, _ := quickFixture(t)
	w := a.current()
	for _, change := range []func(*worktree){
		func(n *worktree) { n.Head = "moved" },
		func(n *worktree) { n.Branch = "other" },
		func(n *worktree) { n.StatusError = "unreadable" },
	} {
		n := *w
		n.Ahead, n.Behind = 7, 7
		change(&n)
		a.adoptRemoteState(&repository{Path: a.repo.Path, Trees: []worktree{n}})
		if w.Ahead != 0 || w.Behind != 0 {
			t.Fatalf("took the counts of %+v", n)
		}
	}
}
