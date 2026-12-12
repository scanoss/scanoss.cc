# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.0.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [0.14.0] 2026-12-03
### Changed
- Scanning runs in-process with the SCANOSS Go SDK (`scanoss.go`) and no longer requires Python or `scanoss-py`
- Component search, license and file contents requests use the SCANOSS v3 API
- Scan results are written in the v3 inventory format; legacy `results.json` files still open
- Default API URL is `https://api.scanoss.com`
- An OSSKB API URL (`api.osskb.org`) is rejected with an error explaining how to configure a v3 URL and key; OSSKB does not serve the v3 API. Settings saved by earlier versions hold the old OSSKB default and need `scanoss-cc configure --apiUrl https://api.scanoss.com --key <key>`
### Removed
- Python and `scanoss-py` from CI; integration tests scan with the Go SDK
- Scan flags that only applied to `scanoss-py`: WFP, stdin and files scan modes, dependency scanning, `--identify`, `--ignore`, `--format`, `--flags`, `--post-size`, `--trace`, `--quiet`. Supported flags: `--output`, `--threads`, `--timeout`, `--retry`, `--settings`, `--skip-settings-file`, `--debug`
### Security
- Upgraded `golang.org/x/crypto` to v0.53.0, `golang.org/x/net` to v0.56.0, `github.com/go-git/go-git/v5` to v5.19.2 and `github.com/labstack/echo/v4` to v4.15.3 to fix open Dependabot security advisories

## [0.13.3] 2026-06-10
### Fixed
- Fixed bug where undoing a single include reverted all completed files to pending after opening a folder at runtime

## [0.13.2] 2026-05-21
### Added
- Added support for env variables (`SCANOSS_SCAN_URL`, `SCANOSS_API_KEY`)

## [0.13.1] 2026-05-20
### Fixed
- Fixed bug where --input is overridden when --scan-root is not set
- Fixed Windows specific bug during configuration
### Changed
- Moved initial configuration outside of status bar

## [0.13.0] 2026-05-19
### Fixed
- Fixed bug where modal was skipped when including/dismissing files
### Changed
- Updated to golang 1.26 and Node 24 (including dependencies)
### Added
- Added separate shortcuts for actions

## [0.12.1] 2026-04-06
### Fixed
- Fixed API key header being set incorrectly in file content requests
- Changed decoration API prefix from `/api/v2` to `/v2`
- Fixed an issue reading decoration API response after the context was cancelled

### Added
- Acknowledgement field in decision dialogs (include, dismiss, replace) — saved in scanoss.json for SBOM export by downstream tools
- Tooltips on Comment and Acknowledgement fields explaining their purpose
- Automatic UTC timestamp (ISO 8601) saved with each BOM decision in scanoss.json

## [0.12.0] 2026-03-10
### Added
- Restore action: Undo a previous decision (include, dismiss, replace) on a completed result, returning it to the pending state
- Keyboard shortcut `U` to restore a file decision
- Add support for `file_snippet` settings in `scanoss.json`, including ranking, snippet hit/line thresholds, file extension handling, and header skipping options
- Add support for `exclude` entries in the scan settings BOM model
- Add ability to change default API URL during compilation: `make build DEFAULT_API_URL=api.something.else`

### Changed
- Allow component filters without requiring a `purl`, enabling path-only filter entries to be serialized cleanly

### Fixed
- Fix component replacement displaying incorrect purl and component name when the scanner pre-applies the replacement
- Fix the result view not scrolling into view when navigating with keyboard shortcuts
- Fix action bar buttons not being interactive on completed results that need to be re-evaluated

## [0.11.0] 2026-01-26
### Added
- Folder actions: Include, dismiss, replace, or skip all files within a folder in a single action
- Skip action: New option to skip files, folders, or components, deferring them for later review
- Keyboard shortcuts for actions — Quickly trigger actions without leaving the keyboard:
- I / D / R / S - Include, dismiss, replace, or skip the current file
- Alt + Shift + I / D / R / S — Include, dismiss, replace, or skip the parent folder of the selected file 
- Menubar integration: All file, folder, and component actions are accessible from the application menu

### Changed
- Replace Include, dismiss, replace dropdown menu with modal

### Fixed
- Keyboard shortcuts now work while viewing source code in the diff viewer
- After applying an action to a folder or component, the next unaffected file is now automatically selected
- Undo and redo now preserve the current file selection
- Folder actions now correctly apply to all detected components within the folder, not just the first one

