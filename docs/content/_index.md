---
title: tt Documentation
type: docs
---

# tt — Time Tracking CLI

A simple, efficient command-line time tracker. Create projects, start and stop timers, and generate reports — all from your terminal, with no network required.

## Features

- **Projects** — create projects with optional time goals (daily / weekly / monthly / yearly)
- **Timers** — start and stop timers; multiple projects can run simultaneously
- **Entry editing** — fix forgotten start/stop times after the fact
- **Reports** — daily, weekly, monthly, and yearly breakdowns with goal tracking
- **Theming** — fully customizable colors via a TOML config file
- **Shell completion** — bash, zsh, fish, and PowerShell
- **Local storage** — single SQLite file, no network required
- **Single binary** — no runtime dependencies

## Quick Start

```bash
tt project add --name "my-project" --target 40h
tt start my-project
tt status
tt stop my-project
tt report -p my-project
```
