package cli

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/svenluijten/curve/internal/site"
	"github.com/svenluijten/curve/internal/testrepo"
)

type herdCall struct {
	dir  string
	args []string
}

type harness struct {
	env    Env
	stdout *bytes.Buffer
	stderr *bytes.Buffer
	calls  []herdCall
	picked []site.Link // what Pick was offered; nil if it wasn't called
}

func newHarness(t *testing.T) *harness {
	t.Helper()
	herdDir := t.TempDir()
	if err := os.Mkdir(filepath.Join(herdDir, "Sites"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(herdDir, "config.json"), []byte(`{"tld":"test"}`), 0o644); err != nil {
		t.Fatal(err)
	}

	h := &harness{stdout: &bytes.Buffer{}, stderr: &bytes.Buffer{}}
	h.env = Env{
		Stdout:      h.stdout,
		Stderr:      h.stderr,
		Interactive: true,
		HerdDir:     herdDir,
		Version:     "1.2.3",
		Herd: func(dir string, args ...string) error {
			h.calls = append(h.calls, herdCall{dir, args})
			return nil
		},
		Pick: func(links []site.Link) ([]site.Link, error) {
			h.picked = links
			return links, nil
		},
	}
	return h
}

func (h *harness) addBrokenLink(t *testing.T, name string) {
	t.Helper()
	target := filepath.Join(t.TempDir(), "gone")
	if err := os.Symlink(target, filepath.Join(h.env.HerdDir, "Sites", name)); err != nil {
		t.Fatal(err)
	}
}

func (h *harness) addLink(t *testing.T, name, target string) {
	t.Helper()
	if err := os.Symlink(target, filepath.Join(h.env.HerdDir, "Sites", name)); err != nil {
		t.Fatal(err)
	}
}

// args are the arguments of every herd call so far, each joined with spaces.
func (h *harness) args() []string {
	var all []string
	for _, call := range h.calls {
		all = append(all, strings.Join(call.args, " "))
	}
	return all
}

func TestLink(t *testing.T) {
	h := newHarness(t)
	project := testrepo.New(t, "main")

	if code := Run([]string{"link", filepath.Join(project, "feature-one")}, h.env); code != 0 {
		t.Fatalf("exit %d, stderr: %s", code, h.stderr)
	}
	if len(h.calls) != 1 {
		t.Fatalf("herd calls = %+v, want 1", h.calls)
	}
	call := h.calls[0]
	if !strings.HasSuffix(call.dir, "/My_Project/feature-one") {
		t.Errorf("herd ran in %q, want the worktree root", call.dir)
	}
	if !reflect.DeepEqual(call.args, []string{"link", "feat.my-project", "--update-env"}) {
		t.Errorf("herd args = %q", call.args)
	}
	if !strings.Contains(h.stdout.String(), "http://feat.my-project.test") {
		t.Errorf("stdout = %q, want the URL", h.stdout)
	}
}

func TestLinkMissingPath(t *testing.T) {
	h := newHarness(t)
	if code := Run([]string{"link"}, h.env); code != 2 {
		t.Errorf("exit %d, want 2", code)
	}
}

func TestUnlinkPath(t *testing.T) {
	h := newHarness(t)
	project := testrepo.New(t, "main")
	h.addLink(t, "my-project", filepath.Join(project, "main"))

	if code := Run([]string{"unlink", filepath.Join(project, "main")}, h.env); code != 0 {
		t.Fatalf("exit %d, stderr: %s", code, h.stderr)
	}
	if len(h.calls) != 1 || !reflect.DeepEqual(h.calls[0].args, []string{"unlink", "my-project"}) {
		t.Errorf("herd calls = %+v, want one unlink of my-project", h.calls)
	}
}

func TestCleanupInteractive(t *testing.T) {
	h := newHarness(t)
	h.addBrokenLink(t, "dead-a")
	h.addBrokenLink(t, "dead-b")
	h.env.Pick = func(links []site.Link) ([]site.Link, error) {
		h.picked = links
		return links[:1], nil
	}

	if code := Run([]string{"cleanup"}, h.env); code != 0 {
		t.Fatalf("exit %d, stderr: %s", code, h.stderr)
	}
	if len(h.picked) != 2 {
		t.Errorf("Pick offered %+v, want both broken links", h.picked)
	}
	if len(h.calls) != 1 || !reflect.DeepEqual(h.calls[0].args, []string{"unlink", "dead-a"}) {
		t.Errorf("herd calls = %+v, want one unlink of dead-a", h.calls)
	}
}

func TestCleanupCancelled(t *testing.T) {
	h := newHarness(t)
	h.addBrokenLink(t, "dead-a")
	h.env.Pick = func([]site.Link) ([]site.Link, error) { return nil, nil }

	if code := Run([]string{"cleanup"}, h.env); code != 0 {
		t.Fatalf("exit %d", code)
	}
	if len(h.calls) != 0 {
		t.Errorf("herd calls = %+v, want none", h.calls)
	}
}

func TestCleanupNonInteractive(t *testing.T) {
	h := newHarness(t)
	h.addBrokenLink(t, "dead-a")
	h.addBrokenLink(t, "dead-b")
	h.env.Interactive = false

	if code := Run([]string{"cleanup"}, h.env); code != 0 {
		t.Fatalf("exit %d", code)
	}
	if h.picked != nil || len(h.calls) != 0 {
		t.Errorf("picked %+v, herd calls %+v, want neither", h.picked, h.calls)
	}
	if out := h.stdout.String(); !strings.Contains(out, "dead-a") || !strings.Contains(out, "dead-b") {
		t.Errorf("stdout = %q, want both names", out)
	}
}

func TestCleanupNothingBroken(t *testing.T) {
	h := newHarness(t)
	if code := Run([]string{"cleanup"}, h.env); code != 0 {
		t.Fatalf("exit %d", code)
	}
	if h.stdout.String() != "No broken Herd links.\n" {
		t.Errorf("stdout = %q", h.stdout)
	}
	if h.picked != nil {
		t.Error("Pick should not be called when nothing is broken")
	}
}

func TestCleanupMissingHerdDir(t *testing.T) {
	h := newHarness(t)
	h.env.HerdDir = filepath.Join(t.TempDir(), "nope")
	if code := Run([]string{"cleanup"}, h.env); code != 1 {
		t.Errorf("exit %d, want 1", code)
	}
	if h.stderr.Len() == 0 {
		t.Error("want an error message on stderr")
	}
}

func TestHerdFails(t *testing.T) {
	h := newHarness(t)
	project := testrepo.New(t, "main")
	h.env.Herd = func(string, ...string) error { return errors.New("herd not found on PATH") }

	if code := Run([]string{"link", filepath.Join(project, "main")}, h.env); code != 1 {
		t.Errorf("exit %d, want 1", code)
	}
	if !strings.Contains(h.stderr.String(), "herd not found on PATH") {
		t.Errorf("stderr = %q", h.stderr)
	}
}

func TestUsage(t *testing.T) {
	for _, args := range [][]string{nil, {"bogus"}, {"unlink"}} {
		h := newHarness(t)
		if code := Run(args, h.env); code != 2 {
			t.Errorf("Run(%q) exit %d, want 2", args, code)
		}
		if !strings.Contains(h.stderr.String(), "Usage:") {
			t.Errorf("Run(%q) stderr = %q, want usage", args, h.stderr)
		}
	}
}

func TestVersion(t *testing.T) {
	h := newHarness(t)
	if code := Run([]string{"--version"}, h.env); code != 0 {
		t.Fatalf("exit %d", code)
	}
	if h.stdout.String() != "curve 1.2.3\n" {
		t.Errorf("stdout = %q", h.stdout)
	}
}

func TestUnlinkPathThatIsGone(t *testing.T) {
	h := newHarness(t)
	project := testrepo.New(t, "main")

	if code := Run([]string{"unlink", filepath.Join(project, "deleted-worktree")}, h.env); code != 1 {
		t.Errorf("exit %d, want 1", code)
	}
	if !strings.Contains(h.stderr.String(), "curve cleanup") {
		t.Errorf("stderr = %q, want a hint to run curve cleanup", h.stderr)
	}
	if len(h.calls) != 0 {
		t.Errorf("herd calls = %+v, want none", h.calls)
	}
}

func TestLinkDefaultBranchKeepsAppURL(t *testing.T) {
	h := newHarness(t)
	project := testrepo.New(t, "main")

	if code := Run([]string{"link", filepath.Join(project, "main")}, h.env); code != 0 {
		t.Fatalf("exit %d, stderr: %s", code, h.stderr)
	}
	if want := []string{"link my-project"}; !reflect.DeepEqual(h.args(), want) {
		t.Errorf("herd calls = %q, want %q", h.args(), want)
	}
	if strings.Contains(h.stdout.String(), "curve install") {
		t.Errorf("stdout = %q, want no hint: Herd serves these subdomains itself", h.stdout)
	}
}

func TestLinkHintsForDefaultBranchOfDottedProject(t *testing.T) {
	h := newHarness(t)
	project := filepath.Join(t.TempDir(), "example.com")
	if err := os.Rename(testrepo.New(t, "main"), project); err != nil {
		t.Fatal(err)
	}
	testrepo.Git(t, filepath.Join(project, ".git"), "worktree", "repair", filepath.Join(project, "main"))

	if code := Run([]string{"link", filepath.Join(project, "main")}, h.env); code != 0 {
		t.Fatalf("exit %d, stderr: %s", code, h.stderr)
	}
	if want := []string{"link example.com"}; !reflect.DeepEqual(h.args(), want) {
		t.Errorf("herd calls = %q, want %q", h.args(), want)
	}
	if !strings.Contains(h.stdout.String(), "curve install") {
		t.Errorf("stdout = %q, want a hint to run curve install", h.stdout)
	}
}

func TestLinkRemovesOlderLinks(t *testing.T) {
	h := newHarness(t)
	project := testrepo.New(t, "main")
	worktree := filepath.Join(project, "feature-one")
	h.addLink(t, "feat.my-project", worktree)
	h.addLink(t, "feature-one.my-project", worktree) // made by v0.1.0
	h.addLink(t, "my.feature-one.my-project", worktree)
	h.addLink(t, "my-project", filepath.Join(project, "main"))
	h.addLink(t, "feature-one.other", worktree)
	h.addLink(t, "not-my-project", worktree)

	if code := Run([]string{"link", worktree}, h.env); code != 0 {
		t.Fatalf("exit %d, stderr: %s", code, h.stderr)
	}
	want := []string{"link feat.my-project --update-env", "unlink feature-one.my-project", "unlink my.feature-one.my-project"}
	if !reflect.DeepEqual(h.args(), want) {
		t.Errorf("herd calls = %q, want %q", h.args(), want)
	}
}

func TestLinkRefusesNameOfAnotherFolder(t *testing.T) {
	h := newHarness(t)
	project := testrepo.New(t, "main")
	h.addLink(t, "feat.my-project", t.TempDir())

	if code := Run([]string{"link", filepath.Join(project, "feature-one")}, h.env); code != 1 {
		t.Errorf("exit %d, want 1", code)
	}
	if !strings.Contains(h.stderr.String(), "already linked") || len(h.calls) != 0 {
		t.Errorf("stderr = %q, herd calls = %q, want a refusal and no calls", h.stderr, h.args())
	}
}

func TestLinkReplacesBrokenLink(t *testing.T) {
	h := newHarness(t)
	project := testrepo.New(t, "main")
	h.addBrokenLink(t, "feat.my-project")

	if code := Run([]string{"link", filepath.Join(project, "feature-one")}, h.env); code != 0 {
		t.Errorf("exit %d, stderr: %s", code, h.stderr)
	}
}

func TestUnlinkRemovesAllLinksToWorktree(t *testing.T) {
	h := newHarness(t)
	project := testrepo.New(t, "main")
	worktree := filepath.Join(project, "feature-one")
	h.addLink(t, "feature-one.my-project", worktree) // made by v0.1.0
	h.addLink(t, "old-branch.my-project", worktree)
	h.addLink(t, "feat.my-project", t.TempDir())

	if code := Run([]string{"unlink", worktree}, h.env); code != 0 {
		t.Fatalf("exit %d, stderr: %s", code, h.stderr)
	}
	want := []string{"unlink feature-one.my-project", "unlink old-branch.my-project"}
	if !reflect.DeepEqual(h.args(), want) {
		t.Errorf("herd calls = %q, want %q", h.args(), want)
	}
}

func TestUnlinkNotLinked(t *testing.T) {
	h := newHarness(t)
	project := testrepo.New(t, "main")

	if code := Run([]string{"unlink", filepath.Join(project, "main")}, h.env); code != 0 {
		t.Fatalf("exit %d, stderr: %s", code, h.stderr)
	}
	if !strings.Contains(h.stdout.String(), "is not linked") || len(h.calls) != 0 {
		t.Errorf("stdout = %q, herd calls = %q", h.stdout, h.args())
	}
}

func TestInstallAndUninstall(t *testing.T) {
	h := newHarness(t)
	worktree := filepath.Join(testrepo.New(t, "main"), "feature-one")
	run := func(args ...string) string {
		t.Helper()
		h.stdout.Reset()
		if code := Run(args, h.env); code != 0 {
			t.Fatalf("%q: exit %d, stderr: %s", args, code, h.stderr)
		}
		return h.stdout.String()
	}

	if out := run("link", worktree); !strings.Contains(out, "curve install") {
		t.Errorf("link without the driver printed %q, want a hint", out)
	}
	run("install")
	if out := run("link", worktree); strings.Contains(out, "curve install") {
		t.Errorf("link with the driver printed %q, want no hint", out)
	}

	path := site.DriverPath(h.env.HerdDir)
	if err := os.WriteFile(path, []byte("<?php // older version"), 0o644); err != nil {
		t.Fatal(err)
	}
	if out := run("link", worktree); !strings.Contains(out, "curve install") {
		t.Errorf("link with an outdated driver printed %q, want a hint", out)
	}
	run("install")
	if !site.DriverInstalled(h.env.HerdDir) {
		t.Error("install did not update the outdated driver")
	}

	run("uninstall")
	if _, err := os.Stat(path); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("driver still there after uninstall: %v", err)
	}
	if out := run("uninstall"); !strings.Contains(out, "not installed") {
		t.Errorf("second uninstall printed %q", out)
	}
}

func TestInstallWithoutHerd(t *testing.T) {
	h := newHarness(t)
	h.env.HerdDir = filepath.Join(t.TempDir(), "nope")
	if code := Run([]string{"install"}, h.env); code != 1 {
		t.Errorf("exit %d, want 1", code)
	}
}
