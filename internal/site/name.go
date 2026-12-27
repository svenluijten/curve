// Package site maps worktrees to Herd site names and finds Herd links that point nowhere.
package site

import (
	"fmt"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
)

// Worktree is a git worktree and the Herd site name (without TLD) it is served under.
type Worktree struct {
	Root    string
	Name    string
	Project string // the name of the worktree on the default branch
}

var nonAlnum = regexp.MustCompile(`[^a-z0-9]+`)

// Slug turns s into a valid DNS label.
func Slug(s string) string {
	s = nonAlnum.ReplaceAllString(strings.ToLower(s), "-")
	s = strings.Trim(s, "-")
	if len(s) > 63 {
		s = strings.TrimRight(s[:63], "-")
	}
	return s
}

// Resolve finds the worktree containing path, which must belong to a bare repository at
// project/.git. The worktree on the default branch is served as "project"; any other worktree
// as "branch.project", or "folder.project" when no branch is checked out.
func Resolve(path string) (Worktree, error) {
	path, err := filepath.Abs(path)
	if err == nil {
		path, err = filepath.EvalSymlinks(path)
	}
	if err != nil {
		return Worktree{}, err
	}

	notBareWorktree := fmt.Errorf("%s is not a worktree of a bare repository (expected project/.git with worktrees next to it)", path)
	out, err := git("-C", path, "rev-parse", "--show-toplevel", "--git-common-dir")
	if err != nil {
		return Worktree{}, notBareWorktree
	}
	root, common, _ := strings.Cut(out, "\n")
	if !filepath.IsAbs(common) {
		common = filepath.Join(path, common)
	}
	if common, err = filepath.EvalSymlinks(common); err != nil {
		return Worktree{}, err
	}

	if bare, _ := git("--git-dir", common, "rev-parse", "--is-bare-repository"); filepath.Base(common) != ".git" || bare != "true" {
		return Worktree{}, notBareWorktree
	}

	defaultBranch, err := git("--git-dir", common, "symbolic-ref", "--short", "HEAD")
	if err != nil {
		return Worktree{}, err
	}
	branch, err := git("-C", root, "branch", "--show-current")
	if err != nil {
		return Worktree{}, err
	}

	// A project folder is often named after a domain, so keep its dots.
	var labels []string
	for part := range strings.SplitSeq(filepath.Base(filepath.Dir(common)), ".") {
		if label := Slug(part); label != "" {
			labels = append(labels, label)
		}
	}
	project := strings.Join(labels, ".")
	label := Slug(branch)
	if branch == "" {
		label = Slug(filepath.Base(root))
	}
	if project == "" || label == "" {
		return Worktree{}, fmt.Errorf("cannot derive a Herd site name for %s: its project folder and branch names need letters or digits", root)
	}
	if branch == defaultBranch {
		return Worktree{Root: root, Name: project, Project: project}, nil
	}
	return Worktree{Root: root, Name: label + "." + project, Project: project}, nil
}

func git(args ...string) (string, error) {
	out, err := exec.Command("git", args...).Output()
	if err != nil {
		if exit, ok := err.(*exec.ExitError); ok {
			return "", fmt.Errorf("git %s: %s", strings.Join(args, " "), strings.TrimSpace(string(exit.Stderr)))
		}
		return "", err
	}
	return strings.TrimSpace(string(out)), nil
}
