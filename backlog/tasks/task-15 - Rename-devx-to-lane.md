---
id: TASK-15
title: Rename devx to lane
status: Done
assignee:
  - '@claude'
created_date: '2026-11-28T08:13:36Z'
updated_date: '2026-11-28T08:16:03Z'
labels: []
dependencies: []
ordinal: 19000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
devx is a generic name for a tool that starts a project's services and supervises them. lane was chosen because it's four letters typed with alternating hands, it's not taken in Homebrew or winget (only small unrelated projects use it), and it fits the picture of each service running in its own lane while you watch them side by side. Existing .devx.json files get no migration: this is a clean break and users rename them by hand.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 The Go module is `lane` and the built binary and root command are `lane`
- [x] #2 The per-repo config file is `.lane.json`; `.devx.json` is no longer read
- [x] #3 Help text, UI strings, desktop notification app name, log export folder and helper flags say lane instead of devx
- [x] #4 No reference to devx remains in Go code, comments, tests or .gitignore
- [x] #5 Build and all tests pass
<!-- AC:END -->

## Implementation Plan

<!-- SECTION:PLAN:BEGIN -->
1. go.mod module devx -> lane; import paths devx/internal -> lane/internal.
2. config.File .lane.json; .devx.json no longer read (no migration, per the task).
3. Every devx in Go code, comments, tests and user-facing strings -> lane: root command, help, window title, notification app name, log export folder (lane-logs), test helper flag (lane-helper).
4. .gitignore: /lane and /lane.exe.
5. go vet, go test, cross-compile; grep confirms no devx left in Go code, tests or .gitignore; install lane.
<!-- SECTION:PLAN:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
Renamed devx to lane throughout: Go module lane (imports lane/internal/...), binary and root command lane, config file .lane.json (config.File; .devx.json is no longer read and there is no migration, per the task), and every UI string, help text, window title, notification app name, log export folder (lane-logs) and test helper flag (lane-helper). .gitignore ignores /lane and /lane.exe. A grep of Go code, go.mod and .gitignore finds no devx. go vet and all tests pass, it cross-compiles for Linux and macOS, and lane --help shows the new name. Not changed: the repo folder name and the backlog's own project name.
<!-- SECTION:FINAL_SUMMARY:END -->
