# Timetrack CLI

A simple, efficient command-line time tracking tool built with Go. Track time spent on projects, generate reports, and manage your work hours directly from your terminal.

## Quick Start

```bash
# Install globally
just install

# Add a project with a goal
tt project add --name "website-redesign" --target 10h

# Start tracking time
tt start website-redesign

# Check active timers
tt status

# Stop tracking
tt stop website-redesign

# View report
tt report -p website-redesign
```

## Table of Contents

- [Purpose](#purpose)
- [Features](#features)
- [Prerequisites](#prerequisites)
- [Installation](#installation)
  - [Standard Installation](#standard-installation)
  - [Development Installation](#development-installation)
  - [Manual Installation](#manual-installation)
- [Database Location](#database-location)
- [Usage](#usage)
  - [Project Management](#project-management)
  - [Time Tracking](#time-tracking)
  - [Entry Management](#entry-management)
  - [Reporting](#reporting)
- [Build Options](#build-options)
- [Uninstalling](#uninstalling)
- [Examples](#examples)
- [Testing](#testing)
- [Code Quality](#code-quality)
- [Shell Completion](#shell-completion)
- [Development](#development)
- [Troubleshooting](#troubleshooting)

## Purpose

tt is a command-line application designed for developers who want to:

- Track time spent on different projects
- Set time goals for projects (daily, weekly, monthly, or yearly)
- Generate reports to analyze time allocation
- Keep everything simple and fast in the terminal

The tool uses SQLite for data storage, making it lightweight, portable, and requiring no external database setup.

## Features

- **Project Management**: Create, list, edit, and delete projects with time goals
- **Time Tracking**: Start and stop timers for projects with accuracy
- **Status Monitoring**: View all active timers at a glance
- **Entry Management**: List, edit, and delete individual time entries, usefull if you forget to start/stop a session
- **Flexible Reporting**: Generate daily, weekly, monthly, or yearly reports for any date range
- **Multiple Active Timers**: Track time on multiple projects simultaneously
- **Duration Formats**: Support for hours (h), minutes (m), and seconds (s)
- **Local Storage**: All data stored locally in SQLite database
- **No Dependencies**: Single binary with no runtime dependencies

## Prerequisites

- **Go 1.24.3 or later** (for building from source)
- **SQLite** (embedded via modernc.org/sqlite, no separate installation needed)
- **just** (task runner, must be installed separately — see [https://github.com/casey/just](https://github.com/casey/just))

## Installation

### Standard Installation

#### Download Pre-built Binary (Recommended)

Download the latest release from [GitHub Releases](https://github.com/fr-son/tt/releases/latest).
Use the GitHub CLI, browser UI, or direct `curl` commands to get the appropriate binary for your platform:

```bash
# Linux (AMD64)
curl -LO https://github.com/fr-son/tt/releases/latest/download/tt-linux-amd64
chmod +x tt-linux-amd64
sudo mv tt-linux-amd64 /usr/local/bin/tt
```

For other platforms, choose the appropriate binary:
- `tt-linux-amd64` / `tt-linux-arm64`
- `tt-darwin-amd64` / `tt-darwin-arm64` (macOS)
- `tt-windows-amd64.exe` / `tt-windows-arm64.exe`

#### Verify the Download (Recommended)

```bash
# Install slsa-verifier
go install github.com/slsa-framework/slsa-verifier/v2/cli/slsa-verifier@latest

# Download provenance file alongside the binary
curl -LO https://github.com/fr-son/tt/releases/latest/download/tt-linux-amd64.intoto.jsonl

# Verify
slsa-verifier verify-artifact \
  --provenance-path tt-linux-amd64.intoto.jsonl \
  --source-uri github.com/fr-son/tt \
  tt-linux-amd64
```

#### Build from Source

```bash
# Clone the repository
git clone https://github.com/fr-son/tt.git
cd tt

# Install globally (creates 'tt' command)
just install
```

After installation, you can use `tt` from anywhere:

```bash
tt project list
tt status
```

**Database Location**: see [Database Location](#database-location)

### Development Installation

Use this method if you're developing features or want the database in the project directory.

```bash
# Build development version
just dev

# Run from project directory
./tt project list
```

**Database Location**: `.tt.db` (next to the binary)

## Database Location

The database location depends on how you build the application:

| Build Type | Command | Database Location | Use Case |
|------------|---------|-------------------|----------|
| **Release** | `just install` or `go build -tags release` | see platform table below | Regular use, global installation |
| **Development** | `just dev` or `go build` | `.tt.db` (next to binary) | Testing, development |

**Release database location by platform:**

| Platform | Release Database |
|---|---|
| Linux | `~/.local/share/tt/tt.db` |
| macOS | `~/Library/Application Support/tt/tt.db` |
| Windows | `%LOCALAPPDATA%\tt\tt.db` |

### Why Two Locations?

- **Release builds** (`-tags release`) store data in your home directory, making it accessible from anywhere
- **Development builds** store data locally, keeping test data separate from your real tracking data


## Usage

### Project Management

Projects are the foundation of `tt`. Each project has a name and an optional time goal.

#### Add a Project

```bash
tt project add --name "project-name" --target 10h
tt project add --name "project-name" --target 8h --timeframe daily
tt project add --name "project-name" --target 160h --timeframe monthly
```

**Flags**:
- `--target` — goal duration; must include a unit suffix: `h` (hours) or `m` (minutes). Examples: `10h`, `30m`, `5.5h`
- `--timeframe` — `daily`, `weekly` (default), `monthly`, or `yearly`

#### Interactive Mode

```bash
tt project -i
```

Opens a TUI for adding, editing, and deleting projects without having to remember flag names.

#### List Projects

```bash
tt project list
```

Shows all projects with their goal duration and timeframe.

#### Edit a Project

```bash
tt project edit --name "project-name" --target 15h
tt project edit --name "project-name" --timeframe monthly
tt project edit --name "project-name" --new-name "new-name" --target 15h --timeframe weekly
```

Update the name, goal duration, and/or goal timeframe of an existing project.

#### Delete a Project

```bash
tt project delete --name "project-name"
```

Deletes the project and all associated time entries. Requires confirmation (`y/n`).

For automation:
```bash
echo "y" | tt project delete --name "project-name"
```

### Time Tracking

#### Start Tracking

```bash
tt start project-name
```

Starts a timer for the specified project. You can have multiple active timers.

#### Stop Tracking

```bash
tt stop project-name
```

Stops the active timer for the specified project and saves the entry.

#### Check Status

```bash
tt status
```

Shows all currently active timers with elapsed time.

### Entry Management

#### List Entries
The primary use of this comand is to identify the id of an entry and use that to edit the entry.
```bash
# List last 10 entries
tt entry list

# List last 20 entries
tt entry list --limit 20

# List entries for specific project
tt entry list --project "project-name"

# Combine filters
tt entry list --project "project-name" --limit 5
```

#### Edit an Entry

```bash
tt entry edit --id 123 --start "2024-01-15 09:00:00" --end "2024-01-15 17:00:00"
```

Modify the start and/or end time of an existing entry.

#### Delete an Entry

```bash
tt entry delete --id 123
```

Permanently removes a time entry. Requires confirmation.

### Reporting

Generate reports to analyze time spent on projects.

#### Basic Report

```bash
tt report -p "project-name"
```

Shows a summary for the current period. The breakdown defaults to the project's own goal timeframe (e.g. a monthly project defaults to monthly grouping). Falls back to weekly if the project has no goal.

#### Date Range Report

```bash
tt report -p "project-name" --start 2024-01-01 --end 2024-01-31
```

Date format: `YYYY-MM-DD`

#### Breakdown Options

Use `--breakdown` (or `-b`) to override the grouping regardless of the project's goal timeframe:

```bash
tt report -p "project-name" --start 2024-01-01 --end 2024-01-31 --breakdown weekly
tt report -p "project-name" --start 2024-01-01 --end 2024-12-31 --breakdown monthly
tt report -p "project-name" --start 2024-01-01 --end 2024-12-31 --breakdown yearly
tt report -p "project-name" --start 2024-01-01 --end 2024-01-07 --breakdown daily
```

- `weekly` — groups by week; includes a per-day breakdown table
- `monthly` — groups by month; includes a per-date breakdown table
- `yearly` — groups by year; includes a per-month breakdown table
- `daily` — one row per day

#### Report Output

Reports show:
- Time period header (day / week range / month / year)
- Total hours tracked
- Goal hours (prorated to the report period)
- Status (✓ if goal met, ✗ if not)

## Build Options

### Using Justfile

> `just` is an external tool and must be installed before use. See [https://github.com/casey/just](https://github.com/casey/just) for installation instructions.

```bash
just dev              # Development build (local database)
just release          # Release build (user config database)
just install          # Install globally as 'tt' (release build)
just test             # Run all tests
just test-verbose     # Run tests with verbose output
just fmt              # Auto-format all Go files
just lint             # Run golangci-lint
just check            # Run all quality checks (format + lint + test)
just setup-hooks      # Install pre-commit hook
just clean            # Remove built binaries
just uninstall        # Remove 'tt' command only
just full-uninstall   # Remove 'tt' command AND database
```

### Manual Building

```bash
# Development build
go build -o tt .

# Release build
go build -tags release -o tt .

# Install globally
go install -tags release
```

## Uninstalling

### Remove Binary Only

```bash
just uninstall
```

Removes the `tt` command from `$(go env GOPATH)/bin`. Your time tracking data remains intact.

### Complete Removal

```bash
just full-uninstall
```

Removes both:
- The `tt` binary
- The release database directory

**Warning**: This deletes all your time tracking data permanently.

### Manual Cleanup

```bash
# Remove binary
rm $(go env GOPATH)/bin/tt # this is an example path, adjust if you installed elsewhere

# Remove release database (platform-specific)
rm -rf ~/.local/share/tt/           # Linux
rm -rf ~/Library/Application\ Support/tt/  # macOS

# Remove development database (if in project directory)
rm .tt.db
```

## Examples

### Typical Workflow

```bash
# Setup
tt project add --name "client-work" --target 40h --timeframe weekly
tt project add --name "internal-tools" --target 10h --timeframe weekly

# During work
tt start client-work
# ... work on client project ...
tt stop client-work

tt start internal-tools
# ... work on internal tools ...
tt stop internal-tools

# Check progress
tt status
tt project list

# Weekly review
tt report -p client-work
tt report -p internal-tools

# Monthly analysis
tt report -p client-work --start 2024-01-01 --end 2024-01-31 --breakdown monthly
```

### Managing Entries

```bash
# List recent entries
tt entry list --limit 5

# Fix incorrect entry
tt entry edit --id 42 --start "2024-01-15 14:00:00" --end "2024-01-15 16:30:00"

# Remove incorrect entry
echo "y" | tt entry delete --id 43
```

### Multiple Active Timers

```bash
# Start multiple projects
tt start project-a
tt start project-b
tt start project-c

# Check all active
tt status

# Stop specific project
tt stop project-b

# Check remaining active
tt status
```

## Testing

### Run Tests

```bash
# All tests
just test

# Verbose output
just test-verbose
```


## Code Quality

The project uses `gofmt` for formatting and `golangci-lint` for static analysis. A GitHub Actions CI pipeline runs on all pushes to `main` and pull requests, checking formatting, linting, tests, and build.

### Quick Commands

```bash
just fmt          # Auto-format all Go files
just lint         # Run golangci-lint
just check        # Run all checks (format + lint + test)
just setup-hooks  # Install pre-commit hook
```

### Pre-commit Hook

Install the hook to run checks automatically before each commit:

```bash
just setup-hooks
```

This runs format checking, linting, and tests on every commit. Works with both standard repos and bare+worktree setups.

### CI Pipeline

The CI workflow (`.github/workflows/ci.yml`) runs on every push to `main` and every PR, checking:

1. `gofmt` produces no diff
2. `golangci-lint` passes
3. `go test ./...` passes
4. `go build ./...` succeeds

## Shell Completion

`tt` supports autocompletion for **bash**, **zsh**, **fish**, and **PowerShell** via the built-in `completion` command. Run the following to get shell-specific setup instructions:

```bash
tt completion --help        # list supported shells
tt completion <shell> --help  # full instructions for your shell
```

## Troubleshooting

### "command not found: tt"

The binary is not in your PATH.

```bash
# Check Go bin directory is in PATH
echo $PATH | grep $(go env GOPATH)/bin

# If not, add to your shell config
export PATH="$PATH:$(go env GOPATH)/bin"
```

### "database is locked"

Another instance is accessing the database.

```bash
# Check for running instances
ps aux | grep tt

# Kill if necessary
killall tt
```

### Wrong Database Location

Verify which database is being used:

```bash
# Release build uses platform-specific XDG data directory
tt project list

# Check if database exists (Linux)
ls -la ~/.local/share/tt/tt.db

# Check if database exists (macOS)
ls -la ~/Library/Application\ Support/tt/tt.db

# For dev build
ls -la .tt.db
```

### Duration Parsing Errors

Always include unit suffix:

```bash
# Wrong
tt project add --name test --target 10

# Correct
tt project add --name test --target 10h
```

# Release Guide

## Quick Release Steps

1. **Ensure all changes are committed and pushed**
   ```bash
   git status
   git push
   ```

2. **Create and push a version tag**
   ```bash
   git tag v1.0.0
   git push origin v1.0.0
   ```

3. **Monitor the workflow**
   - Go to: https://github.com/fr-son/tt/actions
   - Watch the "SLSA Go Releaser" workflow
   - Wait for all builds to complete (~5-10 minutes)

4. **Check the release**
   - Go to: https://github.com/fr-son/tt/releases
   - Verify all 6 binaries are uploaded
   - Verify all 6 provenance files are present

## Version Numbering

Follow [Semantic Versioning](https://semver.org/):
- `v1.0.0` - Major release (breaking changes)
- `v1.1.0` - Minor release (new features)
- `v1.1.1` - Patch release (bug fixes)

## What Gets Built

The SLSA workflow automatically builds:
- `tt-linux-amd64` + provenance
- `tt-linux-arm64` + provenance
- `tt-darwin-amd64` + provenance (macOS Intel)
- `tt-darwin-arm64` + provenance (macOS Apple Silicon)
- `tt-windows-amd64` + provenance
- `tt-windows-arm64` + provenance

Each binary includes embedded version information.

## Manual Workflow Trigger

To trigger a build without creating a release:

1. Go to: https://github.com/fr-son/tt/actions
2. Select "SLSA Go Releaser"
3. Click "Run workflow"
4. Select branch
5. Click "Run workflow"

This builds artifacts but doesn't create a GitHub release.

## Testing Before Release

```bash
just dev
./tt version
just check
```

## Release Checklist

- [ ] All quality checks pass (`just check`)
- [ ] Manual CLI testing completed
- [ ] All changes committed and pushed
- [ ] Tag follows semver format (`vX.Y.Z`)
- [ ] Tag pushed to GitHub
- [ ] Workflow completed successfully
- [ ] All binaries present in release
- [ ] All provenance files present

## Verifying a Release

Users can verify binaries with slsa-verifier:

```bash
# Download binary and provenance
curl -LO https://github.com/fr-son/tt/releases/download/v1.0.0/tt-linux-amd64
curl -LO https://github.com/fr-son/tt/releases/download/v1.0.0/tt-linux-amd64.intoto.jsonl

# Verify
slsa-verifier verify-artifact \
  --provenance-path tt-linux-amd64.intoto.jsonl \
  --source-uri github.com/fr-son/tt \
  tt-linux-amd64
```

## Rollback

If a release has issues:

```bash
git tag -d v1.0.0
git push origin :refs/tags/v1.0.0
# Delete the GitHub Release via web UI
# Then fix issues and re-release
```

# SLSA Go Releaser Setup

This project uses the [SLSA GitHub Generator](https://github.com/slsa-framework/slsa-github-generator) to build binaries with SLSA Build Level 3 provenance. This provides supply chain security by generating tamper-proof attestations about how the software was built.

## Configuration Files

### `.slsa-goreleaser/` Directory

Contains build configurations for each platform/architecture combination:
- `linux-amd64.yml`
- `linux-arm64.yml`
- `darwin-amd64.yml` (macOS Intel)
- `darwin-arm64.yml` (macOS Apple Silicon)
- `windows-amd64.yml`
- `windows-arm64.yml`

Each config specifies:
- Build flags: `-trimpath -tags=netgo,release`
- Environment: `GO111MODULE=on`, `CGO_ENABLED=0`
- Binary naming: `tt-{os}-{arch}`
- Version ldflags for embedding build info

### `.github/workflows/slsa-releaser.yml`

The GitHub Actions workflow that:
1. Generates version information (commit hash, date, version tag, tree state)
2. Builds binaries for all 6 platform/architecture combinations
3. Generates SLSA provenance for each binary
4. Uploads binaries and provenance files to GitHub Releases

## Triggers

The workflow runs when:
- **Tags are pushed** matching `v*` pattern (e.g., `v1.0.0`, `v2.1.3`)
- **Manual trigger** via GitHub Actions UI (workflow_dispatch)

## Version Information

The binaries include embedded version information accessible via:

```bash
./tt version
```

This displays:
- **version**: Git tag (or commit hash if no tag)
- **commit**: Full git commit SHA
- **built**: Unix timestamp of the commit
- **tree state**: "clean" or "dirty" (uncommitted changes)

Version variables are defined in `cmd/root.go` and populated at build time by the SLSA builder using ldflags.

## Verifying Provenance

Users can verify the binaries using [slsa-verifier](https://github.com/slsa-framework/slsa-verifier):

```bash
# Install slsa-verifier
go install github.com/slsa-framework/slsa-verifier/v2/cli/slsa-verifier@latest

# Verify a binary
slsa-verifier verify-artifact \
  --provenance-path tt-linux-amd64.intoto.jsonl \
  --source-uri github.com/fr-son/tt \
  tt-linux-amd64
```

This proves:
- The binary came from your repository
- It was built by the official SLSA builder
- The source code matches the tagged commit
- The build process was isolated and secure
- 