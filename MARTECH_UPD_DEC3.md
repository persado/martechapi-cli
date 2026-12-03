# Martech CLI update plan, 2026-12-03

Dated plan. Code baseline: martechapi-cli `32fb753` (0.1.5). API baseline: production pmcp 0.80.172, commit `993e26`, spec date 2026-12-02. Gap analysis: [doc/PROD_API_GAP_PLAN_2026-12-03.md](doc/PROD_API_GAP_PLAN_2026-12-03.md).

The CLI calls 9 of the 22 production operations outside "Developer keys" and `/version`. This plan brings it to 22 in five phases, ordered by return on effort. Phase 1 changes only existing commands and unblocks the rest. Phases 2 to 4 add the asset lifecycle, compliance and creation from a brief. Phase 5 (emotions) is independent and can run in parallel with any other phase.

## 1. Constraints for every landing

Each work item below is one landing on `develop`: one branch, one PR, one patch bump. AGENTS.md rules apply:

- Rule 8: the patch version is incremented in `src/pkg/version/version.go`. Rule 6: a matching `CHANGELOG.md` section is added.
- Rule 5: every changed source file in `src/pkg/cli/` and `src/pkg/api/` has its paired `_test.go` updated.
- Rule 11: new API commands follow the `score.go` shape (`--file`, flag overrides, `finalize`, `-e/--edit` template, tabwriter output, `-o json` unchanged).
- Rule 13: local validation mirrors the production spec. Rule 14: bounded I/O. Rule 15: shared helpers live in `common.go`.
- Gates: `make test-race`, `make vuln` (Rule 10) and `make ci` on push.
- Rule 16: one staging run per changed command. Then one production run per changed command with key `pdmyun4a7hbd` (account 1777, file `~/.persado/prod-api.key`); units on 1777 are approved (D2, 2026-12-03). Keep runs to the smallest request: one variant, one asset, free sample requests where they exist.
- Docs: `USER_MANUAL.md` gets a section per new command; `doc/architecture.md` changes only when the job result decoding changes (item 3.1).

Effort: S is a field set or one small command plus tests, about half a day. M is a new command with its request model, validation and `--edit` template, one to two days. These are estimates.

## 2. Phases and dependencies

| Phase | Items | Depends on | Effort |
|---|---|---|---|
| 1. Existing commands | 1.1 asset fields, 1.2 `--pii-check` and credit headers, 1.3 brand-fit removal, 1.4 word attribution | none | 4 × S |
| 2. Asset lifecycle | 2.1 `asset delete`, 2.2 `asset update`, 2.3 `asset bucket` | 1.1 | 3 × S |
| 3. Compliance | 3.1 job result by kind, 3.2 `compliance creative`, 3.3 `compliance` | 1.1, 1.2 | S + 2 × M |
| 4. Create | 4.1 `create` | 3.1, 1.2 | M |
| 5. Emotions | 5.1 `emotions list`, 5.2 `emotions detect`, 5.3 `emotions score` | 1.2 | S + M |

Table 1. Phases. Items 3.1 and 1.2 are the only shared prerequisites across phases.

Phases 2, 3 and 5 can run in parallel once phase 1 has landed. Phase 4 waits for 3.1. Two PRs in flight follow Rule 8: the second to merge rebases and takes the next patch number.

## 3. Phase 1: existing commands

### 1.1 Asset bucket, path and visibility

- `api/models.go`: add `Path`, `Bucket`, `Visibility` to `AssetMetadata`. Add `Path`, `Bucket`, `Visibility`, `Permalink *string` to `Asset` and `AssetURL`.
- `api/endpoints.go`: `ListAssets` gains `bucket` and `folder` query parameters.
- `api/validate.go`: `bucket` matches `^[a-z0-9][a-z0-9_-]{0,62}$`; `path` is at most 512 characters; `visibility` is `public` or `private`, never empty.
- `cli/asset_create.go`: flags `--bucket`, `--path`, `--visibility`. When the uploaded file name is a relative path (`briefs/q4.pdf`), send it as `path` and its base name as `filename`. Absolute and `..` paths keep the base-name rule of Rule 14.
- `cli/asset_list.go`: flags `--bucket`, `--folder`; add `Bucket`, `Path`, `Visibility` columns.
- `cli/asset_get.go`: show `Bucket`, `Path`, `Visibility`, `Permalink` (`-` when null).
- `cli/asset_download.go`: no change; `X-Asset-*` headers are not needed.
- Tests: validation table for bucket, path and visibility; upload with a relative path; list query string; 404 on an unknown bucket.
- Verify: staging upload to a bucket and path, then `asset list --bucket`; production `asset list`.

### 1.2 Personal-data check, credit headers, sample notice

