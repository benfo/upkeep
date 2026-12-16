---
id: TASK-24
title: Clear the logs
status: Done
assignee:
  - '@claude'
created_date: '2026-12-08T19:48:04Z'
updated_date: '2026-12-16T16:52:45Z'
labels:
  - tui
dependencies: []
ordinal: 28000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Logs only grow while upkeep runs. After a restart or a fixed bug the old output stays above the new, and the only ways past it are filtering by level or searching, which hide lines without removing them. There is no way to start from an empty pane, or to drop everything before a point, to watch what happens next.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 One key and a palette command empty the logs on screen: the selected service's, or every shown service's in the combined view
- [x] #2 With log lines selected, the same action removes those lines and everything older, keeping what came after
- [x] #3 Other services' logs are untouched, and new output shows as usual after a clear
- [x] #4 Help lists the key and still fits 80x24; tests cover it; go test passes
<!-- AC:END -->

## Implementation Plan

<!-- SECTION:PLAN:BEGIN -->
1. logs.Store gets Clear (all of the given apps' lines) and ClearThrough (their lines up to and including one position in the view), keeping other apps' lines and each app's error count in step.
2. ctrl+l on the main screen clears the logs in view; with whole lines selected it clears through the newest selected line. The cursor, scroll and selection reset and a notice says how many lines went.
3. A palette command 'Clear the logs' runs the same action.
4. Help row for ctrl+l in Logs, kept within 80x24.
5. Tests: store clearing (all, through a line, other apps untouched, error count), model tests for the key with and without a selection and in combined view.
<!-- SECTION:PLAN:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
ctrl+l clears the logs in view (Store.Clear); with whole lines selected it clears through the newest selected line (Store.ClearThrough), dropping older lines of any level even when a level filter hides them. A part-of-a-line selection counts as no selection. Error counts follow: cleared errors since the app last started come off its count (the store now remembers when each app started). After a partial clear the newer lines stay where they were on screen. Palette: 'Clear the logs'. No confirmation is asked. The help had no spare row at 80x24, so y and Y share one row. README mentions it. Tests: three store tests, two model tests (key, palette, combined view, selection); go test ./... passes. Not yet tried in a real terminal, so whether every terminal passes ctrl+l through is unchecked.

ctrl+l confirmed working in the user's terminal.
<!-- SECTION:NOTES:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
ctrl+l and the palette command 'Clear the logs' empty the logs in view; with whole lines selected they clear those lines and everything older. Other services' logs and error counts stay in step. Store and model tests cover it, go test ./... passes, and the key was confirmed in a real terminal.
<!-- SECTION:FINAL_SUMMARY:END -->
