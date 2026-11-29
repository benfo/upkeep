---
id: TASK-19
title: Run a service's other package.json scripts from lane
status: Done
assignee:
  - '@claude'
created_date: '2026-11-28T12:59:34Z'
updated_date: '2026-11-28T15:10:03Z'
labels:
  - tui
  - discovery
dependencies: []
ordinal: 23000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
A package.json usually has more scripts than the one lane runs (build, lint, test, ts, analyze in dealx web). Today lane ignores them, so you leave lane to run them. Offer them as one-off scripts on the selected service, run in its folder with its mode's env, output in its log.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Node services list their package.json scripts other than the one lane runs as the service, run with the package's package manager
- [x] #2 m on a service with scripts offers 'run a script', picking one with arrows; the palette has 'Run <script> in <service>' for each
- [x] #3 A script runs in the service's folder with the env of its current mode; its output and a started and a finished line (with exit code and time taken) go to the service's log, without changing the service's own state
- [x] #4 A script already running isn't started twice; choosing it again stops it; quitting lane stops running scripts
- [x] #5 A notice says when a script finishes or fails; the desktop is told when it took long and you're looking elsewhere
- [x] #6 Tests cover discovery, running and stopping a script with its env, and the menu; go test passes
<!-- AC:END -->

## Implementation Plan

<!-- SECTION:PLAN:BEGIN -->
1. apps: Script{Name, Command}; App.Scripts.
2. discovery/node: every script but the one run as the service, sorted, as <pm> run <name>.
3. runner: RunScript/StopScript/ScriptRunning, keyed by app and script, with ScriptStarted/ScriptFinished events; Output events carry the lines; Stop and Busy include scripts.
4. logs store and logview: started/finished lines.
5. tui: m entry r 'run a script' with a pick-only prompt; palette commands; notice and desktop on finish.
6. Tests per layer; reinstall.
<!-- SECTION:PLAN:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
Scripts are apps.Script on App, filled by Node discovery with every script but the one run as the service. The runner runs them apart from the service's process (RunScript/StopScript/ScriptRunning), holds their output until the started line is logged, and kills them on quit without reporting. m then g opens the palette scoped to the service's scripts (a footer picker would cut off long lists at 80 columns); the full palette also lists 'Run <script> in <service>'. Notices come from ScriptFinished.Outcome. Desktop notification on a long script is wired but not covered by a test.
<!-- SECTION:NOTES:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
Node services offer their other package.json scripts (all but the one run as the service). m then g opens the palette on the service's scripts, and the full palette lists 'Run <script> in <service>'; choosing a running one stops it. Scripts run in the service's folder with its package manager and its mode's env, output into its log between a started and an outcome line, without touching the service's state; quitting stops them. A notice gives the outcome, and the desktop is told about long ones when you're elsewhere. A first version froze lane because the script was started on the screen's goroutine and its started event waited on the screen; it now starts off it, and the screen test delivers events the way the real program does so that kind of hang fails it. User confirmed running ts on web works.
<!-- SECTION:FINAL_SUMMARY:END -->
