---
id: TASK-4
title: Line timestamps in the logs
status: Done
assignee:
  - '@claude'
created_date: '2026-11-27T16:11:06Z'
updated_date: '2026-11-28T07:17:50Z'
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
- [x] #1 `t` shows or hides the time each line arrived, for every line in view
- [x] #2 The choice is kept in the view settings like wrap
- [x] #3 Copying lines with y includes the timestamps only while they are shown
<!-- AC:END -->

## Implementation Plan

<!-- SECTION:PLAN:BEGIN -->
1. logs.Line records At (time it arrived) in the store.
2. config.View gets timestamps (bool, saved like wrap).
3. Binding t toggles it; the view menu gets an entry; the help row for e gains t without adding a row (help must fit 80x24).
4. Rendering: a dim HH:MM:SS prefix before the app tag; row counting for wrap uses the same prefix.
5. PlainText takes whether to include times; copy and open-in-editor pass the setting.
6. Tests: store stamps lines, toggle shows times, copy text includes them only when shown.
<!-- SECTION:PLAN:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
Each log line now records when it arrived (logs.Line.At). t, or l in the view menu, shows a dim HH:MM:SS before every line in view, ahead of the app tag; wrapping counts it. The setting is saved in .devx.json as view.timestamps, like wrap. Copying (y/Y) and opening the logs in VS Code include the times only while they're shown (logs.TextOptions). The help's e row now also lists t, so the help still fits 80x24. Tests: lines are stamped, plain text includes times only when asked, t shows and hides them.
<!-- SECTION:FINAL_SUMMARY:END -->
