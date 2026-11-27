---
id: TASK-4
title: Line timestamps in the logs
status: To Do
assignee: []
created_date: '2026-11-27T16:11:06Z'
labels:
  - tui
dependencies: []
ordinal: 4000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Many services print no time on their log lines, so it is hard to tell when something happened or how long a step took.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 `t` shows or hides the time each line arrived, for every line in view
- [ ] #2 The choice is kept in the view settings like wrap
- [ ] #3 Copying lines with y includes the timestamps only while they are shown
<!-- AC:END -->
