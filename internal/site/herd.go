package site

import (
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

// Link is a Herd link: a symlink named after the site in Herd's Sites folder.
type Link struct {
	Name   string
	Target string
}

// HerdDir is where Herd keeps its Valet configuration and links.
func HerdDir() string {
	home, _ := os.UserHomeDir()
	return filepath.Join(home, "Library", "Application Support", "Herd", "config", "valet")
}

// BrokenLinks lists the links in herdDir/Sites whose target no longer exists, sorted by name.
func BrokenLinks(herdDir string) ([]Link, error) {
	sites := filepath.Join(herdDir, "Sites")
	entries, err := os.ReadDir(sites) // sorted by name
	if err != nil {
		return nil, err
	}

	var broken []Link
	for _, entry := range entries {
		if entry.Type()&fs.ModeSymlink == 0 {
			continue
		}
		path := filepath.Join(sites, entry.Name())
		if _, err := os.Stat(path); !errors.Is(err, fs.ErrNotExist) {
			continue
		}
		target, err := os.Readlink(path)
		if err != nil {
			return nil, err
		}
		broken = append(broken, Link{Name: entry.Name(), Target: target})
	}
	return broken, nil
}

// LinksTo lists the names of the project's links that point at wt: "project" and anything ending in
// ".project". Links made for a branch wt was on before are among them.
func LinksTo(herdDir string, wt Worktree) ([]string, error) {
	root, err := os.Stat(wt.Root)
	if err != nil {
		return nil, err
	}
	sites := filepath.Join(herdDir, "Sites")
	entries, err := os.ReadDir(sites)
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return nil, err
	}

	var names []string
	for _, entry := range entries {
		name := entry.Name()
		if entry.Type()&fs.ModeSymlink == 0 || (name != wt.Project && !strings.HasSuffix(name, "."+wt.Project)) {
			continue
		}
		if target, err := os.Stat(filepath.Join(sites, name)); err == nil && os.SameFile(target, root) {
			names = append(names, name)
		}
	}
	return names, nil
}

// TLD is the top-level domain Herd serves sites on, "test" unless configured otherwise.
func TLD(herdDir string) string {
	var config struct {
		TLD string `json:"tld"`
	}
	data, err := os.ReadFile(filepath.Join(herdDir, "config.json"))
	if err != nil || json.Unmarshal(data, &config) != nil || config.TLD == "" {
		return "test"
	}
	return config.TLD
}
