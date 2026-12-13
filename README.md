# Kizuna

A native Git worktree client. Parallel branches, one home.

Built with **Go 1.27.3 + MyGo v0.11.1**, following the native desktop conventions
in `second-brain/Go-MyGo-GUI-Desktop`.

The interface follows GitHub Desktop's layout in the quiet chrome of Nimbo and
Tomori. The top bar has three sections: **Current repository ▾** (recent
repositories, Add, Clone, Refresh, and the remote to use when there are several),
**Current worktree ▾** (switch worktree, New worktree, Manage worktrees, Open
folder, Open terminal, Open in editor), and one remote button showing what matters now: *Pull*
when behind, *Push* when ahead, *Publish branch* without an upstream, otherwise
*Fetch*. Its colour says the same: green to push or publish, amber to pull,
neutral otherwise; blue is the commit. The Commit button names what it makes
("Commit 3 files to main") or what is missing, and a click on it then goes there.
The sidebar has **Changes** and **Worktrees** tabs; the commit summary,
description and **Commit to ‹branch›** button stay pinned under the file list.
The right pane shows the selected file's diff, or "No local changes" with next
steps. **Add** and **Clone** stay in the top bar while a repository is open.
After a commit, a card above the form offers the same Push, Publish or Pull as
the top bar, which steps back to a tint meanwhile; nothing is pushed until it is clicked. Clone, New worktree and Keyboard shortcuts share one modal
dialog style with a dimmed backdrop; Remove and Quit ask with MyGo's alert,
where Enter is Cancel. Errors stay in a banner under the top bar until
dismissed. A title bar button cycles the appearance System → Light → Dark
(default System); the palette offers each one too. The top bar's **Commands**
button opens the palette. Kizuna follows the shared UI/UX baseline of
`go-mygo-starter` (UI-001..016): MyGo's `command.Palette`, one command catalog
for palette, shortcut list and native menu, the same title bar on every OS.

## Features

- Open a Git repository, linked worktree, or bare repository.
- Switch repositories from a dropdown showing remote `owner/repo` (including
  organizations such as `Omniflow-id`) and local path. Add local repositories or
  clone HTTPS/SSH URLs into a new directory.
  Clone defaults to `~/Documents/GitHub/<repository-name>` from the URL; **Choose…**
  selects a different parent folder. The complete destination remains editable.
  Enter in either field clones, once both are filled.
- Changes-first workspace: check files on the left, review their unified diff in
  the main pane, and enter a commit summary/description below the file list.
- Commit the full current contents of selected files while preserving unrelated
  staged changes. Rename sources and deleted files are included correctly.
- Fetch, fast-forward pull, and push/publish branches using a selected remote.
- Browse and filter worktrees with branch, HEAD, changed files, and recent commits.
- Show upstream ahead/behind counts using locally available refs.
- Create worktrees with a new branch, an existing local branch, or detached HEAD.
- History tab: the current worktree's commits, 50 at a time, with an arrow on
  those not pushed to the upstream, and each commit's message, files and diff.
  Merges compare with their first parent. Reading history never touches the
  index or the working directory.
- The diff header opens the shown file in the editor ("Open in Recode"), and the
  status bar opens the worktree there; a deleted file has nothing to open.
- Right-click a changed file (copy its path or relative path, open it in the
  editor, show it in the file manager), a commit (copy its SHA) or a worktree.
- Buttons and menus name the app they open, as in "Open in Tomori"; the fetch
  button says when any worktree last fetched.
- Copy the current worktree's path from the status bar, the "No local changes" page, the worktree dropdown,
  the Worktrees detail, the Repository menu, or the command palette.
- **View on GitHub** (GitLab, Bitbucket, or "View on remote" for other hosts) in
  the status bar and the "No local changes" page opens the chosen remote's
  repository page in the browser; also in the Repository menu and the palette. It
  is hidden when the remote has no web address: a local path, or an SSH host
  without a dot, which is taken for an alias. Sign-in details in the URL are
  never passed on.
