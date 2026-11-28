---
id: TASK-9.2
title: s toggles start and stop
status: To Do
assignee: []
created_date: '2026-11-28T04:38:43Z'
labels:
  - tui
dependencies: []
parent_task_id: TASK-9
type: enhancement
ordinal: 11000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Start has no letter key, only Enter, and s means stop, which is the opposite of what most people guess. One toggle key gives start a letter without using up another one.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 s starts the selected service or preset when it is stopped and stops it when it is running
- [ ] #2 For a preset with some members running, s stops the running ones (asking first, as stopping a preset does today)
- [ ] #3 s on a service whose port is held by another process (yellow ●) still offers to stop that process
- [ ] #4 Enter still starts the selection
- [ ] #5 Help, footer and palette hints describe s as start/stop
- [ ] #6 Tests cover starting, stopping, a partly running preset and a held port
<!-- AC:END -->
