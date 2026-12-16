---
id: TASK-1
title: Stop leftover compose services that publish no port
status: Done
assignee:
  - '@claude'
created_date: '2026-11-27T16:11:04Z'
updated_date: '2026-12-16T17:05:17Z'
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
- [x] #1 A compose service running in a container devx did not start shows the yellow dot, whether or not it publishes a port
- [x] #2 `s` on such a service asks first, then stops its container
- [x] #3 The log title says which container it is, as it does for port holders
- [x] #4 Tests cover reading the running services from docker compose output
<!-- AC:END -->

## Implementation Plan

<!-- SECTION:PLAN:BEGIN -->
1. ports reads each running service's container from docker compose ps --format json (one object per line, or one array in older compose).
2. The regular busy check asks each compose project which services run, for compose apps upkeep isn't running that no port has tied to a container, and marks them with that container.
3. s, the palette and the log title word it as 'runs <service>' / 'running in container <name>' when the service has no port; stopping reuses the existing ask-then-docker-stop path.
4. Tests: parsing compose ps output in both shapes, the merge into the busy set, and the screen (dot, title, s asks, then stops).
<!-- SECTION:PLAN:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
The busy check now asks each compose project which services run (docker compose ps --status running --format json) for compose apps upkeep isn't running that no port tied to a container; those get the container as their owner, so the yellow dot, s (asks, then docker stop), the palette and the log title all follow from the existing port-holder path. Wording without a port: 'running in container <name>', 'Stop container <name>, which runs <service>?'. The empty log pane no longer says 'hasn't been started' for a service running elsewhere; it says what runs it and that s stops it. A forwarded port docker ps names no container for also takes the compose container. A scaled service shows its first container only. README lists it. Tests: compose ps parsing (per-line and array shapes), the merge into the busy set, and the screen (dot, title, palette, s asks). go test ./... passes. Not yet run against a live Docker: the daemon was down, so AC 1 and 2 are unchecked until a real leftover container is seen and stopped.

Tried against live Docker (compose v5.5.1) with a throwaway project of one port-less service and one publishing a port, both started outside upkeep: both showed the yellow dot, the log title named the port-less one's container, s asked, y stopped it (docker ps showed it exited) and the dot cleared on the next check.
<!-- SECTION:NOTES:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
A compose service running in a container upkeep didn't start now shows the yellow dot and can be stopped with s even when it publishes no port. The regular check asks each compose project which services run (docker compose ps) for compose apps no port has tied to a container, and marks them with that container, so the dot, the ask-then-stop on s, the palette command and the log title reuse the port-holder path with wording for the no-port case. The empty log pane now says what runs such a service instead of 'hasn't been started'. Tests cover parsing compose ps output in both shapes, the merge and the screen; go test ./... passes, and it was confirmed against live Docker. A service scaled to several containers shows and stops its first container per press.
<!-- SECTION:FINAL_SUMMARY:END -->
