# Development build (database in executable directory)
dev:
	go build -o tt .

# Release build (database in OS data directory, e.g. ~/.local/share/tt/ on Linux)
release:
	go build -tags release -o tt .

# Install as global command (release version)
install:
	go install -tags release

# Run tests
test:
	go test ./...

# Run tests with verbose output
test-verbose:
	go test -v ./...

# Format all Go files
fmt:
	gofmt -w .

# Run linter
lint:
	golangci-lint run

# Run all quality checks (format check + lint + test)
check:
	@echo "Checking formatting..."
	@test -z "$(gofmt -l .)" || (echo "Run 'just fmt' to fix formatting"; gofmt -l .; exit 1)
	@echo "Running linter..."
	golangci-lint run
	@echo "Running tests..."
	go test ./...
	@echo "All checks passed!"

# Install pre-commit hook (works with both regular repos and bare+worktree setups)
setup-hooks:
	#!/usr/bin/env sh
	hooks_dir="$(git rev-parse --git-common-dir)/hooks"
	mkdir -p "$hooks_dir"
	cp scripts/pre-commit "$hooks_dir/pre-commit"
	chmod +x "$hooks_dir/pre-commit"
	echo "Pre-commit hook installed to $hooks_dir"

# Generate CLI reference docs from cobra command tree into docs/cli/
gen-docs:
    go run ./docs

# Clean up built binaries
clean:
	rm -f tt
	rm -f timetracking

# Clean up built binaries and development database
full-clean: clean
	@echo "Removing development database..."
	rm -f .tt.db

# Uninstall binary from GOPATH/bin
uninstall:
	rm -f $(shell go env GOPATH)/bin/tt

# Uninstall binary and remove release database
full-uninstall: uninstall
	@echo "Removing release database..."
	rm -rf ~/Library/Application\ Support/tt #mac os path,  on Linux: ~/.local/share/tt;  on Windows: %LOCALAPPDATA%\tt
	@echo "Uninstall complete. Binary and database removed."
