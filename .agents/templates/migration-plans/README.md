# Migration plan templates

Copy these into a target project's `.migra/` knowledge base when starting a Laravel → Laravel Go migration.

## Main factors (step-by-step)

Every endpoint migration is driven by these factors, in order:

| Step | Factor | Why it matters |
|-----:|--------|----------------|
| 1 | **Endpoint doc** | Comprehensive legacy map (classes, methods, lines, call graph) so humans and AI work from one dense artifact instead of re-exploring the whole codebase |
| 2 | **Planning files** | Plan, checklist, response/logic parity trackers, and progress report (% migrated) |
| 3 | **Logic parity** | Same business rules, side effects, DB/events/jobs as Laravel |
| 4 | **Response parity** | Same HTTP status, headers, and body shape/values as legacy for equivalent inputs |
| 5 | **Passing tests** | Generated (and existing) tests must pass; green compile is not enough |

An endpoint is **done** only when docs + plans are complete, logic and response parity are verified, tests pass, and the report reflects progress.

## Templates

| Template | Destination | Role |
|----------|-------------|------|
| `ROADMAP.md.tmpl` | `.migra/ROADMAP.md` | Program manifesto and factor-based phases |
| `PRIORITIES.md.tmpl` | `.migra/PRIORITIES.md` | Ordered endpoints/domains |
| `PROCESS.md.tmpl` | `.migra/PROCESS.md` | Gates tied to the five factors |
| `config.yaml.tmpl` | `.migra/config.yaml` | Project config (`legacy.path`, `target.path`, draft output) |
| `LEGACY-PROJECT.md.tmpl` | `.migra/LEGACY-PROJECT.md` | Phase 1 — shared legacy project overview (versions, packages, routes, run/test) |
| `ENDPOINT-DOC.md.tmpl` | `.migra/migration/<id>/plan/ENDPOINT-DOC.md` | Factor 1 — comprehensive legacy endpoint doc |
| `plan.md.tmpl` | `.migra/migration/<id>/plan/plan.md` | Factor 2 — migration plan for one slice |
| `checklist.md.tmpl` | `.migra/migration/<id>/plan/checklist.md` | Factor 2 — detailed checklist |
| `response-parity.md.tmpl` | `.migra/migration/<id>/plan/response-parity.md` | Factor 4 — golden response sheet (HTML report is separate) |
| `logic-parity.md.tmpl` | `.migra/migration/<id>/plan/logic-parity.md` | Factor 3 — logic report |
| `report.md.tmpl` | `.migra/migration/<id>/plan/report.md` | Factor 2/progress — % migrated so far |

HTML field-diff reports for Factor 4 are produced by the `response-parity` skill into `.migra/verification/<id>/response-parity/` (see `.agents/templates/verification/response-parity-report.html.tmpl`).

The process report (plan, checklist, parity sheets, progress) is one HTML page built from these Markdown files:

```bash
make migration-report
```

That writes `.migra/reports/migration.html` using the `migration-report` skill template (`.agents/skills/verification/migration-report/migration-report.html.tmpl`) and opens it.

Machine config stays in `.migra/config.yaml`. Structured plans may also live as JSON under `.migra/migration/` (see `.agents/schemas/migration-plan.schema.json`).

All per-endpoint factor files live in **one folder**: `.migra/migration/<id>/plan/`. Create `migration/`, `<id>/`, and `plan/` before writing artifacts.

## Suggested layout after copy

```text
.migra/
├── config.yaml
├── ROADMAP.md
├── PRIORITIES.md
├── PROCESS.md
├── LEGACY-PROJECT.md            # Phase 1 — shared legacy overview
├── discovery/
├── specs/
├── migration/
│   └── <id>/
│       ├── analysis/            # endpoint-scoped analysis
│       ├── graph/               # endpoint-scoped graphs
│       └── plan/
│           ├── ENDPOINT-DOC.md  # Factor 1 (before code)
│           ├── plan.md
│           ├── checklist.md
│           ├── logic-parity.md
│           ├── response-parity.md
│           └── report.md        # includes % migrated
├── verification/
└── reports/
```

Per-endpoint analysis and graphs live under `.migra/migration/<id>/analysis/` and `.migra/migration/<id>/graph/`, not shared top-level `.migra/analysis/` / `.migra/graph/`.
