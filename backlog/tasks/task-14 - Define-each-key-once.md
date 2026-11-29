---
id: TASK-14
title: Define each key once
status: Done
assignee:
  - '@claude'
created_date: '2026-11-28T07:13:21Z'
updated_date: '2026-11-28T07:16:25Z'
labels: []
dependencies: []
ordinal: 18000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Key handling (input.go, actions.go), the help screen and the footer are three separate lists, so a key can change in one place and not the others. Upcoming tasks add keys, so the keys should be defined once, with their help, and the help screen and footer built from those definitions.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Each main-screen key is defined once with its help text, and both handling and help read that definition
- [x] #2 The help screen and footer are generated from the definitions and look as before
- [x] #3 Tests check the help still fits 80x24, no key is bound twice, and every main-screen command shows in the help
<!-- AC:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
Main-screen keys are now bindings in internal/tui/keys.go: their key names, help label and description, and footer wording. The main-screen handlers (mainKey, navigate, command, palette and match keys) switch on the bindings; the palette's key-backed commands run them too. The help screen and footer are built from the bindings, and a check against the previous hand-written text showed all 20 help rows identical. Tests: no key bound twice, every binding shown in the help or footer, footer and joined help rows as before. Keys inside overlays, prompts and text fields stay with their modes, which describe them in their own footers.
<!-- SECTION:FINAL_SUMMARY:END -->
