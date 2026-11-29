---
id: TASK-13
title: Empty states for the list and logs
status: Done
assignee:
  - '@claude'
created_date: '2026-11-28T07:01:49Z'
updated_date: '2026-11-28T07:02:50Z'
labels: []
dependencies: []
ordinal: 17000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
With running-only on and nothing running, the service list is blank with no hint why or how to get services back; the same happens for a filter with no matches, all services hidden, or a repo where devx found nothing. The log pane is similarly blank before a service prints anything.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 An empty service list says why (nothing running, filter matches nothing, all hidden, nothing found) and the key that fills it
- [x] #2 An empty log pane says why (nothing selected, not started, no output yet, level hides everything, combined view empty) and what to do
- [x] #3 Tests cover each case
<!-- AC:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
Added empty states (internal/tui/empty.go). The service list explains running-only with nothing running (v then u, or : to start one), a filter with no matches (esc), every service hidden (v then .) and a repo with nothing found (what devx looks for, and custom entries). The log pane explains nothing selected, not started (s or enter), waiting for output, a level that hides everything (e) and an empty combined view (c). Text wraps to the pane. Covered by two model tests; all packages pass.
<!-- SECTION:FINAL_SUMMARY:END -->
