---
id: TASK-16
title: 'One rule per menu: m for the selection, comma for settings'
status: Done
assignee:
  - '@claude'
created_date: '2026-11-28T08:20:40Z'
updated_date: '2026-11-28T08:23:22Z'
labels: []
dependencies: []
ordinal: 20000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Options were split confusingly between m and v: hiding a service was in m but showing hidden ones in v; v mixed list layout, log display and lane's own behaviour; m held a preset action unrelated to the selection; log settings were scattered (wrap only in v, level only on e); and menu letters clashed with main-screen keys (t sort in v but line times outside, w watch in m but wrap in v). v also sat next to V (select lines), which vim users expect to be selection too. Decided with the user: m is only about the selected row, comma opens Settings in sections, and v joins V for selecting lines.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 m shows only the selected row's options, under headings: Service (dotnet watch, hidden) and Presets (add, remove), or rename and delete for a preset
- [x] #2 comma opens Settings with sections List (group, sort, running only, show hidden), Logs (level, wrap, line times, combined) and lane (notifications, restore last session, new preset from everything running)
- [x] #3 Settings letters match the main-screen keys where both exist (e, t, c) and no letter means two things across the menus
- [x] #4 v and V both start a line selection; the help, footer, palette (Settings: …), notices and empty states use the new keys
- [x] #5 Tests cover the new menus and keys; go test passes
<!-- AC:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
m now offers only the selected row's options under headings: Service (dotnet watch, hidden) and Presets (add, remove), or Preset (rename, delete). Comma opens Settings with List (b group, s sort, u running only, . show hidden), Logs (e level, l wrap, t line times, c combined) and lane (o notifications, a restore last session, n new preset from everything running). e, t and c are the same letters as on the main screen and share their code (cycleLevel, toggleTimestamps, toggleCombined); a test checks no letter means two things across the menus. v now starts a line selection like V. Menus draw section headings and still map clicks to entries. The palette lists Settings: … entries in place of View: … and the duplicate level/combined/new-preset commands; notices, empty states and help use the new keys. Tests updated and added; go test passes.
<!-- SECTION:FINAL_SUMMARY:END -->
