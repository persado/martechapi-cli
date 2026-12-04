# Changelog

All notable changes to this project are recorded here, in [Keep a Changelog](https://keepachangelog.com/en/1.1.0/) format. Versions follow [SemVer 2.0.0](https://semver.org/spec/v2.0.0.html); AGENTS.md Rule 8 sets when each part changes.

## [0.2.1] — 2026-12-04

### Changed

- **docs:** `REMAINING_WORK_2026-12-03.md` links each server finding to its Jira bug: SEN-37787 (paid runs ignore `account.name`), SEN-37794 (`/v1/performance` returns empty `resolvedLanguage` and `localeSource`) and SEN-37774 (create ranks not ordered by performance).

## [0.2.0] — 2026-12-03

Brings the CLI to the production API as of pmcp 0.80.172 (spec date 2026-12-02). Plan: `MARTECH_UPD_DEC3.md`.

### Added

- **asset:** `asset create` takes `--bucket`, `--path` (one file), `--folder` (several files) and `--visibility public|private`. A relative file path with directories, such as `campaigns/q4/brief.pdf`, is sent as the asset's `path`; an absolute path or one with `..` sends no path.
- **asset:** `asset list` takes `--bucket` and `--folder` (`--folder ""` lists the root folder). `asset list` and `asset get` show the bucket, path, visibility and, in `asset get`, the public permalink.
- **score, optimize, performance, uplift:** `--pii-check` asks the server to refuse copy that holds personal data (`piiCheck`). The `--edit` templates carry `piiCheck`.
- **score, optimize, performance, uplift:** when the key has a credit quota, the credits charged and remaining (`X-PMDK-Credits-Charged`, `X-PMDK-Credits-Remaining`) are printed on stderr.
- **job, score, optimize:** a `Words` table lists the words that raised (`+`) or lowered (`-`) each variant's score, with their strength, or why none are listed (`none`, `unavailable`).
- **performance:** a `notice` such as `sample_content` is printed.
- **asset:** `asset delete ID...` deletes assets (`POST /v1/asset/delete`). An id that is not found does not stop the others; the exit code is 1 if any delete failed.
- **asset:** `asset update ID` moves an asset with `--path` (`--path ""` for the root folder) and `--bucket`, or changes `--visibility` (`POST /v1/asset/update`).
- **asset:** `asset bucket list`, `create NAME [--key KEY]`, `rename KEY NAME` and `delete KEY` manage buckets (`/v1/asset/buckets`). The errors `bucket_exists`, `bucket_limit_reached`, `bucket_protected` and `bucket_not_empty` name the next step.
- **compliance:** `compliance text` checks one variant of text copy against the advertising rules of US, GB (or UK), FR or GR (`POST /v1/compliance`, synchronous, 1 run unit). Flags: `--country` (required), `-a`, `--industry`, `--language`, `-c`, `-v`, `--communication-type`, `--product`, `--disclosure`, `--prescreened`, `--pii-check`.
- **compliance:** `compliance creative ASSET_ID...` checks PNG, JPEG, WebP or PDF assets (`POST /v1/compliance/creative`, one job per asset, 2 run units each), with `--min-tier` and the flags of `compliance text`. `--upload FILE` (repeatable) checks the file's type and its size (at most 10 MiB) locally, uploads it, prints the new asset id on stderr and checks it. The upload flag is `--upload`, not `--file`, because `--file` is the JSON request on every API command. Several checks end with a summary table; with `-o json` they print as one JSON array. `sample-creative` runs the free sample.
- **emotions:** `emotions list` prints the emotion families and the definition and cues of each emotion (`GET /v1/emotions`, free). `emotions detect -t TEXT` returns the emotions found in one text with confidence, performance lift and win rate (`POST /v1/emotions`, 1 run unit), with `--top-k`, `--threshold`, `--industry`, `-c`, `--version` and `--pii-check`. `emotions score --industry I -c C -m MSG...` scores 1 to 10 messages for an industry and channel (`POST /v1/emotions/score`, 1 run unit); a score without a benchmark prints `-`. Both accept `--file` and `-e`; the sample texts shown in their help run free.
- **create:** `create` writes new variants for a channel from a brief (`POST /v1/create`, a job, 5 credits): `-c` (required), `-a`, `--offer` or `--offer-file`, `--variants` (1 to 15), `--score performance|compliance`, `--campaign-id`, `--context`, `--always-use`, `--char-limit`, `--async`, `--file` and `-e`. There is no `--pii-check`: the server always checks the brief. The output ranks the variants best first with one column per touchpoint. `catalogue --section limits` shows the create limits where the server has them.

### Changed

- **asset:** `asset create` stores the file's base name as `filename`; the directories go into `path`. Before, the relative path was the file name. The upload table's last column is `Location` (`bucket:path`).
- **job:** `job` renders `compliance_creative` jobs (risk, findings, recommended disclosures, copy read from the creative, regulations, reminders) and `create` jobs (variants by rank, one column per touchpoint). Before, a `create` job was read as a score result and printed scores without text.

### Removed

- **optimize:** `--brand-file`, `--style-set`, `--exclude` and `--brand-char-limit`, and the `brand` object of the request. The API no longer documents `brand` (pmcp SEN-37715). A `--file` request that still holds `brand` fails locally as an unknown field.
- **job, score, optimize:** the `Brand fit` column; the API no longer returns brand scores.

## [0.1.5] — 2026-11-18

### Added

- **release:** each release also publishes `persadomapicli-linux-arm64`, for 64-bit ARM Linux such as AWS Graviton. `install.sh` installs it on machines where `uname -m` prints `aarch64` or `arm64`.

## [0.1.4] — 2026-11-18

### Changed

- **docs:** the open work list is one file, `REMAINING_WORK_2026-11-18.md`, holding only open items; `REMAINING_WORK_2026-11-15.md` is removed.

## [0.1.3] — 2026-11-18

### Added

- **docs:** `USER_MANUAL.md` walks through every command with screenshots of real runs against the staging API; the README links to it.
- **score:** `score` scores 1 to 4 variants for predicted performance, brand fit and compliance risk (`POST /v1/score`). It waits for the job by default, or prints the job id with `--async`.
- **optimize:** `optimize` generates scored, ranked alternatives for one variant (`POST /v1/optimize`), with `--context`, `--always-use`, `--char-limit`, `--brand-file`, `--style-set`, `--exclude`, `--brand-char-limit`, `--assistant-id` and `--content-seeding`.
- **job:** `job JOB_ID` reads a score or optimize job and waits for it to finish. `--no-wait` prints it as it is, `--timeout` bounds the wait (default 15 minutes). A failed job is printed and the command exits 1.
- **performance, uplift:** `performance` predicts the performance of 1 to 10 variants. `uplift` projects the optimization potential and uplift of one variant, with `--category`.
- **catalogue, server-version:** `catalogue` lists channels, display channels, industries and limits, with `--section` to print one. `server-version` prints the API server's version, commit, build time, spec date and environment.
- **asset:** `asset create` (alias `upload`) uploads one or more files, `asset list` lists assets with `--limit`, `--cursor` and `--all`, `asset get` shows an asset's metadata and a one-hour download link, and `asset download` saves the file with `--out` and `--force`.
- **Requests:** every request command takes its input from flags, from `--file` (JSON, `-` for stdin) or both, and validates it locally before any network call.
- **Editor:** `-e/--edit` opens a built-in full-screen editor on a commented JSON template filled with the flags given. `Ctrl+S` validates and runs, `Esc` cancels, `Ctrl+R` resets, and the editor stays open until the request is valid. It needs an interactive terminal.
- **Authentication:** the API key comes from `--api-key`, `--api-key-file` or `PERSADO_API_KEY`, and the region from `--base-url` or `PERSADO_API_URL` (default `https://api.persado.com/api`).
- **Output:** `-o json` prints the server's JSON unchanged. `--lang` sets the language of localized text.
- **API client:** a request that gets `429 rate_limited` or `503` is resent up to 3 times, honoring `Retry-After` for at most 30 seconds per wait. API errors show the status, code, invalid fields and request id.
- **Docs:** README usage section, request-flow, editor and error-model sections in `doc/architecture.md`, and two new diagrams.

## [0.1.2] — 2026-11-15

### Added

- **Update check:** every run checks GitHub for a newer release in the background. If one exists, the tool prints the upgrade one-liner for the current OS on stderr before it exits, waiting at most 2 seconds for the check.
- **API banner:** commands that call the Martech API print `Persado Martech API <version>-<commit>` on stderr before they run.
- **Install:** `install.ps1` installs or upgrades the latest release on Windows x86-64 and ARM64 with `irm https://raw.githubusercontent.com/persado/martechapi-cli/main/install.ps1 | iex`, without administrator rights.

### Changed

- **version:** the output now starts with `Persado Martech API`, for example `Persado Martech API 0.1.2 (commit fed3a10, built 2026-11-15T09:53:19Z)`.

## [0.1.1] — 2026-11-15

### Added

- **Install:** `install.sh` installs the latest release on macOS (Apple silicon) and Linux (x86-64) with one `curl | bash` command. It verifies the SHA-256 checksum, clears the macOS quarantine attribute, and installs to `/usr/local/bin` after asking for confirmation when sudo is needed, or to `~/.local/bin` without sudo. The README opens with it as the Quickstart.

## [0.1.0] — 2026-11-15

### Added

- **Docs:** README instructions for downloading the release binaries, verifying them, and running them on macOS (quarantine removal), Linux and Windows (SmartScreen, `Path`).
- **CLI:** `persadomapicli` binary built on cobra, with a `version` command that prints the version, the commit and the UTC build time.
- **Build:** root `Makefile` driving build, test, coverage, vet, format, lint and govulncheck. `make build` produces a static `CGO_ENABLED=0` binary at `src/bin/persadomapicli`.

### DevOps / CI

- **CI:** GitHub Actions workflow `ci` runs `make ci` on pushes and pull requests to `develop` and `main`, with the Go version read from `src/go.mod`.
- **Releases:** GitHub Actions workflow `release` publishes release `vX.Y.Z` on every merge into `main`, with binaries for Windows x86-64 and ARM64, Linux x86-64 and macOS Apple silicon, plus `SHA256SUMS`. `make dist` builds the same binaries locally.
- **Hooks:** `make hooks` installs a pre-commit hook that runs `make vuln` and a pre-push hook that runs `make ci`.
