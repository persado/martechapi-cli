# Remaining work, 2026-12-03

Open items after the 0.2.0 work on `feature/prod-api-gap` (phases 1, 2, 3 and 5 of `MARTECH_UPD_DEC3.md`, not yet pushed). This file replaces every earlier `REMAINING_WORK_*` file; finished items were removed.

| Item | Why it is open |
|---|---|
| Decide whether `main` should require the `ci` status check before merge | Branch protection requires a pull request only. |
| Test `--edit` in a real Windows terminal (PowerShell, Windows Terminal) | The Bubble Tea editor was tested only through its model, piped input and tmux on macOS. |
| Review `httpTimeout` (2 min per exchange) against slow links | A 10 MiB upload needs at least 85 KB/s to finish; the server allows 10 min. A per-command timeout for asset transfers may be needed. |
| Confirm on the server whether `alwaysUse` terms must appear in the original variant | The spec is ambiguous; the CLI does not check it locally. |
| pmcp does not serve the OpenAPI spec at `api.persado.com/api/openapi.json` | Answers 404; the plan used the pmcp `main` file at the deployed commit. |
| Phase 4 of `MARTECH_UPD_DEC3.md`: the `create` command | Not requested in this round. `job` prints a `create` job's header and points to `-o json`. |
| Push `feature/prod-api-gap` and open the PR to `develop` | Waiting for the maintainer. |
| Recapture the `USER_MANUAL.md` screenshots on 0.2.0 | The screenshots show 0.1.3 with the `Brand fit` column; sections 10 (update, delete, buckets), 11 and 12 have none. |
| pmcp: `POST /v1/performance` returns `resolvedLanguage: ""` and `localeSource: ""` | The spec enum has no empty value. The CLI does not validate responses, so nothing fails; reported here for the pmcp team. |
| Staging test assets expire on their own | `smoke.txt` expires 2026-12-17. The production verification assets of this round were deleted. |
