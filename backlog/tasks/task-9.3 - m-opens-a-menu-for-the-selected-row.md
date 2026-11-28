---
id: TASK-9.3
title: m opens a menu for the selected row
status: To Do
assignee: []
created_date: '2026-11-28T04:38:44Z'
labels:
  - tui
dependencies: []
parent_task_id: TASK-9
type: enhancement
ordinal: 12000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Preset management (n a d R) and per-service settings (A W H) take prime letters but are used once in a while, and their capitals clash with the vim-style ones (G N Y V). Moving them behind one key that lists its own options, as v does for view settings, frees the letters and makes the actions discoverable.

After this, the only capitals left on the main screen should be vim-style reversals or extensions of their lowercase key.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 m on a service opens a menu with auto-restart, dotnet watch (only for .NET services), hide/unhide and add to preset, each showing its current state where it has one
- [ ] #2 m on a preset or preset member opens a menu with rename, delete (asks first) and, on a member, remove from preset
- [ ] #3 New preset from everything running is in the menu and the palette
- [ ] #4 The menu closes on esc, m or after running an action
- [ ] #5 A, W, H, R, a, d and the main-screen n for new preset are gone; n and N only step through search matches
- [ ] #6 Palette entries for these actions still work and show m as the way in
- [ ] #7 Help and footer describe the menu
- [ ] #8 Tests cover the menu for a service, a .NET service, a preset and a member
<!-- AC:END -->
