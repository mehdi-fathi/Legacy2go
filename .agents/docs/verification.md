# Verification

Compare **Laravel** behavior with **Laravel Go** behavior for a migrated unit. A successful compile is not a successful migration; behavioral verification is mandatory.

## Comparison dimensions

- HTTP status
- Response body
- Response schema
- Database changes
- Redis changes
- Events
- Jobs
- External API calls
- Error behavior

## HTTP response parity (Factor 4)

For field-by-field API response comparison with match percent and an HTML report, use the `response-parity` skill (`/response-parity`).

Outputs:

```text
.migra/verification/<endpoint_id>/response-parity/
├── scenarios.json
├── results.json      # .agents/schemas/response-parity.schema.json
├── report.html
└── SUMMARY.md
```

That skill owns dual HTTP (or fixture) calls, deep JSON path diffs, and the HTML report. Broader dimensions (DB, events, jobs) stay under `behavioral-verification`.

## Output

Results belong under `.migra/verification/` as structured JSON (Markdown reports optional).

Schemas:

- [`.agents/schemas/verification.schema.json`](../schemas/verification.schema.json) — multi-dimension verification
- [`.agents/schemas/response-parity.schema.json`](../schemas/response-parity.schema.json) — HTTP field parity runs
