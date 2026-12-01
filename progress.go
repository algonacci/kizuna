package main

import (
	"bytes"
	"errors"
	"regexp"
	"strconv"

	"github.com/egoist/mygo/ui"
)

var (
	// Only these stages are shown; every progress line stays out of errors.
	progressLine = regexp.MustCompile(`^(?:remote: )?([A-Z][a-z]+ [a-z]+): +(\d{1,3})% \(`)
	countingLine = regexp.MustCompile(`^(?:remote: )?[A-Z][a-z]+ objects: \d+(?:, done\.)?\s*$`)
	// Over HTTP the user part can be a token on its own; over SSH it is
	// only a name.
	urlSecret = regexp.MustCompile(`(?i)\b(https?|ftps?)://[^/\s'"]*@|\b(ssh|git)://([^/\s:@'"]+):[^/\s'"]*@`)
)

// progressReader reads Git's progress from its stderr, which overwrites a
// line with \r, and passes the other lines on to rest.
type progressReader struct {
	report func(stage string, percent int)
	rest   *cappedOutput
	line   []byte
}

func (p *progressReader) Write(b []byte) (int, error) {
	for rest := b; len(rest) > 0; {
		i := bytes.IndexAny(rest, "\r\n")
		if i < 0 {
			p.line = append(p.line, rest...)
			if len(p.line) > 4096 { // no progress line is this long
				p.rest.Write(p.line)
				p.line = p.line[:0]
			}
			break
		}
		p.line = append(p.line, rest[:i]...)
		p.flush()
		rest = rest[i+1:]
	}
	return len(b), nil
}

// flush ends the current line, as the end of the output does.
func (p *progressReader) flush() {
	line := p.line
	p.line = nil
	m := progressLine.FindSubmatch(line)
	if m == nil {
		if len(line) > 0 && !countingLine.Match(line) {
			p.rest.Write(append(line, '\n'))
		}
		return
	}
	percent, _ := strconv.Atoi(string(m[2]))
	if stage := string(m[1]); percent <= 100 && (stage == "Receiving objects" || stage == "Resolving deltas") {
		p.report(stage, percent)
	}
}

// redact hides what a URL carries to sign in with.
func redact(s string) string {
	return urlSecret.ReplaceAllStringFunc(s, func(m string) string {
		g := urlSecret.FindStringSubmatch(m)
		if g[1] != "" {
			return g[1] + "://"
		}
		return g[2] + "://" + g[3] + "@"
	})
}

// redactError keeps a cancellation or timeout recognizable.
func redactError(err error) error {
	if err == nil || redact(err.Error()) == err.Error() {
		return err
	}
	return errors.New(redact(err.Error()))
}

// cloneStatus is how the clone goes, or why it failed.
func (a *app) cloneStatus(c *ui.Context) {
	if a.cloneErr != "" {
		c.Key("clone-error")
		ui.Scroll(c).FillWidth().MaxHeight(96).Children(func() {
			ui.Text(c, a.cloneErr).FontSize(11.5).TextColor(red).Wrap().FillWidth().Selectable()
		})
		return
	}
	if a.cloneStage == "" {
		return
	}
	c.Key("clone-progress")
	ui.Column(c).FillWidth().Gap(6).Children(func() {
		label := a.cloneStage
		if a.clonePercent >= 0 && a.operation != "" {
			label += " " + strconv.Itoa(a.clonePercent) + "%"
		}
		ui.Text(c, label).FontSize(11.5).TextColor(muted)
		ui.Progress(c, float64(max(0, a.clonePercent))/100).Label("Clone progress").FillWidth().Height(4)
	})
}
