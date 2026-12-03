# scanoss-api-v3-sdk-scanning

**Objective.** Code Compare talks to the SCANOSS v3 API and scans in-process with the Go SDK (`github.com/scanoss/scanoss.go`, the library behind `scanoss-cli`) instead of shelling out to `scanoss-py`.

**Problem.** Scanning needs Python plus `scanoss-py` on the user's machine. The three API calls (component search, licenses by purl, file contents) hit v2 paths. The v3 scan output (`scanoss-cli scan -o`, raw inventory schema 2.1) is component-centric, so the current results reader, which expects the legacy `map[path][]match`, cannot open it.

**Why.** scanoss-py is no longer needed. v3 is the supported API and the SDK already batches WFP uploads, applies scanoss.json, and retries.

**Scope.**
- Results reader accepts the raw v3 inventory and keeps reading legacy results.json.
- Component search, licenses, file contents go through the SDK v3 client.
- Scan service runs `scanpipeline.Run` in-process and writes the raw v3 document. Python impl deleted.
- Default API URL becomes `https://api.scanoss.com` (SDK is not compatible with OSSKB.org).

**Out of scope.** Dependency scanning, `--identify/--ignore` SBOM files, WFP/stdin/files scan modes.

**Constraints.** Go 1.26+. Frontend keeps its event names (`commandOutput`, `commandError`, `scanComplete`, `scanFailed`, `scanAborted`). Keep the `ScanArguments` table as the single source of supported scan flags.

**TDD.** off (no project/session config; source: default). Runner: `go test ./...` (root package needs `frontend/dist` to exist; create an empty placeholder locally, never commit it).

**RDD.** off (`gentle-ai review mode status`: decided by default). Delivery: disabled/unmanaged, work-unit commits only; push and PR are the user's call.

**Delivery forecast.** ~900 authored lines across tasks. Strategy: ask-on-risk; no PR is created by the agent, so slicing is deferred to the user.

## Tasks

- [x] T1. Add SDK dependency, `internal/scanossclient` (client from config, URL normalisation), default URL to api.scanoss.com.
- [x] T2. Results reader: detect raw v3 inventory, convert to `[]entities.Result` (pure function, table tests); legacy path untouched.
- [x] T3. API service and file repository on SDK v3 (search, licenses, file contents), mapped onto existing DTOs.
- [x] T4. Scan service on `scanpipeline.Run`: args parsed via the `ScanArguments` table, progress → events, abort via context; delete Python impl; wire main.go, cmd/scan.go, frontend binding.
- [x] T5. Docs (README, CHANGELOG) and end-to-end verification (`go vet`, `go test`, `wails build` or `go build`, frontend typecheck).
- [x] T6. Reject OSSKB API URLs with an actionable error (scan, search, licenses, file contents, configure). Added after review: OSSKB does not serve v3.
- [x] T7. Remove Python from CI; replace the deleted scanoss-py integration test with an SDK scan test. Added after review: drop the dependency completely.
- [x] T8. Open the PR with evidence (CLI output, GUI screenshots). User asked for one PR.

## Acceptance

- A raw v3 document written by `scanoss-cli scan -o` opens in Code Compare with file and snippet matches, line highlights, purls, licenses.
- A legacy results.json still opens.
- No reference to `scanoss-py` or `/v2/` remains in Go or TS sources.
- Scan from the dialog and from `scanoss-cc scan` produces a v3 results file without Python installed.

## Progress

- T1 commit 0362144. `go test ./internal/scanossclient/` ok (TestNormalizeAPIURL).
- T2 commit 7294966. `go test ./backend/repository/...` ok (TestIsRawInventory, TestResultsFromInventory*, TestParseScanResults). v3 `declared` license maps to legacy `component_declared` so license ordering keeps working.
- T3 commit 33381cd. Staged tree built and passed `go test -tags=unit ./...` in an isolated worktree before commit.
- T4 commit 0df3f06. `go build`, `go vet -tags=unit`, `go test -tags=unit ./...` ok; frontend `tsc --noEmit` ok. Real binary scanned a 2-file project against a fake v3 server (POST /v3/wfp/scan, GET poll, POST /v3/licenses) and wrote a v3 2.1 document; `parseRawInventory` reads it back to snippet `src/inflate.c` 2-6 / file `src/zutil.h`, purl pkg:github/madler/zlib, license Zlib.
- T5: README scan section and CHANGELOG. README examples previously used `scan --input/--key/--apiurl`, which the scan subcommand never had; corrected.
- Not verified: `wails build` (no Wails CLI run), a scan against the live api.scanoss.com (needs a key), the scan dialog in the running desktop app.
- Remaining `scanoss-py` mentions are comments describing the legacy results format the reader still accepts.

- T6 commit 818d1e9: `TestValidateAPIURL`, `TestScanRejectsOSSKBBeforeKeyCheck`, API service OSSKB subtest ok. Real binary: `configure --apiUrl https://api.osskb.org` and `scan` with an OSSKB URL exit 1 with the message. Settings saved by earlier versions hold the old OSSKB default, so upgraded users hit this error until they configure a key.
- T7 commit f251cbd: actionlint ok; `TestScanAgainstLiveAPI` skips without a key and passes against the fake v3 server. Not run against live api.scanoss.com.
- T8 evidence: Wails dev build (`-tags dev,webkit2_41`) in Docker under Xvfb, driven through the dev server on :34115. Screenshots: snippet match with lines 2-6 highlighted and remote contents from /v3/file-contents, file match, scan dialog scan, OSSKB error in the remote panel and in the scan dialog.
- Open question for the user: multi-candidate matches (match_index > 0) are kept in `Result.Matches` but the side-by-side shows only `Matches[0]`, as it did for scanoss-py results.

## Next step

User reviews the PR; decide whether to add a candidate switcher for secondary matches.
