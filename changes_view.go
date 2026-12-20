package main

import (
	"fmt"
	"path/filepath"
	"strings"

	"github.com/egoist/mygo/ui"
)

func (a *app) commitLabel(w *worktree) string {
	if w.Detached {
		return "Commit to detached HEAD"
	}
	name := []rune(branchLabel(*w))
	if len(name) > 30 {
		name = append(name[:29], '…')
	}
	return "Commit to " + string(name)
}

func (a *app) changesSidebar(c *ui.Context) {
	w := a.current()
	if w == nil {
		return
	}
	_, height := c.Size()
	compact := height < 680
	rowHeight := float32(32)
	if compact {
		rowHeight = 28
	}
	selected := len(a.selectedChanges())
	ui.Column(c).FillWidth().Grow(1).MinHeight(0).Children(func() {
		ui.Row(c).FillWidth().Height(36).Shrink(0).Padding(0, 14).Gap(10).BorderWidth(0, 0, 1, 0).BorderColor(softLine).Children(func() {
			all := len(w.Changes) > 0 && selected == len(w.Changes)
			ui.Checkbox(c, &all, "").Label("Select all").Disabled(a.busy || len(w.Changes) == 0).OnChange(func() {
				for _, ch := range w.Changes {
					a.checked[ch.Path] = all
				}
			})
			summary := fmt.Sprintf("%d changed files", len(w.Changes))
			switch {
			case len(w.Changes) == 0:
				summary = "No changed files"
			case len(w.Changes) == 1:
				summary = "1 changed file"
			case len(w.Changes) > 0 && selected != len(w.Changes):
				summary = fmt.Sprintf("%d of %d files selected", selected, len(w.Changes))
			}
			ui.Text(c, summary).FontSize(11.5).TextColor(muted).SingleLine().Grow(1).Basis(0).MinWidth(0)
		})
		ui.Scroll(c).Grow(1).MinHeight(0).FillWidth().Children(func() {
			// Keyed by worktree: rows leave softly after a commit, not when
			// another worktree's list replaces this one.
			c.Key("files:" + a.currentKey())
			ui.Column(c).FillWidth().Padding(4, 0).Children(func() {
				for _, ch := range w.Changes {
					c.Key("file:" + ch.Path)
					row := ui.Row(c).FillWidth().Height(rowHeight).Padding(0, 14).Gap(10).Transition(rowExit)
					dim := faint
					if a.file == ch.Path || row.Hovered() {
						dim = muted
					}
					if a.file == ch.Path {
						row.Background(chosen)
					} else if row.Hovered() {
						row.Background(softLine)
					}
					row.ContextMenu(func(m *ui.Menu) { a.fileMenu(m, w, ch) })
					row.Children(func() {
						checked := a.checked[ch.Path]
						ui.Checkbox(c, &checked, "").Label("Include: " + ch.Path).Disabled(a.busy).OnChange(func() { a.checked[ch.Path] = checked })
						path := ch.Path
						if ch.From != "" {
							path = ch.From + " → " + ch.Path
						}
						b := ui.ButtonBase(c).Grow(1).Basis(0).MinWidth(0).FillHeight().Gap(8).Justify(ui.Start).Label("Change: " + ch.Path).Tooltip(path).TextColor(text)
						b.OnClick(func() { a.selectFile(ch.Path) }).Children(func() {
							ui.Row(c).Grow(1).Basis(0).MinWidth(0).Gap(6).Children(func() {
								ui.Text(c, filepath.Base(ch.Path)).FontSize(12.5).SingleLine().Shrink(0).MaxWidth(200)
								if dir := filepath.Dir(ch.Path); dir != "." {
									ui.Text(c, dir).FontSize(11).TextColor(dim).SingleLine().Grow(1).Basis(0).MinWidth(0)
								}
							})
							statusMark(c, ch.Code)
						})
					})
				}
			})
		})
		padding, gap, descriptionHeight := float32(12), float32(8), float32(64)
		if compact {
			padding, gap, descriptionHeight = 10, 6, 36
		}
		ui.Column(c).FillWidth().Shrink(0).Padding(padding).Gap(gap).BorderWidth(1, 0, 0, 0).BorderColor(softLine).Children(func() {
			a.commitCardView(c)
			disabled := a.busy || w.Bare || w.Prunable || w.StatusError != ""
			// Keyed: the card above comes and goes, and unkeyed siblings would
			// hand their focus and state to one another.
			c.Key("commit-summary")
			ui.TextInput(c, &a.summary).Bind(&a.summaryInput).Label("Commit summary").Placeholder("Summary (required)").FillWidth().Disabled(disabled).OnChange(a.messageTyped)
			c.Key("commit-description")
			ui.TextArea(c, &a.description).Label("Commit description").Placeholder("Description").FillWidth().Height(descriptionHeight).MinHeight(descriptionHeight).Disabled(disabled).OnChange(a.messageTyped)
			c.Key("commit-button")
			a.commitButton(c, w, selected)
		})
	})
}

