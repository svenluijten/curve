package site

import (
	"bytes"
	_ "embed"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
)

// driver makes Herd serve the subdomains of links with a dot in their name.
//
//go:embed CurveValetDriver.php
var driver []byte

// DriverPath is where InstallDriver puts the driver.
func DriverPath(herdDir string) string {
	return filepath.Join(herdDir, "Drivers", "CurveValetDriver.php")
}

// DriverInstalled reports whether this version of the driver is installed.
func DriverInstalled(herdDir string) bool {
	installed, err := os.ReadFile(DriverPath(herdDir))
	return err == nil && bytes.Equal(installed, driver)
}

// InstallDriver installs the driver, replacing any other version of it.
func InstallDriver(herdDir string) error {
	path := DriverPath(herdDir)
	// Not MkdirAll: without herdDir there is no Herd to install into.
	if err := os.Mkdir(filepath.Dir(path), 0o755); err != nil && !errors.Is(err, fs.ErrExist) {
		return err
	}
	return os.WriteFile(path, driver, 0o644)
}
