---
id: TASK-23
title: Copy part of a log line
status: Done
assignee:
  - '@claude'
created_date: '2026-12-08T15:34:49Z'
updated_date: '2026-12-08T19:16:22Z'
labels:
  - tui
dependencies: []
ordinal: 27000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Copying from the logs takes whole lines only. To copy a URL, an id or one value out of a long line you have to hold shift and use the terminal's own selection, which runs across the service list and the pane borders and breaks up wrapped lines.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Part of a log line can be selected and copied to the clipboard without the terminal's own selection
- [x] #2 The selected part is highlighted on screen, on cut and on wrapped lines
- [x] #3 Selecting and copying whole lines by keyboard still works as before
- [x] #4 Help lists how to do it and still fits 80x24; tests cover it; go test passes
<!-- AC:END -->

## Implementation Plan

<!-- SECTION:PLAN:BEGIN -->
1. A drag that stays on the line it started on selects cells of that line; once it reaches another line it selects whole lines as before. Keyboard selection is unchanged.
2. logState.part holds the line (position and the line itself, to notice a different line in its place) and the cell range into the line as drawn: time and tag, then text without colour codes.
3. mouse.go maps the pointer to a cell through the line's drawn rows, so cut and wrapped lines work; frame keeps the part only while its line is on screen.
4. view.go draws the part in reverse and drops the whole-line highlight while a part is selected.
5. y copies the part; esc, moving the cursor, a line selection or changing pane clears it.
6. Help row for drag; tests for selecting, drawing, copying on plain and wrapped lines, and that a drag across lines still selects lines.
<!-- SECTION:PLAN:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
A drag that stays on the line it began on selects cells of that line (logState.part); reaching another line turns it into the whole-line selection as before. Cells count along the line as drawn, time and tag included, so the copy is exactly what is highlighted. frame.cellAt maps the pointer through the line's drawn rows, which covers wrapped lines and lines cut to fit. While a part is selected the whole-line highlight is off; y copies the part and says how many characters; esc, moving the cursor, starting a line selection or changing pane drops it. The part remembers the line itself, so it is ignored if another line takes its position (level change, old lines dropped). The help had no spare row at 80x24, so shift+arrows and v V share one row and drag has its own. Model tests drive it with mouse messages on plain, tagged, wrapped and cut lines; go test ./... passes. Not yet tried in a real terminal, and the tests do not write to the real clipboard.
<!-- SECTION:NOTES:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
Dragging along one log line selects just those characters and y copies them, on plain, tagged, wrapped and cut lines; the copy is exactly what is highlighted, time and tag included. Dragging onto another line still selects whole lines, and keyboard selection is unchanged. To fit the drag row in the help at 80x24, shift+arrows and v V now share one row. Covered by three model tests driven with mouse messages; go test ./... passes. User confirmed it works in their terminal.
<!-- SECTION:FINAL_SUMMARY:END -->
