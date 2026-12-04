# Production API gap and exposure plan, 2026-12-03

Dated plan. Code baseline: martechapi-cli `32fb753` (0.1.5). API baseline: production pmcp 0.80.172, commit `993e26`.

The CLI works against production unchanged, but it calls 9 of the 22 operations outside "Developer keys" and `/version` and misses fields added since 2026-11-18. The recommended order starts with small fixes to the asset commands the CLI already has, then adds asset delete and update, then image and PDF compliance, which builds on asset upload and job polling.

## 1. Source of the production spec

`https://api.persado.com/api/openapi.json` answers 404, as do `/api/v1/openapi.json`, `/openapi.json` and the staging equivalent. `GET https://api.persado.com/api/version` reports version `0.80.172`, commit `993e26`, spec date `2026-12-02`, environment `prod-eks01`. That commit is pmcp `origin/main` HEAD, so this plan uses `apidocs/v1/refs/persado-api.json` at `993e2668` as the production spec. The CLI baseline is the same file at pmcp `30d40234` (2026-11-17), the last change before CLI PR #3 merged on 2026-11-18.

## 2. Coverage of production operations

The "Developer keys" operations (3) and `GET /version` are excluded from the count. `/v1/devkeys/*` is out of scope (AGENTS.md Rule 11), and `server-version` already covers `/version`.

| Area | Production operations | CLI command | Status |
|---|---|---|---|
| Runs | `POST /v1/score`, `/v1/optimize`, `/v1/performance`, `/v1/uplift` | `score`, `optimize`, `performance`, `uplift` | Covered, fields missing (section 3) |
| Runs | `POST /v1/create` | none | Missing |
| Runs | `POST /v1/compliance`, `/v1/compliance/creative` | none | Missing |
| Jobs | `GET /v1/jobs/{id}` | `job` | Covered; kinds `create` and `compliance_creative` are not rendered |
| Catalogue | `GET /v1/catalogue` | `catalogue` | Covered; `limits.create` not shown |
| Assets | `GET /v1/asset/list`, `POST /v1/asset/create`, `GET /v1/asset/retrieve` | `asset list`, `asset create`, `asset get`, `asset download` | Covered, fields missing (section 3) |
| Assets | `POST /v1/asset/update`, `/v1/asset/delete` | none | Missing |
| Assets | `GET /v1/asset/buckets`, `POST /v1/asset/buckets/create`, `/rename`, `/delete` | none | Missing |
| Assets | `GET /v1/asset/file/{id}/{token}` | none | Missing; the public permalink needs no key, so `curl` serves it |
| Emotions | `GET /v1/emotions`, `POST /v1/emotions`, `/v1/emotions/score` | none | Missing |

Table 1. Operations the production spec lists, against CLI commands at 0.1.5.

## 3. Differences on operations the CLI already calls

Local validation agrees with production on `Channel`, `DisplayChannel` and `Industry`: the enum sets are identical, so Rule 13 is not broken. No change below makes a current CLI request fail on production.

| Production change | Effect on the CLI today |
|---|---|
| `Asset` and `AssetURL` gain `bucket`, `path`, `visibility` and `permalink`, all required | Decoded and discarded; `asset list` and `asset get` do not show them |
| `AssetCreateMetadata` gains `bucket`, `path` and `visibility` | `asset create` cannot place a file in a bucket or folder, or make it public |
| `GET /v1/asset/list` gains `bucket` and `folder` query parameters | `asset list` always lists the `default` bucket, all folders |
| `piiCheck` (default false) on score, optimize, performance and uplift requests | No flag to turn the personal-data check on |
| `brandAlignment`, `brandBand`, `brandRationale` and `brandApplicable` removed from responses (pmcp SEN-37715) | The "Brand fit" column is always `-` |
| `brand` removed from the documented `OptimizeRequest`, still accepted by the server (pmcp CHANGELOG, SEN-37715) | `--brand-file`, `--style-set`, `--exclude` and `--brand-char-limit` drive an undocumented field. Ranking still uses the brand weight |
| `Variant` gains `wordAttribution` and `wordAttributionState` | Not shown |
| `Job.kind` gains `create` and `compliance_creative`; `Job.result` becomes one of three shapes | `job` decodes both into the score/optimize result. A `create` job prints ranks and scores without text; a `compliance_creative` job prints a header and no findings. `-o json` is complete |
| `X-PMDK-Credits-Charged` and `X-PMDK-Credits-Remaining` response headers on run operations | Not shown |
| `notice` `sample_content` on performance and uplift responses | Not modelled on `PerformanceResponse` |
| New error and job-error codes (`invalid_input` and others) | Printed as received; no change needed |