func (a *app) diffView(c *ui.Context) {
	w := a.current()
	if w == nil {
		return
	}
	if a.file == "" {
		a.emptyState(c, w)
		return
	}
	ui.Column(c).Fill().Children(func() {
		ui.Column(c).Grow(1).Basis(0).MinHeight(0).FillWidth().Children(func() {
			renderDiff(c, "diff:"+a.selected+":"+a.file, a.file, a.diff, a.diffLoading, func() {
				path := filepath.Join(w.Path, filepath.FromSlash(a.file))
				enabled := !a.busy && !w.Prunable && !a.fileGone(w, a.file)
				a.openButton(c, "diff-open", "file", path, enabled, func() { a.openAt(openEditor, path) })
			})
		})
		a.worktreeActions(c, w)
	})
}

// worktreeActions is the bar under a file's diff: what the no-changes
// page offers, still at hand while changes are shown. View on GitHub
// stays the status bar's alone, so the bar fits a small window.
func (a *app) worktreeActions(c *ui.Context, w *worktree) {
	usable := !a.busy && !w.Prunable
	c.Key("worktree-actions")
	ui.Row(c).FillWidth().Height(36).Shrink(0).Padding(0, 10).Gap(2).Background(panel).
		BorderWidth(1, 0, 0, 0).BorderColor(softLine).AlignItems(ui.Center).Label("Worktree actions").Children(func() {
		a.actionButton(c, "act-terminal", icTerminal, openLabel(a.terminalApp, "terminal"), w.Path, usable && !w.Bare, func() { a.openSelected(openTerminal) })
		a.actionButton(c, "act-editor", icCode, openLabel(a.editorApp, "editor"), w.Path, usable && !w.Bare, func() { a.openSelected(openEditor) })
		a.actionButton(c, "act-folder", icFolder, "Open folder", w.Path, usable, func() { a.openSelected(openFolder) })
		a.copyPathText(c, "actions", 26)
	})
}

// actionButton is a worktree action with its icon and word, in the look
// of Copy path.
func (a *app) actionButton(c *ui.Context, key string, ic *ui.SVG, word, path string, enabled bool, run func()) {
	c.Key(key)
	b := ui.ButtonBase(c).Height(26).Padding(0, 8).Shrink(0).Radius(smallRadius).Gap(6).Center().
		Label(word).Tooltip(path).Disabled(!enabled).TextColor(muted).Transition(hoverFade)
	if !enabled {
		b.TextColor(faint)
	} else if b.Hovered() {
		b.Background(raised).TextColor(text)
	}
	pressable(c, b).OnClick(run).Children(func() {
		ui.Icon(c, ic).FontSize(13).Shrink(0)
		ui.Text(c, word).FontSize(11.5).FontWeight(500).SingleLine()
	})
}

// fileGone says the changed file was deleted, so there is nothing to open.
func (a *app) fileGone(w *worktree, file string) bool {
	for _, ch := range w.Changes {
		if ch.Path == file {
			return strings.Contains(ch.Code, "D")
		}
	}
	return false
}

