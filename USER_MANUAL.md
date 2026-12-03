# persadomapicli user manual

| | |
|---|---|
| Version | 0.2.0 |
| Audience | Martech API users who score, optimize and predict copy, check compliance, detect emotions and manage assets, from a terminal or a script |
| Scope | Every command of `persadomapicli` except `completion`. The API's Developer keys operations are not part of the tool. |

`persadomapicli` sends requests to the Persado Martech API from the command line. Each task below gives the goal, the command and the result to expect. Every screenshot is a real run of version 0.2.0 against the production API (`https://api.persado.com/api`) on 2026-12-03, captured in a tmux session. Scores, job ids and dates differ in your runs.

Installation is described in the [README](README.md#quickstart).

## Contents

1. [Set up the key and the region](#1-set-up-the-key-and-the-region)
2. [Check the tool and the server](#2-check-the-tool-and-the-server)
3. [Look up channels, industries and limits](#3-look-up-channels-industries-and-limits)
4. [Score copy](#4-score-copy)
5. [Run a job in the background and read it later](#5-run-a-job-in-the-background-and-read-it-later)
6. [Generate alternatives with optimize](#6-generate-alternatives-with-optimize)
7. [Write new copy from a brief](#7-write-new-copy-from-a-brief)
8. [Predict performance](#8-predict-performance)
9. [Project uplift](#9-project-uplift)
10. [Fill a request in the built-in editor](#10-fill-a-request-in-the-built-in-editor)
11. [Upload, list, download and delete assets](#11-upload-list-download-and-delete-assets)
12. [Check compliance](#12-check-compliance)
13. [Detect and score emotions](#13-detect-and-score-emotions)
14. [Get JSON for scripts](#14-get-json-for-scripts)
15. [Read errors and exit codes](#15-read-errors-and-exit-codes)
16. [Command reference](#16-command-reference)

## 1. Set up the key and the region

**Goal:** let every command authenticate without repeating the key.

1. Get an API key (`pmk_...`) from Persado.
2. Store it in the environment, or in a file that only you can read:

   ```sh
   export PERSADO_API_KEY=pmk_...
   # or
   persadomapicli score --api-key-file ~/.persado/key ...
   ```

3. A key works only in the region that issued it. Set the region's base URL if it is not the default `https://api.persado.com/api`:

   ```sh
   export PERSADO_API_URL=https://eapi.persado.com/api
   ```

The tool takes the key from `--api-key`, then `--api-key-file`, then `PERSADO_API_KEY`, and the URL from `--base-url`, then `PERSADO_API_URL`. The screenshots in this manual set both variables, so the commands carry no key.

**Expected result:** `persadomapicli server-version` answers without an authentication error (section 2).

## 2. Check the tool and the server

**Goal:** confirm which tool version you run and which API environment answers.

1. Run `persadomapicli version`.
2. Run `persadomapicli server-version`. This call needs no key.

![version and server-version output](doc/manual/version.png)

**Expected result:** the tool prints its version, commit and build time; the server prints its version, spec date and environment (`staging` here). Every command that calls the API first prints the banner line `Persado Martech API <version>-<commit>` on stderr.

`persadomapicli --help` lists the commands, and `persadomapicli COMMAND --help` describes one command with its limits and examples.

![persadomapicli --help](doc/manual/help.png)

## 3. Look up channels, industries and limits

**Goal:** find the values that `--channel`, `--industry` and the variant touchpoints accept.

1. Run `persadomapicli catalogue` for every section, or pick one with `--section channels`, `display-channels`, `industries` or `limits`.

![catalogue --section channels](doc/manual/catalogue-channels.png)

![catalogue --section limits](doc/manual/catalogue-limits.png)

**Expected result:** a table per section. The Touchpoints column gives the keys a variant uses for that channel: `text` for `EMAIL_SUBJECT`, `headline` and `body` for `PUSH_NOTIFICATION`.

## 4. Score copy

**Goal:** get predicted performance and compliance risk for 1 to 4 variants.

1. Name the brand with `-a/--account` (required).
2. Give each variant with `-v/--variant`. Plain text fills the channel's `text` touchpoint. For a channel with several touchpoints, pass a JSON object, such as `-v '{"headline":"Hi","body":"Apply today"}'`.
3. Optionally set `-c/--channel` (default `EMAIL_SUBJECT`), `--industry`, `--country` and `--language`. `--pii-check` makes the server refuse copy that holds personal data.

```sh
persadomapicli score -a "Acme Bank" --industry FINANCIAL_SERVICES \
  -v "Your new card is waiting" -v "Apply in minutes and get 0% intro APR"
```

![score with two variants](doc/manual/score.png)

**Expected result:** the job summary, then one row per variant with its performance score (0 to 100), band, compliance risk and text, then a `Words` table of the words that raised (`+`) or lowered (`-`) each score. A `-` marks a value the API did not return. When the key has a credit quota, the credits charged and remaining are printed on stderr.

A score runs as a job. The command asks the API to hold the connection for up to 50 seconds, then polls every 2 seconds and prints dots on stderr until the job completes. `--timeout` (default 15 minutes) bounds the wait.

## 5. Run a job in the background and read it later

**Goal:** start a score, optimize, create or compliance creative job without waiting, then fetch its result.

1. Add `--async` to `score`, `optimize`, `create` or `compliance creative`. The command prints the job as soon as the API accepts it.
2. Note the job id (`job_` followed by 32 hex digits).
3. Run `persadomapicli job JOB_ID`. It waits for the job to finish; `--no-wait` prints the job as it is now.

![score --async](doc/manual/score-async.png)

![job JOB_ID](doc/manual/job.png)

**Expected result:** `--async` prints the job with status `running`, or `completed` when the API has already finished it, as in this run. `job` prints the same result as a waiting `score` would. The API keeps a job for 24 hours after it was created; the Expires line gives the time.

## 6. Generate alternatives with optimize

**Goal:** get scored, ranked rewrites of one variant.

1. Name the brand with `-a` and give one variant with `-v`.
2. Optionally add background with `--context` (no personal data), terms every alternative must contain with `--always-use` and maximum lengths with `--char-limit KEY=N`.

```sh
persadomapicli optimize -a "Acme Bank" --industry FINANCIAL_SERVICES \
  -v "Apply in minutes and get 0% intro APR" \
  --context "Spring campaign: 0% intro APR for 15 months"
```

![optimize](doc/manual/optimize.png)

**Expected result:** the original with its scores, then the alternatives ranked best first. Optimize takes longer than score, typically a few minutes, and prints a dot per poll while it waits. When no alternative beats the original by enough, the API returns none and the Notice line says why (`performance_floor`).

## 7. Write new copy from a brief

**Goal:** get new variants for a channel when there is no original to optimize.

1. Name the brand with `-a`, the channel with `-c` (required, no default), and the offer with `--offer` or `--offer-file`.
2. Optionally set `--variants` (1 to 15, default 5), `--score performance` and `--score compliance` (no score is returned otherwise), `--campaign-id`, `--context`, `--always-use` and `--char-limit KEY=N`.

```sh
persadomapicli create -a "Acme Bank" --industry FINANCIAL_SERVICES -c PUSH_NOTIFICATION \
  --offer "Earn 3% cash back on groceries for the first year. No annual fee." \
  --variants 3 --score performance --score compliance
```

![create](doc/manual/create.png)

**Expected result:** the job summary, then the variants ranked best first, one column per touchpoint of the channel in the channel's order. Variants that break a limit or a required term, or whose compliance risk is high, are discarded, so fewer can return: the Notice line then says `below_target`, or `no_variants` when none is left. A run costs 5 credits; the offer shown in `create --help` runs a free sample.

## 8. Predict performance

**Goal:** compare 1 to 10 variants by predicted performance, without starting a job.

1. Name the brand with `-a` and give each variant with `-v`.

```sh
persadomapicli performance -a "Acme Bank" \
  -v "Your new card is waiting" -v "Apply in minutes" -v "Get 0% intro APR today"
```

![performance with three variants](doc/manual/performance.png)

**Expected result:** the model, resolved language and locale source, then one row per variant with its predicted performance in percent, to two decimals. The answer is immediate.

## 9. Project uplift

**Goal:** see how far one variant is from its optimization potential, and the uplift per response category.

1. Name the brand with `-a` and give one variant with `-v`.
2. Optionally choose categories with `--category Click`, `Conversion` or `Open` (repeatable; default Click and Conversion).

```sh
persadomapicli uplift -a "Acme Bank" -v "Apply in minutes and get 0% intro APR"
```

![uplift](doc/manual/uplift.png)

**Expected result:** the current performance and the potential, then a row per category. Each row gives the variant against today's industry average, the projected optimized result against the industry, and the total uplift, in percent.

## 10. Fill a request in the built-in editor

**Goal:** write or correct a request as JSON in the terminal, with the allowed values in view.

1. Add `-e/--edit` to any command that takes input. Flags you pass are filled in.

   ```sh
   persadomapicli score -a "Acme Bank" --edit
   ```

2. Edit the JSON. Lines that start with `//` list the allowed values and are ignored.
3. Press **Ctrl+S** to validate and run. If the request is invalid, the editor stays open and shows the error in red above the key bar.
4. Press **Esc** to cancel. If you changed the text, the editor asks for confirmation; press **Y** to discard.

The editor runs inside the tool and starts no external program, so it behaves the same on macOS, Linux and Windows. It needs an interactive terminal.

| Key | Action |
|---|---|
| Ctrl+S | Validate and run |
| Esc | Cancel (asks first if you changed the text) |
| Ctrl+R | Reset the text to the template |
| Ctrl+K | Delete to the end of the line |

The template, with the brand name given by `-a`, after Ctrl+S on an empty variant:

![editor showing a validation error](doc/manual/editor-error.png)

Esc after a change asks before discarding it:

![editor asking to discard changes](doc/manual/editor-confirm.png)

A template pre-filled from flags (`performance -a "Acme Bank" -v "Your new card is waiting" --edit`):

![editor pre-filled from flags](doc/manual/editor-prefilled.png)

After Ctrl+S the editor closes and the command runs:

![result after saving in the editor](doc/manual/editor-result.png)

**Expected result:** the same output as the command without `--edit`. Esc ends the command with `error: edit canceled` and exit code 1, and nothing is sent.

## 11. Upload, list, download and delete assets

**Goal:** store files with the API for later runs, and get them back.

### Upload

1. Run `persadomapicli asset create FILE...` (alias `asset upload`). Each file is checked before the first upload: a non-empty regular file of at most 10 MiB.
2. Optionally set `--expires-in-days` (1 to 90, default 30), `--attr KEY=VALUE` (up to 20), `--mime-type`, `--bucket`, `--visibility public|private`, and, for one file, `--name` and `--path`; for several files, `--folder`. A relative file path such as `campaigns/q4/brief.pdf` is stored as file name `brief.pdf` in folder `campaigns/q4`.

![asset create](doc/manual/asset-create.png)

**Expected result:** one row per uploaded file with its asset id, size, expiry and stored file name. A failed upload does not stop the others; failures are listed on stderr and the exit code is 1.

An absolute path, or one containing `..`, is stored as its base name only, so your directory layout is not sent.

### List

1. Run `persadomapicli asset list`. `--limit` sets the page size (1 to 200, default 50), `--cursor` continues from a previous page, and `--all` follows every page. `--bucket` lists one bucket and `--folder` one folder (`--folder ""` the root folder).

![asset list](doc/manual/asset-list.png)

**Expected result:** your assets, newest first. Expired assets are not listed. When more pages exist, the next cursor is printed on stderr.

### Get a download link

1. Run `persadomapicli asset get ASSET_ID`.

![asset get](doc/manual/asset-get.png)

**Expected result:** the asset's metadata and a presigned download URL valid for one hour. Anyone who holds the URL can read the file until it expires, so do not share it. The screenshot removes the URL's signature.

### Download

1. Run `persadomapicli asset download ASSET_ID`. The file is saved under its own name in the current directory; `--out PATH` saves it elsewhere, and `--out -` writes it to stdout.

![asset download](doc/manual/asset-download.png)

**Expected result:** `Saved PATH (N bytes)` on stderr. An existing file is not overwritten unless you pass `--force`. The tool writes to a temporary file and renames it, so a failed download leaves no partial file.

### Move an asset or change its visibility

1. Run `persadomapicli asset update ASSET_ID` with `--path` (`--path ""` for the root folder), `--bucket` or `--visibility public|private`.

**Expected result:** the asset's new row. Nothing is sent unless at least one of the three flags is given.

### Delete

1. Run `persadomapicli asset delete ASSET_ID...`.

![asset delete](doc/manual/asset-delete.png)

**Expected result:** one row per deleted asset. An id that is not found is reported on stderr, the other ids are still deleted, and the exit code is 1. An asset not deleted is removed when it expires.

### Buckets

1. `persadomapicli asset bucket list` prints the buckets and, on stderr, how many of your own buckets exist out of the maximum.
2. `asset bucket create NAME [--key KEY]`, `asset bucket rename KEY NAME` and `asset bucket delete KEY` manage your own buckets. System buckets cannot be renamed or deleted, and a bucket that still holds assets cannot be deleted; the error names the next step.

The screenshot creates a bucket, moves an asset into it with `asset update`, and lists the buckets.

![asset bucket and asset update](doc/manual/asset-bucket.png)

## 12. Check compliance

**Goal:** find the advertising-rule risks of a text or of a creative (image or PDF) before it goes out.

### Text

1. Run `persadomapicli compliance text -a BRAND --country US -v "TEXT"`. `-a` names the brand and is required; `--country` is US, GB (or UK), FR or GR.
2. Optionally set `--industry`, `--language`, `-c`, `--communication-type`, `--product` (repeatable), `--disclosure` (repeatable), `--prescreened` and `--pii-check`.

```sh
persadomapicli compliance text -a "Acme Bank" --country US --industry FINANCIAL_SERVICES \
  -v "Get 0% APR for 15 months. Apply today."
```

![compliance text](doc/manual/compliance-text.png)

**Expected result:** the overall risk and assessment, then each finding with its regulation, risk, the content flagged and the rationale, then the regulations checked and the reminders. The call is synchronous and costs one run unit.

### Creative

1. Upload the creative with `asset create`, or let the command do it: `persadomapicli compliance creative --country US --upload ad.png`. PNG, JPEG, WebP and PDF files of at most 10 MiB are accepted; the type and size are checked before the upload.
2. To check assets already uploaded, pass their ids: `persadomapicli compliance creative --country US ASSET_ID...`. `--min-tier` hides findings below a risk tier, and `--async` returns the job without waiting.

![compliance creative with --upload](doc/manual/compliance-creative.png)

**Expected result:** one job per creative, each costing two run units: its risk, the findings, the recommended disclosures and the copy read from the creative. Several creatives end with a summary table. `persadomapicli job JOB_ID` reads a creative check later.

The asset id `sample-creative` and the texts shown in `compliance text --help` run free samples.

## 13. Detect and score emotions

**Goal:** see which emotions a text evokes, and how messages score against an industry and channel benchmark.

1. `persadomapicli emotions list` prints the emotion families and each emotion's definition and cues. It is free.
2. `persadomapicli emotions detect -t "TEXT"` lists the emotions of one text (up to 2000 characters), highest confidence first. `--top-k` and `--threshold` limit the list; `--industry` with `-c` adds each emotion's benchmark performance lift and win rate.
3. `persadomapicli emotions score --industry FINANCIAL_SERVICES -c EMAIL_SUBJECT -m "MESSAGE" -m "MESSAGE"` scores 1 to 10 messages.

![emotions detect and score](doc/manual/emotions.png)

**Expected result:** detect prints one row per emotion with its family, confidence, lift, win rate and benchmark. Score prints one row per message with its emotion score, win-rate score, coverage, benchmark and top emotion. A channel or industry without a benchmark (ADWORD, DIRECT_MAIL, EDUCATION) prints `-` for the scores and a `no_benchmark` notice. Detect and score cost one run unit each; the texts shown in their `--help` run free samples.

## 14. Get JSON for scripts

**Goal:** feed the API's answer to another program.

1. Add `-o json` to any command. stdout then carries the server's JSON unchanged; the banner, progress and errors stay on stderr.

   ```sh
   persadomapicli score -a "Acme Bank" -v "Apply today" -o json > result.json
   ```

2. To send a prepared request, pass it with `--file request.json`, or `--file -` for stdin. Flags you give override fields of the file. An unknown field is an error.

![server-version -o json](doc/manual/json.png)

**Expected result:** valid JSON on stdout, exactly as the API returned it.

## 15. Read errors and exit codes

**Goal:** recognize what went wrong and what to do next.

Every request is validated locally before it is sent. The error names the field, the flag that sets it, and the rule. An API error adds the HTTP status, the error code and the request id; quote the request id when you contact Persado support.

![a validation error and an API error](doc/manual/errors.png)

| Exit code | Meaning |
|---|---|
| 0 | Success |
| 1 | Any error: invalid input, API error, `--edit` canceled, timeout, or a job that finished as failed (the job is printed first) |

The tool resends a request up to 3 times when the API answers `429 rate_limited` or `503`, waiting for the server's `Retry-After`, at most 30 seconds each time. A job wait that reaches `--timeout` ends with the job id and the command to read it later.

## 16. Command reference

| Command | Purpose | Main flags |
|---|---|---|
| `version` | The tool's version, commit and build time | |
| `server-version` | The API server's version and environment (no key needed) | |
| `catalogue` | Channels, display channels, industries and limits | `--section` |
| `score` | Score 1 to 4 variants (job) | `-a`, `-v`, `-c`, `--industry`, `--async`, `--timeout` |
| `optimize` | Scored, ranked alternatives for one variant (job) | `-a`, `-v`, `--context`, `--always-use`, `--char-limit`, `--async` |
| `create` | New variants for a channel from a brief (job) | `-a`, `-c`, `--offer`, `--offer-file`, `--variants`, `--score`, `--campaign-id`, `--async` |
| `job JOB_ID` | Read a job, waiting for it to finish | `--no-wait`, `--timeout` |
| `performance` | Predicted performance of 1 to 10 variants | `-a`, `-v` |
| `uplift` | Potential and uplift of one variant | `-a`, `-v`, `--category` |
| `asset create FILE...` | Upload files (alias `asset upload`) | `--expires-in-days`, `--attr`, `--name`, `--mime-type`, `--bucket`, `--path`, `--folder`, `--visibility` |
| `asset list` | List your assets | `--limit`, `--cursor`, `--all`, `--bucket`, `--folder` |
| `asset get ASSET_ID` | Metadata and a one-hour download URL | |
| `asset download ASSET_ID` | Save the file | `--out`, `--force` |
| `asset update ASSET_ID` | Move an asset or change its visibility | `--path`, `--bucket`, `--visibility` |
| `asset delete ASSET_ID...` | Delete assets | |
| `asset bucket list\|create\|rename\|delete` | Manage buckets | `--key` (create) |
| `compliance text` | Compliance risk of one text variant | `--country`, `-v`, `--industry`, `--product`, `--disclosure` |
| `compliance creative ASSET_ID...` | Compliance risk of images and PDFs (job per asset) | `--country`, `--upload`, `--min-tier`, `--async` |
| `emotions list` | Emotion families, definitions and cues | |
| `emotions detect` | Emotions of one text | `-t`, `--top-k`, `--threshold`, `--industry`, `-c` |
| `emotions score` | Emotion scores of 1 to 10 messages | `--industry`, `-c`, `-m` |

Flags on every command: `--api-key`, `--api-key-file`, `--base-url`, `--lang` (language of localized text) and `-o text|json`. Commands that take input also accept `-f/--file` and `-e/--edit`. `COMMAND --help` lists every flag with its allowed values.
