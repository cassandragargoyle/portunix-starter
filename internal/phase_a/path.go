/*
 *  This file is part of CassandraGargoyle Community Project
 *  Licensed under the MIT License - see LICENSE file for details
 */
package phase_a

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// UpdatePath adds the portunix bin directory to the user's PATH
func UpdatePath(prefix string, platform *PlatformInfo) error {
	binDir := filepath.Join(prefix, "bin")

	switch platform.OS {
	case "linux", "darwin":
		return updateUnixPath(binDir)
	case "windows":
		return updateWindowsPath(binDir)
	default:
		return fmt.Errorf("unsupported platform for PATH update: %s", platform.OS)
	}
}

func updateUnixPath(binDir string) error {
	// Check if already in PATH
	currentPath := os.Getenv("PATH")
	if strings.Contains(currentPath, binDir) {
		return nil
	}

	// Determine shell config file
	shell := os.Getenv("SHELL")
	var rcFile string
	switch {
	case strings.HasSuffix(shell, "/zsh"):
		rcFile = filepath.Join(os.Getenv("HOME"), ".zshrc")
	default:
		rcFile = filepath.Join(os.Getenv("HOME"), ".bashrc")
	}

	// Append PATH export
	entry := fmt.Sprintf("\n# Added by ptx-starter\nexport PATH=\"%s:$PATH\"\n", binDir)

	// Check if already added
	content, err := os.ReadFile(rcFile)
	if err == nil && strings.Contains(string(content), binDir) {
		return nil
	}

	f, err := os.OpenFile(rcFile, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	if err != nil {
		return fmt.Errorf("failed to open %s: %w", rcFile, err)
	}
	defer f.Close()

	if _, err := f.WriteString(entry); err != nil {
		return fmt.Errorf("failed to write PATH entry: %w", err)
	}

	// Update current process PATH
	os.Setenv("PATH", binDir+":"+currentPath)

	return nil
}

func updateWindowsPath(binDir string) error {
	// On Windows, PATH update requires registry modification or setx
	// For now, just update the current process environment
	currentPath := os.Getenv("PATH")
	if strings.Contains(currentPath, binDir) {
		return nil
	}

	os.Setenv("PATH", binDir+";"+currentPath)

	// TODO:003 [ZD]: implement persistent Windows PATH update via registry or setx
	return nil
}
