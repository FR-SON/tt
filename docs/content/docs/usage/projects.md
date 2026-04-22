---
title: Projects
weight: 1
---

# Projects

Projects are the foundation of `tt`. Every time entry belongs to a project. Each project has a name and an optional time goal.
## Interactive Mode

```bash
tt project -i
```

Opens a terminal UI for managing projects without needing to remember flag names. You can add, edit, and delete projects from a single interface.

## Add a Project

```bash
tt project add --name "project-name" --target 40h
tt project add --name "project-name" --target 40h --timeframe weekly
tt project add --name "project-name" --target 8h --timeframe daily
tt project add --name "project-name" --target 160h --timeframe monthly
```

**Flags:**

| Flag | Description |
|---|---|
| `--name` / `-n` | Project name (required) |
| `--target` / `-t` | Goal duration — must include a unit: `h` (hours) or `m` (minutes). Examples: `10h`, `30m`, `5.5h` |
| `--timeframe` / `-f` | `daily`, `weekly` (default), `monthly`, or `yearly` |

A project without a `--target` is valid — it will track time without any goal.

## List Projects

```bash
tt project list
```

Shows all projects with their goal duration and timeframe.

## Edit a Project

```bash
# Rename
tt project edit --name "old-name" --new-name "new-name"

# Change goal
tt project edit --name "project-name" --target 20h

# Change timeframe
tt project edit --name "project-name" --timeframe monthly

# Multiple changes at once
tt project edit --name "project-name" --new-name "new-name" --target 15h --timeframe weekly
```

Any combination of `--new-name`, `--target`, and `--timeframe` can be used together.

## Delete a Project

```bash
tt project delete --name "project-name"
```

Deletes the project **and all associated time entries**. Requires a `y/n` confirmation.

For scripting without interactive confirmation:

```bash
echo "y" | tt project delete --name "project-name"
```
