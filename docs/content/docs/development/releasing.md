---
title: Releasing
weight: 3
draft: true
---

# Releasing

`tt` uses the [SLSA GitHub Generator](https://github.com/slsa-framework/slsa-github-generator) to produce binaries with SLSA Build Level 3 provenance — tamper-proof attestations that prove each binary was built from the tagged source by the official CI pipeline.

## Release Steps

1. **Ensure everything is committed and pushed**

   ```bash
   git status
   git push
   ```

2. **Run the release checklist** (see below)

3. **Create and push a version tag**

   ```bash
   git tag v1.2.0
   git push origin v1.2.0
   ```

4. **Monitor the workflow**
   - Go to the [Actions tab](https://github.com/fr-son/tt/actions)
   - Watch the "SLSA Go Releaser" workflow (~5–10 minutes)

5. **Verify the release**
   - Check [Releases](https://github.com/fr-son/tt/releases) for all 6 binaries and 6 provenance files

## Release Checklist

- [ ] All quality checks pass (`just check`)
- [ ] Manual CLI testing completed
- [ ] All changes committed and pushed
- [ ] Tag follows semver format (`vX.Y.Z`)
- [ ] Tag pushed to GitHub
- [ ] Workflow completed successfully
- [ ] All 6 binaries present in the release
- [ ] All 6 provenance files present

## Version Numbering

Follow [Semantic Versioning](https://semver.org/):

- `v1.0.0` — major release (breaking changes)
- `v1.1.0` — minor release (new features)
- `v1.1.1` — patch release (bug fixes)

## What Gets Built

The SLSA workflow builds for all six targets:

| Binary | Platform |
|---|---|
| `tt-linux-amd64` | Linux x86_64 |
| `tt-linux-arm64` | Linux ARM64 |
| `tt-darwin-amd64` | macOS Intel |
| `tt-darwin-arm64` | macOS Apple Silicon |
| `tt-windows-amd64.exe` | Windows x86_64 |
| `tt-windows-arm64.exe` | Windows ARM64 |

Each binary includes embedded version info (tag, commit hash, build date, tree state) accessible via `tt version`.

## Manual Workflow Trigger

To build artifacts without creating a release:

1. Go to [Actions → SLSA Go Releaser](https://github.com/fr-son/tt/actions)
2. Click **Run workflow**, select branch, confirm

This produces artifacts but does not create a GitHub Release.

## Verifying a Release

Users can verify any binary with [slsa-verifier](https://github.com/slsa-framework/slsa-verifier):

```bash
go install github.com/slsa-framework/slsa-verifier/v2/cli/slsa-verifier@latest

curl -LO https://github.com/fr-son/tt/releases/download/v1.0.0/tt-linux-amd64
curl -LO https://github.com/fr-son/tt/releases/download/v1.0.0/tt-linux-amd64.intoto.jsonl

slsa-verifier verify-artifact \
  --provenance-path tt-linux-amd64.intoto.jsonl \
  --source-uri github.com/fr-son/tt \
  tt-linux-amd64
```

## Rolling Back a Release

```bash
git tag -d v1.0.0
git push origin :refs/tags/v1.0.0
# Delete the GitHub Release via the web UI
# Fix the issue, then re-release
```

## SLSA Configuration

Build configs live in `.slsa-goreleaser/` — one YAML file per platform/arch combination. Each specifies build flags (`-trimpath -tags=netgo,release`), environment (`CGO_ENABLED=0`), and version ldflags. The workflow file is `.github/workflows/slsa-releaser.yml`.