- Open a worktree in the file manager, a terminal or a code editor. The terminal
  is Tomori when installed (also when it is not on PATH), else Terminal on macOS, PowerShell on Windows, or
  the system terminal on Linux (`x-terminal-emulator`, GNOME Terminal, Konsole,
  …). The editor is the first installed of Recode, VS Code, Cursor,
  Antigravity, Windsurf, Zed and Sublime Text. On Linux a `recode` found only
  on PATH is not used: it can be GNU recode, the charset converter.
- Lock/unlock linked worktrees and remove them while retaining their branches.
- Remember the last 50 repositories opened and restore the latest on launch.
  Repositories registered through the CLI stay available in the repository picker.
- Refresh manually or when the window regains focus.
- Light and dark appearance following the system, or chosen in the title bar.

Removal uses Git's normal protections: locked, modified, and untracked worktrees
are refused. Kizuna never force-removes a worktree. Primary worktrees cannot be
removed. Missing worktrees are labeled as prunable. The **Worktrees** tab lists
worktrees with lock/unlock, removal, status, and recent commits; Open folder, Open
terminal, Open in editor, and New worktree are in the worktree dropdown and the Repository menu.

## Changes and remotes

Diffs compare the working directory against HEAD, including staged and unstaged
changes together. New text files get an added-lines preview; binary files show a
notice. Previews are bounded to 512 KiB and 2,500 displayed lines. Long individual
lines are truncated at 4,000 bytes. Diff gutters show old/new file line numbers.

Checkboxes select **whole files**, not hunks or the existing staged snapshot.
Commit stages selected files and uses `git commit --only`; unchecked staged files
remain staged. If a hook rejects a commit, the error is shown, the draft is retained,
and selected files may remain staged. Finish active merges/rebases/cherry-picks in
your terminal before committing here.

After a clone, and when a repository is opened whose last fetch is over five
minutes old, Kizuna fetches once in the background. It locks nothing, only
updates the ahead/behind counts, and stops for your own Fetch, Pull or Push. A
failure shows on the fetch button ("click to retry"); it is never retried by
itself. The Clone dialog shows Git's own progress, and the reason of a failure.
Credentials in URLs are left out of errors and menus.

Fetch updates remote refs. Pull uses `--ff-only --no-autostash`; diverging histories
surface a Git error. Push publishes the current branch with upstream tracking and
honors an existing differently named upstream on the selected remote. There is no
force push. Existing Git credential helpers, SSH configuration, and agent are used;
Kizuna does not provide a sign-in flow. Git errors appear in the status area.
Network operations have a two-minute timeout. Pruning, moving worktrees, partial-hunk
staging, and an integrated merge/conflict editor are not implemented.

## Run

Install Go 1.27.3 and Git, then:

```sh
go tool mygo dev
# Or open a particular repository:
go run . /absolute/path/to/repository
```

