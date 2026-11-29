---
id: TASK-18
title: Edit .lane.json from lane, reloaded on save, with a schema
status: Done
assignee:
  - '@claude'
created_date: '2026-11-28T10:12:31Z'
updated_date: '2026-11-28T12:40:02Z'
labels:
  - config
  - tui
dependencies: []
ordinal: 22000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Hand-editing .lane.json is awkward: you have to find it, lane must be closed (it only reads the file at startup and its own saves overwrite hand edits), and nothing tells you about a typo such as dependOn until it silently does nothing.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 The palette and Settings have an entry that opens .lane.json in VS Code (or the default app), creating it first when the repo has none
- [x] #2 lane notices when .lane.json changes on disk and reloads it without a restart: overrides, modes, custom services, presets, hidden services and view settings take effect, with a notice
- [x] #3 lane never writes over a change made on disk it hasn't read; a change made in lane is applied on top of the file's latest content
- [x] #4 A file with a syntax error is reported once in a notice and the last good settings stay in use until it's fixed
- [x] #5 lane ships a JSON schema for .lane.json; opening the file from lane points it at the schema so VS Code completes keys and flags unknown ones
- [x] #6 Tests cover external reloads, the no-overwrite rule, a broken file, and that the schema names every config field; go test passes
<!-- AC:END -->

## Implementation Plan

<!-- SECTION:PLAN:BEGIN -->
1. config: Saver remembers the bytes it last loaded or wrote (known). It never writes when the file on disk differs from known. Saver.Check reads the file and returns a newly parsed config when it changed elsewhere, or an error once per broken version. Save goes through one encode function.
2. discovery: Project keeps the discovered apps before overrides; Project.Apply(config) rebuilds Apps (custom + overrides + sort) under a lock that Find shares, because the runner looks apps up from other goroutines.
3. tui: a 1s tick calls Saver.Check, and updateConfig also checks first, so lane's own change lands on the latest file. On reload: replace config, re-apply to the project, and pass changed saved modes and watch settings to the runner, with a notice.
4. desktop.Edit(file, line): code --goto or the default app, shared with the log export.
5. schema: embedded lane.schema.json written to the user config dir; the edit entry (palette and Settings 'f') writes it, adds $schema to the file and opens the file.
6. Tests per layer; reinstall.
<!-- SECTION:PLAN:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
Saver remembers the file's bytes as lane last read or wrote them: it skips a write when the disk differs, and Check parses a changed file (an empty file is taken as mid-save, a broken one is reported once). The TUI checks every second and before each of its own changes, so lane's change lands on the latest file. Project keeps the discovered apps and re-applies custom apps and overrides on reload, under a lock that Find shares with the runner. Modes or watch changed in the file are passed to the runner. The schema is embedded, written to the user config dir as lane.schema.json and referenced by file URL; a test keeps it in step with every config field. Settings key f and the palette open the file. Covered by saver, schema and screen tests; opening VS Code and its completions still need a look by the user.
<!-- SECTION:NOTES:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
Settings (, then f) and the palette open .lane.json in VS Code with $schema pointed at lane's embedded schema, written to the user config dir. lane checks the file every second and before its own saves, reloads valid edits with a notice, reports a broken file once and keeps its last settings, and never writes over an edit it hasn't read. The user confirmed the file opens from lane; the schema is kept in step with every config field by a test. Known limit: lane's saves drop comments and unknown keys.
<!-- SECTION:FINAL_SUMMARY:END -->
