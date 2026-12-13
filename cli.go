package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

const cliUsage = `Usage:
  kizuna [repository-path]                       Open the desktop app
  kizuna repo add [--json] <path>...              Register local repositories
  kizuna repo add [--json] --scan <directory>    Register repositories one level below a directory
  kizuna repo list [--json]                       List repositories shown in the app
`

type repoAddResult struct {
	Input  string `json:"input"`
	GitDir string `json:"git_dir,omitempty"`
	Status string `json:"status"`
	Error  string `json:"error,omitempty"`
}

type cliResult struct {
	Results      *[]repoAddResult `json:"results,omitempty"`
	Repositories *[]string        `json:"repositories,omitempty"`
	Error        string           `json:"error,omitempty"`
}

// A plain path still opens the desktop app. CLI commands return before the window starts.
func runCLI(ctx context.Context, args []string, stdout, stderr io.Writer, configPath func() (string, error)) (handled bool, code int) {
	if len(args) == 0 {
		return false, 0
	}
	switch args[0] {
	case "-h", "--help":
		fmt.Fprint(stdout, cliUsage)
		return true, 0
	case "repo":
	default:
		return false, 0
	}
	if len(args) == 1 || args[1] == "help" || args[1] == "--help" || args[1] == "-h" {
		fmt.Fprint(stdout, cliUsage)
		return true, 0
	}

	command := args[1]
	flags := flag.NewFlagSet(command, flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	jsonOutput := flags.Bool("json", false, "write JSON to stdout")
	var scan string
	if command == "add" {
		flags.StringVar(&scan, "scan", "", "import repositories one level below this directory")
	}
	fail := func(code int, err error) (bool, int) {
		if *jsonOutput {
			_ = json.NewEncoder(stdout).Encode(cliResult{Error: err.Error()})
		} else {
			fmt.Fprintln(stderr, err)
		}
		return true, code
	}
	if err := flags.Parse(args[2:]); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			fmt.Fprint(stdout, cliUsage)
			return true, 0
		}
		return fail(2, err)
	}
	paths := flags.Args()
	switch command {
	case "add":
		if len(paths) == 0 && scan == "" {
			return fail(2, errors.New("repo add requires at least one path or --scan <directory>"))
		}
	case "list":
		if len(paths) > 0 {
			return fail(2, errors.New("repo list takes no paths"))
		}
	default:
		return fail(2, fmt.Errorf("unknown repo command %q", command))
	}

	recentPath, err := configPath()
	if err != nil {
		return fail(1, err)
	}
	registry := registeredPath(recentPath)
	if command == "list" {
		recent, err := readPaths(recentPath)
		if err != nil {
			return fail(1, err)
		}
		registered, err := readPaths(registry)
		if err != nil {
			return fail(1, err)
		}
		repositories := mergeRepositoryPaths(existingPaths(recent), existingPaths(registered))
		if *jsonOutput {
			if err := json.NewEncoder(stdout).Encode(cliResult{Repositories: &repositories}); err != nil {
				fmt.Fprintln(stderr, err)
				return true, 1
			}
		} else {
			for _, path := range repositories {
				fmt.Fprintln(stdout, path)
			}
		}
		return true, 0
	}

	results, err := addCLIRepositories(ctx, registry, paths, scan)
	if err != nil {
		return fail(1, err)
	}
	for _, result := range results {
		if result.Status == "error" {
			code = 1
		}
		if !*jsonOutput {
			if result.Status == "error" {
				fmt.Fprintf(stderr, "%q: %s\n", result.Input, result.Error)
			} else {
				fmt.Fprintf(stdout, "%s\t%s\n", result.Status, result.GitDir)
			}
		}
	}
	if *jsonOutput {
		if err := json.NewEncoder(stdout).Encode(cliResult{Results: &results}); err != nil {
			fmt.Fprintln(stderr, err)
			return true, 1
		}
	}
	return true, code
}

type repoCandidate struct {
	path, metadata string
}

func addCLIRepositories(ctx context.Context, registry string, paths []string, scan string) ([]repoAddResult, error) {
	var candidates []repoCandidate
	for _, path := range paths {
		candidates = append(candidates, repoCandidate{path: path})
	}
	if scan != "" {
		scanned, err := scanRepositories(scan)
		if err != nil {
			return nil, err
		}
		candidates = append(candidates, scanned...)
	}

	results := make([]repoAddResult, 0, len(candidates))
	var gitDirs []string
	for _, candidate := range candidates {
		result := repoAddResult{Input: candidate.path}
		dir, err := candidate.commonDirectory(ctx)
		if err != nil {
			result.Status, result.Error = "error", err.Error()
		} else {
			result.GitDir = dir
			gitDirs = append(gitDirs, dir)
		}
		results = append(results, result)
	}
	added, err := registerRepositories(registry, gitDirs)
	if err != nil {
		return nil, err
	}
	next := 0
	for i := range results {
		if results[i].Status == "error" {
			continue
		}
		results[i].Status = "already_registered"
		if added[next] {
			results[i].Status = "added"
		}
		next++
	}
	return results, nil
}

func (candidate repoCandidate) commonDirectory(ctx context.Context) (string, error) {
	if candidate.path == "" {
		return "", errors.New("empty repository path")
	}
	dir, err := filepath.Abs(candidate.path)
	if err != nil {
		return "", err
	}
	dir, err = filepath.EvalSymlinks(dir)
	if err != nil {
		return "", err
	}
	if candidate.metadata != "" {
		// Verify the child's own Git directory, so Git can't discover a parent repository.
		metadata, err := git(ctx, dir, "rev-parse", "--resolve-git-dir", candidate.metadata)
		if err != nil {
			return "", err
		}
		dir = strings.TrimSuffix(metadata, "\n")
	}
	return gitCommonDirectory(ctx, dir)
}

func scanRepositories(directory string) ([]repoCandidate, error) {
	dir, err := filepath.Abs(directory)
	if err != nil {
		return nil, err
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	var candidates []repoCandidate
	for _, entry := range entries {
		path := filepath.Join(dir, entry.Name())
		if entry.Name() == ".git" || (!entry.IsDir() && (entry.Type()&os.ModeSymlink == 0 || !isDir(path))) {
			continue
		}
		dotGit := filepath.Join(path, ".git")
		if _, err := os.Lstat(dotGit); err == nil {
			candidates = append(candidates, repoCandidate{path: path, metadata: dotGit})
		} else if !errors.Is(err, os.ErrNotExist) {
			return nil, err
		} else if head, err := os.Stat(filepath.Join(path, "HEAD")); err == nil && !head.IsDir() && isDir(filepath.Join(path, "objects")) {
			candidates = append(candidates, repoCandidate{path: path, metadata: path})
		}
	}
	return candidates, nil
}
