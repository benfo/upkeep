---
id: TASK-9.1
title: Arrow keys walk the service list like a tree; Tab switches panes
status: To Do
assignee: []
created_date: '2026-11-28T04:37:39Z'
labels:
  - tui
dependencies: []
parent_task_id: TASK-9
type: enhancement
ordinal: 10000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Pressing → on a preset to expand it is the natural reflex, but today ←→ and h/l switch focus and presets only fold with Space. File trees (VS Code explorer, gitui) and drill-down TUIs (ranger, yazi, ncdu) use → to go deeper and ← to back out, and leave pane switching to Tab. With only two panes, → on a service can simply go on into its logs, so "right means deeper" holds everywhere.

Folder groups cannot fold yet (TASK-6); they should take the same keys when they can.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 → or l on a collapsed preset expands it; on an expanded preset it moves to the first member
- [ ] #2 ← or h on an expanded preset collapses it; on a preset member it selects the member's preset
- [ ] #3 → or l on a service moves focus to the logs; ← or h with the logs focused moves focus back to the list
- [ ] #4 Tab still switches focus between the list and the logs from anywhere
- [ ] #5 Space no longer expands or collapses presets
- [ ] #6 Help and footer describe the new keys
- [ ] #7 Tests cover expand, collapse, jump to parent and focus changes
<!-- AC:END -->
