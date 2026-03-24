/*
 *  This file is part of CassandraGargoyle Community Project
 *  Licensed under the MIT License - see LICENSE file for details
 */
package phase_b

import (
	"fmt"
	"os"
	"path/filepath"

	"portunix.ai/portunix-starter/internal/ui"
)

// ConfigureAI sets up the AI provider configuration
func ConfigureAI(prefix string, provider string, p *ui.Printer) error {
	switch provider {
	case "openai":
		return configureOpenAI(prefix, p)
	case "local":
		return configureOllama(prefix, p)
	case "claude":
		return configureClaude(prefix, p)
	case "none":
		p.Info("Skipping AI configuration")
		return nil
	default:
		return fmt.Errorf("unknown AI provider: %s", provider)
	}
}

func configureOpenAI(prefix string, p *ui.Printer) error {
	p.Info("Configuring OpenAI provider...")

	// Create pilot plugin config directory
	configDir := filepath.Join(prefix, "plugins", "pilot")
	if err := os.MkdirAll(configDir, 0o755); err != nil {
		return fmt.Errorf("failed to create pilot config directory: %w", err)
	}

	// TODO:004 [ZD]: prompt for API key and write pilot config
	p.Warn("OpenAI configuration requires API key (not yet implemented in MVP)")
	return nil
}

func configureOllama(prefix string, p *ui.Printer) error {
	p.Info("Configuring local AI via Ollama...")

	// TODO:005 [ZD]: install Ollama via portunix and configure pilot for local models
	p.Warn("Ollama configuration not yet implemented in MVP")
	return nil
}

func configureClaude(prefix string, p *ui.Printer) error {
	p.Info("Configuring Claude Code via MCP...")

	// TODO:006 [ZD]: configure ptx-mcp helper for Claude Code integration
	p.Warn("Claude Code MCP configuration not yet implemented in MVP")
	return nil
}
