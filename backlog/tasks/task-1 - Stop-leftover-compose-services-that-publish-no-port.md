---
id: TASK-1
title: Stop leftover compose services that publish no port
status: To Do
assignee: []
created_date: '2026-11-27T16:11:04Z'
labels:
  - containers
dependencies: []
ordinal: 1000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
devx finds leftover containers through the ports they hold, so `s` can stop a container holding a service's port. A compose service that publishes no port, such as a worker, is invisible when something else started it (Docker Desktop, an earlier session): it shows no dot and `s` does nothing, so you have to go to Docker Desktop to stop it.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 A compose service running in a container devx did not start shows the yellow dot, whether or not it publishes a port
- [ ] #2 `s` on such a service asks first, then stops its container
- [ ] #3 The log title says which container it is, as it does for port holders
- [ ] #4 Tests cover reading the running services from docker compose output
<!-- AC:END -->
