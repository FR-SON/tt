---
title: Quick Start
weight: 2
---

# Quick Start

This walks through the core workflow: create a project, track time, and view a report.

## 1. Create a Project

Projects are the top-level containers for your time entries. Each project can have an optional time goal.

```bash
tt project add --name "my-project" --target 40h
```

This creates a project called `my-project` with a weekly goal of 40 hours. To see all projects:

```bash
tt project list
```

## 2. Start Tracking

```bash
tt start my-project
```

`tt` records the current time as the start of a new entry. You can have multiple timers running at once across different projects.

## 3. Check What's Running

```bash
tt status
```

Shows all active timers and how long they've been running.

## 4. Stop Tracking

```bash
tt stop my-project
```

Saves the entry with the current time as the end time.

## 5. View a Report

```bash
tt report -p my-project
```

Shows time tracked for the current period vs. your goal. The default breakdown matches the project's goal timeframe (weekly in this case).

---

Next: read the [Usage]({{< relref "/docs/usage" >}}) section for the full command reference, or check [Theming]({{< relref "/docs/customization/theming" >}}) to customize colors.
