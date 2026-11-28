---
id: TASK-9.3
title: m opens a menu for the selected row
status: Done
assignee:
  - '@claude'
created_date: '2026-11-28T04:38:44Z'
updated_date: '2026-11-28T04:50:11Z'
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
- [x] #1 m on a service opens a menu with auto-restart, dotnet watch (only for .NET services), hide/unhide and add to preset, each showing its current state where it has one
- [x] #2 m on a preset or preset member opens a menu with rename, delete (asks first) and, on a member, remove from preset
- [x] #3 New preset from everything running is in the menu and the palette
- [x] #4 The menu closes on esc, m or after running an action
- [x] #5 A, W, H, R, a, d and the main-screen n for new preset are gone; n and N only step through search matches
- [x] #6 Palette entries for these actions still work and show m as the way in
- [x] #7 Help and footer describe the menu
- [x] #8 Tests cover the menu for a service, a .NET service, a preset and a member
<!-- AC:END -->

## Implementation Plan

<!-- SECTION:PLAN:BEGIN -->
1. Generalise ViewMenu in widgets.tsx into a Menu (title, entries with optional value) used by both v and m.
2. In app.tsx build the selection menu: on a service auto-restart, dotnet watch (.NET only), hidden, add to preset, remove from preset (members), new preset; on a preset rename, delete, new preset. Add a "menu" overlay; a listed key runs its action and closes; esc, m or q close.
3. Remove A, W, H, R, a, d and new-preset n from the main screen; n/N stay for search matches.
4. Point notices, palette hints and help at m; add palette entries for hide, rename and delete preset.
5. Drive the Tui for a service, a .NET service, a preset and a member.
<!-- SECTION:PLAN:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
Menu entries live in a pure selectionMenu() (src/tui/menu.ts) taking state and action callbacks, so the per-row contents and dispatch are unit-tested. ViewMenu became a generic Menu widget used by both v and m. Driven through the real Tui: preset, member, compose and .NET service menus showed the expected entries; a toggled auto-restart and the reopened menu showed it on; esc, m and q closed it; A W H R a d n on the main screen had no effect; p opened the add-to-preset prompt. Added palette entries for hide/unhide and rename/delete preset (hint m).
<!-- SECTION:NOTES:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
m now opens a menu for the selected row. A service gets auto-restart, dotnet watch (only .NET), hidden, add to preset, and on a preset member remove from preset; a preset gets rename and delete (asks first); both offer a new preset from everything running. A key runs its action and closes the menu; esc, m or q close it.

A, W, H, R, a, d and new-preset n are gone from the main screen, so n/N only step through log search matches and the only capitals left are G, N, Y, V and L (L is handled in TASK-9.4). Notices, palette hints and help now point at m.

73 tests pass (7 new for the menu), tsc clean, behaviour exercised through the real Tui.
<!-- SECTION:FINAL_SUMMARY:END -->