- `api/models.go`: `PIICheck bool` with `json:"piiCheck,omitempty"` on `ScoreRequest`, `OptimizeRequest`, `PerformanceRequest`, `UpliftRequest`. Add `Notice *Notice` to `PerformanceResponse`.
- `cli/common.go`: one helper that registers `--pii-check`, applied only when the flag is set (Rule 11). A second helper prints `Credits charged N, remaining M` on stderr when the response carries `X-PMDK-Credits-Charged` or `X-PMDK-Credits-Remaining`.
- `api/endpoints.go`: `Response[T]` carries only `Status`, `Raw` and `Value`; add `Header http.Header`, filled in `call`.
- `--edit` templates of the four commands list `piiCheck`.
- Tests: flag sets the field and is omitted otherwise; headers printed to stderr only; `sample_content` notice printed.
- Verify: staging `score --pii-check` with harmless copy.

### 1.3 Brand fit removal

Maintainer decision D1 (2026-12-03): remove. This is a breaking change to `optimize`, so it lands as a MINOR bump (Rule 8), `0.1.x` → `0.2.0`. Items landed after it continue from `0.2.0`.

- `cli/job.go` `variantTable`: drop the `Brand fit` column. The result's `Brand` line (account brand name) stays; the spec still returns `brand`.
- `cli/optimize.go`: remove `--brand-file`, `--style-set`, `--exclude`, `--brand-char-limit`, `applyBrand`, the brand part of the `--edit` template and the help sentence on brand options. Remove `mergeLimits` only if nothing else uses it.
- `api/models.go`: remove `Brand`, `OptimizeRequest.Brand`, `Variant.BrandAlignment`, `Variant.BrandRationale`. `api/validate.go`: remove the brand checks.
- Effect: `--file` is strict JSON, so a request file that still carries `brand` fails locally with an unknown-field error, as the production spec (`additionalProperties: false`) describes.
- Tests: delete the brand cases in `optimize_test.go` and `validate_test.go`; add one case that a `brand` key in `--file` is rejected.
- CHANGELOG under `Removed`; `USER_MANUAL.md` optimize section updated.

### 1.4 Word attribution

- `api/models.go`: `WordAttribution []WordAttribution` and `WordAttributionState string` on `Variant`.
- `cli/job.go`: under each variant table, one `Words` line per touchpoint, or the state (`none`, `unavailable`) when null.
- Tests: attribution present, null with each state.

## 4. Phase 2: asset lifecycle

### 2.1 `asset delete ID...`

- `api/endpoints.go`: `DeleteAsset(ctx, id)` → `POST /v1/asset/delete` `{"id"}`.
- `cli/asset_delete.go`: one or more ids. It continues past a not-found id and exits 1 if any delete failed. It stops at the first context cancellation (Rule 14). Output table `ID`, `Deleted`.
- Tests: success, unknown id, another owner's id (404), cancellation mid-batch.
- Also: replace the manual expiry of staging test assets in `REMAINING_WORK_2026-12-03.md` with `asset delete` in the smoke steps.

### 2.2 `asset update ID`

- `api/endpoints.go`: `UpdateAsset` → `POST /v1/asset/update`.
- `cli/asset_update.go`: `--bucket`, `--path`, `--visibility`; at least one is required (spec). Validation shared with 1.1. Prints the updated asset as `asset get` does.
- Tests: no flag given is a local error; each field alone; visibility change shows the permalink.

### 2.3 `asset bucket list|create|rename|delete`

- `api/models.go`: `Bucket`, `BucketList`.
- `api/endpoints.go`: four calls to `/v1/asset/buckets*`.
- `cli/asset_bucket.go` (parent) plus `asset_bucket_list.go`, `asset_bucket_create.go` (`--name`, optional `--key`), `asset_bucket_rename.go` (`KEY --name`), `asset_bucket_delete.go` (`KEY`).
- Error codes printed with a next step: `bucket_exists`, `bucket_limit_reached` (20 own buckets), `bucket_protected` (system buckets), `bucket_not_empty`.
- Tests per file; staging create, rename, delete of one bucket.

## 5. Phase 3: compliance

### 3.1 Job result by kind

- `api/models.go`: decode `Job.Result` as `json.RawMessage`, then into `Result`, `CreateResult` or `ComplianceCreativeResult` by `Job.Kind`. An unknown kind prints the raw JSON in text mode.
- `cli/job.go`: one renderer per kind. Score and optimize output is unchanged.
- `doc/architecture.md`: update the job section.
- Tests: one fixture per kind, plus an unknown kind.

### 3.2 `compliance creative`

