---
id: TASK-12
title: Remove auto-restart after a crash
status: Done
assignee:
  - '@claude'
created_date: '2026-11-28T06:56:29Z'
updated_date: '2026-11-28T06:58:28Z'
labels: []
dependencies: []
ordinal: 16000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Auto-restart ("restart": true, toggled with m → a) restarted crashed services with backoff, giving up after 5 crashes in a row. In local development most crashes are code or config errors, so restarting repeats them and delays the moment you look; watch modes already reload on changes, dependsOn covers start order, and r/s restart by hand. The feature cost runner bookkeeping (including stop-versus-restart races), a menu toggle, palette commands, a config field, notices and a list marker. Decided with the user to drop it: a crash stays crashed and devx says so.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Crashed services are never started again on their own
- [x] #2 The m menu, palette, list, log title and help no longer offer or show auto-restart
- [x] #3 A .devx.json with "restart" in an override still loads, and the setting is dropped on the next save
- [x] #4 go test passes
<!-- AC:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
Removed auto-restart: the runner's restart scheduling, crash counting and stop-versus-restart guards (restart.go), the Restarting and GaveUp events, App.Restart and the "restart" override field, the m-menu toggle, palette commands, the ∞ marker, restart-pending dot, notices and help mention. A crash now stays crashed; the notice says r starts it again. Tests: restart tests dropped, menu tests updated, and a new config test loads a .devx.json with "restart" and checks the save drops it. go test passes on all packages; net 185 lines fewer.
<!-- SECTION:FINAL_SUMMARY:END -->
