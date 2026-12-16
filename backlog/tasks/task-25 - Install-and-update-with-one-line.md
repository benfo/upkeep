---
id: TASK-25
title: Install and update with one line
status: Done
assignee:
  - '@claude'
created_date: '2026-12-15T16:10:25Z'
updated_date: '2026-12-15T16:20:06Z'
labels:
  - release
dependencies: []
ordinal: 29000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Installing on Windows means pasting four PowerShell lines, one of which must be left out when updating or PATH gets a duplicate entry. On macOS and Linux the reader has to pick the right archive name and needs sudo. Nothing checks the download against the published checksums.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 One PowerShell line installs or updates upkeep on Windows for the current user, picking amd64 or arm64, and adds the folder to the user PATH only once
- [x] #2 One shell line installs or updates upkeep on macOS and Linux, picking the build for the machine, without needing sudo when the default folder is not writable
- [x] #3 Both scripts refuse to install an archive whose SHA-256 does not match checksums.txt of the release
- [x] #4 Both scripts were run against the published release and the installed up reports its version
- [x] #5 README install section uses the scripts and still says how to install by hand
<!-- AC:END -->

## Implementation Plan

<!-- SECTION:PLAN:BEGIN -->
1. install.ps1 and install.sh at the repo root, fetched from raw.githubusercontent.com. 2. Both download the archive and checksums.txt from releases/latest/download (or a version in UPKEEP_VERSION), verify, and put up in UPKEEP_INSTALL_DIR or the default folder. 3. Run each against v0.5.0 into a scratch folder. 4. Rewrite the README install section.
<!-- SECTION:PLAN:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
install.ps1 uses .NET for hashing and unzipping because Get-FileHash failed to load in Windows PowerShell 5.1 started from another shell. UPKEEP_NO_MODIFY_PATH=1 leaves PATH alone. .gitattributes keeps install.sh LF.
<!-- SECTION:NOTES:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
Added install.ps1 and install.sh at the repo root and rewrote the README install section around them. Verified against releases v0.5.0 and v0.4.0: install.ps1 under PowerShell 7 and Windows PowerShell 5.1 (piped to iex and as a file), install.sh in WSL Ubuntu (chosen folder, default ~/.local/bin fallback, piped). A wrong checksum and a missing version both stop with an error and install nothing. Not run on macOS or on arm64. The one-liners fetch the scripts from main, so they work once this is pushed.
<!-- SECTION:FINAL_SUMMARY:END -->