Keyboard shortcuts: **Cmd/Ctrl+O** adds a repository, **Cmd/Ctrl+N** creates a
worktree, **Cmd/Ctrl+Enter** commits the checked files while the form is shown, **Cmd/Ctrl+R** refreshes, **Cmd/Ctrl+Shift+T** fetches,
**Cmd/Ctrl+Shift+P** pulls, **Cmd/Ctrl+P** pushes, **Cmd/Ctrl+/** shows all
shortcuts, **Cmd/Ctrl+K** searches and runs any command, **Cmd/Ctrl+B** shows or
hides the sidebar, **Cmd/Ctrl+F** goes to the worktree filter when it is shown,
**Ctrl+Cmd+F** (macOS) or **F11** enters or exits full screen, and
**Cmd/Ctrl+W** closes the open dialog or dropdown, else quits. Quitting
(including the window's close button) asks first while a Git command is running
or a commit message is typed but not committed.

Recent repositories are stored in `kizuna/recent.json` under `os.UserConfigDir()`
(`~/Library/Application Support` on macOS); the appearance choice and whether the sidebar is
hidden are stored beside it in `kizuna/settings.json`.
A repository whose folder no longer exists (moved or deleted) is left out of
the picker, is not opened at launch, and drops out of `recent.json` on the next
successful open; a drive that cannot be reached keeps its entries.

### Register cloned repositories from the CLI

Build a terminal executable with `go build -o build/kizuna .` on macOS or Linux,
or `go build -o build/kizuna.exe .` on Windows. The examples assume the executable
is on your `PATH`. You can also run the same commands with `go run .` in place of
`kizuna` from this project.

```sh
# After cloning an organization's repos into one folder
kizuna repo add --json --scan "$HOME/Projects/my-org"

# Or register specific checkouts from anywhere
kizuna repo add --json "/path/to/repo one" "/path/to/repo two"
kizuna repo list --json
```

`--scan` checks direct child folders for Git repositories. It skips ordinary
folders. Registration only reads local Git metadata and runs without a window.
The repositories appear under **Current repository** on launch, when the window
regains focus, or after **Cmd/Ctrl+R**. The app keeps CLI registrations in
`kizuna/registered.json` alongside the recent list.

Put options before paths. With `--json`, `add` writes a `results` array in input
order (folder name order for scanned paths). Each entry includes `input`,
`status` (`added`, `already_registered`, or `error`), and either `git_dir`
(the absolute path to shared Git metadata) or `error`. Valid entries are saved
even when another input fails. `list` writes a `repositories` array of absolute
Git directory paths. Command-level failures such as an unreadable scan directory
appear as a top-level `error`. The executable exits with `0` for success,
including a repeated add or an empty scan, `1` for input or storage errors, and
`2` for invalid command usage.

## Build

```sh
go tool mygo build
open build/darwin-arm64/Kizuna.app
```

The macOS build produces an application bundle and DMG in `build/darwin-arm64/`.
macOS arm64 is the build-verified target. Linux and Windows native runtime behavior
has not been verified in this repository.

## Verification

```sh
go test ./...
go test -race ./...
go vet ./...
go tool mygo vet .
CGO_ENABLED=0 go test ./...
KIZUNA_SNAPSHOT=build/screenshots go test -run TestSnapshots .
```

Integration tests use temporary Git repositories for create/lock/unlock/remove,
dirty-file protection, retained branches, detached HEAD, bare repositories,
missing directories, staged renames, and paths containing spaces/newlines.
UI tests drive creation, selection-dependent actions, removal cancellation, and
resizing through MyGo's headless tester with a queued host. Additional real-Git tests
cover selected commits, preservation of unchecked staged files, initial commits,
rename/deletion, literal filenames, bounded diffs, clone, fetch, pull, publishing,
upstream target names, and non-fast-forward rejection using local bare remotes.
UI tests also exercise checkbox selection, commit, diff selection, repository
dropdown switching, clone, fetch, pull, push, the contextual remote button, dialog
backdrops, and cycling/persisting the appearance. Screenshots (light and dark, at
1280×800 and 760×520) cover welcome, changes/diff, no changes, both dropdowns,
worktree management, create, clone, remove, quit, and keyboard shortcuts. These tests do
not substitute for testing native file dialogs and terminal launching on the OS.

## Structure

| File | Responsibility |
| --- | --- |
| `git.go` | Context-bound Git commands, NUL-delimited parsing, worktree operations |
| `changes.go` | Bounded diffs, selected-file commits, clone, fetch/pull/push |
| `repository_identity.go` | Remote URL to owner/repository identity |
| `app.go` | App state, asynchronous jobs, queued UI updates |
| `view.go`, `changes_view.go`, `theme.go` | Native interface and palette |
| `view_remote.go` | Remote URL to web address, and the buttons that open it |
| `quick.go` | Commit check, post-commit card, success marks, motion |
| `main.go` | Window, menu, folder dialog, desktop integration |
| `config.go` | Recent repositories with atomic file replacement |

Git commands use argument arrays rather than shell interpolation. Repository
operations are serialized while background jobs run; view rendering performs no
filesystem or Git I/O. Application shutdown cancels active Git commands.
