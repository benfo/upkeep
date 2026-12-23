---
id: TASK-34
title: Start a compose file as a whole
status: Done
assignee:
  - '@claude'
created_date: '2026-12-23T09:38:15Z'
updated_date: '2026-12-23T09:41:05Z'
labels:
  - containers
dependencies:
  - TASK-33
type: feature
ordinal: 38000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
A compose file lists every service on its own, so in a project someone else wrote (Sure: web, worker, db, redis and two optional backup services) nothing says which to start. Starting them together runs docker compose up once per service at the same time, which can clash over a shared dependency, and what depends_on brings along isn't counted as started by upkeep, so quitting leaves it running.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Each compose file with several services has a row that starts and stops what docker compose up would start; up start and up stop take the file's name too
- [x] #2 Services behind an inactive profile are marked optional, and the row leaves them out
- [x] #3 Services of one file started together are started by one docker compose command, and commands on the same file never overlap
- [x] #4 What depends_on brings along counts as started by upkeep and stops when upkeep quits
- [x] #5 A compose service with no port is ready once compose has it up
- [x] #6 Starting a service that already runs in its own compose container takes it over, whether or not it publishes a port
- [x] #7 Quitting while compose is still bringing services up leaves none running
- [x] #8 Tests cover the above, it is tried against live Docker, and the README describes it
<!-- AC:END -->

## Implementation Plan

<!-- SECTION:PLAN:BEGIN -->
1. Discovery reads depends_on and profiles (with COMPOSE_PROFILES).
2. The runner starts free compose services of one file with one up, retries one by one when that fails so each gets its own error, and guards each file with a lock.
3. Compose files become rows beside presets, in the list, the palette, up ls, up start and up stop.
4. Tests, README and a live run.
<!-- SECTION:PLAN:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
Tried against live Docker with a project shaped like Sure's (web and worker needing a healthy db, backup behind a profile): starting the file, starting web alone, and starting the file while docker compose up already ran it. Each time everything started was marked running, up stop stopped all of it, and backup was never started. Quitting halfway through an up is covered by a test with a stand-in for docker compose, not live. The row itself is covered by list and menu tests, not seen in a real terminal.
<!-- SECTION:NOTES:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
A compose file with several services is now a row beside the presets, a target for up start and up stop, and a line in up ls: it starts what docker compose up would, leaving out services behind an inactive profile, which are marked optional. Services of one file start with one docker compose up, retried one by one if it fails so each shows its own error. What depends_on brings along counts as started by upkeep, a service with no port is ready once compose has it up, and one already running in its own container is taken over. All tests pass.
<!-- SECTION:FINAL_SUMMARY:END -->
