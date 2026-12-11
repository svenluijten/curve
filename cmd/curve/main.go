package main

import (
	"errors"
	"os"
	"os/exec"

	"github.com/svenluijten/curve/internal/cli"
	"github.com/svenluijten/curve/internal/picker"
	"github.com/svenluijten/curve/internal/site"
	"golang.org/x/term"
)

// version is set by GoReleaser.
var version = "dev"

func main() {
	os.Exit(cli.Run(os.Args[1:], cli.Env{
		Stdout:      os.Stdout,
		Stderr:      os.Stderr,
		Interactive: term.IsTerminal(int(os.Stdin.Fd())) && term.IsTerminal(int(os.Stdout.Fd())),
		HerdDir:     site.HerdDir(),
		Version:     version,
		Herd:        herd,
		Pick:        picker.Pick,
	}))
}

func herd(dir string, args ...string) error {
	path, err := exec.LookPath("herd")
	if err != nil {
		return errors.New("herd not found on PATH; is Laravel Herd installed?")
	}
	cmd := exec.Command(path, args...)
	cmd.Dir = dir
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	return cmd.Run()
}