// renderDiff shows one file's unified diff; key keeps its scroll its own.
func renderDiff(c *ui.Context, key, file, diff string, loading bool, actions func()) {
	ui.Column(c).Fill().Children(func() {
		ui.Row(c).FillWidth().Height(36).Shrink(0).Padding(0, 16).Gap(10).Background(panel).BorderWidth(0, 0, 1, 0).BorderColor(softLine).Children(func() {
			c.Key("title:" + key)
			ui.Text(c, file).Transition(fadeIn).FontSize(12).FontWeight(600).SingleLine().Grow(1).Basis(0).MinWidth(0).Tooltip(file)
			added, removed := 0, 0
			for _, s := range strings.Split(diff, "\n") {
				if strings.HasPrefix(s, "+") && !strings.HasPrefix(s, "+++") {
					added++
				}
				if strings.HasPrefix(s, "-") && !strings.HasPrefix(s, "---") {
					removed++
				}
			}
			ui.Text(c, fmt.Sprintf("+%d", added)).Font("monospace").FontSize(11).TextColor(green)
			ui.Text(c, fmt.Sprintf("−%d", removed)).Font("monospace").FontSize(11).TextColor(red)
			if actions != nil {
				actions()
			}
		})
		c.Key(key)
		ui.Scroll(c).Grow(1).MinHeight(0).FillWidth().Children(func() {
			ui.Column(c).FillWidth().Padding(8, 0).Children(func() {
				if loading {
					ui.Text(c, "Loading diff…").TextColor(muted).Padding(20)
					return
				}
				lines := strings.Split(diff, "\n")
				oldLine, newLine := 0, 0
				inHunk := false
				for i, s := range lines {
					if strings.HasPrefix(s, "diff --git ") {
						inHunk = false
						continue
					}
					if !inHunk && (strings.HasPrefix(s, "index ") || strings.HasPrefix(s, "--- ") || strings.HasPrefix(s, "+++ ")) {
						continue
					}
					if i >= 2500 {
						ui.Text(c, "Preview limited to 2,500 lines.").Padding(16).TextColor(amber)
						break
					}
					color, bg := text, canvas
					oldNumber, newNumber := "", ""
					if strings.HasPrefix(s, "@@ ") {
						parts := strings.Fields(s)
						if len(parts) >= 3 {
							fmt.Sscanf(strings.Split(parts[1], ",")[0], "-%d", &oldLine)
							fmt.Sscanf(strings.Split(parts[2], ",")[0], "+%d", &newLine)
							inHunk = true
						}
					} else if strings.HasPrefix(s, "diff ") {
						inHunk = false
					} else if inHunk {
						switch {
						case strings.HasPrefix(s, "+"):
							newNumber = fmt.Sprint(newLine)
							newLine++
						case strings.HasPrefix(s, "-"):
							oldNumber = fmt.Sprint(oldLine)
							oldLine++
						case strings.HasPrefix(s, " "):
							oldNumber, newNumber = fmt.Sprint(oldLine), fmt.Sprint(newLine)
							oldLine++
							newLine++
						}
					}
					if len(s) > 4000 {
						s = s[:4000] + " … [long line truncated]"
					}
					switch {
					case strings.HasPrefix(s, "+++") || strings.HasPrefix(s, "---"):
						color = muted
					case strings.HasPrefix(s, "+"):
						color = green
						bg = addBg
					case strings.HasPrefix(s, "-"):
						color = red
						bg = delBg
					case strings.HasPrefix(s, "@@"):
						color = accentInk
						bg = hunkBg
					case strings.HasPrefix(s, "diff ") || strings.HasPrefix(s, "index "):
						color = muted
					}
					// Wrap long lines instead of clipping code off the edge of the viewport.
					ui.Row(c).FillWidth().MinHeight(22).Padding(2, 16).Gap(12).Background(bg).AlignItems(ui.Start).Children(func() {
						ui.Text(c, oldNumber).Font("monospace").FontSize(10).TextColor(muted).Width(28).Shrink(0)
						ui.Text(c, newNumber).Font("monospace").FontSize(10).TextColor(muted).Width(28).Shrink(0)
						ui.Text(c, s).Font("monospace").FontSize(12).TextColor(color).Grow(1).MinWidth(0)
					})
				}
			})
		})
	})
}

