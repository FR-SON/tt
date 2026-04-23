# tt

A simple, lightweight command-line time tracker. Track time spent on projects, generate reports, and manage your work hours directly from your terminal.

<img width="1400" height="1100" alt="tt-demo" src="https://github.com/user-attachments/assets/6988b5f8-66e6-4fc3-a9d6-83d05d1f9200" />


Full documentation: **https://fr-son.github.io/tt/**

## Quick Start

*Install*: download binary from [GitHub Releases](https://github.com/fr-son/tt/releases/latest), then rename it to `tt` and put it in your PATH.
```bash
curl -LO https://github.com/fr-son/tt/releases/latest/download/tt-darwin-arm64
chmod +x tt-darwin-arm64 && sudo mv tt-darwin-arm64 /usr/local/bin/tt
```

For MacOS and Linux, you can also install via Homebrew:
```bash
brew tap FR-SON/tt
brew install timetrack
```

```bash
# Create a project with a weekly goal
tt project add --name "my-project" --target 40h

# Track time
tt start my-project
tt status
tt stop my-project

# View report
tt report -p my-project
```

## Features

- **Projects** — create projects with optional time goals (daily / weekly / monthly / yearly)
- **Timers** — start and stop timers; multiple projects can run simultaneously
- **Entry editing** — fix forgotten start/stop times with `tt entry`
- **Reports** — daily, weekly, monthly, and yearly breakdowns with goal tracking
- **Theming** — fully customizable color scheme via a TOML config file
- **Shell completion** — bash, zsh, fish, and PowerShell
- **Local storage** — single SQLite file, no network required
- **Single binary** — no runtime dependencies

## License

MIT
