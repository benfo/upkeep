---
id: TASK-30
title: 'Compose: merge override files and read ports set through variables'
status: Done
assignee:
  - '@claude'
created_date: '2026-12-23T08:47:30Z'
updated_date: '2026-12-23T08:50:40Z'
labels:
  - containers
dependencies: []
type: bug
ordinal: 34000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
A docker-compose.override.yml is taken for a compose file of its own, so its services are listed twice under one id, and the base is run with -f alone, which stops compose applying the override. Ports written as ${DB_PORT:-5432}:5432 aren't read, so the service shows no port and never counts as ready.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 A service in both a compose file and its override is listed once, and runs with both files
- [x] #2 An override left out of git is still applied
- [x] #3 Ports the override adds, replaces with !override or drops with !reset are honoured
- [x] #4 Ports set through variables are read, with values from the environment, then .env, then the default in the file
- [x] #5 Stopping, following logs and finding leftover containers use both files
<!-- AC:END -->

## Implementation Plan

<!-- SECTION:PLAN:BEGIN -->
1. Read compose files as projects: a default-named file plus the first override beside it, chosen in the order compose uses, looked up on disk.
2. Interpolate ports with compose's variable syntax, from the environment and .env.
3. ComposeBase takes everything before up, rather than the first four words.
4. Tests, and a run against live Docker.
<!-- SECTION:PLAN:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
Tried against live Docker with a throwaway project: the port came from .env through the override, the service became ready on it, and up stop stopped its container. Other hand-named overlays, such as docker-compose.dev.yml, are still read as compose files of their own.
<!-- SECTION:NOTES:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
A default-named compose file is now read and run together with the override compose would add to it, so services are no longer listed twice and the override applies. The override is looked up on disk, so one kept out of git counts. Ports are read with compose's variable syntax, from the environment, .env and defaults. ComposeBase carries both files, so stop, logs and the leftover check use them too. All tests pass.
<!-- SECTION:FINAL_SUMMARY:END -->
