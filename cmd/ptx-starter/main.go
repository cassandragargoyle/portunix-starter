/*
 *  This file is part of CassandraGargoyle Community Project
 *  Licensed under the MIT License - see LICENSE file for details
 */
package main

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"

	"portunix.ai/portunix-starter/internal/config"
	"portunix.ai/portunix-starter/internal/phase_a"
	"portunix.ai/portunix-starter/internal/phase_b"
	"portunix.ai/portunix-starter/internal/ui"
)

var version = "dev"

var rootCmd = &cobra.Command{
	Use:   "ptx-starter",
	Short: "Standalone entry point into the Portunix ecosystem",
	Long: `ptx-starter is an independent binary that requires nothing pre-installed.
It detects the platform, downloads and installs portunix core, configures
plugins and AI integration, and guides you through your first working scenario.`,
}

// Init flags
var (
	aiProvider     string
	pluginBundle   string
	skipDemo       bool
	nonInteractive bool
	installPrefix  string
	phaseAOnly     bool
)

var initCmd = &cobra.Command{
	Use:   "init",
	Short: "Full bootstrap (Phase A + B)",
	Long:  "Downloads and installs portunix core, then configures plugins and AI",
	RunE:  runInit,
}

var statusCmd = &cobra.Command{
	Use:   "status",
	Short: "Show what is installed and configured",
	RunE:  runStatus,
}

var demoCmd = &cobra.Command{
	Use:   "demo [scenario]",
	Short: "Run a demo scenario",
	RunE:  runDemo,
}

var updateCmd = &cobra.Command{
	Use:   "update",
	Short: "Update portunix and plugins to latest",
	RunE:  runUpdate,
}

var resetCmd = &cobra.Command{
	Use:   "reset",
	Short: "Remove config (keep portunix binary)",
	RunE:  runReset,
}

var versionCmd = &cobra.Command{
	Use:   "version",
	Short: "Print ptx-starter version",
	Run: func(cmd *cobra.Command, args []string) {
		fmt.Printf("ptx-starter %s\n", version)
	},
}

func init() {
	initCmd.Flags().StringVar(&aiProvider, "ai", "", "AI provider: openai, local, claude, none (default: prompt)")
	initCmd.Flags().StringVar(&pluginBundle, "plugins", "basic", "Plugin set: basic, full, minimal")
	initCmd.Flags().BoolVar(&skipDemo, "skip-demo", false, "Skip verification demo")
	initCmd.Flags().BoolVar(&nonInteractive, "non-interactive", false, "Use defaults, do not prompt")
	initCmd.Flags().StringVar(&installPrefix, "prefix", "", "Installation prefix (default: ~/.portunix)")
	initCmd.Flags().BoolVar(&phaseAOnly, "phase-a-only", false, "Only install portunix core (skip plugins and AI)")

	rootCmd.AddCommand(initCmd)
	rootCmd.AddCommand(statusCmd)
	rootCmd.AddCommand(demoCmd)
	rootCmd.AddCommand(updateCmd)
	rootCmd.AddCommand(resetCmd)
	rootCmd.AddCommand(versionCmd)
}

func main() {
	if err := rootCmd.Execute(); err != nil {
		os.Exit(1)
	}
}

func runInit(cmd *cobra.Command, args []string) error {
	p := ui.NewPrinter()

	p.Header(fmt.Sprintf("Portunix Starter %s", version))

	// Resolve installation prefix
	prefix, err := config.ResolvePrefix(installPrefix)
	if err != nil {
		return fmt.Errorf("failed to resolve installation prefix: %w", err)
	}

	// Phase A: Self-sufficient bootstrap
	p.Section("Phase A: Installing portunix core")

	platformInfo, err := phase_a.Detect()
	if err != nil {
		return fmt.Errorf("platform detection failed: %w", err)
	}
	p.Success("Detected platform: %s %s", platformInfo.OS, platformInfo.Arch)

	p.Info("Downloading portunix core...")
	binaryPath, err := phase_a.Download(platformInfo, prefix)
	if err != nil {
		return fmt.Errorf("download failed: %w", err)
	}
	p.Success("Downloaded to %s", binaryPath)

	if err := phase_a.Install(binaryPath, prefix); err != nil {
		return fmt.Errorf("installation failed: %w", err)
	}
	p.Success("Installed to %s", prefix)

	if err := phase_a.UpdatePath(prefix, platformInfo); err != nil {
		p.Warn("PATH update failed: %v (you may need to add %s/bin to PATH manually)", err, prefix)
	} else {
		p.Success("PATH updated")
	}

	ver, err := phase_a.Verify(prefix)
	if err != nil {
		return fmt.Errorf("verification failed: %w", err)
	}
	p.Success("portunix core is ready! (portunix --version → %s)", ver)

	if phaseAOnly {
		p.Info("Phase A complete (--phase-a-only specified, skipping Phase B)")
		return nil
	}

	// Phase B: Portunix-powered setup
	p.Section("Phase B: Configuring ecosystem")

	bundle := pluginBundle
	if !nonInteractive && bundle == "basic" {
		bundle = ui.PromptPluginBundle(p)
	}

	if err := phase_b.InstallPlugins(prefix, bundle, p); err != nil {
		return fmt.Errorf("plugin installation failed: %w", err)
	}

	provider := aiProvider
	if !nonInteractive && provider == "" {
		provider = ui.PromptAIProvider(p)
	}
	if provider != "" && provider != "none" {
		if err := phase_b.ConfigureAI(prefix, provider, p); err != nil {
			p.Warn("AI configuration failed: %v (you can configure later)", err)
		}
	}

	// Verification demo
	if !skipDemo {
		p.Section("Running verification")
		phase_b.RunVerification(prefix, bundle, p)
	}

	// Print next steps
	p.Section("Setup complete! Here's what you can do next")
	p.Info("  portunix docgen build document.md    Generate documents")
	p.Info("  portunix extract text report.pdf     Extract text from files")
	p.Info("  portunix pilot ask \"...\"              Ask AI anything")
	p.Info("  portunix plugin list                 Discover more plugins")
	p.Info("  ptx-starter demo                     Try more demo scenarios")

	return nil
}

func runStatus(cmd *cobra.Command, args []string) error {
	prefix, err := config.ResolvePrefix("")
	if err != nil {
		return err
	}

	p := ui.NewPrinter()
	p.Header("Portunix Status")

	// Check portunix binary
	ver, err := phase_a.Verify(prefix)
	if err != nil {
		p.Warn("portunix core: not installed")
	} else {
		p.Success("portunix core: %s", ver)
	}

	// Check config
	cfg, err := config.Load(prefix)
	if err != nil {
		p.Warn("Configuration: not found")
		return nil
	}

	p.Info("Plugins enabled: %v", cfg.Plugins.Enabled)
	p.Info("AI provider: %s", cfg.AI.Provider)

	return nil
}

func runDemo(cmd *cobra.Command, args []string) error {
	prefix, err := config.ResolvePrefix("")
	if err != nil {
		return err
	}

	p := ui.NewPrinter()
	scenario := "roundtrip"
	if len(args) > 0 {
		scenario = args[0]
	}

	return phase_b.RunDemo(prefix, scenario, p)
}

func runUpdate(cmd *cobra.Command, args []string) error {
	// TODO:001 [ZD]: implement update command
	return fmt.Errorf("update command not yet implemented")
}

func runReset(cmd *cobra.Command, args []string) error {
	// TODO:002 [ZD]: implement reset command
	return fmt.Errorf("reset command not yet implemented")
}
