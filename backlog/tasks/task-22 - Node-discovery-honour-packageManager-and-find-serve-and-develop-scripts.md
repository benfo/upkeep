---
id: TASK-22
title: 'Node discovery: honour packageManager and find serve and develop scripts'
status: Done
assignee:
  - '@claude'
created_date: '2026-12-08T15:34:29Z'
updated_date: '2026-12-08T15:42:38Z'
labels:
  - discovery
dependencies: []
ordinal: 26000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Node discovery picks the package manager only from the nearest lockfile, so a pnpm, yarn or bun project whose lockfile is missing or not listed runs under npm even when package.json names its manager in the packageManager field. It also only treats a package as a service when it has a dev or start script, so packages run with serve (Vue CLI, Angular, static servers) or develop (Gatsby, Strapi) are not found and need a custom entry.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 A package runs with the manager named in the packageManager field of its own package.json or the nearest one above it, with any version or hash after the name ignored
- [x] #2 The nearest folder at or above the package that names a manager decides; in one folder the packageManager field wins over a lockfile; a field naming an unknown manager is ignored
- [x] #3 A package with no dev or start script is found by its serve script, then its develop script; dev and start keep their preference
- [x] #4 The README says which scripts make a package a service; tests cover the field, its precedence and the new scripts; go test passes
<!-- AC:END -->

## Implementation Plan

<!-- SECTION:PLAN:BEGIN -->
1. node.go: read every package.json first, in parallel, keeping each folder's packageManager name (text before @, only npm, pnpm, yarn or bun).
2. packageManager walks up from the package's folder: at each folder the field, then a lockfile; npm when nothing names one.
3. scripts list becomes dev, start, serve, develop.
4. Tests for the field, its precedence over a lockfile in one folder, nearest folder winning, unknown names, and serve and develop.
5. README: name the scripts under What it finds.
<!-- SECTION:PLAN:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
Node discovery now reads every package.json before making apps, so a package can take the manager named by a manifest above it. packageManager walks up from the package: at each folder the field (name before @, only npm, pnpm, yarn, bun), then a lockfile; npm when nothing names one. Run scripts are dev, start, serve, develop in that order; watch is left out because it is usually a build or test watcher. README and the empty-list text name the scripts. go test ./... passes.
<!-- SECTION:NOTES:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
Node packages now run with the manager named in a packageManager field, their own or the nearest above them, before falling back to a lockfile and then npm; the nearest folder that names one decides, and in one folder the field wins. A package with no dev or start script is found by serve, then develop. watch was left out because it is usually a build or test watcher, so those packages still need a custom entry. README and the empty-list text name the scripts. Covered by two new discovery tests; go test ./... passes. Not tried against a real repo.
<!-- SECTION:FINAL_SUMMARY:END -->