Table 2. Spec changes from 2026-11-17 to production on operations the CLI calls.

## 4. Plan, ordered by return on effort

Effort: S is one command file or a field set plus tests, about half a day; M is a new command with its own request model, validation and `--edit` template, one to two days. These are estimates, not measurements. Value follows the project's stated purpose, batch upload and processing of assets (AGENTS.md section 1).

| # | Work item | Effort | Why at this position |
|---|---|---|---|
| 1 | `asset create --bucket --path --visibility`; `asset list --bucket --folder`; show `bucket`, `path`, `visibility`, `permalink` in `asset list` and `asset get` | S | Existing commands, core use case. Sending a relative path as `path` gives batch uploads their folder layout and keeps Rule 14 (no absolute path, no `..`) |
| 2 | `asset delete ID...` and `asset update ID --bucket --path --visibility` | S | Users and the smoke tests can clean up assets. Corrects the open item that says the API has no delete |
| 3 | `--pii-check` on `score`, `optimize`, `performance`, `uplift`; credit headers on stderr; `sample_content` notice | S | One shared flag and one shared header print in `common.go` |
| 4 | Brand fit: drop the column, mark the four brand flags deprecated in help and CHANGELOG | S | Removes a column that is always empty. Removing the flags is the maintainer's decision |
| 5 | `compliance creative --asset ID` (and `--file PATH`, which uploads first), with `job` rendering kind `compliance_creative` | M | Builds on asset upload and job polling; the batch case is one upload and one check per file. Costs 2 run units per check |
| 6 | `compliance` for text copy | M | Synchronous like `performance`; same `ComplianceAccount`, products and disclosures model as item 5 |
| 7 | `create --offer` (brief to variants), with `job` rendering kind `create` and `catalogue` showing `limits.create` | M | Same shape as `optimize`; production lists it in the catalogue only where the feature is on |
| 8 | `asset bucket list`, `create`, `rename`, `delete` | S | Needed only once users have more than the three system buckets |
| 9 | `emotions list`, `emotions detect`, `emotions score` | M | Independent of assets; lowest link to the batch use case |
| 10 | `wordAttribution` in `job` text output | S | Explanation detail; `-o json` already carries it |

Table 3. Recommended order. Items 1 to 4 change existing commands only.

Each item lands as its own patch version with a CHANGELOG section (Rules 6 and 8), paired tests (Rule 5) and one staging run per changed command (Rule 16). Items 5 and 6 share the compliance request model; build them in one branch.

## 5. Risks and open questions

- The production spec is not served at the URL users would expect. If a public spec URL is intended, it is a pmcp issue.
- Brand ranking: pmcp keeps the brand weight in ranking while hiding brand scores, so `optimize` and `create` order cannot be explained from the visible scores.
- Item 5 accepts only PNG, JPEG, WebP and PDF up to 10 MiB (pmcp CHANGELOG, SEN-37679). The CLI should check type and size locally before upload.
- Compliance applies for developer keys only to financial services in the US, UK and France (pmcp CHANGELOG, SEN-37549). Enterprise keys are not restricted this way; the CLI should print `complianceApplicable: false` rather than treat it as an error.
