---
id: TASK-2
title: Health check URL per service
status: To Do
assignee: []
created_date: '2026-11-27T16:11:05Z'
labels:
  - runner
dependencies: []
ordinal: 2000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
A service counts as ready as soon as its port opens, but many servers open the port before they can handle requests (migrations, warm-up). Dependents then start too early and fail their first calls. An optional health URL makes ready mean the service actually answers.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 A service can set an optional health path or URL in .devx.json overrides
- [ ] #2 With one set, the service becomes ready only once the URL answers with a 2xx status
- [ ] #3 Dependents wait for that ready, and the existing ready timeout still applies
- [ ] #4 Services without a health URL behave as they do now
- [ ] #5 Tests cover a service that opens its port before its health URL answers
<!-- AC:END -->
