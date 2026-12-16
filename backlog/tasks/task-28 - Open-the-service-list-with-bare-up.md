---
id: TASK-28
title: Open the service list with bare up
status: Done
assignee:
  - '@claude'
created_date: '2026-12-16T06:24:33Z'
updated_date: '2026-12-16T06:52:07Z'
labels:
  - cli
dependencies: []
ordinal: 32000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Typing `up` alone prints help, yet the service list is what the tool is for and its own messages already say "Run `up` inside a git repo". Opening the list takes `up start`, six characters typed every time. Decisions agreed with the user on 2026-12-16: bare up is `up start` with no targets; it takes no targets, so a new command can never shadow a preset name; nothing starts by default.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 In a project and a terminal, `up` opens the service list and starts nothing unless restoreLastSession is set, the same as `up start` with no targets, which keeps working
- [x] #2 `up` accepts --last, --watch and --mode with the same meaning as on start
- [x] #3 `up <name>` fails with the unknown-command error and its suggestions, exit 1, plus a line pointing at `up start <name>`
- [x] #4 Outside a project `up` prints the no-project message, ending with a pointer to `up --help`, and exits 1
- [x] #5 Without a terminal and with nothing to start, `up` and `up start` exit 1 saying to name services with `up start`; `up --last` streams the last session
- [x] #6 `up -h` still prints help; README and help lead with bare `up`; tests cover the new behaviour and go test passes
<!-- AC:END -->

## Implementation Plan

<!-- SECTION:PLAN:BEGIN -->
1. Move start's RunE into a function shared by the root command and start; share the flags. 2. Root gets Args that rejects any argument with the unknown-command error, cobra suggestions and the start hint. 3. Reword the no-terminal message; add the help pointer to the no-project message. 4. Tests; README; run the built binary in and outside a project, piped and not.
<!-- SECTION:PLAN:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
Root and start share one start function and one set of flags. Tests in internal/cli/cli_test.go; the built binary was also run for: up web, up strat, up outside a project, up piped, up --last piped in a scratch project. AC 1 is not checked: the list opening from bare up in a real terminal was not run by the agent; the code path is the one start uses.

The user ran bare up in a terminal and confirmed the list opens (2026-12-16).
<!-- SECTION:NOTES:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
Bare `up` now opens the service list: the root command and `start` share one start function and one set of flags (--last, --watch, --mode). Anything after `up` that is not a command gets the unknown-command error with suggestions and a pointer to `up start`. The no-project message ends with a pointer to `up --help`, and the no-terminal message names `up start`. README, help text and the config schema descriptions lead with `up`. Tests in internal/cli/cli_test.go; the binary was run for each error case and for `up --last` without a terminal; the user confirmed the list opens in a terminal. Not in v0.6.0.
<!-- SECTION:FINAL_SUMMARY:END -->
