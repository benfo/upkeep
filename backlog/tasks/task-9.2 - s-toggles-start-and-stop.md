---
id: TASK-9.2
title: s toggles start and stop
status: Done
assignee:
  - '@claude'
created_date: '2026-11-28T04:38:43Z'
updated_date: '2026-11-28T04:46:57Z'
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
- [x] #1 s starts the selected service or preset when it is stopped and stops it when it is running
- [x] #2 For a preset with some members running, s stops the running ones (asking first, as stopping a preset does today)
- [x] #3 s on a service whose port is held by another process (yellow ●) still offers to stop that process
- [x] #4 Enter still starts the selection
- [x] #5 Help, footer and palette hints describe s as start/stop
- [x] #6 Tests cover starting, stopping, a partly running preset and a held port
<!-- AC:END -->

## Implementation Plan

<!-- SECTION:PLAN:BEGIN -->
1. Add a pure startOrStop(item, isRunning, portHeld) in sidebar.tsx returning start, stop or freePort; a preset with any member running or awaiting a restart is a stop, a service whose port another process holds is freePort.
2. In app.tsx, s runs it: stop goes through onTargets (asks for a preset), start calls runner.start, freePort keeps the existing confirm.
3. Update footer, help row, palette hints (s on Start/Stop entries) and the notices that point to Enter.
4. Unit tests for startOrStop; drive the Tui to check each case.
<!-- SECTION:PLAN:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
Driven through the real Tui: s on a stopped service called runner.start; on a running service called stopApp; on a preset with 1 of 2 running asked "Stop 1 running service in checkout?" and stopped only the running one; on a service whose port a stray process held asked to stop that process (cancelled); Enter still started. The preset confirm now counts running members rather than all members.
<!-- SECTION:NOTES:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
s now starts the selection when nothing in it runs and stops it otherwise, so start has a letter key. Enter still starts. A preset with any member running (or awaiting a ↻ restart) is stopped after a confirm that counts only the running members. A stopped service whose port another process holds still offers to stop that process.

The decision is a pure startOrStop() in sidebar.tsx with unit tests; the footer, help, palette hints (s on Start/Stop) and the "port freed" notice were updated. 66 tests pass, tsc clean, behaviour exercised through the real Tui with scripted keys.
<!-- SECTION:FINAL_SUMMARY:END -->
