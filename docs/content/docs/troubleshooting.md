---
title: Troubleshooting
weight: 7
---

# Troubleshooting

## "command not found: tt"

The binary is not in your `PATH`. The fix depends on where you put the binary:

**If you moved the binary to `/usr/local/bin` or another system directory** — it should already be in `PATH`. Double-check the filename matches exactly (`tt`, not `tt-darwin-arm64`).

**If the binary is in a custom directory**, add that directory to your `PATH`:

```bash
# Replace /path/to/dir with the directory containing the tt binary
export PATH="$PATH:/path/to/dir"
```

Add the export to your shell's rc file (`~/.zshrc`, `~/.bashrc`, etc.) to make it permanent. This depends on your shell and OS, but there are plenty of online guides for how to modify your `PATH` on different platforms.

**If you installed via `just install` (built from source)**, the binary lands in `$(go env GOPATH)/bin`:

```bash
export PATH="$PATH:$(go env GOPATH)/bin"
```

## "database is locked"

Another `tt` process is already accessing the database.

```bash
# Check for running instances
ps aux | grep tt

# Kill if necessary
killall tt
```

## Wrong Database Location

If you're not seeing your data, verify which database `tt` is reading.

```bash
# Check if the release database exists (macOS)
ls -la ~/Library/Application\ Support/tt/tt.db

# Linux
ls -la ~/.local/share/tt/tt.db

# Development build (database is next to the binary)
ls -la .tt.db
```

See [Database Location]({{< relref "/docs/getting-started/installation#database-location" >}}) for a full explanation of the two build modes and where each stores data.

## Duration Parsing Errors

Duration values must include a unit suffix.

```bash
# Wrong — no unit
tt project add --name test --target 10

# Correct
tt project add --name test --target 10h
tt project add --name test --target 90m
```

Supported units: `h` (hours), `m` (minutes). Decimals are accepted: `5.5h`, `7.25h`.
