---
title: Reports
weight: 4
---

# Reports

Reports show how much time you've tracked for a project, broken down by period, compared against your goal.

## Basic Report

```bash
tt report -p "project-name"
```

Shows the current period. The breakdown defaults to the project's own goal timeframe — a weekly project shows a weekly summary, a monthly project shows a monthly summary. Projects without a goal default to weekly.

## Date Range

```bash
tt report -p "project-name" --start 2026-01-01 --end 2026-01-31

# Only start date, defaults to current period end
tt report -p "project-name" --start 2026-01-01
```

Date format: `YYYY-MM-DD`. If omitted, the range defaults to the current period.

## Breakdown Options

Use `--breakdown` (or `-b`) to override how results are grouped, regardless of the project's goal timeframe:

```bash
tt report -p "project-name" --start 2026-01-01 --end 2026-01-31 --breakdown daily
tt report -p "project-name" --start 2026-01-01 --end 2026-01-31 --breakdown weekly
tt report -p "project-name" --start 2026-01-01 --end 2026-12-31 --breakdown monthly
tt report -p "project-name" --start 2026-01-01 --end 2026-12-31 --breakdown yearly
```

| Breakdown | What you get |
|---|---|
| `daily` | One row per day |
| `weekly` | One row per week + per-day breakdown table |
| `monthly` | One row per month + per-date breakdown table |
| `yearly` | One row per year + per-month breakdown table |

## Report Output

Each period row shows:

- Time period label (e.g., `Week 3 — Jan 15–21`)
- Total hours tracked
- Goal hours for the period (prorated to the date range)
- Status: `✓` if goal met, `✗` if not

## Multi-Column Layout

When multiple periods fit on screen, `tt` automatically arranges them in columns to reduce scrolling. Use `-c` to override the column count:

```bash
tt report -p "project-name" --breakdown daily -c 3
tt report -p "project-name" --breakdown daily -c 1  # single column
```

`-c 0` (default) lets `tt` determine the best fit based on terminal width.
