#!/bin/bash
set -e

# Dev Container Validation Script
# Checks that all required tools and dependencies are properly installed

echo "=========================================="
echo "Dev Container Environment Validation"
echo "=========================================="
echo ""

FAILED=0

# Function to check if a command exists
check_command() {
    local cmd=$1
    local expected_version=$2
    local version_flag=${3:-"--version"}

    echo -n "Checking $cmd... "
    if command -v "$cmd" &> /dev/null; then
        echo "✓ Found"
        if [ -n "$expected_version" ]; then
            local version=$($cmd $version_flag 2>&1 | head -n 1)
            echo "  Version: $version"
        fi
    else
        echo "✗ NOT FOUND"
        FAILED=1
    fi
}

# Function to check environment variable
check_env() {
    local var=$1
    local expected=$2

    echo -n "Checking $var... "
    if [ -n "${!var}" ]; then
        echo "✓ Set"
        echo "  Value: ${!var}"
        if [ -n "$expected" ] && [[ "${!var}" != *"$expected"* ]]; then
            echo "  ⚠ Warning: Expected to contain '$expected'"
        fi
    else
        echo "✗ NOT SET"
        FAILED=1
    fi
}

# Check system tools
echo "System Tools:"
echo "----------------------------------------"
check_command "git"
check_command "make"
check_command "curl"
check_command "wget"
check_command "vim"
check_command "zsh"
echo ""

# Check Go installation
echo "Go Environment:"
echo "----------------------------------------"
check_command "go" "1.24.3" "version"
check_command "gofmt"
echo ""

# Check Go tools
echo "Go Development Tools:"
echo "----------------------------------------"
check_command "gopls" "" "version"
check_command "dlv" "" "version"
check_command "staticcheck" "" "-version"
check_command "goimports"
echo ""

# Check SQLite
echo "Database Tools:"
echo "----------------------------------------"
check_command "sqlite3" "" "-version"
echo ""

# Check environment variables
echo "Environment Variables:"
echo "----------------------------------------"
check_env "GOPATH" "/go"
check_env "PATH" "/go/bin"
check_env "CGO_ENABLED" "1"
check_env "SHELL" "zsh"
check_env "TERM"
echo ""

# Check user
echo "User Configuration:"
echo "----------------------------------------"
echo "Current user: $(whoami)"
echo "User ID: $(id -u)"
echo "Group ID: $(id -g)"
echo "Home directory: $HOME"
echo ""

# Check SSH
echo "SSH Configuration:"
echo "----------------------------------------"
if [ -d "$HOME/.ssh" ]; then
    echo "✓ SSH directory exists"
    echo "  Contents:"
    ls -la "$HOME/.ssh" 2>/dev/null | tail -n +4 | awk '{print "    " $9}' || echo "    (empty or no permission)"
else
    echo "✗ SSH directory not found"
fi
echo ""

# Check Git config
echo "Git Configuration:"
echo "----------------------------------------"
if [ -f "$HOME/.gitconfig" ]; then
    echo "✓ Git config exists"
    git config --get user.name &>/dev/null && echo "  Name: $(git config --get user.name)" || echo "  Name: (not set)"
    git config --get user.email &>/dev/null && echo "  Email: $(git config --get user.email)" || echo "  Email: (not set)"
else
    echo "⚠ Git config not found (not critical)"
fi
echo ""

# Check workspace
echo "Workspace:"
echo "----------------------------------------"
echo "Current directory: $(pwd)"
if [ -f "go.mod" ]; then
    echo "✓ go.mod found"
    echo "  Module: $(grep '^module' go.mod | cut -d' ' -f2)"
else
    echo "✗ go.mod not found - are you in the project root?"
    FAILED=1
fi

if [ -f "Makefile" ]; then
    echo "✓ Makefile found"
else
    echo "✗ Makefile not found"
    FAILED=1
fi
echo ""

# Check Go modules
echo "Go Modules:"
echo "----------------------------------------"
if [ -f "go.mod" ]; then
    echo -n "Verifying modules... "
    if go mod verify &>/dev/null; then
        echo "✓ OK"
    else
        echo "✗ Failed"
        echo "  Try running: go mod download"
        FAILED=1
    fi

    echo -n "Checking for outdated modules... "
    go list -u -m all &>/dev/null && echo "✓ OK" || echo "⚠ Check manually"
fi
echo ""

# Try building the project
echo "Build Test:"
echo "----------------------------------------"
echo -n "Attempting to build project... "
if go build -o /tmp/test-build . &>/dev/null; then
    echo "✓ Success"
    rm -f /tmp/test-build
else
    echo "✗ Failed"
    echo "  Try running: go build -o tt ."
    FAILED=1
fi
echo ""

# Try running tests
echo "Test Run:"
echo "----------------------------------------"
echo -n "Running project tests... "
if go test ./... &>/dev/null; then
    echo "✓ All tests passed"
else
    echo "✗ Some tests failed"
    echo "  Try running: make test-verbose"
    FAILED=1
fi
echo ""

# Check for database file
echo "Database:"
echo "----------------------------------------"
if [ -f ".timetrack.db" ]; then
    echo "⚠ Development database exists"
    echo "  Location: $(pwd)/.timetrack.db"
    if command -v sqlite3 &>/dev/null; then
        echo "  Tables:"
        sqlite3 .timetrack.db ".tables" 2>/dev/null | tr ' ' '\n' | sed 's/^/    /' || echo "    (unable to read)"
    fi
else
    echo "✓ No development database (will be created on first run)"
fi
echo ""

# Final result
echo "=========================================="
if [ $FAILED -eq 0 ]; then
    echo "✓ All checks passed!"
    echo "=========================================="
    echo ""
    echo "Your dev container is ready to use."
    echo ""
    echo "Quick commands:"
    echo "  make dev        - Build development version"
    echo "  make test       - Run all tests"
    echo "  make install    - Install globally as 'tt'"
    echo ""
    exit 0
else
    echo "✗ Some checks failed"
    echo "=========================================="
    echo ""
    echo "Please review the errors above and:"
    echo "  1. Ensure Docker container is properly built"
    echo "  2. Run: go mod download"
    echo "  3. Rebuild container if needed"
    echo ""
    exit 1
fi