// emptyState is the right pane when the worktree has nothing to commit:
// it says so, and offers the next steps.
func (a *app) emptyState(c *ui.Context, w *worktree) {
	ui.Scroll(c).Fill().Children(func() {
		ui.Column(c).FillWidth().AlignItems(ui.Center).Padding(48, 24).Children(func() {
			ui.Column(c).FillWidth().MaxWidth(520).Gap(18).Children(func() {
				label, color := statusLabel(*w)
				title, body := "No local changes", "There are no uncommitted changes in "+filepath.Base(w.Path)+". Here are some next steps."
				if w.Bare || w.Prunable || w.StatusError != "" {
					title, body = label, "Kizuna cannot read this worktree's files."
					if w.StatusError != "" {
						body = w.StatusError
					} else if w.Prunable {
						body = w.PruneReason
					}
				} else {
					color = text
				}
				ui.Column(c).FillWidth().Gap(6).Children(func() {
					ui.Text(c, title).FontSize(20).FontWeight(700).TextColor(color)
					ui.Text(c, body).FontSize(12.5).TextColor(muted).Wrap().FillWidth()
				})
				usable := !a.busy && !w.Prunable
				ui.Column(c).FillWidth().Background(surface).Radius(8).Border(1, line).Children(func() {
					suggestion(c, "Open in terminal", "Build, test or run Git commands in this worktree.", openLabel(a.terminalApp, "terminal"), "", usable && !w.Bare, func() { a.openSelected(openTerminal) })
					suggestion(c, "Open in editor", "Edit this worktree's files.", openLabel(a.editorApp, "editor"), "", usable && !w.Bare, func() { a.openSelected(openEditor) })
					suggestion(c, "Show in file manager", w.Path, "Open folder", "", usable, func() { a.openSelected(openFolder) }, func() { a.copyPathText(c, "empty", 28) })
					suggestion(c, "Work on another branch", "Check out a branch side by side in a new worktree.", "New worktree", ui.ShortcutText(ui.Cmd, ui.KeyN), !a.busy, a.startCreate)
					if page := a.remotePage(); page != "" {
						suggestionRow(c, "View in the browser", page, func() { a.viewRemoteButton(c, page, 30, true) })
					}
				})
			})
		})
	})
}

// extra draws more buttons before the main one.
func suggestion(c *ui.Context, title, detail, button, shortcut string, enabled bool, fn func(), extra ...func()) {
	suggestionRow(c, title, detail, func() {
		if shortcut != "" {
			ui.Text(c, shortcut).FontSize(11).TextColor(faint).Shrink(0)
		}
		for _, fn := range extra {
			fn()
		}
		ui.Button(c, button).Shrink(0).Disabled(!enabled).OnClick(fn)
	})
}

func suggestionRow(c *ui.Context, title, detail string, buttons func()) {
	ui.Row(c).FillWidth().MinHeight(60).Padding(10, 14).Gap(12).BorderWidth(0, 0, 1, 0).BorderColor(softLine).Children(func() {
		ui.Column(c).Grow(1).Basis(0).MinWidth(0).Gap(3).Children(func() {
			ui.Text(c, title).FontSize(12.5).FontWeight(600)
			ui.Text(c, detail).FontSize(11.5).TextColor(muted).SingleLine().FillWidth().Tooltip(detail)
		})
		buttons()
	})
}

func (a *app) cloneView(c *ui.Context) {
	dialogTitle(c, "Clone repository", "Uses your existing Git credentials and SSH agent.")
	ui.Column(c).FillWidth().Gap(6).Children(func() {
		ui.Text(c, "Repository URL").FontSize(11.5).TextColor(muted)
		ui.TextInput(c, &a.cloneURL).Label("Input: REPOSITORY URL").Placeholder("https://github.com/owner/repo.git").FillWidth().AutoFocus().Disabled(a.busy).OnChange(func() { a.cloneErr = ""; a.updateClonePath() }).OnSubmit(a.submitClone)
	})
	ui.Column(c).FillWidth().Gap(6).Children(func() {
		ui.Text(c, "Local path").FontSize(11.5).TextColor(muted)
		ui.Row(c).FillWidth().Gap(8).Children(func() {
			ui.TextInput(c, &a.clonePath).Label("Input: CLONE DESTINATION").Placeholder("Paste a URL to fill this in").Grow(1).Basis(0).MinWidth(0).Disabled(a.busy).OnSubmit(a.submitClone)
			ui.Button(c, "Choose…").Label("Choose clone folder").Tooltip("Choose the parent folder; the repository name is added automatically").Shrink(0).Disabled(a.busy).OnClick(a.chooseCloneFolder)
		})
		ui.Text(c, "Parent folder: "+a.cloneParent).FontSize(11).TextColor(faint).SingleLine().FillWidth().Tooltip(a.cloneParent)
	})
	a.cloneStatus(c)
	dialogButtons(c, func() {
		ui.Button(c, "Cancel").Disabled(a.busy).OnClick(func() { a.cloning = false })
		ui.PrimaryButton(c, "Clone and open").Disabled(a.busy || a.cloneURL == "" || a.clonePath == "").OnClick(a.cloneRepository)
	})
}

