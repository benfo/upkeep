---
id: TASK-5
title: Toggle dotnet watch per service
status: To Do
assignee: []
created_date: '2026-11-27T16:11:07Z'
labels:
  - runner
  - tui
dependencies: []
ordinal: 5000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
`devx start --watch` runs every .NET service under dotnet watch, but you usually edit only one or two of them. Watching all of them costs memory and restarts services you are not touching.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 A key toggles dotnet watch for the selected .NET service, saved in .devx.json overrides like auto-restart
- [ ] #2 Toggling a running service restarts it in the new mode
- [ ] #3 The list or log title shows which services are watched
- [ ] #4 The --watch flag still turns it on for every .NET service
<!-- AC:END -->
