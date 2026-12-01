package main

import (
	"context"
	"path/filepath"
	"strings"
	"time"

	"github.com/egoist/mygo/ui"
)

// historyState is the History tab. Each kind of work has a generation: a
// result for an older worktree, commit or file is dropped.
type historyState struct {
	shown bool
	dir   string // the worktree the state belongs to
	list  historyList
	limit int

	loading, loaded bool
	err             string
	gen             uint64
	cancel          context.CancelFunc

	selected      string // full hash
	detail        *commitDetail
	detailErr     string
	detailGen     uint64
	detailCancel  context.CancelFunc
	file          string
	diff          string
	diffLoading   bool
	diffGen       uint64
	diffCancel    context.CancelFunc
	detailLoading bool
}

func (a *app) showHistory() {
	if a.repo == nil {
		return
	}
	a.managing, a.removing, a.history.shown = false, false, true
	a.syncHistory()
}

// syncHistory follows the current worktree: it forgets another one's
// history, and reloads this one's while the tab is shown.
func (a *app) syncHistory() {
	h := &a.history
	w := a.current()
	dir := ""
	if w != nil && !w.Bare && !w.Prunable {
		dir = w.Path
	}
	if h.cancel != nil {
		h.cancel()
	}
	h.gen++
	h.loading = false
	if dir != h.dir {
		a.selectCommit("")
		*h = historyState{shown: h.shown, dir: dir, gen: h.gen, detailGen: h.detailGen, diffGen: h.diffGen}
	}
	if !h.shown || dir == "" {
		return
	}
	h.limit = max(h.limit, historyPage)
	ctx, cancel := context.WithCancel(a.ctx)
	h.cancel, h.loading = cancel, true
	gen, upstream, limit := h.gen, w.Upstream, h.limit
	go func() {
		list, err := loadHistory(ctx, dir, upstream, limit)
		a.host.Update(func() {
			if gen != h.gen {
				return
			}
			h.loading, h.loaded, h.err = false, true, ""
			if err != nil {
				h.list, h.err = historyList{}, err.Error()
				a.selectCommit("")
				return
			}
			h.list = list
			for _, c := range list.Commits {
				if c.Hash == h.selected {
					return // a commit never changes: keep what is shown
				}
			}
			if len(list.Commits) == 0 {
				a.selectCommit("")
			} else {
				a.selectCommit(list.Commits[0].Hash)
			}
		})
	}()
}

func (a *app) loadMoreHistory() {
	if a.history.loading {
		return
	}
	a.history.limit += historyPage
	a.syncHistory()
}

func (a *app) selectCommit(hash string) {
	h := &a.history
	if h.detailCancel != nil {
		h.detailCancel()
	}
	h.detailGen++
	h.selected, h.detail, h.detailErr, h.detailLoading = hash, nil, "", false
	a.selectHistoryFile("")
	if hash == "" {
		return
	}
	ctx, cancel := context.WithCancel(a.ctx)
	h.detailCancel, h.detailLoading = cancel, true
	gen, dir := h.detailGen, h.dir
	go func() {
		detail, err := loadCommit(ctx, dir, hash)
		a.host.Update(func() {
			if gen != h.detailGen {
				return
			}
			h.detailLoading = false
			if err != nil {
				h.detailErr = err.Error()
				return
			}
			h.detail = detail
			if len(detail.Files) > 0 {
				a.selectHistoryFile(detail.Files[0].Path)
			}
		})
	}()
}

func (a *app) selectHistoryFile(path string) {
	h := &a.history
	if h.diffCancel != nil {
		h.diffCancel()
	}
	h.diffGen++
	h.file, h.diff, h.diffLoading = path, "", false
	if h.detail == nil || path == "" {
		return
	}
	for _, ch := range h.detail.Files {
		if ch.Path != path {
			continue
		}
		ctx, cancel := context.WithCancel(a.ctx)
		h.diffCancel, h.diffLoading = cancel, true
		gen, dir, parent, hash := h.diffGen, h.dir, h.detail.Parent, h.selected
		go func() {
			diff, err := commitFileDiff(ctx, dir, parent, hash, ch)
			a.host.Update(func() {
				if gen != h.diffGen {
					return
				}
				h.diffLoading, h.diff = false, diff
				if err != nil {
					h.diff = "Could not load diff: " + err.Error()
				}
			})
		}()
		return
	}
}

