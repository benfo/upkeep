---
id: TASK-29
title: Keep services running in the background
status: Done
assignee:
  - '@claude'
created_date: '2026-12-16T17:18:48Z'
updated_date: '2026-12-17T06:40:58Z'
labels:
  - runner
  - cli
dependencies: []
references:
  - https://github.com/F1bonacc1/process-compose/issues/169
  - https://github.com/tilt-dev/tilt/issues/4288
type: feature
ordinal: 33000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Services live only while the service list is open: quitting upkeep, or closing its terminal window, stops everything. To keep a stack up you must give a terminal tab to upkeep for the whole day, and a closed window means starting every service again. Running detached and reattaching later is the most upvoted request on process-compose, the closest similar tool (its issue 169, 28 upvotes), and Tilt has an open "daemon" request with 21. Found in a survey of similar tools with the user on 2026-12-16. Decisions agreed with the user on 2026-12-16: leaving services running is chosen on quit, not at start, because you rarely know at start that you will close the window; q keeps stopping everything; d leaves them running; bare `up` reconnects; `up stop [targets]` stops from the command line (not `up down`); `up ls` marks what is running, with no separate status command. Choosing on quit means a background process must own the services every time, with the list connecting to it, since a running process cannot be handed from one program to another; closing the terminal window therefore leaves services running, a change from today. This is likely too large for one change and may need splitting into subtasks once planned.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 In the service list, d closes the list and leaves the services running; q still stops everything, as it does now
- [x] #2 Services left running survive the terminal window being closed, and closing the window while the list is open leaves them running too
- [x] #3 Bare `up` in the same project shows those services as running, with their logs, including lines written while no list was open
- [x] #4 `up stop` stops everything left running and `up stop <targets>` stops the named presets or apps, without opening the list
- [x] #5 `up ls` marks the services that are running
- [x] #6 Opening upkeep a second time in a project where it is already open does not start a second copy of any service
- [x] #7 If whatever keeps the services running dies, the next upkeep in that project says so and can stop the leftover services
- [x] #8 Works on Windows, macOS and Linux
- [x] #9 Tests cover leaving services running, reconnecting and stopping them; the README and the key help explain it
<!-- AC:END -->

## Implementation Plan

<!-- SECTION:PLAN:BEGIN -->
1. runner: a Service interface the screen and commands use, a Snapshot of the runner state, and the pids of what it runs. 2. logs: lines keep the time they were written, a store can be copied whole, and clearing is passed on. 3. New package keeper: a background process per project that owns the runner and the log store and listens on a local socket; a client that mirrors its state and satisfies runner.Service; starting it detached from the terminal; a state file naming what it runs, to find leftovers after it dies. 4. cli: `up` and `up start` go through the keeper; hidden `up keeper` command; `up stop [targets]`; `up ls` marks what runs; leftovers are reported and offered for stopping. 5. tui: d closes the list and leaves services running; the list closes with a message when the keeper goes away. 6. Tests for leaving, reconnecting, stopping, two lists at once and leftovers; README and key help. 7. Run the built binary: start, d, reopen, `up ls`, `up stop`, kill the keeper.
<!-- SECTION:PLAN:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
Built as planned in one change. New package internal/keeper: `up keeper <root>` (hidden) is a background process per project that owns the runner and the log store and listens on a unix socket in the user cache folder (UPKEEP_STATE_DIR moves it, for tests); keeper.Client is a runner.Service that mirrors its state, so the list and the commands use it as they used the runner. It ends on q or `up stop`, or by itself once no list is open and nothing runs and nothing crashed unseen. It writes down the pids it runs, which is how a later `up` finds what one that was killed left behind.

Decisions made while building: services start in the environment of the terminal that asked, not the keeper's; clearing logs in the list clears them in the keeper too; `up start` without a terminal goes through the keeper as well; a list refuses a keeper from another upkeep release and points at `up stop`; d with nothing running quits as q does; the q question now offers d; ctrl+c shares the q row in the help so it still fits 80x24.

Checked by running the built binary on Windows, the list driven through a pseudo-terminal: d leaves services up and says so; bare `up` shows them with logs from before and during the time no list was open; q q stops all; two lists share one copy; `up stop` closes an open list with a reason; closing the terminal with the list open leaves services running; after killing the keeper, `up ls`, `up stop` and `up` (answering y) find and stop the leftovers; no service opens a console window. On Linux, in a golang:1.27 container: go test passes for keeper, cli, tui, runner and logs, and the built binary was run for start, killing the client, ls and stop. One bug found this way and fixed: stopping a leftover that was already ending was reported as failed.

AC 8 is not checked: macOS was only compiled (go vet with GOOS=darwin), never run. In the Linux container internal/ports TestFindsARealListenerAndStopsIt fails; that package is untouched and the image lacks the tools it looks listeners up with.

macOS: the keeper, cli and tui tests pass on macos-latest in CI (added to the matrix). Not run by hand on a Mac.
<!-- SECTION:NOTES:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
Services now belong to a per-project background process, so the list can be closed with d (or its terminal closed) and reopened with up, with logs intact. up stop stops them, up ls marks them, a second list shares the same services, and leftovers from a killed background process are named and stopped. Released in v0.8.0. Tests pass on Windows, Linux and macOS in CI; the list was driven by hand on Windows only.
<!-- SECTION:FINAL_SUMMARY:END -->
