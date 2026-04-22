---
title: Testing & Code Quality
weight: 2
---

# Testing & Code Quality

## Running Tests

```bash
just test             # Run all tests
just test-verbose     # Verbose output
```

Or directly:

```bash
go test ./...
go test -v ./...

# Run a single test
go test -run TestName ./path/to/package
```

Tests use the standard `testing` package with a table-driven style. Test helpers create temp SQLite databases with deferred cleanup — no third-party test framework.

## Formatting and Linting

```bash
just fmt          # Auto-format all Go files (gofmt)
just lint         # Run golangci-lint
just check        # Run all checks: format + lint + test
```

Always run `just fmt && just lint` after making code changes, then verify the build and tests pass:

```bash
just dev && just test
```

## Pre-commit Hook

Install the hook to run checks automatically before each commit:

```bash
just setup-hooks
```

This runs format checking, linting, and tests on every `git commit`. Works with both standard repos and bare+worktree setups.

## CI Pipeline

The CI workflow (`.github/workflows/ci.yml`) runs on every push to `main` and every PR:

1. `gofmt` produces no diff
2. `golangci-lint` passes
3. `go test ./...` passes
4. `go build ./...` succeeds
5. `govulncheck` runs (warnings only, non-blocking)
