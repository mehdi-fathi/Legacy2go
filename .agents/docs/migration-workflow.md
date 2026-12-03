# Migration Workflow

Laravel → Laravel Go, one endpoint at a time, driven by five factors.

## Main factors

| Step | Factor | Meaning |
|-----:|--------|---------|
| 1 | Endpoint doc | Comprehensive legacy map (classes, methods, lines) **before** coding |
| 2 | Planning files | Plan, checklist, logic/response parity sheets, progress report |
| 3 | Logic parity | Same business rules and side effects as Laravel |
| 4 | Response parity | Same HTTP status/body/errors as legacy for the same inputs |
| 5 | Passing tests | Generated and related tests must pass |

Templates: [`.agents/templates/migration-plans/`](../templates/migration-plans/).

## Project manifesto

| File | Purpose |
|------|---------|
| `ROADMAP.md` | Goals, factors, phases, definition of done |
| `PRIORITIES.md` | What to migrate first (+ % from reports) |
| `PROCESS.md` | Factor gates and hard rules |

## Pipeline

```text
1. Install legacy2go
2. Initialize `.migra/` (roadmap / priorities / process)
3. Detect Laravel application
4. Analyze Laravel repository
5. Build dependency graph
6. Select endpoint (PRIORITIES.md)
7. Create `.migra/migration/<id>/` (`analysis/`, `graph/`, `plan/`)
8. Generate comprehensive endpoint doc     ← Factor 1 (hard gate)
   (.migra/migration/<id>/plan/ENDPOINT-DOC.md)
9. Human reviews / approves endpoint doc
10. Create planning pack                   ← Factor 2
   (.migra/migration/<id>/plan/{plan,checklist,logic-parity,response-parity,report})
11. Generate behavioral specification (from doc + analysis)
12. Implement Laravel Go for logic parity      ← Factor 3
13. Verify response parity vs Laravel      ← Factor 4
14. Generate / run tests until green       ← Factor 5
15. Update report (% migrated)
16. Migration review
17. Create PR/MR
```

Do not jump to Laravel Go generation before an approved endpoint doc and planning pack in `.migra/migration/<id>/plan/`.

## HTML process report

`make migration-report` runs the `migration-report` skill: it reads project and endpoint Markdown under `.migra/` and opens `.migra/reports/migration.html` (plan, checklist, parity sheets, and progress).
