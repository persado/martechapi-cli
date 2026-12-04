# Remaining work, 2026-12-03

Open items after release candidate 0.2.0 (all five phases of `MARTECH_UPD_DEC3.md`, merged into `develop`). This file replaces every earlier `REMAINING_WORK_*` file; finished items were removed.

| Item | Why it is open |
|---|---|
| Decide whether `main` should require the `ci` status check before merge | Branch protection requires a pull request only. |
| Test `--edit` in a real Windows terminal (PowerShell, Windows Terminal) | The Bubble Tea editor was tested only through its model, piped input and tmux on macOS. |
| Review `httpTimeout` (2 min per exchange) against slow links | A 10 MiB upload needs at least 85 KB/s to finish; the server allows 10 min. A per-command timeout for asset transfers may be needed. |
| Confirm on the server whether `alwaysUse` terms must appear in the original variant | The spec is ambiguous; the CLI does not check it locally. |
| Staging test assets expire on their own | `smoke.txt` expires 2026-12-17. The production verification assets of this round were deleted. |
| pmcp: `POST /v1/performance` returns `resolvedLanguage: ""` and `localeSource: ""` on every paid call ([SEN-37794](https://persado.atlassian.net/browse/SEN-37794)) | The spec makes both required and gives `localeSource` the enum `request`, `account_language`, `account_country`, `default`, with no empty value. Two paid calls on 2026-12-03 returned `""` with and without `--language en`; with `--language en`, `localeSource` should be `request`. The free sample returns `en` and `account_language`, so sample-based tests do not catch it. The CLI prints `-`; no CLI change. |
| pmcp: paid `score`, `optimize` and `create` runs ignore `account.name` ([SEN-37787](https://persado.atlassian.net/browse/SEN-37787), P1; production evidence added as a comment on 2026-12-04) | Every paid run on 2026-12-03 sent `account.name` "Acme Bank" (confirmed on the wire for `create`) and got back the key's account as brand: "Silverton Financial", or "Silverton Store" for a `score` without `--industry`. Generated copy names Silverton Financial. Free samples echo the name because their output is fixed. The USER_MANUAL screenshots show this. |
| pmcp: `POST /v1/create` without `account` answers `400 account: is required` | The spec lists only `channel` and `brief` as required. The CLI follows the server and requires `-a`. |
| pmcp: `CreateRequest` lists `generation`, whose description says "Optimize only" | The CLI accepts it in `--file` but has no flags for it. Ask which is right. |
| pmcp: create ranks are not ordered by performance (same symptom as [SEN-37774](https://persado.atlassian.net/browse/SEN-37774), seen on staging MCP) | The sample ranks a variant with performance 38 first and one with 67 third. Same open question as the brand weight in optimize ranking (`MARTECH_UPD_DEC3.md` section 10). |
