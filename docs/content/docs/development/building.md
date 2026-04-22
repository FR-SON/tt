---
title: Building
weight: 1
---

# Building

`tt` uses [`just`](https://github.com/casey/just) as a task runner. Install it before using the justfile commands.

## Justfile Commands

```bash
just dev              # Development build (local database)
just release          # Release build (XDG data directory database)
just install          # Install globally as 'tt' (release build)
just clean            # Remove built binaries
just uninstall        # Remove 'tt' from GOPATH/bin
just full-uninstall   # Remove 'tt' binary and database
```

## Manual Building

```bash
# Development build — database stored next to the binary
go build -o tt .

# Release build — database stored in XDG data directory
go build -tags release -o tt .

# Install globally (release build)
go install -tags release
```

## Build Tag Duality

The `release` build tag switches three behaviors:

| Behavior | Development build | Release build |
|---|---|---|
| Database path | `.tt.db` next to binary | XDG data dir (`~/.local/share/tt/` on Linux) |
| Config path | `.tt.toml` next to binary | `~/.config/tt/config.toml` |
| Logger | Debug output to stderr | Silent (discarded) |

This separation keeps test data out of your real tracking data during development.

## Prerequisites

- **Go 1.25.8 or later**
- **just** — `brew install just` / `cargo install just` / see [casey/just](https://github.com/casey/just)
