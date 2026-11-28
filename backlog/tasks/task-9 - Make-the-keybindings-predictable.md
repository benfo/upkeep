---
id: TASK-9
title: Make the keybindings predictable
status: In Progress
assignee:
  - '@claude'
created_date: '2026-11-28T04:37:31Z'
updated_date: '2026-11-28T04:42:08Z'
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
