---
id: TASK-20
title: Rename lane to upkeep, with up as the command
status: Done
assignee:
  - '@claude'
created_date: '2026-11-29T05:28:03Z'
updated_date: '2026-11-29T05:29:51Z'
labels: []
dependencies: []
ordinal: 24000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
The name lane says nothing about what the tool does. upkeep says both halves of the job: get a project's services up and keep watch over them. The command is the shorter up, so it stays quick to type. upkeep is free as a package and command on Homebrew and winget (checked 2026-11-29); up is a Homebrew formula (a pipe-preview tool), accepted because this is a personal binary. Existing .lane.json files get no migration, as with the devx to lane rename in TASK-15: users rename them by hand.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 The Go module is `upkeep`; the built binary and root command are `up`
- [x] #2 The per-repo config file is `.upkeep.json`; `.lane.json` is no longer read
- [x] #3 Help text and messages name the command as `up` and the tool as upkeep; the notification app name, schema file, config folder, log export folder and helper flag say upkeep
- [x] #4 No reference to lane remains in Go code, comments, tests, the schema or .gitignore
- [x] #5 Build and all tests pass
<!-- AC:END -->

## Implementation Plan

<!-- SECTION:PLAN:BEGIN -->
1. go.mod module lane -> upkeep; import paths lane/internal -> upkeep/internal.
2. Move main.go to cmd/up/main.go so go build and go install produce a binary called up; root command Use is up.
3. Command references in help and messages (lane ls, lane start) -> up ls, up start; every other lane -> upkeep: config.File .upkeep.json, upkeep.schema.json, config folder upkeep, notification app name, window title, log export folder upkeep-logs, test helper flag upkeep-helper.
4. .gitignore: /up and /up.exe.
5. go vet, go test, cross-compile; grep confirms no lane left; go install ./cmd/up and run up --help.
<!-- SECTION:PLAN:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
Renamed lane to upkeep, with up as the command. The Go module is upkeep (imports upkeep/internal/...), and main.go moved to cmd/up/main.go so go build and go install ./cmd/up produce a binary called up; the root command is up. The config file is .upkeep.json (config.File; .lane.json is no longer read and there is no migration, per the task), the schema is upkeep.schema.json in an upkeep config folder, and the notification app name, window title, settings section, log export folder (upkeep-logs) and test helper flag (upkeep-helper) all say upkeep. Help text and messages refer to the commands as `up ls` and `up start`. .gitignore ignores /up and /up.exe. A grep of everything outside backlog finds no lane. go vet and all tests pass, it cross-compiles for Linux and macOS, and the installed up --help and --version show the new name. Not changed: the repo folder name, the backlog project name and older task records. The old lane.exe in the Go bin folder was left in place.
<!-- SECTION:FINAL_SUMMARY:END -->
