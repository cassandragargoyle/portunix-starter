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

// RunVerification executes the post-install verification demo
func RunVerification(prefix string, bundle string, p *ui.Printer) {
	portunixBin := filepath.Join(prefix, "bin", "portunix")

	// Demo 1: Document generation (all bundles include docgen)
	demoDir := filepath.Join(prefix, "starter", "demo")
	cmd := exec.Command(portunixBin, "docgen", "build",
		filepath.Join(demoDir, "welcome.md"),
		"--output", filepath.Join(demoDir, "welcome.docx"))

	if err := cmd.Run(); err != nil {
		p.Warn("docgen verification failed: %v", err)
	} else {
		p.Success("portunix docgen build → welcome.docx created")
	}

	// Demo 2: Text extraction (basic and full bundles)
	plugins := bundles[bundle]
	hasExtractor := false
	for _, pl := range plugins {
		if pl == "text-extractor" {
			hasExtractor = true
			break
		}
	}

	if hasExtractor {
		cmd = exec.Command(portunixBin, "extract", "text",
			filepath.Join(demoDir, "welcome.docx"),
			"--format", "markdown")
		if err := cmd.Run(); err != nil {
			p.Warn("extract verification failed: %v", err)
		} else {
			p.Success("portunix extract text → content extracted")
		}
	}
}

// RunDemo executes a named demo scenario
func RunDemo(prefix string, scenario string, p *ui.Printer) error {
	switch scenario {
	case "roundtrip":
		RunVerification(prefix, "basic", p)
		return nil
	case "ai":
		return runAIDemo(prefix, p)
	case "search":
		return runSearchDemo(prefix, p)
	default:
		return fmt.Errorf("unknown demo scenario: %s (available: roundtrip, ai, search)", scenario)
	}
}

func runAIDemo(prefix string, p *ui.Printer) error {
	// TODO:007 [ZD]: implement AI demo scenario
	p.Warn("AI demo scenario not yet implemented")
	return nil
}

func runSearchDemo(prefix string, p *ui.Printer) error {
	// TODO:008 [ZD]: implement search demo scenario
	p.Warn("Search demo scenario not yet implemented")
	return nil
}
