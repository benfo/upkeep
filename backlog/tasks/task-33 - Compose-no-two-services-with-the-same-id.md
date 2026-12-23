---
id: TASK-33
title: 'Compose: no two services with the same id'
status: Done
assignee:
  - '@claude'
created_date: '2026-12-23T09:16:34Z'
updated_date: '2026-12-23T09:17:41Z'
labels:
  - containers
dependencies:
  - TASK-30
type: bug
ordinal: 37000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
A folder can hold several compose files: both compose.yml and docker-compose.yml, or an overlay such as compose.dev.yml. upkeep reads each on its own under the same ids, so a service in two of them is listed twice, and presets, overrides and starting by id can't tell which is meant.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Of several default-named compose files in a folder, only the one compose itself would use is read
- [x] #2 A service another file in the folder already has gets its file's name in its id; every other id stays as it was
- [x] #3 A clashing service that can't run from its own file, having no image, build or extends, is left out
- [x] #4 Tests cover each case, and it is tried against live Docker
<!-- AC:END -->

## Implementation Plan

<!-- SECTION:PLAN:BEGIN -->
1. composeBases drops the default files compose would pass over and puts default files first.
2. Compose.Discover adds the file name to an id already taken, or skips the service when its file can't run it.
3. Tests, README, and a live run.
<!-- SECTION:PLAN:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
Tried against live Docker with compose.yml, compose.dev.yml and docker-compose.yml all defining db: docker-compose.yml was passed over, as docker compose config does, and compose:db and compose:compose.dev.yml:db each ran their own file's version. The two share one container, since compose names it after the folder, so starting one replaces the other's.
<!-- SECTION:NOTES:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
Compose services no longer share ids. In each folder only the default-named file compose would use is read, and default files come first; a service another file there already has gets its file's name in its id, or is left out when it has no image, build or extends. Other ids are unchanged, so presets and overrides keep working. All tests pass.
<!-- SECTION:FINAL_SUMMARY:END -->
