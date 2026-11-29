---
id: TASK-17
title: 'Modes per service: named environment and dependency sets'
status: Done
assignee:
  - '@claude'
created_date: '2026-11-28T09:59:28Z'
updated_date: '2026-11-28T10:08:03Z'
labels:
  - runner
  - tui
dependencies: []
ordinal: 21000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
A frontend sometimes runs against the API on dev and sometimes against one running locally, which today means editing .env.local each time. Next.js and most tools let process environment variables override .env files, so lane can set them. A service gets named modes in .lane.json overrides, each with environment variables and extra dependencies; you switch modes from the m menu and lane remembers the choice.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 A service override in .lane.json can set env for every start, and modes: an ordered list, each with a name, env and dependsOn
- [x] #2 Starting a service uses its chosen mode (the saved one, or the first): the mode's env is set on the process and its dependencies are started and waited for first
- [x] #3 The m menu on a service with modes shows the current mode and a key cycles it, saving it to .lane.json and restarting the service if it's running
- [x] #4 The service list and lane ls show a service's current mode
- [x] #5 lane start --mode picks a mode for the services named on the command line for that run
- [x] #6 Tests cover config parsing, env and dependencies per mode, the menu entry and the CLI flag; go test passes
<!-- AC:END -->

## Implementation Plan

<!-- SECTION:PLAN:BEGIN -->
1. config: Override gets env (map), modes ([]{name, env, dependsOn}) and mode (chosen name); ApplyOverrides copies them onto apps.App as Env, Modes and Mode.
2. apps: Mode type and App.WithMode(name) resolving the chosen mode (falls back to the first), merging env and dependsOn.
3. runner: modeChoices like watchChoices (SetMode, ModeOf); launch resolves every app through its mode before working out dependencies; startOne passes app env (and PORT) to every kind, not only shell lines.
4. tui: m menu entry 'v mode <name>' cycling modes, saved to overrides and restarting a running service; list row shows the mode next to the name.
5. cli: lane ls shows the mode; lane start --mode name applies to the named targets.
6. Tests for each layer; reinstall.
<!-- SECTION:PLAN:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
Env and dependencies are worked out from the chosen mode at each start (App.EnvIn, App.DependsOnIn) instead of rewriting the app, so switching mode never leaves the old mode's dependencies attached. Env now reaches every kind of process, not only shell lines. The menu key is v (free in both menus). Verified with unit tests per layer, a model test that switches a running service's mode, and the installed binary on a scratch project: ls marks the current mode, the default mode's env reaches the process, --mode 'local api' starts the dependency first, and an unknown mode exits 1. Separately fixed: the runner could start a process after Stop had gathered what to kill (a restart or queued dependent in flight while quitting).
<!-- SECTION:NOTES:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
Services can have named modes in .lane.json overrides, each with env and extra dependsOn, plus an env every start gets. The m menu cycles the mode (v), saving it and restarting a running service; the list and lane ls show it; lane start --mode picks one for a run. Process env beats .env files in Next.js and most tools, so a frontend can switch between a hosted and a local API without editing .env.local. Known gap: a dependency without a port or a printed URL never counts as ready, so its dependents wait out the 2-minute timeout (TASK-2 territory).
<!-- SECTION:FINAL_SUMMARY:END -->
