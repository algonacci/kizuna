package main

import (
	"fmt"
	"net/url"
	"path"
	"strings"

	"github.com/egoist/mygo/ui"
)

// The repository's page in the browser (specification/view-remote/).

// remotePage is the web address of a remote URL, "" when it has none. It
// is built from the host and path alone, so nothing the URL carries to
// sign in with can follow (KIZ-VR-002).
func remotePage(raw string) string {
	page := url.URL{Scheme: "https"}
	var repository string
	if strings.Contains(raw, "://") {
		u, err := url.Parse(raw)
		if err != nil || u.Hostname() == "" {
			return ""
		}
		switch u.Scheme {
		case "http", "https":
			page.Scheme, page.Host = u.Scheme, u.Host
		case "ssh":
			page.Host = sshWebHost(u.Hostname())
		}
		repository = u.Path
	} else if host, rest, ok := strings.Cut(raw, ":"); ok && !strings.ContainsAny(host, `/\`) {
		// An @ after the colon is a user:token@host that lost its https://.
		if strings.Contains(rest, "@") {
			return ""
		}
		page.Host = sshWebHost(host[strings.LastIndex(host, "@")+1:])
		if i := strings.IndexAny(rest, "?#"); i >= 0 {
			rest = rest[:i]
		}
		repository = rest
	}
	repository = strings.TrimSuffix(strings.TrimRight(repository, "/"), ".git")
	page.Path = path.Clean("/" + repository)
	if page.Host == "" || page.Path == "/" {
		return ""
	}
	s := page.String()
	if u, err := url.Parse(s); err != nil || u.Hostname() == "" {
		return ""
	}
	return s
}

// sshWebHost is the web host of an SSH one, "" for what looks like an
// alias from ~/.ssh/config: a name without a dot.
func sshWebHost(host string) string {
	if strings.EqualFold(host, "ssh.github.com") {
		return "github.com"
	}
	if !strings.Contains(host, ".") {
		return ""
	}
	return host
}

func viewRemoteLabel(page string) string {
	if u, err := url.Parse(page); err == nil {
		switch strings.ToLower(u.Hostname()) {
		case "github.com":
			return "View on GitHub"
		case "gitlab.com":
			return "View on GitLab"
		case "bitbucket.org":
			return "View on Bitbucket"
		}
	}
	return "View on remote"
}

// remotePage is the chosen remote's page; another remote's never stands in.
func (a *app) remotePage() string {
	if a.repo == nil || a.remote == "" {
		return ""
	}
	return remotePage(a.repo.RemoteURLs[a.remote])
}

// viewRemote runs no Git, so it does not wait for one that does.
func (a *app) viewRemote() {
	page := a.remotePage()
	if page == "" {
		return
	}
	go func() {
		if err := a.host.OpenURL(page); err != nil {
			a.host.Update(func() { a.report(fmt.Errorf("Could not open the browser: %w", err)) })
		}
	}()
}

// viewRemoteButton looks like Copy path; bordered, like a suggestion's
// main button.
func (a *app) viewRemoteButton(c *ui.Context, page string, height float32, bordered bool) {
	label := viewRemoteLabel(page)
	c.Key("view-remote")
	b := ui.ButtonBase(c).Height(height).Padding(0, 7).Shrink(0).Radius(smallRadius).Gap(5).Center().
		Label(label).Tooltip(page).TextColor(muted).Transition(hoverFade)
	size, weight := float32(11), 500
	if bordered {
		b.Padding(0, 12).Radius(radius).Gap(7).Border(1, line).TextColor(text)
		size, weight = 13, 400
	}
	if b.Hovered() {
		b.Background(raised).TextColor(text)
	}
	pressable(c, b).OnClick(func() { a.execute("view-remote") }).Children(func() {
		ui.Icon(c, icExternal).FontSize(size + 1).Shrink(0)
		ui.Text(c, label).FontSize(size).FontWeight(weight).SingleLine()
	})
}
