package main

import (
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

// KIZ-VR-001, KIZ-VR-002
func TestRemotePage(t *testing.T) {
	for raw, want := range map[string]string{
		"git@github.com:owner/repo.git":                          "https://github.com/owner/repo",
		"github.com:/owner/repo.git/":                            "https://github.com/owner/repo",
		"https://user:token@github.com/owner/repo.git?a=key#top": "https://github.com/owner/repo",
		"https://token@github.com/owner/repo":                    "https://github.com/owner/repo",
		"ssh://git:secret@ssh.github.com:443/owner/repo.git":     "https://github.com/owner/repo",
		"git@gitlab.com:group/sub/repo.git":                      "https://gitlab.com/group/sub/repo",
		"git@gitlab.com:group/repo.git?a=key#top":                "https://gitlab.com/group/repo",
		"ssh://git@git.example.com:2222/owner/repo.git":          "https://git.example.com/owner/repo",
		"http://localhost:3000/owner/repo.git":                   "http://localhost:3000/owner/repo",
		"https://git.example.com:8443/my repo.git":               "https://git.example.com:8443/my%20repo",
		"git@github-work:owner/repo.git":                         "",
		"ssh://git@github-work/owner/repo.git":                   "",
		"first.last:token@github.com/owner/repo":                 "",
		"git@[1.2.3.4:22]:owner/repo":                            "",
		"/srv/repo.git":                                          "",
		"./a:b/repo.git":                                         "",
		`C:\repo.git`:                                            "",
		"C:/repo.git":                                            "",
		`\\server.local\share:x`:                                 "",
		"file:///srv/repo.git":                                   "",
		"file://server.local/repo.git":                           "",
		"git://github.com/owner/repo.git":                        "",
		"javascript://github.com/owner":                          "",
		"ext::sh -c true":                                        "",
		"https://github.com/":                                    "",
		"https:///owner/repo":                                    "",
		"https://user:to%zz@github.com/owner/repo":               "",
		"": "",
	} {
		if got := remotePage(raw); got != want {
			t.Errorf("%q: %q, want %q", raw, got, want)
		}
	}
}

func TestViewRemoteLabel(t *testing.T) {
	for page, want := range map[string]string{
		"https://github.com/o/r":            "View on GitHub",
		"https://GitHub.com/o/r":            "View on GitHub",
		"https://gitlab.com/o/r":            "View on GitLab",
		"https://bitbucket.org/o/r":         "View on Bitbucket",
		"https://github.com.example.io/o/r": "View on remote",
		"http://localhost:3000/o/r":         "View on remote",
	} {
		if got := viewRemoteLabel(page); got != want {
			t.Errorf("%s: %q, want %q", page, got, want)
		}
	}
}

func setRemotes(a *app) {
	a.repo.Remotes = []string{"origin", "upstream", "local"}
	a.repo.RemoteURLs = map[string]string{
		"origin":   "https://user:token@github.com/owner/repo.git",
		"upstream": "git@gitlab.com:group/sub/repo.git",
		"local":    "/srv/repo.git",
	}
	a.remote = "origin"
}

func opened(t *testing.T, h *fakeHost, want string) {
	t.Helper()
	select {
	case got := <-h.opened:
		if got != "url:"+want {
			t.Fatalf("opened %q, want %q", got, want)
		}
	case <-time.After(time.Second):
		t.Fatalf("%s was not opened", want)
	}
	notOpened(t, h)
}

func notOpened(t *testing.T, h *fakeHost) {
	t.Helper()
	select {
	case got := <-h.opened:
		t.Fatalf("also opened %q", got)
	case <-time.After(30 * time.Millisecond):
	}
}

// KIZ-VR-003, KIZ-VR-004
func TestViewRemote(t *testing.T) {
	a, h, tt := closeFixture(t)
	setRemotes(a)
	const github, gitlab = "https://github.com/owner/repo", "https://gitlab.com/group/sub/repo"
	click(t, tt, "View on GitHub")
	opened(t, h, github)
	a.remote = "upstream"
	click(t, tt, "View on GitLab")
	opened(t, h, gitlab)
	if _, ok := tt.Find("View on GitHub"); ok {
		t.Error("the button still names the other remote")
	}
	tt.Key(ui.Cmd, ui.KeyK)
	tt.Type("view on remote")
	tt.Key(0, ui.KeyEnter)
	opened(t, h, gitlab)

	a.busy, a.operation = true, "Git push · upstream…"
	click(t, tt, "View on GitLab")
	opened(t, h, gitlab)
	if !a.busy || a.operation != "Git push · upstream…" {
		t.Error("opening the page touched the running Git")
	}
	a.busy, a.operation = false, ""

	a.keyboardHelp = true
	a.execute("view-remote") // as the native menu does
	notOpened(t, h)
	a.keyboardHelp = false

	a.remote = "local"
	a.execute("view-remote")
	notOpened(t, h)

	a.remote, h.urlErr = "origin", errors.New("no browser")
	a.execute("view-remote")
	opened(t, h, github)
	select {
	case fn := <-h.queue:
		fn()
	case <-time.After(time.Second):
		t.Fatal("the failure was not reported")
	}
	if !a.errorMessage || !strings.Contains(a.message, "no browser") || strings.Contains(a.message, "token") {
		t.Errorf("a failure said %q", a.message)
	}

	other := *a.repo
	other.RemoteURLs = map[string]string{"origin": "git@bitbucket.org:team/other.git"}
	a.setRepo(&other)
	h.urlErr = nil
	click(t, tt, "View on Bitbucket")
	opened(t, h, "https://bitbucket.org/team/other")
}

// KIZ-VR-005
func TestViewRemoteVisibility(t *testing.T) {
	a, _, _ := closeFixture(t)
	setRemotes(a)
	count := func(tt *ui.Tester, s string) (n int) {
		for _, info := range tt.AccessAll() {
			if info.Role == ui.RoleButton && info.Name == s {
				n++
			}
		}
		return n
	}
	for _, size := range [][2]int{{1280, 800}, {760, 520}} {
		for remote, label := range map[string]string{"origin": "View on GitHub", "upstream": "View on GitLab"} {
			a.remote = remote
			a.file = ""
			a.message = strings.Repeat("A long status message ", 20)
			tt := ui.NewTester(a.view, size[0], size[1])
			tt.Frame()
			if n := count(tt, label); n != 2 {
				t.Errorf("%v: %q shown %d times, want 2", size, label, n)
			}
			// Without the page's own buttons, Find is the status bar's.
			a.showWorktrees()
			tt.Frame()
			view, ok := tt.Find(label)
			path, found := tt.Find("Copy path")
			if !ok || !found {
				t.Fatalf("%v: %s %v, Copy path %v", size, label, ok, found)
			}
			if path.X < 0 || path.X+path.W > view.X || view.X+view.W > float32(size[0]) || view.Y+view.H > float32(size[1]) {
				t.Errorf("%v: Copy path %+v, %s %+v", size, path, label, view)
			}
			a.showChanges()
		}
		for _, remote := range []string{"local", ""} {
			a.remote = remote
			tt := ui.NewTester(a.view, size[0], size[1])
			tt.Frame()
			for _, text := range tt.Texts() {
				if strings.HasPrefix(text, "View on ") {
					t.Errorf("remote %q: %q is shown", remote, text)
				}
			}
			a.query = "view on remote"
			if len(a.matchingCommands()) != 0 {
				t.Errorf("remote %q: the palette offers it", remote)
			}
			a.query = ""
		}
	}
}
