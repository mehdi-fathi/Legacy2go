---
name: continue-endpoint-migration
description: >-
  Resumes one Laravel to Laravel Go endpoint migration and runs every remaining phase in order. Use after laravel-end-point-migrate, or when the user says continue, resume, or keep going the migration phases for an endpoint that already has .migra/migration artifacts.
---

# continue-endpoint-migration

# Purpose

Continue **one** endpoint slice that `laravel-end-point-migrate` already started. Detect the first unfinished phase and run from there through Phase 7. Do not restart discovery when the artifacts are already valid.

Phase steps, evidence rules, and failure conditions stay in `laravel-end-point-migrate`. This skill only decides **where to resume** and **that later phases keep going**.

Use the same subagents as `laravel-end-point-migrate` for the phase you resume. Read `.agents/subagents/<name>.md` and let that subagent run its skills. Do not reimplement the phase here. `go-migrator` starts this skill; do not call it from inside a phase. No subagent sets `plan/ENDPOINT-DOC.md` to `approved`.

# When to use

After `/laravel-end-point-migrate` has created `.migra/migration/<endpoint_id>/`, or when the user asks to continue that migration.

Do not use this skill to start a slice that has no endpoint folder. Run `laravel-end-point-migrate` first.

# Inputs

- Endpoint id, or HTTP method + path (for example `GET-api-news` or `GET /api/news`)
- `.migra/migration/<endpoint_id>/` from the previous run
- Optional: an explicit approval of `plan/ENDPOINT-DOC.md` in the user message

If several endpoint folders exist and the user did not name one, ask which id to continue. If only one folder exists, use it.

# Layout

Factor files live under `plan/`:

```text
.migra/migration/<endpoint_id>/
├── analysis/
├── graph/
└── plan/
    ├── ENDPOINT-DOC.md
    ├── plan.md
    ├── checklist.md
    ├── logic-parity.md
    ├── response-parity.md
    └── report.md
```

# Workflow

Copy and update this list as you go:

```text
Continue migration:
- [ ] 1. Resolve endpoint id and read plan/report.md
- [ ] 2. Detect the first unfinished phase
- [ ] 3. Honor the doc-approval stop
- [ ] 4. Run that phase, then each later phase, without pausing
- [ ] 5. Update plan/report.md after every phase
- [ ] 6. Stop on a real blocker; do not skip ahead
```

## Step 1 — Resolve the slice

1. Map method + path to the existing `endpoint_id` folder. Do not create a second folder for the same route.
2. Read `plan/ENDPOINT-DOC.md`, `plan/report.md`, and whichever later files exist.
3. Reuse `.migra/LEGACY-PROJECT.md` when it still matches the legacy root.

## Step 2 — Detect the first unfinished phase

Use the first row that is not done:

| Phase | Done when |
|------:|-----------|
| 1 | `.migra/LEGACY-PROJECT.md` exists and `<id>/` has `analysis/`, `graph/`, and `plan/` |
| 2 | `plan/ENDPOINT-DOC.md` exists and its **Status** line is `approved` |
| 3 | A spec exists under `.migra/specs/`, and `plan/plan.md`, `plan/checklist.md`, `plan/logic-parity.md`, `plan/response-parity.md`, and `plan/report.md` are seeded from that spec and the approved doc |
| 4 | In-scope logic rows are `PASS` or `WAIVED` with evidence, or a scored `FAIL` has an owner. No unexplained `FAIL` / `CONFLICTING` |
| 5 | Response rows are tracked the same way, and `.migra/verification/<id>/response-parity/` has `results.json` and `report.html` when a run was possible |
| 6 | Slice tests in the target Go app pass. Compile-only is not done |
| 7 | `plan/report.md` total % is recalculated and `migration-review` findings that block the slice are resolved |

`draft` and `reviewed` are not `approved`.

## Step 3 — Approval stop

This is the only planned stop.

1. If Phase 2 is not done, stop. Show the draft path and ask for approval.
2. Do **not** set **Status** to `approved` yourself.
3. If the user message explicitly approves that endpoint doc, set **Status** to `approved`, set doc progress to 100% in `plan/report.md`, then continue at Phase 3 in the same run.
4. Do not write Go code while status is anything other than `approved`.

## Step 4 — Keep going

After the doc is `approved`, execute Phase 3, then 4, then 5, then 6, then 7 in one run. Do not ask the user to start each phase.

Follow the matching phase in `laravel-end-point-migrate`. Read the subagent file, then run its skills:

| Phase | Subagent | File | Skills |
|------:|----------|------|--------|
| 1 | `discovery-agent` | `.agents/subagents/discovery-agent.md` | `project-discovery` → `laravel-analysis` → `dependency-analysis` → `database-analysis` |
| 2 | `analysis-agent` | `.agents/subagents/analysis-agent.md` | `endpoint-analysis` → `dependency-analysis` → `business-logic-analysis` → `database-analysis` |
| 3 | `specification-agent`, then `migration-planner-agent` | `.agents/subagents/specification-agent.md`, `.agents/subagents/migration-planner-agent.md` | Spec: `business-logic-analysis` → `behavioral-specification` under `.migra/specs/`. Plan: `dependency-analysis` → `migration-planning` → `laravel-to-go` → `go-architecture`. Templates in `.agents/templates/migration-plans/` |
| 4 | `migration-agent` | `.agents/subagents/migration-agent.md` | `go-architecture` → `laravel-to-go` → `go-implementation` (implement only) |
| 5 | `verification-agent` | `.agents/subagents/verification-agent.md` | `response-parity` → `behavioral-verification` |
| 6 | `test-agent` | `.agents/subagents/test-agent.md` | Read the Phase 3 spec, then `test-generation` |
| 7 | `review-agent` | `.agents/subagents/review-agent.md` | `migration-review` → `behavioral-verification` → `go-architecture`. Open a PR/MR only when the user asks |

Implement Go in the Laravel for Go app (`target.path` in `.migra/config.yaml`). Merge new files from the `legacy2go write` output into that app. Append to `All` slices and route files. Do not replace the skeleton `migrations.All`. Do not put application code inside `.migra/`.

## Step 5 — Progress

After each phase, update `plan/report.md` and the checklist boxes that phase closed.

Weights: doc 15%, plan 10%, logic 30%, response 25%, tests 20%.

## Step 6 — Blockers

Stop at the blocked phase. Do not mark a later phase done.

Stop when:

- The endpoint folder or `plan/ENDPOINT-DOC.md` is missing
- The doc is not approved and the user did not approve it in this message
- A logic or response row is `FAIL` or `CONFLICTING` without an owner or waiver
- Response parity cannot be run and no fixture/captured pair exists. Do not invent match percentages
- Slice tests fail
- A claim would be marked `CONFIRMED` without evidence

Report the blocker, the file to edit, and the phase that will run next.

# Rules

1. One endpoint per run.
2. Never invent legacy behavior.
3. Do not treat a draft doc as approved.
4. Keep factor Markdown in `plan/`. Keep analysis and graphs in `analysis/` and `graph/`.
5. Update `plan/report.md` when a phase moves.
6. Compilation alone is not Phase 6.
7. Phase 7 does not open a PR unless the user asks.

# Examples

```text
/continue-endpoint-migration GET /api/news
```

If `plan/ENDPOINT-DOC.md` is still `draft`, stop for approval.

```text
/continue-endpoint-migration GET-api-news
The endpoint doc is approved.
```

Set status to `approved`, then run Phase 3 through Phase 7.