## [0.10.0] 2026-01-07
### Fixed
- Fix View menu closure capturing loop variable by reference
- Fix menu bar Actions and File menu items not triggering UI actions
- Fix Ctrl+Enter dialog confirm using Wails event instead of browser keyboard shortcut
- Fix --quiet checkbox not working in Scan Options dialog

### Changed
- Remove `--no-wfp-output` flag as scanoss.py 1.43.0+ no longer generates WFP files during scan

## [0.9.9] 2025-11-18
### Added
- Filter dependency matches from results

## [0.9.8] 2025-11-18
### Fixed
- Fix menu options not working on Linux, fixes issue [#130](https://github.com/scanoss/scanoss.cc/issues/130)

## [0.9.7] 2025-11-14
### Fixed
- Add trailing new line when saving a .json file to comply with POSIX text file standards, fixes issue [#127](https://github.com/scanoss/scanoss.cc/issues/127)

## [0.9.6] 2025-11-11
### Changed
- Add `--no-wfp-output` flag to default scan options to disable WFP output

## [0.9.5] 2025-11-07
### Fixed
- Fix macOS postinstall script where it was not properly handling the `--scan-root` argument.

## [0.9.4] 2025-11-06
### Changed
- Modify `install-linux.sh` to handle webkit 4.0 and 4.1 depending on Ubuntu/Debian versions

## [0.9.3] 2025-11-05
### Added
- Add `build_webkit41` Makefile target for Ubuntu 24.04+ and Debian 13+ support
- Add Linux matrix builds for webkit 4.0 and 4.1 support in CI

### Fixed
- Fix Linux startup crash by making EditMenu macOS-only

### Changed
- Update README and INSTALLATION documentation for webkit 4.0/4.1 support

## [0.9.2] 2025-11-04
### Added
- Add uninstall instructions to `INSTALLATION.md`

### Fixed
- Fix installation scripts

## [0.9.1] 2025-11-04
### Fixed
- Fix installation scripts
- Fix .dmg installer

## [0.9.0] 2025-11-03
### Added
- Comprehensive installation guide (INSTALLATION.md) covering all platforms and distribution methods
- Automated installation scripts for all platforms:
  - Universal installer script (install.sh) with platform auto-detection
  - macOS-specific installation script (install-macos.sh)
  - Linux-specific installation script (install-linux.sh)
  - Windows PowerShell installation script (install-windows.ps1)
- Installation script features:
  - Automatic latest version download
  - SHA256 checksum verification for security
  - Automatic dependency installation (Linux)
  - PATH configuration
  - Desktop shortcuts and application entries creation
- Auto-update service with update notifications
- Update notification component in UI
- Semantic version validation
- GitHub release checksum verification

### Changed
- Standardized binary names across platforms
- Improved release workflow with enhanced distribution packaging
- Updated README with new installation instructions
- Updated macOS installation documentation (INSTALL_MACOS.md)

### Fixed
- Unit test mocks

## [0.8.1] 2025-10-06
### Fixed
- Remove `test` and `tests` from default skipped directories

## [0.8.0] 2025-10-01
### Added
- Add keyboard navigation support to tables
- Add capability to search online for component information when replacing a component

## [0.7.5] 2025-05-20
### Fixed
- Handle malformed JSON in results file

## [0.7.4] 2025-05-20
### Fixed
- Normalize paths when adding/removing skip patterns

## [0.7.3] 2025-05-01
### Fixed
- Fix splitting paths on Windows

## [0.7.1] 2025-04-28
### Fixed
- Disable pop-up warning message that appeared when launching the application from a graphical interface on Windows.


## [0.7.0] 2025-03-24

### Added
- Add abort scan button

## [0.6.5] 2025-03-21

### Added
- Add UI for modifying scanoss.json skip settings
- Add Settings menu

### Modified
- Improve scanning performance


## [0.6.4] 2025-03-18

### Fixed
- Fix search bar not resetting results
- Fix scan terminal output not showing output immediately
- Fix scan dialog size

## [0.6.3] 2025-03-12

### Fixed
- Fix windows build

## [0.6.2] 2025-03-12

### Fixed
- Fix windows build

## [0.6.1] 2025-02-19

### Fixed
- Fix scan dialog animation not working when clicking "Scan With Options"
- Fix path building when selecting scan root
- Fix scan dialog resetting to default values when opening

### Changed
- Use a single function to get all scan root derived paths in ScanDialog (results path, settings path, etc)

## [0.6.0] 2024-02-03

### Added
- Add sort options for results:
  - By path
  - By match percentage
- Add empty state for results
- Add scan root selector and info in top bar


### Fixed
- Improved diff viewer scrolling performance
- Show help command without running the process
- Check for several python default install locations when running scan command
- Set proper scan root when executing the app from symlink

### Changed
- Use same color for left and right code viewers
- "Scan With Options" improvements
  - Add advanced options input
  - Do not allow to manually select output path
  - Show boolean options as checkboxes
  - Hide console output when no lines are available
  - Create .scanoss directory if it does not exist

### Removed
- Remove "Scan Current Directory" menu option

## [0.5.0] - 2024-01-24
### Added
- Initial open source release
- React-based frontend for diff viewer
- Go backend with scanning capabilities
- Component and license management
- Decision saving and loading from SCANOSS settings file
- File scanning and result filtering
- Keyboard shortcuts support
- Terminal output viewer
- Configuration management through CLI


[0.5.0]: https://github.com/scanoss/scanoss.cc/compare/v0.4.0...v0.5.0
[0.6.0]: https://github.com/scanoss/scanoss.cc/compare/v0.5.0...v0.6.0
[0.6.1]: https://github.com/scanoss/scanoss.cc/compare/v0.6.0...v0.6.1
[0.6.2]: https://github.com/scanoss/scanoss.cc/compare/v0.6.1...v0.6.2
[0.6.3]: https://github.com/scanoss/scanoss.cc/compare/v0.6.2...v0.6.3
[0.6.4]: https://github.com/scanoss/scanoss.cc/compare/v0.6.3...v0.6.4
[0.6.5]: https://github.com/scanoss/scanoss.cc/compare/v0.6.4...v0.6.5
[0.7.0]: https://github.com/scanoss/scanoss.cc/compare/v0.6.5...v0.7.0
[0.7.1]: https://github.com/scanoss/scanoss.cc/compare/v0.7.0...v0.7.1
[0.7.2]: https://github.com/scanoss/scanoss.cc/compare/v0.7.0...v0.7.2
[0.7.3]: https://github.com/scanoss/scanoss.cc/compare/v0.7.2...v0.7.3
[0.7.4]: https://github.com/scanoss/scanoss.cc/compare/v0.7.3...v0.7.4
[0.7.5]: https://github.com/scanoss/scanoss.cc/compare/v0.7.4...v0.7.5
[0.7.6]: https://github.com/scanoss/scanoss.cc/compare/v0.7.5...v0.7.6
[0.8.0]: https://github.com/scanoss/scanoss.cc/compare/v0.7.6...v0.8.0
[0.8.1]: https://github.com/scanoss/scanoss.cc/compare/v0.8.0...v0.8.1
[0.9.0]: https://github.com/scanoss/scanoss.cc/compare/v0.8.1...v0.9.0
[0.9.1]: https://github.com/scanoss/scanoss.cc/compare/v0.9.0...v0.9.1
[0.9.2]: https://github.com/scanoss/scanoss.cc/compare/v0.9.1...v0.9.2
[0.9.3]: https://github.com/scanoss/scanoss.cc/compare/v0.9.2...v0.9.3
[0.9.4]: https://github.com/scanoss/scanoss.cc/compare/v0.9.3...v0.9.4
[0.9.5]: https://github.com/scanoss/scanoss.cc/compare/v0.9.4...v0.9.5
[0.9.6]: https://github.com/scanoss/scanoss.cc/compare/v0.9.5...v0.9.6
[0.9.7]: https://github.com/scanoss/scanoss.cc/compare/v0.9.6...v0.9.7
[0.9.8]: https://github.com/scanoss/scanoss.cc/compare/v0.9.7...v0.9.8
[0.9.9]: https://github.com/scanoss/scanoss.cc/compare/v0.9.8...v0.9.9
[0.10.0]: https://github.com/scanoss/scanoss.cc/compare/v0.9.9...v0.10.0
[0.11.0]: https://github.com/scanoss/scanoss.cc/compare/v0.10.0...v0.11.0
[0.12.0]: https://github.com/scanoss/scanoss.cc/compare/v0.11.0...v0.12.0
[0.12.1]: https://github.com/scanoss/scanoss.cc/compare/v0.12.0...v0.12.1
[0.13.0]: https://github.com/scanoss/scanoss.cc/compare/v0.12.1...v0.13.0
[0.13.1]: https://github.com/scanoss/scanoss.cc/compare/v0.13.0...v0.13.1
[0.13.2]: https://github.com/scanoss/scanoss.cc/compare/v0.13.1...v0.13.2
[0.13.3]: https://github.com/scanoss/scanoss.cc/compare/v0.13.2...v0.13.3
[0.14.0]: https://github.com/scanoss/scanoss.cc/compare/v0.13.3...v0.14.0
