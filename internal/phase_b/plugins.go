/*
 *  This file is part of CassandraGargoyle Community Project
 *  Licensed under the MIT License - see LICENSE file for details
 */
package phase_b

import (
	"fmt"
	"os/exec"
	"path/filepath"

	"portunix.ai/portunix-starter/internal/ui"
)

// Plugin bundles define which plugins to install
var bundles = map[string][]string{
	"minimal": {"docgen"},
	"basic":   {"docgen", "text-extractor", "pilot"},
	"full":    {"docgen", "text-extractor", "pilot", "fulltext", "vim-parser", "redmine"},
}

// pluginsRequiringJava lists plugins that need Java 21
var pluginsRequiringJava = map[string]bool{
	"text-extractor": true,
	"fulltext":       true,
	"vim-parser":     true,
}

// InstallPlugins installs the selected plugin bundle via portunix
func InstallPlugins(prefix string, bundle string, p *ui.Printer) error {
	plugins, ok := bundles[bundle]
	if !ok {
		return fmt.Errorf("unknown plugin bundle: %s (available: minimal, basic, full)", bundle)
	}

	portunixBin := filepath.Join(prefix, "bin", "portunix")

	// Check if any plugin requires Java
	needsJava := false
	for _, plugin := range plugins {
		if pluginsRequiringJava[plugin] {
			needsJava = true
			break
		}
	}

	if needsJava {
		if err := ensureJava(portunixBin, p); err != nil {
			return fmt.Errorf("Java dependency resolution failed: %w", err)
		}
	}

	// Install each plugin
	for _, plugin := range plugins {
		p.Info("Installing %s...", plugin)
		cmd := exec.Command(portunixBin, "plugin", "install", plugin)
		if output, err := cmd.CombinedOutput(); err != nil {
			p.Warn("Failed to install %s: %v\n%s", plugin, err, string(output))
			continue
		}
		p.Success("Installed %s", plugin)
	}

	return nil
}

func ensureJava(portunixBin string, p *ui.Printer) error {
	// Check if Java is available
	if _, err := exec.LookPath("java"); err == nil {
		p.Info("Java already available")
		return nil
	}

	p.Info("Java 21 required for some plugins")
	p.Info("Installing Java via portunix...")

	cmd := exec.Command(portunixBin, "system", "install", "java")
	if output, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("Java installation failed: %v\n%s", err, string(output))
	}

	p.Success("Java installed")
	return nil
}
