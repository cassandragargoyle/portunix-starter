/*
 *  This file is part of CassandraGargoyle Community Project
 *  Licensed under the MIT License - see LICENSE file for details
 */
package ui

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

// PromptPluginBundle asks the user to select a plugin bundle
func PromptPluginBundle(p *Printer) string {
	fmt.Println()
	fmt.Println("  Which plugins would you like to install?")
	fmt.Println("  [1] basic   — docgen, text-extractor, pilot (recommended)")
	fmt.Println("  [2] full    — basic + fulltext, vim-parser, redmine")
	fmt.Println("  [3] minimal — docgen only")
	fmt.Println("  [4] none    — skip plugins for now")

	reader := bufio.NewReader(os.Stdin)
	for {
		fmt.Print("  > ")
		input, _ := reader.ReadString('\n')
		input = strings.TrimSpace(input)

		switch input {
		case "1", "basic":
			return "basic"
		case "2", "full":
			return "full"
		case "3", "minimal":
			return "minimal"
		case "4", "none":
			return "minimal"
		default:
			fmt.Println("  Please enter 1-4")
		}
	}
}

// PromptAIProvider asks the user to select an AI provider
func PromptAIProvider(p *Printer) string {
	fmt.Println()
	fmt.Println("  Configure AI assistant?")
	fmt.Println("  [1] OpenAI  — requires API key")
	fmt.Println("  [2] Local   — Ollama with local models (~8GB)")
	fmt.Println("  [3] Claude  — Claude Code via MCP")
	fmt.Println("  [4] Skip    — configure later")

	reader := bufio.NewReader(os.Stdin)
	for {
		fmt.Print("  > ")
		input, _ := reader.ReadString('\n')
		input = strings.TrimSpace(input)

		switch input {
		case "1", "openai":
			return "openai"
		case "2", "local":
			return "local"
		case "3", "claude":
			return "claude"
		case "4", "skip", "none":
			return "none"
		default:
			fmt.Println("  Please enter 1-4")
		}
	}
}

// PromptYesNo asks a yes/no question
func PromptYesNo(question string, defaultYes bool) bool {
	reader := bufio.NewReader(os.Stdin)
	suffix := "[Y/n]"
	if !defaultYes {
		suffix = "[y/N]"
	}

	fmt.Printf("  %s %s ", question, suffix)
	input, _ := reader.ReadString('\n')
	input = strings.TrimSpace(strings.ToLower(input))

	if input == "" {
		return defaultYes
	}
	return input == "y" || input == "yes"
}
