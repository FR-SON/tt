---
title: Time Tracking
weight: 2
---

# Time Tracking

The core loop: start a timer when you begin work, stop it when you're done.

## Start Tracking

```bash
tt start project-name
```

Creates a new time entry for the project with the current time as the start. The timer runs until you stop it.

You can have multiple timers running simultaneously across different projects:

```bash
tt start project-a
tt start project-b
```

## Stop Tracking

```bash
tt stop project-name
```

Records the current time as the end of the active entry and saves it.

## Check Active Timers

```bash
tt status
```

Lists all currently running timers with their elapsed time. Useful for a quick sanity check before you close your laptop.

## Typical Session

```bash
tt start client-work
# ... work ...
tt stop client-work

tt start internal-tools
# ... work ...
tt stop internal-tools

tt status        # should show nothing if all timers stopped
tt report -p client-work
```

## Forgot to Start or Stop?

If you forgot to start a timer, or left one running overnight, use `tt entry` to fix the timestamps after the fact. See [Entries]({{< relref "entries" >}}).
