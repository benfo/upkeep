---
id: TASK-9.4
title: Tidy the remaining keys and group the help
status: To Do
assignee: []
created_date: '2026-11-28T04:38:44Z'
labels:
  - tui
dependencies:
  - TASK-9.1
  - TASK-9.2
  - TASK-9.3
parent_task_id: TASK-9
type: enhancement
ordinal: 13000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Once the other subtasks land, a few loose ends remain. L (open logs in VS Code) is a capital that does not reverse l. w and . duplicate view-menu entries. Inside the view menu, r n l g mean something unrelated to the same keys on the main screen. The help is one flat list, which hides the structure the redesign creates.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 o opens the selected service in the browser with the list focused, and opens the logs in VS Code with the logs focused; L is gone
- [ ] #2 Wrap and show-hidden are toggled from the view menu only; w and . are gone from the main screen
- [ ] #3 View menu letters avoid letters that mean something else on the main screen, or match their meaning there
- [ ] #4 Help is grouped into sections (move, service, logs, menus) and fits on an 80x24 terminal
- [ ] #5 Footer lists only the most used keys plus ? for the rest
<!-- AC:END -->
