// Package cli implements curve's commands.
package cli

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/svenluijten/curve/internal/site"
)

const usage = `Usage:
  curve install         Make Herd serve every subdomain of a linked worktree
  curve uninstall       Undo curve install
  curve link <path>     Serve the worktree at <path> with Herd
  curve unlink <path>   Stop serving the worktree at <path>
  curve cleanup         Pick broken Herd links to remove
`

// Env is everything Run needs from the outside world.
type Env struct {
	Stdout, Stderr io.Writer
	Interactive    bool // stdin and stdout are a terminal
	HerdDir        string
	Version        string
	Herd           func(dir string, args ...string) error // runs `herd args...` in dir
	Pick           func([]site.Link) ([]site.Link, error)
}

// Run executes the command in args and returns the process exit code.
func Run(args []string, env Env) int {
	if len(args) == 0 {
		fmt.Fprint(env.Stderr, usage)
		return 2
	}

	var err error
	switch {
	case args[0] == "--version" || args[0] == "-v":
		fmt.Fprintf(env.Stdout, "curve %s\n", env.Version)
	case args[0] == "--help" || args[0] == "-h":
		fmt.Fprint(env.Stdout, usage)
	case args[0] == "install" && len(args) == 1:
		err = install(env)
	case args[0] == "uninstall" && len(args) == 1:
		err = uninstall(env)
	case args[0] == "link" && len(args) == 2:
		err = link(env, args[1])
	case args[0] == "unlink" && len(args) == 2:
		err = unlink(env, args[1])
	case args[0] == "cleanup" && len(args) == 1:
		err = cleanup(env)
	default:
		fmt.Fprint(env.Stderr, usage)
		return 2
	}

	if err != nil {
		fmt.Fprintf(env.Stderr, "curve: %v\n", err)
		return 1
	}
	return 0
}

func install(env Env) error {
	if err := site.InstallDriver(env.HerdDir); err != nil {
		return err
	}
	fmt.Fprintf(env.Stdout, "Installed %s\n", site.DriverPath(env.HerdDir))
	return nil
}

func uninstall(env Env) error {
	path := site.DriverPath(env.HerdDir)
	err := os.Remove(path)
	if errors.Is(err, fs.ErrNotExist) {
		fmt.Fprintln(env.Stdout, "The Herd driver is not installed.")
		return nil
	}
	if err != nil {
		return err
	}
	fmt.Fprintf(env.Stdout, "Removed %s\n", path)
	return nil
}

// link serves the worktree containing path under its current name only.
func link(env Env, path string) error {
	wt, err := site.Resolve(path)
	if err != nil {
		return err
	}
	existing, err := site.LinksTo(env.HerdDir, wt)
	if err != nil {
		return err
	}

	// herd link silently replaces a link to another folder.
	if !slices.Contains(existing, wt.Name) {
		linkPath := filepath.Join(env.HerdDir, "Sites", wt.Name)
		if _, err := os.Stat(linkPath); err == nil {
			target, err := filepath.EvalSymlinks(linkPath)
			if err != nil {
				return err
			}
			return fmt.Errorf("%s is already linked to %s; run herd unlink %s first to replace it", wt.Name, target, wt.Name)
		} else if !errors.Is(err, fs.ErrNotExist) {
			return err
		}
	}

	args := []string{"link", wt.Name}
	if wt.Name != wt.Project {
		// A .env copied from another worktree has that worktree's APP_URL, which herd link would keep.
		args = append(args, "--update-env")
	}
	if err := env.Herd(wt.Root, args...); err != nil {
		return err
	}
	tld := site.TLD(env.HerdDir)
	fmt.Fprintf(env.Stdout, "Linked http://%s.%s → %s\n", wt.Name, tld, wt.Root)

	for _, name := range existing {
		if name == wt.Name {
			continue
		}
		if err := env.Herd(wt.Root, "unlink", name); err != nil {
			return err
		}
		fmt.Fprintf(env.Stdout, "Unlinked %s.%s, an older link to this worktree\n", name, tld)
	}

	// Herd serves the subdomains of names without a dot itself.
	if strings.Contains(wt.Name, ".") && !site.DriverInstalled(env.HerdDir) {
		fmt.Fprintln(env.Stdout, "Run curve install to serve its subdomains from this worktree too; the Herd driver is missing or outdated.")
	}
	return nil
}

// unlink removes all of the project's links to the worktree containing path.
func unlink(env Env, path string) error {
	if _, err := os.Stat(path); errors.Is(err, fs.ErrNotExist) {
		return fmt.Errorf("%s does not exist; run curve cleanup to remove broken Herd links", path)
	}
	wt, err := site.Resolve(path)
	if err != nil {
		return err
	}
	names, err := site.LinksTo(env.HerdDir, wt)
	if err != nil {
		return err
	}
	if len(names) == 0 {
		fmt.Fprintf(env.Stdout, "%s is not linked.\n", wt.Root)
		return nil
	}

	tld := site.TLD(env.HerdDir)
	for _, name := range names {
		if err := env.Herd(wt.Root, "unlink", name); err != nil {
			return err
		}
		fmt.Fprintf(env.Stdout, "Unlinked %s.%s\n", name, tld)
	}
	return nil
}

// cleanup lets the user pick broken Herd links to remove, or lists them without a terminal.
func cleanup(env Env) error {
	broken, err := site.BrokenLinks(env.HerdDir)
	if err != nil {
		return err
	}
	if len(broken) == 0 {
		fmt.Fprintln(env.Stdout, "No broken Herd links.")
		return nil
	}

	if !env.Interactive {
		fmt.Fprintln(env.Stdout, "Broken Herd links (run curve cleanup in a terminal to remove them):")
		for _, link := range broken {
			fmt.Fprintf(env.Stdout, "  %s → %s\n", link.Name, link.Target)
		}
		return nil
	}

	selected, err := env.Pick(broken)
	if err != nil {
		return err
	}
	tld := site.TLD(env.HerdDir)
	for _, link := range selected {
		if err := env.Herd("", "unlink", link.Name); err != nil {
			return err
		}
		fmt.Fprintf(env.Stdout, "Unlinked %s.%s\n", link.Name, tld)
	}
	return nil
}
