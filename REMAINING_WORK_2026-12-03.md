# Remaining work, 2026-12-03

Open items after release 0.1.5. This file replaces every earlier `REMAINING_WORK_*` file; finished items were removed.

| Item | Why it is open |
|---|---|
| Decide whether `main` should require the `ci` status check before merge | Branch protection requires a pull request only. |
| Test `--edit` in a real Windows terminal (PowerShell, Windows Terminal) | The Bubble Tea editor was tested only through its model, piped input and tmux on macOS. |
| Review `httpTimeout` (2 min per exchange) against slow links | A 10 MiB upload needs at least 85 KB/s to finish; the server allows 10 min. A per-command timeout for asset transfers may be needed. |
| Confirm on the server whether `alwaysUse` terms must appear in the original variant | The spec is ambiguous; the CLI does not check it locally. |
| Staging test assets expire on their own | Production now has `POST /v1/asset/delete`; the CLI has no `asset delete` yet (plan item 2). `smoke.txt` expires 2026-12-17; `ux-smoke.txt`, `brief.txt` and the `asset-check` file expire by 2026-11-19. |
| Implement items 1 to 10 of `doc/PROD_API_GAP_PLAN_2026-12-03.md` | Plan only; no code changed. |
| pmcp does not serve the OpenAPI spec at `api.persado.com/api/openapi.json` | Answers 404; the plan used the pmcp `main` file at the deployed commit. |
