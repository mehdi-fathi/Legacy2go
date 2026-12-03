# Response parity — reference

Companion to [SKILL.md](SKILL.md). Read when implementing the Go harness or tuning comparison.

## Match percent

Per scenario (and identically for aggregates over all leaf fields):

```text
compared = fields_total - fields_ignored
match_percent = 0                          if compared == 0
match_percent = 100 * fields_matched / compared   otherwise
```

- `fields_total` counts every leaf path discovered in the **union** of legacy and Go JSON trees (plus a synthetic `$.__http.status` entry).
- `fields_matched` counts leaves classified `match`.
- Status mismatch ⇒ scenario cannot be `PASS` even if body fields match.

Overall run percent: average of scenario `match_percent` weighted equally, **or** global leaf totals across scenarios — pick one and document it in `results.json` (`metrics.aggregation`: `per_scenario_mean` | `global_leaves`). Default: `global_leaves`.

## JSON walk

1. Parse both bodies as JSON when either side is JSON (`Content-Type` contains `json` or body parses as JSON).
2. Recurse objects by key; recurse arrays by index.
3. Leaf values: null, bool, number, string.
4. Emit a path using JSONPath-ish dotted form: `$.user.name`, `$.items[0].id`.
5. If one side fails to parse, classify whole body as `type_mismatch` at `$`.

## Normalizers (optional, explicit)

Apply only when listed in scenario or config:

| Name | Behavior |
|------|----------|
| `ignore` | Classify path as `ignored` |
| `uuid_format` | Match if both look like UUIDs (any value) |
| `rfc3339_timestamp` | Match if both parse as time (any value) |
| `float_epsilon` | Match numbers if `abs(a-b) <= eps` |
| `sort_array_by` | Sort array of objects by key before compare (waiver-level; document) |

Default: **no** normalizers.

## Headers

Always record:

- HTTP status
- `Content-Type` (normalize: strip parameters for equality, keep full value in report)

Other headers: compare only if present in `compare_headers` list for the endpoint.

## Go package sketch

Place under `tests/parity` in the Laravel for Go app. Names are suggestions; match the existing test layout. Do not use `internal/`.

```go
package parity

type Scenario struct {
    ID      string            `json:"id"`
    Method  string            `json:"method"`
    Path    string            `json:"path"`
    Headers map[string]string `json:"headers"`
    Query   map[string]string `json:"query"`
    Body    json.RawMessage   `json:"body"`
}

type FieldDiff struct {
    Path    string `json:"path"`
    Legacy  any    `json:"legacy"`
    Go      any    `json:"go"`
    Status  string `json:"status"` // match|mismatch|missing_in_go|missing_in_legacy|type_mismatch|ignored
}

type ScenarioResult struct {
    ID            string      `json:"id"`
    LegacyStatus  int         `json:"legacy_status"`
    GoStatus      int         `json:"go_status"`
    StatusMatch   bool        `json:"status_match"`
    MatchPercent  float64     `json:"match_percent"`
    Verdict       string      `json:"verdict"` // PASS|FAIL|PARTIAL|ERROR
    LegacyBody    string      `json:"legacy_body,omitempty"`
    GoBody        string      `json:"go_body,omitempty"`
    Fields        []FieldDiff `json:"fields"`
    Metrics       Metrics     `json:"metrics"`
}

func CompareJSON(legacy, goBody []byte, ignores []string) (Metrics, []FieldDiff)
func WriteHTMLReport(path string, run *RunResult) error
```

### Dual call

```go
legacyResp, err1 := client.Do(legacyBase, scenario)
goResp, err2 := client.Do(goBase, scenario)
```

Use the same timeout, redirect policy, and body encoding on both. Do not silently follow redirects differently.

### Test entrypoint

```go
func TestResponseParity(t *testing.T) {
    // load scenarios.json
    // for each scenario: dual call → Compare → collect
    // write results.json + report.html under MIGRA_VERIFICATION_DIR or -output flag
    // t.Errorf on FAIL when PARITY_STRICT=1
}
```

Env / flags:

| Name | Purpose |
|------|---------|
| `LEGACY_BASE_URL` | Legacy origin |
| `GO_BASE_URL` | Go origin |
| `PARITY_OUT` | Directory for results/HTML (default `.migra/verification/<id>/response-parity`) |
| `PARITY_STRICT` | Fail `go test` on any non-PASS scenario |

## HTML report contract

Single file, inline CSS. Source of visual truth: `.agents/templates/verification/response-parity-report.html.tmpl` (keep `report.go` CSS identical).

Required blocks:

1. **Title** — `Response parity — {endpoint_id}`
2. **Hero score** — overall match % (large), progress bar, `fields_matched / (fields_total - fields_ignored)` synced label
3. **Summary stats + chips** — result, scenario counts, status-match %, field totals by classification
4. **Scenario index** — numbered (`#01`…), jump links, verdict, HTTP `legacy → go`, match %, fields synced
5. **Per-scenario cards** — same numbering, mini bar, `% · N/M fields synced`, chips, **two response boxes** (legacy and Go raw bodies), field table with row numbers
6. **Response boxes** — HTML-escape each captured body into `{{legacy_response}}` and `{{go_response}}`. Do not pre-highlight. The template script pretty-prints JSON (sorted object keys), then paints differing spans: red background for a changed value, amber when that text exists on only one side
7. **Field rows** — tinted by status (`match` green, `mismatch`/`type_mismatch` red, `missing_*` amber, `ignored` muted)
8. **Diffs-only toggle** — default on when any out-of-sync field exists; hide matches; show “all synced” for clean scenarios
9. **Footer** — `results.json`, aggregation, ignore paths

Developer goal: answer in one glance “what % is synced?” and “which fields are not?”.

## Mapping to response-parity.md

| Scenario verdict | Sheet status |
|------------------|--------------|
| PASS | `PASS` |
| PARTIAL | `PARTIAL` |
| FAIL | `FAIL` |
| ERROR | `FAIL` (note transport/error in Notes) |
| waived in sheet | `WAIVED` (do not auto-PASS) |

## Relation to other skills

| Skill | Role |
|-------|------|
| `test-generation` | Broader behavioral unit/integration tests |
| `behavioral-verification` | DB, events, jobs, Redis, external calls |
| `laravel-end-point-migrate` | Orchestrates Factor 4; this skill executes the HTTP compare + HTML |
| `migration-review` | Consumes parity artifacts before merge |
