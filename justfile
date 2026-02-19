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
