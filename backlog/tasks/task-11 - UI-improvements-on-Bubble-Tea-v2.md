---
id: TASK-11
title: UI improvements on Bubble Tea v2
status: Done
assignee:
  - '@claude'
created_date: '2026-11-28T06:00:18Z'
updated_date: '2026-11-28T09:50:18Z'
labels: []
dependencies:
  - TASK-10
ordinal: 15000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
The Go port carried over workarounds from Ink: text fields that only append and backspace, overlays that replace the log pane, wheel-and-click-only mouse support, a fixed 100 ms redraw poll, and colours tuned for dark terminals. Bubble Tea v2 (stable), Lip Gloss v2 and Bubbles v2 remove those limits and also report terminal focus on Windows natively. Builds on TASK-10's go-port branch.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 devx runs on Bubble Tea v2, Lip Gloss v2 and Bubbles v2 with every existing key, mouse action and view setting still working
- [x] #2 The filter, log search, prompts and palette are real text fields: cursor movement, word delete, home/end and paste
- [x] #3 The palette, selection menu, view menu and help open as boxes over the screen instead of replacing the log pane, and their entries can be clicked
- [x] #4 Dragging over log lines selects them, and dragging the border between the panes resizes the list and saves the width
- [x] #5 A starting service shows an animated indicator, and the terminal tab shows progress while services start and an error state when one failed
- [x] #6 Colours stay readable on light terminal backgrounds
- [x] #7 New log lines redraw promptly without a fixed polling timer
- [x] #8 Desktop notifications use the terminal's own focus reports, with the Windows foreground check only as a fallback
- [x] #9 Help lists the new mouse actions and still fits 80x24; tests cover the new behaviour and go test passes
<!-- AC:END -->

## Implementation Plan

<!-- SECTION:PLAN:BEGIN -->
One commit per step, each building and passing tests:
1. Migrate to bubbletea/lipgloss/bubbles v2: View() returns tea.View with AltScreen, MouseMode, ReportFocus and WindowTitle; KeyPressMsg/PasteMsg; split mouse messages. No behaviour change.
2. Styles from a theme built from the terminal background (RequestBackgroundColor), passed to rendering instead of package globals; light variants for yellow/green/cyan accents.
3. One editor (bubbles textinput) bound to whichever field is being typed: filter, search, prompt, palette query; paste goes to it.
4. Overlays as floating boxes composited over the panes (lipgloss Compositor); clickable entries.
5. Mouse drag: select log lines; drag the pane border to resize (save on release).
6. Spinner for starting services; tab progress bar (indeterminate while starting, error when failed).
7. Log store change notifications throttled to the frame rate instead of the 100 ms poll.
8. Focus: trust FocusMsg/BlurMsg once one arrives; foreground check before that.
9. Help/tests; rerun the ConPTY harness against the installed binary.
<!-- SECTION:PLAN:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
Bubble Tea v2.2.0, Lip Gloss v2.1.1 and Bubbles v2.2.2 are stable; v2 turns Windows console focus events into focus messages, unlike v1. Eight commits, each building on its own. Verified with go test (new model tests for text editing, paste, overlays and clicks, drag-select, border drag, light theme, spinner and tab progress, log change signals) and by driving the installed binary in a Windows pseudo-console: filter editing with arrows, palette entry click, border drag saved to .devx.json, quit stopping everything. ACs 5, 6 and 8 are covered by unit tests of the model's state, but how the tab indicator, light colours and focus behave in a real terminal still needs a look from the user.

User confirmed in Windows Terminal: the tab shows progress while services start, the light palette is readable, and notifications arrive while the terminal is unfocused (banners were suppressed by a Windows setting, not by lane).
<!-- SECTION:NOTES:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
Moved to Bubble Tea v2, Lip Gloss v2 and Bubbles v2: real text fields, overlay boxes with clickable entries, drag-select and border resizing, a spinner and tab progress, a light palette chosen from the terminal background, event-driven redraws, and notifications driven by terminal focus reports with a Windows fallback. Covered by model tests and confirmed by the user in Windows Terminal.
<!-- SECTION:FINAL_SUMMARY:END -->
