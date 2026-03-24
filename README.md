# Portunix Starter

Standalone entry point into the Portunix ecosystem. `ptx-starter` is an independent
binary that requires nothing pre-installed — it detects the platform, downloads and
installs portunix core, configures plugins and AI integration, and guides the user
through their first working scenario.

## Quick Start

### Linux / macOS

```bash
curl -fsSL https://get.portunix.dev/install | bash
```

### Windows (PowerShell)

```powershell
iwr -useb https://get.portunix.dev/install.ps1 | iex
```

### From Source

```bash
git clone https://github.com/CassandraGargoyle/portunix-starter.git
cd portunix-starter
make build
./build/ptx-starter init
```

## CLI Commands

```bash
ptx-starter init [flags]       # Full bootstrap (Phase A + B)
ptx-starter status             # Show what is installed and configured
ptx-starter demo [scenario]    # Run a demo scenario
ptx-starter update             # Update portunix and plugins to latest
ptx-starter reset              # Remove config (keep portunix binary)
ptx-starter version            # Print version
```

### Init Flags

```bash
ptx-starter init
  --ai string          AI provider: openai, local, claude, none (default: prompt)
  --plugins string     Plugin set: basic, full, minimal (default: basic)
  --skip-demo          Skip verification demo
  --non-interactive    Use defaults, do not prompt
  --prefix string      Installation prefix (default: ~/.portunix)
  --phase-a-only       Only install portunix core (skip plugins and AI)
```

## Architecture

```text
Layer 1: Bootstrap script (install.sh / install.ps1)
         Downloads ptx-starter binary
              |
              v
Layer 2: ptx-starter (Phase A)
         Downloads and installs portunix core
              |
              v
Layer 2: ptx-starter (Phase B)
         Installs plugins, configures AI
              |
              v
Layer 3: Portunix (full ecosystem)
         User works here from now on
```

## Project Structure

```text
portunix-starter/
├── cmd/ptx-starter/          # CLI entry point (Cobra)
├── internal/
│   ├── phase_a/              # Self-sufficient bootstrap (no portunix)
│   ├── phase_b/              # Portunix-powered setup
│   ├── config/               # Config file generation
│   ├── ui/                   # Interactive prompts and output
│   └── releases/             # Release URL and checksum resolution
├── bootstrap/                # Layer 1: install scripts
├── packages/                 # Package manager manifests
├── assets/                   # Demo content and templates
├── Makefile
└── .goreleaser.yml
```

## Development

### Prerequisites

- Go 1.24+

### Build

```bash
make build                    # Build for current platform
make build-all                # Cross-compile all platforms
make test                     # Run tests
make lint                     # Run go vet
```

## Project Information

- **Repository**: https://github.com/CassandraGargoyle/portunix-starter
- **Language**: Go
- **Binary**: `ptx-starter`
- **License**: Proprietary - CassandraGargoyle team only
