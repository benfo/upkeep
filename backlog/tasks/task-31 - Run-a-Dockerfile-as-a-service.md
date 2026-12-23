---
id: TASK-31
title: Run a Dockerfile as a service
status: Done
assignee:
  - '@claude'
created_date: '2026-12-23T08:47:41Z'
updated_date: '2026-12-23T08:52:20Z'
labels:
  - containers
dependencies:
  - TASK-30
type: feature
ordinal: 35000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
A project that only has a Dockerfile can't be started from upkeep without writing its docker build and run commands under custom, and stopping such a command leaves the container running. Dockerfiles that a compose service builds, or that sit beside a .NET or Node service, are left out so the list has no near-duplicates (Ben's choice).
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 A Dockerfile, or a variant such as Dockerfile.dev or web.Dockerfile, is listed as a service
- [x] #2 One that a compose service builds, or whose folder has a .NET or Node service, is not listed
- [x] #3 Starting it builds the image and runs it, with the output of both in its log; a failed build shows as exited
- [x] #4 The ports its final stage exposes are published on localhost, and a port override changes the host port
- [x] #5 Env and modes from .upkeep.json reach the container, and nothing else from the terminal does
- [x] #6 Stopping it or quitting stops the container, also while it is still building
- [x] #7 A container left running shows the yellow dot and s stops it, whether or not it publishes a port
- [x] #8 README and the empty list text mention Dockerfiles
<!-- AC:END -->

## Implementation Plan

<!-- SECTION:PLAN:BEGIN -->
1. A Dockerfile source reads EXPOSE in the final stage and skips what compose builds; discovery drops those beside .NET and Node services.
2. The runner runs docker build && docker run as one shell line under a fixed container name, and stops the container by that name.
3. The keeper hands over the terminal's environment apart from the app's own, so only the app's own is passed to the container.
4. The busy check finds running containers by name.
5. Tests, and a run against live Docker.
<!-- SECTION:PLAN:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
Tried against live Docker (Windows) with throwaway Dockerfiles: one with a port override and env became ready on the overridden port and saw only its own env; a failing build showed as exited; one was stopped halfway through its build; up stop left no containers; and a container started outside upkeep was found by name and stopped. The build context is always the Dockerfile's own folder. A service with no port stays 'starting', as compose services without one do.
<!-- SECTION:NOTES:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
Dockerfiles are listed as services (docker:<folder>), built from their own folder and run with the ports their final stage exposes published on localhost. Those a compose service builds, or beside a .NET or Node service, are left out. The build and run are one tracked process, so both show in the log; stopping goes through the container's fixed name. The keeper now hands the terminal's environment over apart from the app's own, so only the app's own env is passed to the container. All tests pass, and it was tried on live Docker on Windows; not run on macOS or Linux.
<!-- SECTION:FINAL_SUMMARY:END -->
