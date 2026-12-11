// Package testrepo builds real bare-repository projects for tests.
package testrepo

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// New creates <tmp>/My_Project with a bare .git whose HEAD is defaultBranch, a worktree for
// defaultBranch in a folder of the same name, and a worktree for branch "feat" in feature-one.
// It returns the project directory.
func New(t *testing.T, defaultBranch string) string {
	t.Helper()
	project := filepath.Join(t.TempDir(), "My_Project")
	if err := os.Mkdir(project, 0o755); err != nil {
		t.Fatal(err)
	}

	Git(t, project, "init", "--quiet", "--bare", ".git")
	gitDir := filepath.Join(project, ".git")
	Git(t, gitDir, "symbolic-ref", "HEAD", "refs/heads/"+defaultBranch)
	emptyTree := Git(t, gitDir, "hash-object", "-t", "tree", "-w", "--stdin")
	commit := Git(t, gitDir, "commit-tree", emptyTree, "-m", "initial")
	Git(t, gitDir, "update-ref", "refs/heads/"+defaultBranch, commit)
	Git(t, gitDir, "worktree", "add", "--quiet", filepath.Join(project, defaultBranch), defaultBranch)
	Git(t, gitDir, "worktree", "add", "--quiet", "-b", "feat", filepath.Join(project, "feature-one"), defaultBranch)

	return project
}

// Git runs git in dir with a fixed identity and returns its trimmed output.
func Git(t *testing.T, dir string, args ...string) string {
	t.Helper()
	cmd := exec.Command("git", append([]string{"-C", dir}, args...)...)
	cmd.Env = append(os.Environ(),
		"GIT_AUTHOR_NAME=test", "GIT_AUTHOR_EMAIL=test@example.com",
		"GIT_COMMITTER_NAME=test", "GIT_COMMITTER_EMAIL=test@example.com",
		"GIT_CONFIG_GLOBAL=/dev/null",
	)
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, out)
	}
	return strings.TrimSpace(string(out))
}