- `api/models.go`: `ComplianceCreativeRequest`, `ComplianceCreativeResult`, `CreativeFinding`, `RecommendedDisclosure`, `ExtractedDisclosure`, `DetectedMetadata`, `ComplianceReminder`, `ComplianceDisclosure`.
- `api/validate.go`: `account.name` (at most 256 characters) and `account.country` (`US`, `GB`, `UK`, `FR`, `GR`) required. Enums for `communicationType` (12 values), `products` (18 values, at most 20), `minReportedTier` (`Low`, `Medium`, `High`). Disclosure `content` at most 10,000 characters, `url` at most 2,048. Empty strings are rejected (Rule 13).
- `cli/compliance.go` (parent) and `cli/compliance_creative.go`: `--asset ID`, or `--file PATH`, which uploads first through the 1.1 code. A local check accepts PNG, JPEG, WebP or PDF of at most 10 MiB before upload (pmcp SEN-37679). Other flags: `--account`, `--country`, `--channel`, `--communication-type`, `--product` (repeatable), `--disclosure-file`, `--min-tier`, `--pii-check`, `--file -` for a full JSON request, `-e/--edit`, `--no-wait`, `--timeout`.
- Batch: several `--file` arguments make one upload and one job each. The loop stops at cancellation and prints one summary row per file: `Filename`, `Asset`, `Job`, `Risk`, `Score`, `Findings`.
- Output: risk level and score, explanation, then a findings table, recommended disclosures and reminders.
- Cost: 2 run units per check (pmcp SEN-37679). The fixed `assetId` `sample-creative` returns a free sample job, so it is used for production verification.
- Tests: validation table, upload-then-check, `--no-wait`, sample asset, cancellation mid-batch.

### 3.3 `compliance` (text)

- `api/models.go`: `ComplianceRequest`, `ComplianceResponse`, `ComplianceFinding`, `FinePrint`. The account, product and disclosure models are shared with 3.2.
- `cli/compliance_text.go`, registered as `compliance text` (D3): synchronous, same shape as `performance`. Takes `--channel`, touchpoint flags or `--file`, plus the 3.2 account, product and disclosure flags and `--prescreened`.
- Cost: 1 run unit (pmcp SEN-37678). A free sample request (`EMAIL_SUBJECT_BODY` with the three sample touchpoints) is used for production verification.
- Tests: validation, 400 rejection keeps the unit (message only), 503 message.

## 6. Phase 4: create

### 4.1 `create`

- `api/models.go`: `CreateRequest`, `CreateBrief`, `CreateResult`, `CreateVariant`; `Catalogue.Limits.Create`.
- `api/validate.go`: `channel` and `brief.offer` required. `offer` is 1 to 2,000 characters, `numVariants` 1 to 15, `scores` a subset of `performance` and `compliance`. `campaignId` is at most 128 characters, `context` at most 30,000, `alwaysUse` at most 10 items. Production catalogue limits match these values (checked 2026-12-03).
- `cli/create.go`: `--offer` or `--offer-file`, `--channel`, `--account`, `--variants`, `--score` (repeatable), `--campaign-id`, `--context`, `--always-use`, `--char-limit`, `-e/--edit`, `--no-wait`, `--timeout`. Reuse the optimize helpers for context, always-use and character limits.
- `cli/catalogue.go`: show the create limits when present.
- Output: variants in rank order with `Rank`, `Performance`, `Compliance`, `Text`, plus the campaign id and any notice (`no_variants`, `generator_unavailable`, `below_target`).
- Tests: validation, job polling, empty result with a notice.
- Verify: staging, then one production run with `--variants 1` (D2).

## 7. Phase 5: emotions

### 5.1 `emotions list`

- `GET /v1/emotions`: taxonomy table (`Family`, `Emotion`, `Definition`). One read token, no run units.

### 5.2 `emotions detect`

- `POST /v1/emotions`: `--text` or `--file` (at most 2,000 characters), `--top-k` 1 to 15, `--threshold` 0 to 1, `--industry`, `--channel`, `--version` `v1` or `v2`, `--pii-check`. Output: table of emotion and score.

### 5.3 `emotions score`

- `POST /v1/emotions/score`: 1 to 10 messages (repeatable `--message`, or `--file`), `--industry` and `--channel` required. Output columns: `Text`, `Emotion score`, `Win rate`, `Coverage`, `Top emotion`, `Confidence`, with `-` for null. A `no_benchmark` notice is printed when every score is null.
- Files: `cli/emotions.go` (parent), `emotions_list.go`, `emotions_detect.go`, `emotions_score.go`, each with its test. Both POST routes have a free sample request (`sample_content`) for production verification.

## 8. Out of scope

- `/v1/devkeys/*` (Rule 11).
- `GET /v1/asset/file/{id}/{token}`: the public permalink needs no key; `asset get` prints it and any HTTP client downloads it.
- Region selection (`eapi`, `gapi`): `--base-url` already covers it. A `--region` flag is added only if the maintainer asks.

## 9. Decisions

| Id | Decision, 2026-12-03 | Applied in |
|---|---|---|
| D1 | Remove the brand flags and brand model | 1.3, released as 0.2.0 |
| D2 | Production runs that use units on account 1777 are allowed | Section 1, 4.1 |
| D3 | Text compliance command is `compliance text` | 3.3 |

## 10. Open questions and risks

| Item | Owner | Effect |
|---|---|---|
| pmcp does not serve the spec at `api.persado.com/api/openapi.json` (404) | pmcp team | The CLI team reads the spec from pmcp `main` at the deployed commit |
| The server keeps the brand weight in ranking | pmcp team | `optimize` and `create` order cannot be explained from the visible scores |
| Compliance for developer keys covers financial services in US and UK, and financial services or insurance in France (pmcp SEN-37549) | none | The CLI prints `not applicable` and does not treat it as an error |
