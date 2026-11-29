---
id: TASK-21
title: Refuse to run outside a project, and add `up init`
status: Done
assignee:
  - '@claude'
created_date: '2026-11-29T14:21:30Z'
updated_date: '2026-11-29T14:24:20Z'
labels: []
dependencies: []
type: enhancement
ordinal: 25000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Running `up start` from a folder of projects (not itself a git repo) scanned every project beneath it and listed hundreds of services as one project. Outside a git repo upkeep used the current folder as the root and walked everything under it. A project is now a git repo or a folder with `.upkeep.json`; anywhere else upkeep refuses without scanning. Decided against: a prompt, a one-off `--here` flag, a guard on `up init`, and a service-count threshold (a marked project is taken at its word; long lists are TASK-6).
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 `up ls` and `up start` in a folder that is not in a git repo and has no `.upkeep.json` in it or above it print a no-project message to stderr and exit 1 without scanning the folder
- [x] #2 Outside a git repo, the root is the nearest folder at or above the current one that has `.upkeep.json`; inside a git repo it is the top folder as before
- [x] #3 When refusing in a folder whose immediate subfolders include git repos, the message says how many it holds and to run `up` inside one, and does not mention `up init`; otherwise it suggests a git repo or `up init`
- [x] #4 `up init` writes a default `.upkeep.json` at the git top folder inside a repo and in the current folder outside one; when the file is already there it says so and leaves it unchanged
- [x] #5 Tests cover root finding, the two refusal messages and `up init`
- [x] #6 README describes `up init` and what happens outside a project
<!-- AC:END -->

## Implementation Plan

<!-- SECTION:PLAN:BEGIN -->
1. project: GitRoot, and FindRoot(cwd, marker) that returns the git top folder, else the nearest folder upward holding the marker, else a NoProjectError carrying how many immediate subfolders are git repos.
2. discovery.Load passes config.File as the marker and returns the error before listing files.
3. cli: ls and start load through one helper that prints the refusal message to stderr and exits 1; new `up init` command.
4. Tests in project and cli; README note.
<!-- SECTION:PLAN:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
Inside a git repo an `.upkeep.json` in a subfolder is still not a root: git is checked first, as before. `up init` sets `$schema`, as editing the file from settings does.
<!-- SECTION:NOTES:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
Outside a git repo upkeep now needs an `.upkeep.json` in the folder or one above it; otherwise `up ls` and `up start` print why and exit 1 before listing any files. In a folder whose own subfolders include git repos the message counts them and points inside; elsewhere it suggests `up init`, a new command that writes a default `.upkeep.json` at the root upkeep would use.

Verified: `go test ./...` passes with new tests in `internal/project` and `internal/cli`. Run by hand with a built binary: a folder of projects is refused in under a second with the repo count and no file left behind; a plain folder is refused, then works from a subfolder after `up init`; a second `up init` leaves the file alone; a subfolder of this repo still resolves to the repo top.

Behaviour change: an unversioned folder that worked before needs `up init` once.
<!-- SECTION:FINAL_SUMMARY:END -->
