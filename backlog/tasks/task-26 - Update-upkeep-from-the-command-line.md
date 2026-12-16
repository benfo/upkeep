---
id: TASK-26
title: Update upkeep from the command line
status: Done
assignee:
  - '@claude'
created_date: '2026-12-15T16:10:26Z'
updated_date: '2026-12-15T16:20:06Z'
labels:
  - release
  - cli
dependencies: []
ordinal: 30000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Once installed, the only way to learn of a new release is to look at GitHub, and the only way to get it is to repeat the install. A tool run many times a day should be able to bring itself up to date.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 `up update` downloads the latest release for this machine, checks it against the release checksums, and replaces the running binary, on Windows too where a running exe cannot be overwritten
- [x] #2 `up update --check` says whether a newer release exists without changing anything
- [x] #3 When already on the latest release it says so and downloads nothing
- [x] #4 A development build refuses to replace itself and says why
- [x] #5 A checksum mismatch or a failed download leaves the installed binary as it was
- [x] #6 Tests cover the above against a local server; go test passes; README documents the command
<!-- AC:END -->

## Implementation Plan

<!-- SECTION:PLAN:BEGIN -->
1. internal/update: find the latest tag from the releases/latest redirect (no API rate limit), compare versions, download archive and checksums.txt, verify, extract up, swap the binary (rename the old one aside on Windows). 2. internal/cli/update.go: the command with --check. 3. Tests with httptest. 4. Run a build stamped 0.4.0 in a scratch folder against the real release.
<!-- SECTION:PLAN:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
A leftover up.exe.old from a Windows update is deleted at the next start of up. Latest version comes from the releases/latest redirect, not the API.
<!-- SECTION:NOTES:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
Added internal/update and the `up update` command with --check. Tests in internal/cli/update_test.go run it against a local server for zip and tar.gz, already-latest, --check, dev build, bad checksum, missing build and unreachable server. Also run for real on Windows: a build stamped 0.4.0 replaced its own running exe with release 0.5.0. Releases up to 0.5.0 have no update command, so it is usable from the next release on. Not run on macOS.
<!-- SECTION:FINAL_SUMMARY:END -->
