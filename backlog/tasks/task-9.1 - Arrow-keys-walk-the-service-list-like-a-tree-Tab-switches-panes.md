---
id: TASK-9.1
title: Arrow keys walk the service list like a tree; Tab switches panes
status: Done
assignee:
  - '@claude'
created_date: '2026-11-28T04:37:39Z'
updated_date: '2026-11-28T04:45:12Z'
labels:
  - tui
dependencies: []
parent_task_id: TASK-9
type: enhancement
ordinal: 10000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Pressing → on a preset to expand it is the natural reflex, but today ←→ and h/l switch focus and presets only fold with Space. File trees (VS Code explorer, gitui) and drill-down TUIs (ranger, yazi, ncdu) use → to go deeper and ← to back out, and leave pane switching to Tab. With only two panes, → on a service can simply go on into its logs, so "right means deeper" holds everywhere.

Folder groups cannot fold yet (TASK-6); they should take the same keys when they can.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 → or l on a collapsed preset expands it; on an expanded preset it moves to the first member
- [x] #2 ← or h on an expanded preset collapses it; on a preset member it selects the member's preset
- [x] #3 → or l on a service moves focus to the logs; ← or h with the logs focused moves focus back to the list
- [x] #4 Tab still switches focus between the list and the logs from anywhere
- [x] #5 Space no longer expands or collapses presets
- [x] #6 Help and footer describe the new keys
- [x] #7 Tests cover expand, collapse, jump to parent and focus changes
<!-- AC:END -->

## Implementation Plan

<!-- SECTION:PLAN:BEGIN -->
1. Add pure stepRight/stepLeft functions to sidebar.tsx that turn the selected row into an action: expand, collapse, select another row, or focus the logs.
2. In app.tsx navigate(): Tab alone toggles focus; →/l and ←/h use the step functions with the list focused; ←/h with the logs focused returns to the list; →/l in the logs does nothing.
3. Drop the preset toggle from Space.
4. Update the help rows and footer.
5. Unit tests for the step functions in sidebar.test.ts.
<!-- SECTION:PLAN:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
Verified by mounting the real Tui with a scripted fake terminal (ink render with custom stdin/stdout, FORCE_COLOR to read the focused border): → expanded, entered and focused logs; ← collapsed, climbed and returned from logs; h/l matched; Tab flipped focus both ways; Space on a preset left it collapsed; help shows the new rows.
<!-- SECTION:NOTES:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
→/l and ←/h now walk the service list like a file tree: → expands a collapsed preset, then enters it, then goes from a service into its logs; ← reverses each step and returns from the logs to the list. Tab alone switches panes, and Space no longer folds presets.

The step logic is two pure functions in sidebar.tsx (stepRight, stepLeft) with unit tests; app.tsx applies the returned step. Help and footer updated. 59 tests pass, tsc clean, and the behaviour was exercised through the real Tui with scripted keys.

Follow-up: TASK-6 folder groups should reuse stepRight/stepLeft once they fold.
<!-- SECTION:FINAL_SUMMARY:END -->
