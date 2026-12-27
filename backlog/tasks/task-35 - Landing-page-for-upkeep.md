---
id: TASK-35
title: Landing page for upkeep
status: In Progress
assignee:
  - '@claude'
created_date: '2026-12-27T07:55:05Z'
updated_date: '2026-12-27T08:03:43Z'
labels: []
dependencies: []
references:
  - https://www.benfourie.com/oak/
ordinal: 39000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
The project card on benfourie.com links to the GitHub repo, so someone who has not heard of upkeep has to read a README to see what it does. Oak already has a page at benfourie.com/oak/; upkeep has none and benfourie.com/upkeep/ is a 404.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 website/ builds to a static page that works under the /upkeep/ base path
- [x] #2 The page shows upkeep running and gives install commands for Windows and for macOS and Linux that can be copied
- [x] #3 The page only describes features in the latest release
- [x] #4 The page is usable on a phone, by keyboard, in light and dark, and with reduced motion
- [ ] #5 A workflow builds the page on pull requests and publishes it from main
<!-- AC:END -->

## Implementation Plan

<!-- SECTION:PLAN:BEGIN -->
1. Static Astro page in website/, base /upkeep/, plain CSS.
2. Record demo/website.tape with the released version for the hero.
3. Sections: demo, install, repo files to services, background running, daily use, config.
4. Workflow that checks and builds on pull requests and deploys to GitHub Pages from main.
5. Check the build in a browser: phone and desktop, light and dark, keyboard, reduced motion.
<!-- SECTION:PLAN:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
Built and type-checked. Checked in Chrome at 1360, 820 and 375 px, light and dark: no overflow, no failed requests, copy buttons work, every control reachable by Tab, video does not autoplay with reduced motion. The video was recorded with v0.8.0. Dockerfile services and starting a whole compose file are left off until they are released.
AC 5 waits for a push: the workflow is written but has not run, and Pages must be set to deploy from GitHub Actions first.
<!-- SECTION:NOTES:END -->
