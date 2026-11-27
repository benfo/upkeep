---
id: TASK-8
title: Per-service log index if logs get slow
status: To Do
assignee: []
created_date: '2026-11-27T16:11:09Z'
labels:
  - tui
  - performance
dependencies: []
priority: low
ordinal: 8000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
All services share one log buffer that is filtered on every frame. Measured at well under a millisecond per frame with 100,000 lines, so this is only needed if log volume grows enough to make scrolling or filtering lag.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Filtering to one service no longer scans every other service's lines
- [ ] #2 Frame time with 100,000 lines is no worse than before
<!-- AC:END -->
