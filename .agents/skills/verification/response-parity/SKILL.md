---
name: response-parity
description: >-
  Builds the golden test report: Go tests that compare legacy vs Laravel Go HTTP responses field-by-field, compute match percent, and write an HTML diff. Use for Factor 4, response parity, or a golden test report.
---

# response-parity

# Purpose

Build and run **response-parity tests** that call the same HTTP scenarios against the **legacy Laravel app** and the **Laravel Go app**, deep-compare every response field, compute an exact match percentage, and write the **golden test report** (`report.html`) for Factor 4. Legacy bodies are the golden values.

This skill is HTTP-focused. For DB/events/jobs/side effects, compose `behavioral-verification`.

# When to use

- Factor 4 / Phase 5 of an endpoint migration (`laravel-end-point-migrate`)
- User asks for response parity, API response comparison, or a parity HTML report
- After Go implementation exists and both apps can serve the endpoint (or fixtures/captured responses are available)
- When filling or scoring `.migra/migration/<id>/plan/response-parity.md`

# Inputs

- `endpoint_id` (or HTTP method + path)
- Legacy base URL (or captured legacy responses)
- Laravel Go base URL (or in-process Laravel Go test server)
- Scenario list from `ENDPOINT-DOC.md` / `response-parity.md` (success + error cases)
- Paths: legacy Laravel root, target Go app, `.migra/` knowledge base
- Optional: auth headers, cookies, ignore paths (timestamps, request ids), float tolerance

# Outputs

Write under the endpoint verification folder (create if missing):

```text
.migra/verification/<endpoint_id>/response-parity/
├── scenarios.json          # input scenarios used for the run
├── results.json            # structured comparison (schema: response-parity)
├── report.html             # field-by-field HTML report
├── raw/
│   ├── legacy/<scenario_id>.json   # optional captured bodies
│   └── go/<scenario_id>.json
└── SUMMARY.md              # short human summary + link to HTML
```

Also update:

- `.migra/migration/<endpoint_id>/plan/response-parity.md` — scenario statuses + % from results
- `.migra/migration/<endpoint_id>/plan/report.md` — response parity factor %

Go artifacts in the **target** app (preferred layout; adapt to existing test layout):

```text
<laravel-go-app>/tests/parity/
├── client.go       # dual HTTP clients (legacy + Laravel for Go)
├── compare.go      # deep JSON/path compare + metrics
├── report.go       # HTML report writer
├── parity_test.go  # table-driven scenarios
└── testdata/       # fixtures when live dual-call is unavailable
```

Feature tests stay in `tests/feature` and follow the target app's `testing-laravel-go-apps` skill. `tests/parity` is only the golden HTTP compare. Do not add an `internal/` tree.

# Workflow

Copy and track:

```text
Response parity progress:
- [ ] 1. Resolve endpoints + base URLs
- [ ] 2. Define scenarios from endpoint doc / parity sheet
- [ ] 3. Add Go parity harness (client + compare + HTML report)
- [ ] 4. Run scenarios; capture both responses
- [ ] 5. Deep-compare fields; write results.json
- [ ] 6. Generate report.html
- [ ] 7. Update response-parity.md + report.md
- [ ] 8. Gate: no unexplained FAIL
```

## Step 1 — Resolve targets

1. Resolve `endpoint_id`, method, path from the migration folder.
2. Resolve legacy and Go base URLs from `.migra/config.yaml`, env (`LEGACY_BASE_URL`, `GO_BASE_URL`), or user input.
3. Confirm both servers are reachable **or** switch to fixture mode (recorded legacy + live Go, or dual fixtures).
4. Prefer real dual HTTP calls when both apps share the same data/auth setup.

## Step 2 — Define scenarios

1. Seed scenarios from `.migra/migration/<id>/plan/response-parity.md` and `plan/ENDPOINT-DOC.md` success/error matrices.
2. Each scenario must include: `id`, `method`, `path`, `headers`, `query`, `body`, `auth`, expected category (`success` | `error`).
3. Write `scenarios.json`. Do not invent scenarios that contradict the endpoint doc.

## Step 3 — Implement the Go harness

Create or extend tests in the Laravel Go app. Do not put the harness in this module's `extract`, `mapping`, `plan`, or `emit` packages.

**Required capabilities:**

1. **Dual request** — same method/path/headers/body to legacy and Go (normalize path prefixes if needed).
2. **Deep compare** — status code, selected headers, body:
   - JSON: walk every path (`$.data.id`, `$.errors.email[0]`, …)
   - Non-JSON: compare content-type + normalized text/bytes hash
3. **Classification per leaf path:**
   - `match` — equal (after optional normalizers)
   - `mismatch` — both present, values differ
   - `missing_in_go` — in legacy only
   - `missing_in_legacy` — in Go only
   - `type_mismatch` — different JSON types
   - `ignored` — on ignore list (still listed in report)
4. **Metrics** (per scenario and aggregate):
   - `fields_total`, `fields_matched`, `fields_mismatched`, `fields_missing_*`, `fields_ignored`
   - `match_percent` = `fields_matched / (fields_total - fields_ignored) * 100` (0 if denominator is 0)
   - status match boolean; overall scenario `PASS` only if status matches **and** `match_percent == 100` for non-ignored fields (or documented waiver)