// submitClone is Enter in the clone dialog: it clones once both fields
// are filled, like Clone and open.
func (a *app) submitClone() {
	if strings.TrimSpace(a.cloneURL) != "" && a.clonePath != "" {
		a.cloneRepository()
	}
}

// commitCardView follows a commit made here with the toolbar's remote
// action, never running it on its own (K4).
func (a *app) commitCardView(c *ui.Context) {
	card := a.card
	if card == nil || a.repo == nil || card.repo != a.repo.Path || card.tree != a.selected {
		return
	}
	ic, title, detail, _, enabled := a.remoteState()
	action := a.cardAction()
	c.Key("card:" + card.repo + ":" + card.tree + ":" + card.title)
	ui.Column(c).FillWidth().Padding(10, 12).Gap(8).Radius(8).Background(surface).Border(1, line).Transition(cardEnter).Children(func() {
		ui.Row(c).FillWidth().Gap(8).Children(func() {
			ui.Icon(c, icCheck).FontSize(14).TextColor(green).Shrink(0)
			ui.Column(c).Grow(1).Basis(0).MinWidth(0).Gap(2).Children(func() {
				ui.Text(c, "Committed").FontSize(12).FontWeight(600)
				ui.Text(c, card.title).FontSize(11.5).TextColor(muted).SingleLine().FillWidth().Tooltip(card.title)
			})
			x := ui.ButtonBase(c).Size(22, 22).Radius(smallRadius).Center().Shrink(0).Label("Dismiss").Tooltip("Dismiss").TextColor(muted).Transition(hoverFade)
			if x.Hovered() {
				x.Background(raised).TextColor(text)
			}
			pressable(c, x).OnClick(func() { a.card = nil }).Children(func() { ui.Text(c, "×").FontSize(15) })
		})
		if action == "" {
			return
		}
		switch w := a.current(); {
		case action == "pull":
			ui.Text(c, detail).FontSize(11).TextColor(muted).SingleLine().FillWidth()
		case w.Upstream != "" && w.Ahead > 0:
			ui.Text(c, plural(w.Ahead, "commit")+" ready to push").FontSize(11).TextColor(muted).SingleLine().FillWidth()
		}
		running := a.runningRemote() == action
		label := title
		if running {
			label = remoteDoing[action]
		}
		look, _ := toneOf(action)
		c.Key("card-action")
		b := ui.ButtonBase(c).FillWidth().Height(controlHeight).Radius(radius).Gap(8).Center().Label(title).Tooltip(detail).
			Disabled(!enabled).TextColor(look.ink).Background(look.bg).DimDisabled(false).Transition(hoverFade)
		switch {
		case !enabled && !running && a.operation != "":
			b.Opacity(0.6)
		case !enabled:
		case b.Pressed():
			b.Background(look.press)
		case b.Hovered():
			b.Background(look.hover)
		}
		pressable(c, b).OnClick(func() { a.remoteAction(action) }).Children(func() {
			if running {
				busyIcon(c, ic, 14, look.ink)
			} else {
				ui.Icon(c, ic).FontSize(14).Shrink(0)
			}
			ui.Text(c, label).FontSize(12.5).FontWeight(600).SingleLine()
			if action == "push" {
				ui.Text(c, ui.ShortcutText(ui.Cmd, ui.KeyP)).FontSize(11).SingleLine().Shrink(0)
			}
		})
	})
}
