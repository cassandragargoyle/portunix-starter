/*
 *  This file is part of CassandraGargoyle Community Project
 *  Licensed under the MIT License - see LICENSE file for details
 */
package phase_a

import (
	"fmt"
	"os"
	"path/filepath"
)

// Install places the portunix binary into the prefix bin directory
func Install(binaryPath string, prefix string) error {
	binDir := filepath.Join(prefix, "bin")
	if err := os.MkdirAll(binDir, 0o755); err != nil {
		return fmt.Errorf("failed to create bin directory: %w", err)
	}

	destName := filepath.Base(binaryPath)
	destPath := filepath.Join(binDir, destName)

	// Read downloaded binary
	data, err := os.ReadFile(binaryPath)
	if err != nil {
		return fmt.Errorf("failed to read binary: %w", err)
	}

	// Write to destination
	if err := os.WriteFile(destPath, data, 0o755); err != nil {
		return fmt.Errorf("failed to write binary: %w", err)
	}

	// Clean up temp file
	os.Remove(binaryPath)

	// Clean up tmp directory if empty
	tmpDir := filepath.Dir(binaryPath)
	os.Remove(tmpDir)

	return nil
}
