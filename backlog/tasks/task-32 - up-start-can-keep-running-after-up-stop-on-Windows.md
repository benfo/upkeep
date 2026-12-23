---
id: TASK-32
title: up start can keep running after up stop on Windows
status: Done
assignee:
  - '@claude'
created_date: '2026-12-23T09:06:24Z'
updated_date: '2026-12-23T09:08:19Z'
labels: []
dependencies: []
type: bug
ordinal: 36000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
On Windows, up start without a terminal sometimes keeps running after up stop is run elsewhere: 4 of 72 runs of start, stop one service, stop everything. The services and the background process are gone, but the client still waits in a socket read for a hang-up that never arrives, so a script running up start hangs.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 up start ends once the background process says it has stopped, even if the connection is never seen to close
- [x] #2 A test covers a background process that says goodbye without hanging up
- [x] #3 Repeating the failing sequence on Windows at least 100 times leaves no up start running
<!-- AC:END -->

## Implementation Plan

<!-- SECTION:PLAN:BEGIN -->
1. The client ends its connection on the keeper's goodbye, its last frame, rather than waiting for the hang-up as well.
2. Test with a keeper that says goodbye and stays connected.
3. Repeat the failing sequence on Windows at least 100 times.
<!-- SECTION:PLAN:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
Stack dumps of the hung process showed the client blocked reading the socket after the keeper had gone. The new test fails without the fix. The failing sequence ran 104 times on Windows with the fix and every up start exited; before it, 4 of 72 hung.
<!-- SECTION:NOTES:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
The client now ends its connection on the keeper's goodbye, the last frame it sends, instead of also waiting for the hang-up, which Windows sometimes never reports. The service list uses the same client, so it gets the fix too. A keeper that is killed sends no goodbye, so noticing that still depends on the hang-up. All tests pass.
<!-- SECTION:FINAL_SUMMARY:END -->
