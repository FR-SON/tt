# Dev Container Setup for Timetracking CLI

This directory contains the dev container configuration for the Timetracking Go project, optimized for use with Zed editor and other dev container-compatible tools.

## About the 'vscode' Username

You may notice references to a `vscode` user in the configuration. This is **not VS Code-specific** - it's the standard convention used by the [Dev Containers specification](https://containers.dev/). This username is recognized and used by:
- **Zed Editor** (what you're using)
- VS Code
- GitHub Codespaces
- JetBrains Gateway
- Other dev container tools

It's simply the conventional non-root username in dev containers, similar to how Docker images use names like `node`, `python`, or `ubuntu`.

## What's Included

### Base Environment
- **Go 1.24.3** (matching project requirements)
- **SQLite3** for database inspection and management
- **Make** for build automation
- **Git** for version control
- **Zsh with Oh My Zsh** for an enhanced shell experience

### Go Tools
- `gopls` - Go language server
- `dlv` - Delve debugger
- `staticcheck` - Go linter
- `goimports` - Import organizer

## Using with Zed Editor

### Initial Setup
1. Install Zed editor with dev container support (requires Zed v0.159+)
2. Open this project folder in Zed
3. Use the remote development feature to connect to the dev container

### Via SSH Remote
If your dev container is running on a remote server:
```bash
zed ssh://user@hostname/path/to/timetracking_go
```

### Configuration
Zed will automatically:
- Detect the `.devcontainer/devcontainer.json` configuration
- Build the container using the provided Dockerfile
- Mount your SSH keys and git config (read-only)
- Set up the Go development environment

## Using with VS Code

1. Install the "Dev Containers" extension
2. Open this project folder
3. Click "Reopen in Container" when prompted (or use Command Palette: "Dev Containers: Reopen in Container")

## Manual Docker Usage

If you want to use the dev container without an IDE:

```bash
# Build the container
docker build -t timetracking-dev .devcontainer

# Run the container
docker run -it --rm \
  -v $(pwd):/workspace \
  -v ~/.ssh:/home/vscode/.ssh:ro \
  -v ~/.gitconfig:/home/vscode/.gitconfig:ro \
  timetracking-dev
```

## What Happens on Container Creation

1. **Build Phase**: Installs Go 1.24.3, system packages, and Go tools
2. **Post-Create**: Downloads Go module dependencies (`go mod download`)
3. **Runs Tests**: Executes `make test` to verify environment setup
4. **Post-Start**: Displays welcome message with helpful commands

## Development Workflow

Once inside the container:

```bash
# Build development version
make dev

# Run tests
make test

# Build release version
make release

# Install globally as 'tt' command
make install

# Clean up
make clean
```

## Database Location

- **Development builds**: `.timetrack.db` in workspace directory
- **Release builds**: `~/.config/timetrack/timetrack.db`

## Inspecting the Database

Use the included SQLite3 CLI:

```bash
# View development database
sqlite3 .timetrack.db "SELECT * FROM projects;"

# Interactive mode
sqlite3 .timetrack.db
```

## SSH Keys and Git Config

Your local SSH keys and git configuration are mounted read-only into the container:
- `~/.ssh` → `/home/vscode/.ssh` (read-only)
- `~/.gitconfig` → `/home/vscode/.gitconfig` (read-only)

Note: The `vscode` username is a dev container standard, not editor-specific.

This allows you to:
- Push/pull from git repositories
- Use SSH for remote operations
- Maintain your git identity

## Customization

### Adding System Packages
Edit `.devcontainer/Dockerfile` and add packages to the `apt-get install` line.

### Adding Go Tools
Edit `.devcontainer/Dockerfile` and add `go install` commands for additional tools.

### Changing Shell or Settings
Modify `.devcontainer/devcontainer.json`:
- `remoteEnv`: Set environment variables
- `postCreateCommand`: Run commands after container creation
- `customizations`: IDE-specific settings

## Troubleshooting

### Container won't start
- Ensure Docker is running
- Check Docker has enough resources (2GB+ RAM recommended)
- Try rebuilding: "Dev Containers: Rebuild Container"

### Go modules not downloading
- Check internet connectivity from container
- Manually run: `go mod download`

### Permission issues with mounted files
- The container runs as user `vscode` (UID 1000) - this is a dev container convention
- SSH keys must be readable by this user

### SQLite database locked
- Only one process can write to SQLite at a time
- Close any running CLI instances before running tests

## Environment Variables

The following are set automatically:

```bash
GOPATH=/go
PATH=$PATH:/go/bin
CGO_ENABLED=1
TERM=xterm-256color
SHELL=/usr/bin/zsh
```

## Benefits of Dev Containers

1. **Reproducible Environment**: Same setup across all machines
2. **Isolated Dependencies**: No conflicts with host system
3. **Easy Onboarding**: New developers get started instantly
4. **Version Control**: Environment config is part of the repo
5. **Cross-Platform**: Works on macOS, Linux, and Windows

## Resources

- [Dev Containers Specification](https://containers.dev/)
- [Zed Remote Development Docs](https://zed.dev/docs/remote-development)
- [VS Code Dev Containers](https://code.visualstudio.com/docs/devcontainers/containers)