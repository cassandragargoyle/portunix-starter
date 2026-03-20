#!/bin/bash

# Initialize and configure Python virtual environment (.venv)
# Usage: ./setup-venv.sh [python-version] [venv-directory]
# Examples:
#   ./setup-venv.sh              # Use default python3 and .venv
#   ./setup-venv.sh 3.11         # Use specific Python version
#   ./setup-venv.sh 3.11 .venv   # Use specific version and directory

set -euo pipefail

PYTHON_VERSION="${1:-}"
VENV_DIR="${2:-.venv}"

# Detect Python binary
detect_python() {
    # Try portunix first for system/python detection
    if command -v portunix &>/dev/null; then
        local ptx_python
        ptx_python=$(portunix system info --json 2>/dev/null | python3 -c "
import sys, json
try:
    data = json.load(sys.stdin)
    print(data.get('python', ''))
except:
    pass
" 2>/dev/null || true)
        if [ -n "$ptx_python" ] && command -v "$ptx_python" &>/dev/null; then
            echo "$ptx_python"
            return 0
        fi
    fi

    # Manual detection with version preference
    if [ -n "$PYTHON_VERSION" ]; then
        if command -v "python${PYTHON_VERSION}" &>/dev/null; then
            echo "python${PYTHON_VERSION}"
            return 0
        fi
        echo "Error: python${PYTHON_VERSION} not found" >&2
        return 1
    fi

    # Default fallback chain
    if command -v python3 &>/dev/null; then
        echo "python3"
        return 0
    elif command -v python &>/dev/null; then
        # Verify it is Python 3
        local ver
        ver=$(python --version 2>&1 | grep -oP '\d+' | head -1)
        if [ "$ver" = "3" ]; then
            echo "python"
            return 0
        fi
    fi

    echo "Error: No Python 3 interpreter found" >&2
    return 1
}

# Resolve Python binary
PYTHON_BIN=$(detect_python)
PYTHON_FULL_VERSION=$("$PYTHON_BIN" --version 2>&1)
echo "Using: $PYTHON_FULL_VERSION ($PYTHON_BIN)"

# Check if venv already exists
if [ -d "$VENV_DIR" ]; then
    echo "Virtual environment already exists at $VENV_DIR"
    read -rp "Recreate it? (y/n): " answer
    if [ "$answer" = "y" ] || [ "$answer" = "Y" ]; then
        echo "Removing existing $VENV_DIR..."
        rm -rf "$VENV_DIR"
    else
        echo "Keeping existing environment"
        echo "Activate with: source $VENV_DIR/bin/activate"
        exit 0
    fi
fi

# Create virtual environment
echo "Creating virtual environment in $VENV_DIR..."
"$PYTHON_BIN" -m venv "$VENV_DIR"

# Activate for the rest of this script
# shellcheck disable=SC1091
source "$VENV_DIR/bin/activate"

# Upgrade pip
echo "Upgrading pip..."
pip install --upgrade pip --quiet

# Install dependencies from available config files
DEPS_INSTALLED=false

if [ -f "pyproject.toml" ]; then
    echo "Installing dependencies from pyproject.toml..."
    pip install -e "." --quiet 2>/dev/null || pip install . --quiet
    DEPS_INSTALLED=true
elif [ -f "requirements.txt" ]; then
    echo "Installing dependencies from requirements.txt..."
    pip install -r requirements.txt --quiet
    DEPS_INSTALLED=true
fi

if [ -f "requirements-dev.txt" ]; then
    echo "Installing dev dependencies from requirements-dev.txt..."
    pip install -r requirements-dev.txt --quiet
    DEPS_INSTALLED=true
fi

if [ "$DEPS_INSTALLED" = false ]; then
    echo "No dependency files found (pyproject.toml, requirements.txt)"
fi

# Verify setup
echo ""
echo "Virtual environment ready:"
echo "  Location: $VENV_DIR"
echo "  Python:   $(python --version 2>&1)"
echo "  Pip:      $(pip --version 2>&1 | cut -d' ' -f1-2)"
echo ""
echo "Activate with:"
echo "  source $VENV_DIR/bin/activate"
