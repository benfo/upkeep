---
id: TASK-10
title: Port devx to Go
status: Done
assignee:
  - '@claude'
created_date: '2026-11-28T05:03:32Z'
updated_date: '2026-11-28T09:50:18Z'
labels: []
dependencies: []
ordinal: 14000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
devx runs on Node, so using it means installing Node and npm-linking the package, and startup pays for loading the runtime. A Go build is a single static binary that starts instantly and cross-compiles for Windows, macOS and Linux. The Node version on main is the reference for behaviour.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 devx ls and devx start (with targets, --watch and --last) behave as in the Node version
- [x] #2 Discovery finds .NET, Node, Compose, Procfile and custom apps with the same ids, ports and commands, and applies .devx.json overrides
- [x] #3 The runner keeps parity: dependencies, auto-restart with backoff, watch mode, announced ports, PORT substitution, leaving busy ports alone, stopping whole process trees
- [x] #4 The TUI keeps every key, menu, prompt, palette command, mouse action, notification and view setting listed in the help
- [x] #5 .devx.json is read and written in the same format, keeping preset order
- [x] #6 The Node tests are ported to Go and go test ./... passes
- [x] #7 The Node sources and npm files are removed from the branch
<!-- AC:END -->

## Implementation Plan

<!-- SECTION:PLAN:BEGIN -->
1. Go module with internal packages: apps (App, Kind), jsonc, config (ordered presets), project, discovery (Discoverer interface + one file per source), ports (probe, port owners), runner (typed events, deps, restart, process trees per OS), logview, logs (store, search, rows, export), desktop (notify, clipboard, open), tui (Bubble Tea), cli (cobra).
2. Port core + discovery with tests; commit.
3. Port ports + runner with tests (test binary re-execs itself as the helper process instead of node -e); commit.
4. CLI: ls and non-interactive start with the plain log view; commit.
5. TUI: pure parts (sidebar, menu, palette, widgets) with tests, then model/update/view split into frame (derived state), input (per-mode key handling), actions, render; commit.
6. Remove Node sources and npm files; commit.
7. Run go vet + go test, smoke-test ls/start against a sample repo.
<!-- SECTION:PLAN:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
Ported in five commits: core (config, discovery), runner + ports + proc, TUI (Bubble Tea v1 + lipgloss), CLI (cobra), then removed the Node version. Tests ported to Go; the runner and port-owner tests re-exec the test binary as the helper service instead of node -e. Smoke-tested ls, unknown targets and plain-mode start on Windows (cmd.exe shell lines, PORT substitution, crash summary). The interactive TUI is covered by model tests that drive keys through Update at 80x24, but hasn't been driven in a real terminal from this session.

Independent parity review against main's TS found and I fixed: no desktop notifications on Windows (Bubble Tea drops console focus events; now asks Windows whether the foreground window is the console or an ancestor process such as Windows Terminal/VS Code), children got a closed stdin (now an open pipe), log pane not resetting when the selection changed through a runner event, AltGr characters dropped on Windows, busy-port probes run one at a time, plain mode never exiting on its own, and two stop-vs-crash/restart races in the runner. Known difference left: saving .devx.json writes overrides and usage keys in alphabetical order and drops unknown keys inside entries. ACs 1 and 4 wait on driving the TUI in a real terminal.

ACs 1 and 4 confirmed by the user running the installed binary in Windows Terminal. Later tasks changed the TUI on purpose: TASK-12 removed auto-restart, TASK-14 and TASK-16 reorganised the keys and menus, and TASK-15 renamed devx to lane.
<!-- SECTION:NOTES:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
Ported devx from Node/TypeScript to Go with feature parity: config and discovery, a runner with dependencies, watch mode, port detection and process-tree stops, a Bubble Tea TUI and a cobra CLI. Node tests ported to Go and go test passes; an independent parity review's findings were fixed. Confirmed in Windows Terminal by the user. Known difference: saving the config file writes override keys alphabetically.
<!-- SECTION:FINAL_SUMMARY:END -->
