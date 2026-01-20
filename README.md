# Timetrack CLI

A simple, efficient command-line time tracking tool built with Go. Track time spent on projects, generate reports, and manage your work hours directly from your terminal.

## Quick Start

```bash
# Install globally
make install

# Add a project with a weekly target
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
- [Development](#development)
- [Troubleshooting](#troubleshooting)

## Purpose

tt is a command-line application designed for developers who want to:

- Track time spent on different projects
- Set weekly time targets for projects
- Generate reports to analyze time allocation
- Keep everything simple and fast in the terminal

The tool uses SQLite for data storage, making it lightweight, portable, and requiring no external database setup.

## Features

- **Project Management**: Create, list, edit, and delete projects with weekly time targets
- **Time Tracking**: Start and stop timers for projects with accuracy
- **Status Monitoring**: View all active timers at a glance
- **Entry Management**: List, edit, and delete individual time entries, usefull if you forget to start/stop a session
- **Flexible Reporting**: Generate weekly or monthly reports for any date range
- **Multiple Active Timers**: Track time on multiple projects simultaneously
- **Duration Formats**: Support for hours (h), minutes (m), and seconds (s)
- **Local Storage**: All data stored locally in SQLite database
- **No Dependencies**: Single binary with no runtime dependencies

## Prerequisites

- **Go 1.24.3 or later** (for building from source)
- **SQLite** (embedded via modernc.org/sqlite, no separate installation needed)

## Installation

### Standard Installation

This is the recommended method for regular use. It installs the `tt` command globally and stores the database in your user `.config` directory.

```bash
# Clone the repository
git clone https://github.com/fr-son/tt.git
cd tt

# Install globally (creates 'tt' command)
make install
```

After installation, you can use `tt` from anywhere:

```bash
tt project list
tt status
```

**Database Location**: `~/.config/timetrack/timetrack.db`

### Development Installation

Use this method if you're developing features or want the database in the project directory.

```bash
# Build development version
make dev

# Run from project directory
./tt project list
```

**Database Location**: `.timetrack.db` (in the current directory)

### Manual Installation

```bash
# For release version (global database)
go build -tags release -o tt .
sudo mv tt /usr/local/bin/

# For development version (local database)
go build -o tt .
```

## Database Location

The database location depends on how you build the application:

| Build Type | Command | Database Location | Use Case |
|------------|---------|-------------------|----------|
| **Release** | `make install` or `go build -tags release` | `~/.config/timetrack/timetrack.db` | Regular use, global installation |
| **Development** | `make dev` or `go build` | `.timetrack.db` (current directory) | Testing, development |

### Why Two Locations?

- **Release builds** (`-tags release`) store data in your home directory, making it accessible from anywhere
- **Development builds** store data locally, keeping test data separate from your real tracking data


## Usage

### Project Management

Projects are the foundation of `tt`. Each project has a name and a weekly time target.

#### Add a Project

```bash
tt project add --name "project-name" --target 10h
```

**Important**: 
- Duration values **must** include a unit suffix: `h` (hours), `m` (minutes), or `s` (seconds)
- Examples: `10h`, `30m`, `5.5h`, `90m`

#### List Projects

```bash
tt project list
```

Shows all projects with their weekly targets and time tracked this week.

#### Edit a Project

```bash
tt project edit --name "project-name" --target 15h
```

Update the weekly time target for an existing project.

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

Shows weekly summary for the current week.

#### Date Range Report

```bash
tt report -p "project-name" --start 2024-01-01 --end 2024-01-31
```

Date format: `YYYY-MM-DD`

#### Weekly Report

```bash
tt report -p "project-name" --start 2024-01-01 --end 2024-01-31 -w
```

Groups time entries by week (default behavior).

#### Monthly Report

```bash
tt report -p "project-name" --start 2024-01-01 --end 2024-12-31 -m
```

Groups time entries by month.

#### Report Output

Reports show:
- Time period (week/month range)
- Total hours tracked
- Weekly target hours
- Status (✓ if target met, ✗ if not)

## Build Options

### Using Makefile

```bash
make dev              # Development build (local database)
make release          # Release build (user config database)
make install          # Install globally as 'tt' (release build)
make test             # Run all tests
make test-verbose     # Run tests with verbose output
make clean            # Remove built binaries
make uninstall        # Remove 'tt' command only
make full-uninstall   # Remove 'tt' command AND database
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
make uninstall
```

Removes the `tt` command from `$(go env GOPATH)/bin`. Your time tracking data remains intact.

### Complete Removal

```bash
make full-uninstall
```

Removes both:
- The `tt` binary
- The release database (`~/.config/timetrack/` directory)

**Warning**: This deletes all your time tracking data permanently.

### Manual Cleanup

```bash
# Remove binary
rm $(go env GOPATH)/bin/tt

# Remove release database
rm -rf ~/.config/timetrack/

# Remove development database (if in project directory)
rm .timetrack.db
```

## Examples

### Typical Workflow

```bash
# Setup
tt project add --name "client-work" --target 40h
tt project add --name "internal-tools" --target 10h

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
tt report -p client-work -w
tt report -p internal-tools -w

# Monthly analysis
tt report -p client-work --start 2024-01-01 --end 2024-01-31 -m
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
make test

# Verbose output
make test-verbose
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
# Release build should show ~/.config/timetrack/
tt project list

# Check if database exists
ls -la ~/.config/timetrack/timetrack.db

# For dev build
ls -la .timetrack.db
```

### Duration Parsing Errors

Always include unit suffix:

```bash
# Wrong
tt project add --name test --target 10

# Correct
tt project add --name test --target 10h
```
