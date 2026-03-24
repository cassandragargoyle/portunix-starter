/*
 *  This file is part of CassandraGargoyle Community Project
 *  Licensed under the MIT License - see LICENSE file for details
 */
package releases

import (
	"encoding/json"
	"fmt"
	"net/http"
)

// ReleaseManifest holds download URL and checksum for a platform binary
type ReleaseManifest struct {
	Version string `json:"version"`
	URL     string `json:"url"`
	SHA256  string `json:"sha256"`
}

// TODO:009 [ZD]: replace with actual release API endpoint
const releaseBaseURL = "https://get.portunix.dev/releases"

// GetLatest resolves the latest release manifest for the given platform
func GetLatest(os string, arch string) (*ReleaseManifest, error) {
	url := fmt.Sprintf("%s/latest/%s/%s/manifest.json", releaseBaseURL, os, arch)

	resp, err := http.Get(url)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch release manifest: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("release manifest not found (status %d)", resp.StatusCode)
	}

	var manifest ReleaseManifest
	if err := json.NewDecoder(resp.Body).Decode(&manifest); err != nil {
		return nil, fmt.Errorf("failed to parse release manifest: %w", err)
	}

	return &manifest, nil
}
