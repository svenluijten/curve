// Package cli implements curve's commands.
package cli

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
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
		err = changeLink(env, "link", args[1])
	case args[0] == "unlink" && len(args) == 2:
		err = changeLink(env, "unlink", args[1])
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

// changeLink runs `herd link` or `herd unlink` for the worktree containing path.
func changeLink(env Env, action, path string) error {
	if _, err := os.Stat(path); action == "unlink" && errors.Is(err, fs.ErrNotExist) {
		return fmt.Errorf("%s does not exist; run curve cleanup to remove broken Herd links", path)
	}
	wt, err := site.Resolve(path)
	if err != nil {
		return err
	}
	if err := env.Herd(wt.Root, action, wt.Name); err != nil {
		return err
	}

	domain := wt.Name + "." + site.TLD(env.HerdDir)
	if action == "link" {
		fmt.Fprintf(env.Stdout, "Linked http://%s → %s\n", domain, wt.Root)
		// Herd serves the subdomains of names without a dot itself.
		if strings.Contains(wt.Name, ".") && !site.DriverInstalled(env.HerdDir) {
			fmt.Fprintln(env.Stdout, "Run curve install to serve its subdomains from this worktree too; the Herd driver is missing or outdated.")
		}
	} else {
		fmt.Fprintf(env.Stdout, "Unlinked %s\n", domain)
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
