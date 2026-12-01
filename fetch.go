package main

import (
	"context"
	"errors"
	"time"
)

// The automatic fetch (specification/visual-feedback/): after a clone, and
// when a repository is opened whose last fetch is old. It updates what is
// known of the remote and nothing else, so it needs no busy state.

const fetchAge = 5 * time.Minute

// fetchRetry is how long applying a fetch waits for a running action.
const fetchRetry = 200 * time.Millisecond

type autoFetch struct {
	repo, remote string
	ctx          context.Context
	cancel       context.CancelFunc
}

func fetchDue(last, now time.Time) bool { return last.IsZero() || now.Sub(last) > fetchAge }

func (a *app) startAutoFetch() {
	if a.repo == nil || a.remote == "" || a.busy || a.fetching != nil {
		return
	}
	ctx, cancel := context.WithCancel(a.ctx)
	f := &autoFetch{repo: a.repo.Path, remote: a.remote, ctx: ctx, cancel: cancel}
	a.fetching, a.fetchFailed = f, ""
	// The first tree is the main one, which cannot be removed meanwhile.
	dir := a.repo.Trees[0].Path
	go func() {
		a.network.Lock()
		err := ctx.Err()
		if err == nil {
			err = a.syncRemote(ctx, dir, "fetch", f.remote)
		}
		a.network.Unlock()
		a.host.Update(func() {
			if a.fetching != f {
				return
			}
			if err != nil {
				a.failAutoFetch(f, err)
				return
			}
			a.applyAutoFetch(f)
		})
	}()
}

func (a *app) failAutoFetch(f *autoFetch, err error) {
	a.cancelAutoFetch()
	a.fetchFailed, a.fetchFailKey = err.Error(), treeKey(f.repo, f.remote)
	if errors.Is(err, context.DeadlineExceeded) {
		a.fetchFailed = "The fetch timed out"
	}
}

// applyAutoFetch reads how the branches now stand to the remote. What it
// read before an action replaced the repository is read again.
func (a *app) applyAutoFetch(f *autoFetch) {
	if a.fetching != f {
		return
	}
	again := func() {
		time.AfterFunc(fetchRetry, func() {
			if f.ctx.Err() == nil {
				a.host.Update(func() { a.applyAutoFetch(f) })
			}
		})
	}
	if a.busy {
		again()
		return
	}
	gen := a.repoGen
	go func() {
		r, err := loadRepository(f.ctx, f.repo)
		a.host.Update(func() {
			switch {
			case a.fetching != f:
			case a.busy || gen != a.repoGen:
				again()
			case err != nil:
				a.failAutoFetch(f, err)
			default:
				a.cancelAutoFetch()
				a.adoptRemoteState(r)
			}
		})
	}()
}

// adoptRemoteState takes only what a fetch changes from r: the files, the
// selection and the diff on screen stay. A tree whose branch or commit
// moved meanwhile is left to the next refresh.
func (a *app) adoptRemoteState(r *repository) {
	a.repo.Fetched = r.Fetched
	for i := range a.repo.Trees {
		t := &a.repo.Trees[i]
		for _, n := range r.Trees {
			if n.Path == t.Path && n.Head == t.Head && n.Branch == t.Branch && n.StatusError == "" {
				t.Upstream, t.Remote, t.Ahead, t.Behind = n.Upstream, n.Remote, n.Ahead, n.Behind
			}
		}
	}
	a.syncHistory()
	a.syncCard()
	// The mark hides the button's name, so it must not cover a push or
	// pull the owner may be about to click.
	if _, _, _, action, _ := a.remoteState(); action == "fetch" {
		a.remoteFlash = flash{key: a.currentKey(), text: remoteDone["fetch"]}
	}
}

// cancelAutoFetch forgets the fetch at once; its Git may take a moment to
// end, which a.network tells.
func (a *app) cancelAutoFetch() {
	if a.fetching != nil {
		a.fetching.cancel()
		a.fetching = nil
	}
}

// dropForeignFetch cancels a fetch of another repository or remote.
func (a *app) dropForeignFetch() {
	if f := a.fetching; f != nil && (a.repo == nil || f.repo != a.repo.Path || f.remote != a.remote) {
		a.cancelAutoFetch()
	}
}

// fetchError is why the automatic fetch shown now failed, "" if it did not.
func (a *app) fetchError() string {
	if a.repo == nil || a.fetchFailKey != treeKey(a.repo.Path, a.remote) {
		return ""
	}
	return a.fetchFailed
}

func (a *app) fetchDetail() string {
	if a.fetchError() != "" {
		return "Couldn't fetch · click to retry"
	}
	return fetchedLabel(a.repo.Fetched, time.Now())
}