5. **HTML report** — use `.agents/templates/verification/response-parity-report.html.tmpl` as the visual contract; embed CSS in one file; openable offline.

See [reference.md](reference.md) for comparison rules, ignore patterns, and Go sketch.

## Step 4 — Run and capture

1. Run: `go test ./tests/parity/... -count=1`.
2. Persist raw responses under `raw/` when helpful for debugging.
3. On transport failures, mark scenario `ERROR` (not `PASS`); do not invent bodies.

## Step 5 — Write structured results

1. Emit `results.json` conforming to `.agents/schemas/response-parity.schema.json`.
2. Include per-scenario field diffs and aggregate `match_percent`.
3. Evidence type for runtime captures: `RUNTIME_TRACE`.

## Step 6 — Generate HTML report

`report.html` must follow `.agents/templates/verification/response-parity-report.html.tmpl` (CSS + structure). Keep the report self-contained (inline CSS, no CDN).

| Section | Content |
|---------|---------|
| Hero score | large overall match %, progress bar, **fields synced** as `matched / compared` (+ ignored count) |
| Summary stats | result, PASS/total, FAIL/PARTIAL/ERROR, HTTP status-match %, fields total, out-of-sync count |
| Field chips | matched / mismatched / missing_in_go / missing_in_legacy / ignored |
| Scenario index | numbered rows (`#01`…) with link, verdict, `legacy → go` status, match %, `synced/compared` |
| Scenario cards | same numbering, mini bar + `% · N/M fields synced`, HTTP codes, per-scenario chips |
| Response boxes | two side-by-side boxes per scenario: **Legacy response** and **Go response**, filled with the raw bodies (`{{legacy_response}}`, `{{go_response}}`, HTML-escaped plain text). The page highlights differing spans: red for a changed value, amber when the text exists on only one side |
| Field table | row `#`, path, legacy, go, status; row tint by status; sticky header |
| Diffs-only toggle | checkbox; default **on** when any field is out of sync; hide `match` rows; show “all synced” when a scenario has 0 diffs |
| Legend | match / mismatch / missing / ignored |
| Footer | `results.json`, aggregation, ignore paths |

Implement in target app `report.go` using the same CSS as the tmpl (keep them in sync).

## Step 7 — Sync migration artifacts

1. Update each row in `response-parity.md` (`PASS` / `FAIL` / `PARTIAL` / `WAIVED` / `TODO`).
2. Set **Response parity %** from aggregate or sheet formula: `(PASS + WAIVED) / total × 100`.
3. Update `report.md` Factor 4 weight.
4. Write `SUMMARY.md` with overall % and path to `report.html`.

## Step 8 — Gate

Pass only when:

- Every in-scope scenario is `PASS` or explicitly `WAIVED` with owner/reason
- HTML + JSON artifacts exist
- No unexplained `FAIL` / `ERROR`

# Comparison rules

1. **Legacy is source of truth** for expected values; never invent Laravel responses.
2. Default **strict** equality for scalars; optional float epsilon only when documented.
3. Key order in JSON objects does not matter; array order **does** matter unless waived.
4. Normalize only with an explicit ignore/normalize list (e.g. `$.request_id`, `$.meta.generated_at`).
5. Header compare is opt-in: always compare status; compare `Content-Type` when contract-relevant; other headers only if listed in the endpoint doc.
6. `PARTIAL` = status matches but body match_percent &lt; 100 and gaps are tracked.
7. Waivers require id, reason, approver, date in `response-parity.md`.

# Rules

1. Prefer live dual HTTP when safe; fixtures only when servers cannot run.
2. Put harness code in the **target Go app**; put reports under `.migra/verification/<id>/response-parity/`.
3. Do not mark `PASS` without `results.json` evidence (or equivalent test output).
4. Compose with `test-generation` for lasting regression tests; this skill owns the parity compare + HTML report.
5. Compose with `behavioral-verification` for non-HTTP dimensions.
6. Never invent legacy behavior or fabricate match percentages.
7. Follow existing target test layout when one already exists.

# Evidence requirements

Claims about response equality must cite `RUNTIME_TRACE` (captured responses / test output) or `TEST`. Confidence: `CONFIRMED` when both sides were executed or fixtures are checked in; `INFERRED` only for static shape guesses (must not score `PASS`).

# Failure conditions

- Legacy or Go base URL / fixtures missing and no alternative capture path
- Scenarios missing for documented success/error cases
- Go harness missing compare or HTML report capability
- `results.json` or `report.html` not written after a run
- `PASS` claimed with match_percent &lt; 100 and no waiver
- Field diffs omitted from the HTML report
- Unable to parse JSON when Content-Type claims JSON

# Examples

Invoke: `/response-parity` with `POST /api/videos/{id}/publish` (or `endpoint_id`).

Minimal scenario entry:

```json
{
  "id": "R1-publish-ok",
  "method": "POST",
  "path": "/api/videos/1/publish",
  "headers": { "Accept": "application/json", "Authorization": "Bearer …" },
  "body": {}
}
```

After a run, open:

`.migra/verification/<endpoint_id>/response-parity/report.html`

See also: `.agents/templates/migration-plans/response-parity.md.tmpl`, `.agents/templates/verification/response-parity-report.html.tmpl`, [reference.md](reference.md).

