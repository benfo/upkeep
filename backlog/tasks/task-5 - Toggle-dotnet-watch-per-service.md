---
id: TASK-5
title: Toggle dotnet watch per service
status: Done
assignee:
  - '@claude'
created_date: '2026-11-27T16:11:07Z'
updated_date: '2026-11-27T16:46:35Z'
labels:
  - runner
  - tui
dependencies: []
ordinal: 5000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
`devx start --watch` runs every .NET service under dotnet watch, but you usually edit only one or two of them. Watching all of them costs memory and restarts services you are not touching.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 A key toggles dotnet watch for the selected .NET service, saved in .devx.json overrides like auto-restart
- [x] #2 Toggling a running service restarts it in the new mode
- [x] #3 The list or log title shows which services are watched
- [x] #4 The --watch flag still turns it on for every .NET service
<!-- AC:END -->

## Implementation Plan

<!-- SECTION:PLAN:BEGIN -->
1. Runner.watches(app)/setWatch(app): session choice, else --watch or the app's watch override; only apps with a watchCommand. 2. watch override in .devx.json, applied like restart. 3. W key + palette command toggles it, saves the override, restarts the app if running. 4. ◉ in the list and 'dotnet watch' in the log title; help line.
<!-- SECTION:PLAN:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
Turning watch off under --watch lasts for the session only: --watch still turns it on for every .NET service next run (AC4), and the override only stores watch: true. Override saving shared with auto-restart (saveSwitch). Runner tests cover --watch, the per-app override and the session toggle; npm test 54/54 pass. TUI key, restart-on-toggle and markers not yet exercised in a real terminal.

User checked the W toggle, restart-on-toggle and the markers in the TUI.
<!-- SECTION:NOTES:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
W (or the palette) turns dotnet watch on or off per .NET service. The choice is saved as watch: true in .devx.json overrides, a running service restarts in the new mode, and watched services show ◉ in the list and 'dotnet watch' in the log title. --watch still watches every .NET service; turning one off under --watch lasts for the session only. Runner tests cover --watch, the override and the session toggle (54/54 pass); the user checked the TUI by hand.
<!-- SECTION:FINAL_SUMMARY:END -->
