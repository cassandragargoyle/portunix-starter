/*
 *  This file is part of CassandraGargoyle Community Project
 *  Licensed under the MIT License - see LICENSE file for details
 */
package phase_a

import (
	"crypto/sha256"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"

	"portunix.ai/portunix-starter/internal/releases"
)

// Download fetches the portunix binary for the detected platform
func Download(platform *PlatformInfo, prefix string) (string, error) {
	manifest, err := releases.GetLatest(platform.OS, platform.Arch)
	if err != nil {
		return "", fmt.Errorf("failed to resolve release: %w", err)
	}

	// Create temporary download directory
	tmpDir := filepath.Join(prefix, "tmp")
	if err := os.MkdirAll(tmpDir, 0o755); err != nil {
		return "", fmt.Errorf("failed to create temp directory: %w", err)
	}

	destPath := filepath.Join(tmpDir, platform.BinaryName())

	// Download binary
	resp, err := http.Get(manifest.URL)
	if err != nil {
		return "", fmt.Errorf("download request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("download failed with status %d", resp.StatusCode)
	}

	out, err := os.Create(destPath)
	if err != nil {
		return "", fmt.Errorf("failed to create file: %w", err)
	}
	defer out.Close()

	// Download and compute checksum simultaneously
	hasher := sha256.New()
	writer := io.MultiWriter(out, hasher)

	if _, err := io.Copy(writer, resp.Body); err != nil {
		return "", fmt.Errorf("download failed: %w", err)
	}

	// Verify checksum
	checksum := fmt.Sprintf("%x", hasher.Sum(nil))
	if checksum != manifest.SHA256 {
		os.Remove(destPath)
		return "", fmt.Errorf("checksum mismatch: expected %s, got %s", manifest.SHA256, checksum)
	}

	return destPath, nil
}
