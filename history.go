package main

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

// Reading history uses plumbing that compares trees, never the index or
// the working directory, so it cannot change either.

const historyPage = 50

type historyCommit struct {
	Hash, Short, Author, Subject string
	Time                         time.Time
	Unpushed                     bool
}

type historyList struct {
	Commits []historyCommit
	More    bool
}

type commitDetail struct {
	Message, Parent string
	Files           []change
}

// loadHistory lists up to limit commits of the worktree's HEAD. Without an
// upstream nothing is marked: nothing is known to be pushed.
func loadHistory(ctx context.Context, dir, upstream string, limit int) (historyList, error) {
	var list historyList
	head, err := git(ctx, dir, "rev-parse", "--verify", "--quiet", "HEAD^{commit}")
	if err != nil {
		if ctx.Err() != nil {
			return list, ctx.Err()
		}
		// A branch without commits: HEAD names a branch that does not exist.
		if ref, e := git(ctx, dir, "symbolic-ref", "--quiet", "HEAD"); e == nil {
			if _, e = git(ctx, dir, "show-ref", "--verify", "--quiet", strings.TrimSpace(ref)); e != nil && ctx.Err() == nil {
				return list, nil
			}
		}
		return list, fmt.Errorf("Could not read HEAD: %w", err)
	}
	head = strings.TrimSpace(head)
	raw, err := git(ctx, dir, "log", "--no-show-signature", "--no-color", "-n", strconv.Itoa(limit+1),
		"--format=%H%x00%h%x00%an%x00%ct%x00%s%x00", head)
	if err != nil {
		return list, err
	}
	unpushed := make(map[string]bool)
	if upstream != "" {
		ahead, err := git(ctx, dir, "rev-list", head, "--not", "@{upstream}")
		if err != nil {
			return list, err
		}
		for _, hash := range strings.Fields(ahead) {
			unpushed[hash] = true
		}
	}
	fields := strings.Split(raw, "\x00")
	for i := 0; i+4 < len(fields); i += 5 {
		if len(list.Commits) == limit {
			list.More = true
			break
		}
		hash := strings.TrimSpace(fields[i])
		seconds, _ := strconv.ParseInt(fields[i+3], 10, 64)
		list.Commits = append(list.Commits, historyCommit{Hash: hash, Short: fields[i+1], Author: fields[i+2],
			Subject: fields[i+4], Time: time.Unix(seconds, 0), Unpushed: unpushed[hash]})
	}
	return list, nil
}

// loadCommit reads a commit's message and files, against its first parent
// or, for a root commit, the empty tree.
func loadCommit(ctx context.Context, dir, hash string) (*commitDetail, error) {
	message, err := git(ctx, dir, "show", "-s", "--no-show-signature", "--no-color", "--format=%B", hash)
	if err != nil {
		return nil, err
	}
	// The commit as Git reads it: "<hash> <parents…>", none for a root or
	// the edge of a shallow clone.
	line, err := git(ctx, dir, "rev-list", "--parents", "-n", "1", hash)
	if err != nil {
		return nil, err
	}
	d := &commitDetail{Message: strings.TrimSpace(message)}
	if parents := strings.Fields(line); len(parents) > 1 {
		d.Parent = parents[1]
	} else {
		empty, err := gitInput(ctx, dir, "", false, "hash-object", "-t", "tree", "--stdin")
		if err != nil {
			return nil, err
		}
		d.Parent = strings.TrimSpace(empty)
	}
	raw, err := git(ctx, dir, "diff-tree", "-r", "-z", "-M", "--name-status", d.Parent, hash)
	if err != nil {
		return nil, err
	}
	fields := strings.Split(raw, "\x00")
	for i := 0; i+1 < len(fields); i += 2 {
		ch := change{Code: fields[i][:min(1, len(fields[i]))], Path: fields[i+1]}
		if (ch.Code == "R" || ch.Code == "C") && i+2 < len(fields) {
			ch.From, ch.Path = fields[i+1], fields[i+2]
			i++
		}
		d.Files = append(d.Files, ch)
	}
	return d, nil
}

func commitFileDiff(ctx context.Context, dir, parent, hash string, ch change) (string, error) {
	args := []string{"diff-tree", "-p", "-M", "--no-ext-diff", "--no-textconv", "--no-color", parent, hash, "--", ch.Path}
	if ch.From != "" {
		args = append(args, ch.From)
	}
	diff, err := gitInput(ctx, dir, "", false, args...)
	if err == nil && diff == "" {
		diff = "No text changes."
	}
	return diff, err
}

// lastFetched is when any worktree last fetched, as a fetch updates the
// remote branches of them all: each worktree has its own FETCH_HEAD. A
// failed fetch leaves it empty.
func lastFetched(commonDir string) time.Time {
	var last time.Time
	paths, _ := filepath.Glob(filepath.Join(escapeGlob(commonDir), "worktrees", "*", "FETCH_HEAD"))
	for _, path := range append(paths, filepath.Join(commonDir, "FETCH_HEAD")) {
		if info, err := os.Stat(path); err == nil && info.Size() > 0 && info.ModTime().After(last) {
			last = info.ModTime()
		}
	}
	return last
}

// escapeGlob keeps a repository path with [ or * in it literal. Windows has
// no escape in Glob, and cannot have * in a path.
func escapeGlob(path string) string {
	if os.PathSeparator == '\\' {
		return strings.ReplaceAll(path, "[", "[[]")
	}
	return strings.NewReplacer(`\`, `\\`, "*", `\*`, "?", `\?`, "[", `\[`).Replace(path)
}

func relativeTime(t, now time.Time) string {
	plural := func(n int, unit string) string {
		if n == 1 {
			return "1 " + unit + " ago"
		}
		return fmt.Sprintf("%d %ss ago", n, unit)
	}
	switch d := now.Sub(t); {
	case d < time.Minute:
		return "just now"
	case d < time.Hour:
		return plural(int(d/time.Minute), "minute")
	case d < 24*time.Hour:
		return plural(int(d/time.Hour), "hour")
	case d < 30*24*time.Hour:
		return plural(int(d/(24*time.Hour)), "day")
	}
	return t.Format("Jan 2, 2006")
}

func fetchedLabel(t, now time.Time) string {
	if t.IsZero() {
		return "Never fetched"
	}
	return "Last fetched " + relativeTime(t, now)
}