func (a *app) historySidebar(c *ui.Context) {
	h := &a.history
	w := a.current()
	now := time.Now()
	ui.Column(c).FillWidth().Grow(1).MinHeight(0).Children(func() {
		note := func(s string, color ui.Color) {
			ui.Text(c, s).FontSize(12).TextColor(color).Wrap().FillWidth().Padding(14)
		}
		switch {
		case h.dir == "":
			note("This worktree has no history to show.", muted)
			return
		case h.err != "":
			note(h.err, red)
			return
		case !h.loaded:
			note("Loading history…", muted)
			return
		case len(h.list.Commits) == 0:
			note("No commits yet", muted)
			return
		}
		if w != nil && w.Upstream == "" {
			ui.Text(c, "Not published: no upstream to compare with").FontSize(11).TextColor(muted).SingleLine().FillWidth().Padding(10, 14, 4, 14)
		}
		ui.Scroll(c).Grow(1).MinHeight(0).FillWidth().Children(func() {
			ui.Column(c).FillWidth().Children(func() {
				for _, cm := range h.list.Commits {
					c.Key("commit:" + cm.Hash)
					b := ui.ButtonBase(c).FillWidth().Height(48).Shrink(0).Padding(0, 14).Gap(8).Justify(ui.Start).
						Label("Commit "+cm.Short+": "+cm.Subject).Tooltip(cm.Subject).TextColor(text).BorderWidth(0, 0, 1, 0).BorderColor(softLine).Transition(hoverFade)
					if cm.Hash == h.selected {
						b.Background(accent.Alpha(0.14))
					} else if b.Hovered() {
						b.Background(raised)
					}
					b.OnClick(func() { a.selectCommit(cm.Hash) })
					b.ContextMenu(func(m *ui.Menu) {
						if m.Item("Copy SHA").Chosen() {
							a.copyText(cm.Hash)
						}
					})
					b.Children(func() {
						ui.Column(c).Grow(1).Basis(0).MinWidth(0).Gap(3).Children(func() {
							ui.Text(c, cm.Subject).FontSize(12.5).FontWeight(600).SingleLine().FillWidth()
							ui.Text(c, cm.Author+" · "+relativeTime(cm.Time, now)).FontSize(10.5).TextColor(muted).SingleLine().FillWidth()
						})
						if cm.Unpushed {
							ui.Icon(c, icPush).FontSize(13).TextColor(accent).Shrink(0).Label("Not pushed").Tooltip("Not pushed to " + w.Upstream)
						}
					})
				}
				if h.list.More {
					label := "Load more"
					if h.loading {
						label = "Loading…"
					}
					ui.Column(c).FillWidth().Padding(10).Children(func() {
						ui.Button(c, label).Label("Load more commits").FillWidth().Disabled(h.loading).OnClick(a.loadMoreHistory)
					})
				}
			})
		})
	})
}

func (a *app) historyView(c *ui.Context) {
	h := &a.history
	var cm *historyCommit
	for i := range h.list.Commits {
		if h.list.Commits[i].Hash == h.selected {
			cm = &h.list.Commits[i]
		}
	}
	if cm == nil {
		return
	}
	width, height := c.Size()
	ui.Column(c).Fill().MinHeight(0).Children(func() {
		ui.Column(c).FillWidth().Shrink(0).Padding(12, 16).Gap(6).Background(panel).BorderWidth(0, 0, 1, 0).BorderColor(softLine).Children(func() {
			ui.Text(c, cm.Subject).FontSize(14).FontWeight(700).Wrap().FillWidth()
			ui.Row(c).FillWidth().Gap(8).Children(func() {
				ui.Text(c, cm.Author+" · "+cm.Time.Format("Jan 2, 2006 15:04")).FontSize(11.5).TextColor(muted).SingleLine().Shrink(1).MinWidth(0)
				ui.Text(c, cm.Short).Font("monospace").FontSize(11.5).TextColor(accent).Shrink(0)
				a.copyButton(c, "Copy SHA", cm.Hash)
			})
			if h.detail != nil {
				if _, body, ok := strings.Cut(h.detail.Message, "\n"); ok && strings.TrimSpace(body) != "" {
					ui.Scroll(c).FillWidth().MaxHeight(min(120, float32(height)/6)).Children(func() {
						ui.Text(c, strings.TrimSpace(body)).FontSize(12).Wrap().FillWidth().Selectable()
					})
				}
			}
		})
		switch {
		case h.detailErr != "":
			ui.Text(c, h.detailErr).FontSize(12).TextColor(red).Wrap().Padding(16)
			return
		case h.detail == nil:
			ui.Text(c, "Loading commit…").FontSize(12).TextColor(muted).Padding(16)
			return
		case len(h.detail.Files) == 0:
			ui.Text(c, "This commit changes no files.").FontSize(12).TextColor(muted).Padding(16)
			return
		}
		files := float32(230)
		if width < 1000 {
			files = 150
		}
		ui.Row(c).FillWidth().Grow(1).MinHeight(0).AlignItems(ui.Stretch).Children(func() {
			ui.Column(c).Width(files).Shrink(0).MinHeight(0).Background(panel).BorderWidth(0, 1, 0, 0).BorderColor(softLine).Children(func() {
				ui.Scroll(c).Grow(1).MinHeight(0).FillWidth().Children(func() {
					ui.Column(c).FillWidth().Padding(4, 0).Children(func() {
						for _, ch := range h.detail.Files {
							c.Key("history-file:" + ch.Path)
							title := ch.Path
							if ch.From != "" {
								title = ch.From + " → " + ch.Path
							}
							b := ui.ButtonBase(c).FillWidth().Height(28).Shrink(0).Padding(0, 12).Gap(8).Justify(ui.Start).Label("File: " + ch.Path).Tooltip(title).TextColor(text).Transition(hoverFade)
							if ch.Path == h.file {
								b.Background(accent.Alpha(0.14))
							} else if b.Hovered() {
								b.Background(raised)
							}
							b.OnClick(func() { a.selectHistoryFile(ch.Path) }).Children(func() {
								ui.Text(c, filepath.Base(ch.Path)).FontSize(12).SingleLine().Grow(1).Basis(0).MinWidth(0)
								statusMark(c, ch.Code)
							})
						}
					})
				})
			})
			ui.Column(c).Grow(1).Basis(0).MinWidth(0).MinHeight(0).Children(func() {
				if h.file != "" {
					renderDiff(c, "history:"+h.selected+":"+h.file, h.file, h.diff, h.diffLoading)
				}
			})
		})
	})
}
