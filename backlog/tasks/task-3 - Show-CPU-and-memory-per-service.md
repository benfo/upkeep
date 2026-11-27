---
id: TASK-3
title: Show CPU and memory per service
status: To Do
assignee: []
created_date: '2026-11-27T16:11:06Z'
labels:
  - tui
dependencies: []
ordinal: 3000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
When the machine slows down there is no quick way to see which service is spinning or leaking; you have to open Task Manager and match pids to services by hand.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Each running service shows its CPU and memory use in the list or log title, refreshed every few seconds
- [ ] #2 The figures include the processes the service started, such as the app under dotnet run or npm
- [ ] #3 Looking them up does not noticeably slow the TUI
<!-- AC:END -->
