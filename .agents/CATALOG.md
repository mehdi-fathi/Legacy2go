# Skill catalog

Adapted from the Migra toolkit (Laravel → Gin) for **Laravel → Laravel for Go**. Before writing Go, read the target app's `.agents/skills/writing-laravel-go-apps/SKILL.md` and the installed docs from `docs-path.sh`. Those match the `go.laravel.com` version in that app ([laravel/go](https://github.com/laravel/go) `0.x`). This repo's `AGENTS.md` is the scanner and port order. Run `go run ./cmd/legacy2go` from this repository. Do not import this repository into the Laravel Go app. Do not invent a Gin layout, and do not invent a framework call the installed docs do not show.

Skill identity is the leaf folder name. Invoke as `/go-migrator`.

## Pipeline

```text
go-migrator
  → discovery-agent
  → analysis-agent
  → specification-agent
  → migration-planner-agent
  → migration-agent          # logic report
  → verification-agent       # golden test report
  → test-agent
  → review-agent
```

`/go-migrator` reads `laravel-end-point-migrate`, then `continue-endpoint-migration`.

## Reports

| Name in chat | File |
| --- | --- |
| Logic report | `.migra/migration/<id>/plan/logic-parity.md` |
| Golden response sheet | `.migra/migration/<id>/plan/response-parity.md` |
| Golden test report | `.migra/verification/<id>/response-parity/report.html` |
| Process report | `.migra/reports/migration.html` |

Regenerate the process report with:

```bash
python3 .agents/skills/verification/migration-report/scripts/migration-report.py \
  --migra .migra \
  --template .agents/skills/verification/migration-report/migration-report.html.tmpl \
  --out .migra/reports/migration.html
```

## Skills

| Skill | Role |
| --- | --- |
| `project-discovery` | Map the Laravel app. Prefer `legacy2go write` output |
| `laravel-analysis` | Inventory routes, models, jobs, migrations |
| `endpoint-analysis` | Trace one HTTP endpoint |
| `business-logic-analysis` | Evidence-backed rules |
| `database-analysis` | Tables, writes, transactions |
| `dependency-analysis` | Collaborators |
| `behavioral-specification` | Behavior JSON, not Go |
| `migration-planning` | Plan pack, including both reports |
| `laravel-to-go` | PHP construct → Laravel Go call |
| `go-architecture` | Laravel Go layout |
| `go-implementation` | Finish the generated stub. Score the logic report |
| `test-generation` | `tests.New(t)` feature tests |
| `response-parity` | Golden test report |
| `behavioral-verification` | Jobs, mail, DB effects the body does not show |
| `migration-review` | Close-out |
| `migration-report` | HTML process report |
| `go-migrator` | One endpoint, end to end |
| `continue-endpoint-migration` | Resume the first unfinished phase |

## Subagents

`.agents/subagents/*.md`, also linked from `.cursor/agents/`.
