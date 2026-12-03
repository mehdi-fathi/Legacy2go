# Agent catalog

Skills and subagents for finishing a Laravel port in a Laravel for Go app ([laravel/go](https://github.com/laravel/go), module `go.laravel.com`). They were adapted from the Migra toolkit (Laravel → Gin). Framework APIs come from the target app's installed docs, not from this catalog.

This repository stays a standalone tool. Do not import it from the Laravel Go app. The draft is produced by the command:

```bash
go run ./cmd/legacy2go write <laravel-path> -o <out>
```

Read `<out>/queue.json` one item at a time. Then use `/go-migrator` for the endpoint whose behavior is still `review` or `manual`.

## Where files live

| Path | Role |
| --- | --- |
| `.agents/skills/` | Skills. Cursor also sees them at `.cursor/skills` |
| `.agents/subagents/` | Subagents. Cursor also sees them at `.cursor/agents` |
| `.agents/templates/migration-plans/` | Plan, checklist, logic report, golden response sheet |
| `.agents/templates/verification/` | Golden test report HTML contract |
| `.agents/schemas/` | JSON shapes for specs, plans, and parity results |
| `.migra/` | Written per migration. Not part of this catalog |

Create `.migra/` in the workspace that holds the Laravel app and the Laravel Go app. Copy `.agents/templates/migration-plans/config.yaml.tmpl` to `.migra/config.yaml` and set `legacy.path`, `target.path`, and `draft.path`.

## Two reports

- **Logic report:** `.migra/migration/<id>/plan/logic-parity.md` — each business rule, validation rule, DB effect, and side effect, scored `PASS`, `FAIL`, `PARTIAL`, `WAIVED`, or `TODO`.
- **Golden test report:** `.migra/verification/<id>/response-parity/report.html` — the same HTTP scenarios against Laravel and Laravel Go, field by field. Legacy responses are the golden values. The score sheet next to the plan is `response-parity.md`.

An endpoint is done when the doc is approved, both reports have no unexplained failure, the Laravel Go feature tests pass, and no generated stub remains on a path users can hit.

Catalog: [CATALOG.md](CATALOG.md). Shapes: the repo root [AGENTS.md](../AGENTS.md).
