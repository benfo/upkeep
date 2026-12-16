---
id: TASK-27
title: Release with GoReleaser, after the tests pass
status: In Progress
assignee:
  - '@claude'
created_date: '2026-12-15T16:10:27Z'
updated_date: '2026-12-15T16:20:07Z'
labels:
  - release
dependencies: []
ordinal: 31000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
A pushed tag publishes a release without running the tests, so a broken build can ship; nothing runs the tests on pushes to main either. The release is built by a hand-written script that would need more code for every new thing a release should do (changelog grouping, package managers).
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Pushing a v* tag runs go vet and the tests first and publishes nothing when they fail
- [ ] #2 Pushes to main and pull requests run go vet and the tests on Linux and Windows
- [x] #3 GoReleaser builds the same six targets with the same archive and checksum file names as before, so existing download links and the install scripts keep working
- [x] #4 The released binary reports its version without the leading v
- [x] #5 A local snapshot build produces the archives; scripts/release.sh is gone and README says how to cut a release
<!-- AC:END -->

## Implementation Plan

<!-- SECTION:PLAN:BEGIN -->
1. .goreleaser.yaml matching scripts/release.sh output names. 2. ci.yml (push, pull_request, workflow_call) with vet and tests on ubuntu and windows. 3. release.yml calls ci.yml, then goreleaser-action. 4. Check config and run a snapshot locally; run the tests on Linux in a container. 5. Remove scripts/release.sh; README.
<!-- SECTION:PLAN:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
goreleaser check passes and a local snapshot produced the six archives and checksums.txt with the old names; the snapshot binary reports 0.5.0-SNAPSHOT-<sha>. go vet and the tests pass on Windows and, cross-compiled and run in WSL, on Linux. AC 1 and 2 can only be shown by the workflows running on GitHub after a push and a tag.
<!-- SECTION:NOTES:END -->
