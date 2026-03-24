/*
 *  This file is part of CassandraGargoyle Community Project
 *  Licensed under the MIT License - see LICENSE file for details
 */
package phase_a

import (
	"fmt"
	"os/exec"
	"path/filepath"
	"strings"
)

// Verify checks that portunix is installed and returns its version
func Verify(prefix string) (string, error) {
	binPath := filepath.Join(prefix, "bin", "portunix")

	cmd := exec.Command(binPath, "--version")
	output, err := cmd.Output()
	if err != nil {
		return "", fmt.Errorf("failed to run portunix --version: %w", err)
	}

	version := strings.TrimSpace(string(output))
	if version == "" {
		return "", fmt.Errorf("portunix --version returned empty output")
	}

	return version, nil
}
