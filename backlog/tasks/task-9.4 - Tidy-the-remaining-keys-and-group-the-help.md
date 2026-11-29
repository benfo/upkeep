---
id: TASK-9.4
title: Tidy the remaining keys and group the help
status: Done
assignee:
  - '@claude'
created_date: '2026-11-28T04:38:44Z'
updated_date: '2026-11-28T04:53:31Z'
labels:
  - tui
dependencies:
  - TASK-9.1
  - TASK-9.2
  - TASK-9.3
parent_task_id: TASK-9
type: enhancement
ordinal: 13000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Once the other subtasks land, a few loose ends remain. L (open logs in VS Code) is a capital that does not reverse l. w and . duplicate view-menu entries. Inside the view menu, r n l g mean something unrelated to the same keys on the main screen. The help is one flat list, which hides the structure the redesign creates.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 o opens the selected service in the browser with the list focused, and opens the logs in VS Code with the logs focused; L is gone
- [x] #2 Wrap and show-hidden are toggled from the view menu only; w and . are gone from the main screen
- [x] #3 View menu letters avoid letters that mean something else on the main screen, or match their meaning there
- [x] #4 Help is grouped into sections (move, service, logs, menus) and fits on an 80x24 terminal
- [x] #5 Footer lists only the most used keys plus ? for the rest
<!-- AC:END -->

## Implementation Plan

<!-- SECTION:PLAN:BEGIN -->
1. o: list focused opens the browser, logs focused opens the logs in VS Code; drop L (palette entry calls the function directly).
2. Drop w and . from the main screen; they stay in the v menu.
3. Rekey the v menu away from main-screen letters: group b, sort t, running only u, wrap w, notifications d, hidden ., restore last session a.
4. Help: sections (Move, Service, Logs, More) with the section name in a left column so headers cost no rows; render it across the whole body instead of inside the log pane, so it fits 80x24. Unit test row count and widths.
5. Footer: the most used keys plus ? for the rest, within 80 columns.
6. Drive at 80x24.
<!-- SECTION:PLAN:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
Driven at 80x24 through the real Tui: help spans the whole body, all 19 rows plus the closing hint fit with nothing truncated; footer fits; o in the list reported no URL and o in the logs routed to opening the logs (no lines → notice); w, . and L had no effect; v menu shows b t u w d . a and b/u changed grouping and running-only. New widgets.test.ts guards the 80x24 help size and footer width; it caught two overflows during the work.

Seen but out of scope (pre-existing, confirmed on 2ce9be1): at 80 columns, opening a menu in the log pane shrinks the list from 44 to 40 columns because overlay text is not width-bounded.
<!-- SECTION:NOTES:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
o now follows the focused pane: the list opens the service in the browser, the logs open in VS Code, so L is gone. Wrap and show-hidden live only in the v menu (w and . are gone from the main screen), and the v menu keys moved off letters that mean something else on the main screen: group b, sort t, running only u, wrap w, notifications d, hidden ., restore last session a.

Help is grouped into Move, Service, Logs and More with the section name beside its first row, and opens across the whole body, so it fits an 80x24 terminal. The footer lists only s, r, m, /, :, ? and q. widgets.test.ts guards both sizes. 76 tests pass, tsc clean, behaviour exercised through the real Tui at 80x24.

Follow-up worth considering: menus in the log pane squeeze the list at 80 columns (pre-existing).
<!-- SECTION:FINAL_SUMMARY:END -->
