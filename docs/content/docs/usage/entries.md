---
title: Entries
weight: 3
---

# Entries

Each `tt start` / `tt stop` pair creates a time entry. The `entry` subcommand lets you list, edit, and delete entries — useful when you forget to start or stop a timer.

## Interactive Mode

```bash
tt entry -i

# Pre-filter by project
tt entry -i --project "project-name"
```

Opens a terminal UI that lets you browse, select, and edit entries without needing to look up IDs manually. The interactive mode is the most convenient way to fix incorrect entries.


## List Entries

```bash
# Last 10 entries (default)
tt entry list

# Last 20 entries
tt entry list --limit 20

# Entries for a specific project
tt entry list --project "project-name"

# Combine filters
tt entry list --project "project-name" --limit 5
```

The list shows entry IDs, which you need to edit or delete a specific entry.

## Edit an Entry

Use the ID from `tt entry list` to fix the start or end time of an entry:

```bash
tt entry edit --id 123 --start "2026-01-15 09:00"
tt entry edit --id 123 --end "2026-01-15 17:00"
tt entry edit --id 123 --start "2026-01-15 09:00" --end "2026-01-15 17:00"
```

**Accepted time formats:**
- `2006-01-02 15:04` (date and time, no seconds)
- `2006-01-02T15:04:05` (ISO 8601)

At least one of `--start` or `--end` is required.

## Delete an Entry

```bash
tt entry delete --id 123
```

Permanently removes the entry. Requires confirmation.

For scripting:

```bash
echo "y" | tt entry delete --id 123
```
