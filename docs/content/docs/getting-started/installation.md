---
title: Installation
weight: 1
---

# Installation

## Download a Pre-built Binary

The simplest way to install `tt` is to download a pre-built binary from [GitHub Releases](https://github.com/fr-son/tt/releases/latest).

Pick the binary for your platform:

| Platform | Binary |
|---|---|
| macOS (Apple Silicon) | `tt-darwin-arm64` |
| macOS (Intel) | `tt-darwin-amd64` |
| Linux (x86_64) | `tt-linux-amd64` |
| Linux (ARM64) | `tt-linux-arm64` |
| Windows (x86_64) | `tt-windows-amd64.exe` |
| Windows (ARM64) | `tt-windows-arm64.exe` |

Then, rename the binary to `tt` and add it to your `PATH`. For example, on Unix-like systems you can move it to `/usr/local/bin`:

Example for macOS Apple Silicon:

```bash
curl -LO https://github.com/fr-son/tt/releases/latest/download/tt-darwin-arm64
chmod +x tt-darwin-arm64
sudo mv tt-darwin-arm64 /usr/local/bin/tt
```

Example for Linux (x86_64):

```bash
curl -LO https://github.com/fr-son/tt/releases/latest/download/tt-linux-amd64
chmod +x tt-linux-amd64
sudo mv tt-linux-amd64 /usr/local/bin/tt
```

## Verify the Download (Recommended)

Every release includes SLSA Build Level 3 provenance files. Verifying a binary proves it came from the official repository and was built without tampering.

```bash
# Install slsa-verifier (requires Go)
go install github.com/slsa-framework/slsa-verifier/v2/cli/slsa-verifier@latest

# Download the provenance file alongside the binary
curl -LO https://github.com/fr-son/tt/releases/latest/download/tt-linux-amd64.intoto.jsonl

# Verify
slsa-verifier verify-artifact \
  --provenance-path tt-linux-amd64.intoto.jsonl \
  --source-uri github.com/fr-son/tt \
  tt-linux-amd64
```

A successful verification proves the binary was built from the tagged source commit by the official CI pipeline.


## Package Managers
`tt` is available via Homebrew on macOS and Linux:

```bash
brew tap FR-SON/tt
brew install timetrack
tt version
```
The Homebrew formula already includes SLSA provenance verification. You can still [verify](#verify-the-download-recommended) the downloaded artifact yourself to confirm it came from the official repository. The brew tap will be updated with each relaese. You can update with:

```bash
brew update
brew upgrade timetrack
```

## Build from Source

Requires Go 1.25.8 or later.

```bash
git clone https://github.com/fr-son/tt.git
cd tt
just install
```

This builds a release binary and installs it to `$(go env GOPATH)/bin/tt`. Make sure that directory is in your `PATH`.

## Database Location

`tt` stores all data in a single SQLite file. The location depends on how you built the binary:

| Build | Command | Database |
|---|---|---|
| Release | `just install` or downloaded binary | Platform-specific (see below) |
| Development | `just dev` | `.tt.db` next to the binary |

**Release database locations:**

| Platform | Path |
|---|---|
| Linux | `~/.local/share/tt/tt.db` |
| macOS | `~/Library/Application Support/tt/tt.db` |
| Windows | `%LOCALAPPDATA%\tt\tt.db` |

## Uninstalling
Uninstalling requires only to remove the single binary and the database file. It's the easiest to safely remove that manually, depending on you installation method and platform and the resulting locations.

If you built from source and installed with `just install`, you can use the provided `just uninstall` and `just full-uninstall` commands, which will remove the binary and optionally the database file as well.
**Remove binary only** — your data is preserved:

```bash
just uninstall
# or manually:
rm $(go env GOPATH)/bin/tt
```

**Full removal** — binary and all tracking data:

```bash
just full-uninstall
# or manually:
rm $(go env GOPATH)/bin/tt
rm -rf ~/.local/share/tt/          # Linux
rm -rf ~/Library/Application\ Support/tt/  # macOS
```
