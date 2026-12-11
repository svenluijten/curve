package site

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func TestBrokenLinks(t *testing.T) {
	herdDir := t.TempDir()
	sites := filepath.Join(herdDir, "Sites")
	alive := t.TempDir()
	missing := filepath.Join(t.TempDir(), "gone")
	for _, err := range []error{
		os.Mkdir(sites, 0o755),
		os.Symlink(alive, filepath.Join(sites, "alive")),
		os.Symlink(missing+"-b", filepath.Join(sites, "dead-b")),
		os.Symlink(missing+"-a", filepath.Join(sites, "dead-a")),
		os.Mkdir(filepath.Join(sites, "plain"), 0o755),
		os.WriteFile(filepath.Join(sites, "x"), nil, 0o644),
	} {
		if err != nil {
			t.Fatal(err)
		}
	}

	got, err := BrokenLinks(herdDir)
	if err != nil {
		t.Fatal(err)
	}
	want := []Link{{"dead-a", missing + "-a"}, {"dead-b", missing + "-b"}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("BrokenLinks = %+v, want %+v", got, want)
	}
}

func TestBrokenLinksMissingSitesDir(t *testing.T) {
	if _, err := BrokenLinks(filepath.Join(t.TempDir(), "nope")); err == nil {
		t.Error("want an error when the Sites folder does not exist")
	}
}

func TestTLD(t *testing.T) {
	tests := map[string]string{
		`{"tld":"localhost"}`: "localhost",
		`{"tld":""}`:          "test",
		"":                    "test", // no config.json at all
	}
	for config, want := range tests {
		herdDir := t.TempDir()
		if config != "" {
			if err := os.WriteFile(filepath.Join(herdDir, "config.json"), []byte(config), 0o644); err != nil {
				t.Fatal(err)
			}
		}
		if got := TLD(herdDir); got != want {
			t.Errorf("TLD with config %q = %q, want %q", config, got, want)
		}
	}
}
