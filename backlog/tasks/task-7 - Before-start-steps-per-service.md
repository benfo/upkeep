---
id: TASK-7
title: Before-start steps per service
status: To Do
assignee: []
created_date: '2026-11-27T16:11:08Z'
labels:
  - runner
dependencies: []
ordinal: 7000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Some services need a one-off step, such as database migrations, to succeed before they start. Procfile projects chain it with `&&`, which hides the step in the command and gives no clear failure when it breaks.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 A service can list commands in .devx.json that run before it starts
- [ ] #2 Their output appears in the service's logs
- [ ] #3 If a step fails, the service is not started and shows why
- [ ] #4 Tests cover a passing and a failing step
<!-- AC:END -->
