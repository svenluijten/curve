package site

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/svenluijten/curve/internal/testrepo"
)

func TestSlug(t *testing.T) {
	tests := map[string]string{
		"Feature_X.y":           "feature-x-y",
		"--a--b--":              "a-b",
		"a_-b":                  "a-b",
		"main":                  "main",
		strings.Repeat("a", 70): strings.Repeat("a", 63),
	}
	for in, want := range tests {
		if got := Slug(in); got != want {
			t.Errorf("Slug(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestResolveDefaultBranchWorktree(t *testing.T) {
	project := testrepo.New(t, "main")

	wt, err := Resolve(filepath.Join(project, "main"))
	if err != nil {
		t.Fatal(err)
	}
	if wt.Name != "my-project" {
		t.Errorf("Name = %q, want my-project", wt.Name)
	}
	if !strings.HasSuffix(wt.Root, "/My_Project/main") {
		t.Errorf("Root = %q, want it to end in /My_Project/main", wt.Root)
	}
}

func TestResolveOtherWorktree(t *testing.T) {
	project := testrepo.New(t, "main")

	wt, err := Resolve(filepath.Join(project, "feature-one"))
	if err != nil {
		t.Fatal(err)
	}
	if wt.Name != "feat.my-project" {
		t.Errorf("Name = %q, want feat.my-project", wt.Name)
	}
}

func TestResolveMasterDefault(t *testing.T) {
	project := testrepo.New(t, "master")

	wt, err := Resolve(filepath.Join(project, "master"))
	if err != nil {
		t.Fatal(err)
	}
	if wt.Name != "my-project" {
		t.Errorf("Name = %q, want my-project", wt.Name)
	}
}

func TestResolveSubdirectory(t *testing.T) {
	project := testrepo.New(t, "main")
	worktree := filepath.Join(project, "feature-one")
	if err := os.Mkdir(filepath.Join(worktree, "app"), 0o755); err != nil {
		t.Fatal(err)
	}

	want, err := Resolve(worktree)
	if err != nil {
		t.Fatal(err)
	}
	got, err := Resolve(filepath.Join(worktree, "app"))
	if err != nil {
		t.Fatal(err)
	}
	if got != want {
		t.Errorf("Resolve(app) = %+v, want %+v", got, want)
	}
}

func TestResolveNonBare(t *testing.T) {
	dir := t.TempDir()
	testrepo.Git(t, dir, "init", "--quiet")

	_, err := Resolve(dir)
	if err == nil || !strings.Contains(err.Error(), "bare") {
		t.Errorf("err = %v, want an error mentioning a bare repository", err)
	}
}

func TestResolveNotARepository(t *testing.T) {
	_, err := Resolve(t.TempDir())
	if err == nil || !strings.Contains(err.Error(), "bare") {
		t.Errorf("err = %v, want an error mentioning a bare repository", err)
	}
}

func TestResolveDetachedHead(t *testing.T) {
	project := testrepo.New(t, "main")
	testrepo.Git(t, filepath.Join(project, "main"), "checkout", "--quiet", "--detach")

	wt, err := Resolve(filepath.Join(project, "main"))
	if err != nil {
		t.Fatal(err)
	}
	if wt.Name != "main.my-project" {
		t.Errorf("Name = %q, want main.my-project", wt.Name)
	}
}

func TestResolveSanitizesBranch(t *testing.T) {
	project := testrepo.New(t, "main")
	worktree := filepath.Join(project, "feature-one")
	tests := map[string]string{
		"Feature/New_Thing":                   "feature-new-thing.my-project",
		"feature/" + strings.Repeat("a", 100): "feature-" + strings.Repeat("a", 55) + ".my-project",
	}
	for branch, want := range tests {
		testrepo.Git(t, worktree, "checkout", "--quiet", "-b", branch)
		wt, err := Resolve(worktree)
		if err != nil {
			t.Fatal(err)
		}
		if wt.Name != want || wt.Project != "my-project" {
			t.Errorf("on %s: got %+v, want name %q in my-project", branch, wt, want)
		}
	}
}

func TestResolveKeepsDotsInProjectOnly(t *testing.T) {
	project := filepath.Join(t.TempDir(), "My_Site..com")
	if err := os.Rename(testrepo.New(t, "main"), project); err != nil {
		t.Fatal(err)
	}
	testrepo.Git(t, filepath.Join(project, ".git"), "worktree", "repair", filepath.Join(project, "main"), filepath.Join(project, "feature-one"))
	testrepo.Git(t, filepath.Join(project, "feature-one"), "checkout", "--quiet", "-b", "release/1.2")

	for folder, want := range map[string]string{"main": "my-site.com", "feature-one": "release-1-2.my-site.com"} {
		wt, err := Resolve(filepath.Join(project, folder))
		if err != nil {
			t.Fatal(err)
		}
		if wt.Name != want {
			t.Errorf("Name of %s = %q, want %q", folder, wt.Name, want)
		}
	}
}

func TestResolveEmptySlug(t *testing.T) {
	project := testrepo.New(t, "main")
	testrepo.Git(t, project, "--git-dir", ".git", "worktree", "add", "--quiet", "-b", "___", filepath.Join(project, "odd"), "main")

	_, err := Resolve(filepath.Join(project, "odd"))
	if err == nil || !strings.Contains(err.Error(), "site name") {
		t.Errorf("err = %v, want an error about deriving a site name", err)
	}
}
