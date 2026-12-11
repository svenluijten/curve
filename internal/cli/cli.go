// Package cli implements curve's commands.
package cli

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"

	"github.com/svenluijten/curve/internal/site"
)

const usage = `Usage:
  curve link <path>     Serve the worktree at <path> with Herd
  curve unlink <path>   Stop serving the worktree at <path>
  curve unlink          Pick broken Herd links to remove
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
	case args[0] == "link" && len(args) == 2:
		err = changeLink(env, "link", args[1])
	case args[0] == "unlink" && len(args) == 2:
		err = changeLink(env, "unlink", args[1])
	case args[0] == "unlink" && len(args) == 1:
		err = unlinkBroken(env)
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

// changeLink runs `herd link` or `herd unlink` for the worktree containing path.
func changeLink(env Env, action, path string) error {
	if _, err := os.Stat(path); action == "unlink" && errors.Is(err, fs.ErrNotExist) {
		return fmt.Errorf("%s does not exist; run curve unlink without a path to remove broken Herd links", path)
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
	} else {
		fmt.Fprintf(env.Stdout, "Unlinked %s\n", domain)
	}
	return nil
}

// unlinkBroken lets the user pick broken Herd links to remove, or lists them without a terminal.
func unlinkBroken(env Env) error {
	broken, err := site.BrokenLinks(env.HerdDir)
	if err != nil {
		return err
	}
	if len(broken) == 0 {
		fmt.Fprintln(env.Stdout, "No broken Herd links.")
		return nil
	}

	if !env.Interactive {
		fmt.Fprintln(env.Stdout, "Broken Herd links (run curve unlink in a terminal to remove them):")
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
