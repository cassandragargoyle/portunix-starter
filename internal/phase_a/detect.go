/*
 *  This file is part of CassandraGargoyle Community Project
 *  Licensed under the MIT License - see LICENSE file for details
 */
package phase_a

import (
	"fmt"
	"runtime"
)

// PlatformInfo holds detected OS and architecture information
type PlatformInfo struct {
	OS   string // linux, windows, darwin
	Arch string // amd64, arm64
}

// Detect identifies the current platform OS and architecture
func Detect() (*PlatformInfo, error) {
	os := runtime.GOOS
	arch := runtime.GOARCH

	// Validate supported platforms
	switch os {
	case "linux", "windows", "darwin":
		// supported
	default:
		return nil, fmt.Errorf("unsupported operating system: %s", os)
	}

	switch arch {
	case "amd64", "arm64":
		// supported
	default:
		return nil, fmt.Errorf("unsupported architecture: %s", arch)
	}

	return &PlatformInfo{
		OS:   os,
		Arch: arch,
	}, nil
}

// BinaryName returns the portunix binary name for this platform
func (p *PlatformInfo) BinaryName() string {
	if p.OS == "windows" {
		return "portunix.exe"
	}
	return "portunix"
}

// StarterBinaryName returns the ptx-starter binary name for this platform
func (p *PlatformInfo) StarterBinaryName() string {
	if p.OS == "windows" {
		return "ptx-starter.exe"
	}
	return "ptx-starter"
}
