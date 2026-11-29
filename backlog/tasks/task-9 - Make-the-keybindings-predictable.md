---
id: TASK-9
title: Make the keybindings predictable
status: Done
assignee:
  - '@claude'
created_date: '2026-11-28T04:37:31Z'
updated_date: '2026-11-28T04:53:45Z'
labels:
  - tui
dependencies: []
references:
  - src/tui/app.tsx
  - src/tui/widgets.tsx
type: enhancement
ordinal: 9000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
The keys have grown one feature at a time and no longer follow a pattern you can learn. Shift sometimes reverses a key in the vim style (g/G, n/N, y/Y) and sometimes picks an unrelated command (a/A, w/W, r/R, h/H, l/L, v/V). Some keys change job with the state: n is new preset unless a log search is showing, and d deletes a preset or removes a member depending on the row. Rare actions (preset management, per-service settings) take prime letters, while start has no letter at all and s means stop. The help is a flat list of 32 rows.

This parent tracks the redesign. Each subtask changes one part of it.
<!-- SECTION:DESCRIPTION:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
All four subtasks are done:
- 9.1: → and ← walk the list like a tree (expand, enter, into the logs, and back out); Tab alone switches panes.
- 9.2: s starts a stopped selection and stops a running one.
- 9.3: m opens a menu for the selection (auto-restart, dotnet watch, hide, presets); A W H R a d and new-preset n are gone.
- 9.4: o follows the focused pane (browser, or logs in VS Code); w and . live in the v menu, which moved off clashing letters; help is grouped and fits 80x24; the footer is trimmed.

The only capitals left on the main screen are vim-style variants (G N Y V). 76 tests pass; each subtask was exercised through the real Tui with scripted keys.
<!-- SECTION:FINAL_SUMMARY:END -->
