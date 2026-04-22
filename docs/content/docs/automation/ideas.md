---
title: Ideas & Examples
weight: 1
---

# Automation Ideas

`tt` is a plain CLI tool with no daemon or background process, which makes it easy to compose with other tools.

## Shell Completion

`tt` has built-in completion for bash, zsh, fish, and PowerShell via the `completion` command:

```bash
tt completion --help          # list supported shells
tt completion zsh --help      # full setup instructions for zsh
tt completion bash --help     # full setup instructions for bash
```

Follow the per-shell instructions printed by `--help` to enable tab completion.

## tmux + Session Managers

If you name your tmux sessions after your `tt` projects, you can wire tracking into session lifecycle hooks. Add to `~/.tmux.conf`:

```sh
set-hook -g session-created 'run-shell "tt start #{session_name} 2>/dev/null || true"'
set-hook -g session-closed  'run-shell "tt stop  #{session_name} 2>/dev/null || true"'
```

This automatically starts and stops timers as you create and close tmux sessions.

Works well with session managers like [sesh](https://github.com/joshmedeski/sesh) if you name sessions after your projects.

## Justfile Targets

Add `work` and `done` targets to bundle time tracking with your dev workflow:

```just
work:
    tt start my-project && nvim .

done:
    tt stop my-project
```


## Shell Aliases

Simple aliases for frequent projects:

```bash
alias ttamp="tt start my-project"
alias ttomp="tt stop my-project && tt report -p my-project"
```

## Scripting with Automatic Confirmation

Commands that require `y/n` confirmation can be scripted by piping the answer:

```bash
echo "y" | tt project delete --name "old-project"
echo "y" | tt entry delete --id 42
```
