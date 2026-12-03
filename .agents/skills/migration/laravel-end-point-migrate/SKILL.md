---
name: laravel-end-point-migrate
description: >-
  Migrates one Laravel HTTP endpoint to Laravel Go using an approved endpoint doc, a logic report (logic-parity.md), a golden test report (response-parity HTML), and passing tests. Use when migrating a single endpoint end-to-end.
---

# laravel-end-point-migrate

# Purpose

Migrate **one Laravel HTTP endpoint** to **Laravel Go** using legacy2go’s five factors, in order:

1. **Endpoint doc** — comprehensive legacy map (classes, methods, lines, call graph) before any Go code
2. **Planning files** — plan, checklist, logic/response parity sheets, progress report (% migrated)
3. **Logic parity** — same business rules, DB effects, and side effects as Laravel
4. **Response parity** — same HTTP status, headers, and body for equivalent inputs
5. **Passing tests** — generated and related tests must pass (compile ≠ done)

This skill orchestrates the full endpoint slice. Each phase is owned by a subagent under `.agents/subagents/`. Read that file and run its skills for the phase. Do not reimplement the phase here.

| Phase | Subagent | File | Skills that subagent runs for this phase |
|------:|----------|------|------------------------------------------|
| 1 | `discovery-agent` | `.agents/subagents/discovery-agent.md` | `project-discovery` → `laravel-analysis` → `dependency-analysis` → `database-analysis` |
| 2 | `analysis-agent` | `.agents/subagents/analysis-agent.md` | `endpoint-analysis` → `dependency-analysis` → `business-logic-analysis` → `database-analysis` |
| 3 | `specification-agent`, then `migration-planner-agent` | `.agents/subagents/specification-agent.md`, `.agents/subagents/migration-planner-agent.md` | Spec: `business-logic-analysis` → `behavioral-specification`. Plan: read that spec, then `dependency-analysis` → `migration-planning` → `laravel-to-go` → `go-architecture` |
| 4 | `migration-agent` | `.agents/subagents/migration-agent.md` | `go-architecture` → `laravel-to-go` → `go-implementation` (implement only; do not start this skill again) |
| 5 | `verification-agent` | `.agents/subagents/verification-agent.md` | `response-parity` → `behavioral-verification` |
| 6 | `test-agent` | `.agents/subagents/test-agent.md` | Read the Phase 3 spec (`behavioral-specification`), then `test-generation` |
| 7 | `review-agent` | `.agents/subagents/review-agent.md` | `migration-review` → `behavioral-verification` → `go-architecture` |

## Using subagents

1. At the start of a phase, read the subagent file in the table. Follow that file for the phase.
2. Run only the skills listed for that phase, in that order.
3. Write this skill's required artifacts to the paths in **Outputs**. Subagent files may name other defaults (`.migra/legacy-analysis/`, shared `.migra/analysis/`, shared `.migra/graph/`). For this slice those do not replace the endpoint layout: shared overview in `.migra/LEGACY-PROJECT.md`, endpoint analysis in `analysis/`, graphs in `graph/`, factor Markdown in `plan/`, specs in `.migra/specs/`, verification in `.migra/verification/<id>/`.
4. `.agents/subagents/go-migrator.md` starts this skill. Do not call `go-migrator` from inside a phase.
5. No subagent sets `plan/ENDPOINT-DOC.md` to `approved`. Only an explicit user approval in the same request does that.

# When to use

When the user selects a specific Laravel endpoint (method + path) to migrate to Laravel Go, or asks to run an end-to-end endpoint migration following the factor pipeline.

# Inputs

- HTTP method + path (or endpoint id)
- Path to the project and `.migra/` knowledge base
- Paths to legacy Laravel app and target Laravel Go app (from `.migra/config.yaml` when present)
- Optional: existing analysis/spec under `.migra/`

## Legacy path resolution

Resolve the Laravel root in this order (stop at first hit):

1. `legacy.path` from `.migra/config.yaml` (must contain `artisan` or `composer.json`)
2. The Laravel path the user passed to `go run ./cmd/legacy2go write`
3. A path the user names in the request

The root is the directory that contains `artisan` or `composer.json`.

All analysis for this skill must read PHP/Laravel sources from the resolved legacy path.
# Outputs

All factor artifacts for a slice live in **one endpoint folder**. Factor Markdown lives in that folder’s **`plan/`** directory. Create directories if missing:

```text
.migra/
├── LEGACY-PROJECT.md              # Phase 1 — shared legacy project overview
└── migration/<endpoint_id>/
    ├── analysis/                  # Phase 2 — endpoint-scoped analysis outputs
    ├── graph/                     # Phase 2 — endpoint-scoped dependency / call graphs
    └── plan/                      # factor Markdown for this endpoint
        ├── ENDPOINT-DOC.md        # Factor 1 / Phase 2
        ├── plan.md                # Factor 2 / Phase 3
        ├── checklist.md           # Factor 2 / Phase 3
        ├── logic-parity.md        # Factor 3 / Phase 4
        ├── response-parity.md     # Factor 4 / Phase 5
        └── report.md              # progress (% migrated)
```

| Phase | Factor | Artifact |
|------:|--------|----------|
| 1 | — | `.migra/LEGACY-PROJECT.md` (shared; not per-endpoint) |
| 1 | — | `.migra/migration/<id>/analysis/` (endpoint-scoped) |
| 1 | — | `.migra/migration/<id>/graph/` (endpoint-scoped) |
| 2 | 1 | `.migra/migration/<id>/plan/ENDPOINT-DOC.md` |
| 3 | 2 | `.migra/migration/<id>/plan/plan.md` |
| 3 | 2 | `.migra/migration/<id>/plan/checklist.md` |
| 4 | 3 | `.migra/migration/<id>/plan/logic-parity.md` |
| 5 | 4 | `.migra/migration/<id>/plan/response-parity.md` |
| 3 | 2/progress | `.migra/migration/<id>/plan/report.md` (% migrated) |

Fill from `.agents/templates/migration-plans/` (`LEGACY-PROJECT.md.tmpl`, `ENDPOINT-DOC.md.tmpl`, `plan.md.tmpl`, `checklist.md.tmpl`, `logic-parity.md.tmpl`, `response-parity.md.tmpl`, `report.md.tmpl`).

Plus, as the pipeline advances:

- Endpoint analysis / graph under `.migra/migration/<id>/analysis/` and `.migra/migration/<id>/graph/` (not the shared top-level `.migra/analysis/` or `.migra/graph/`)
- Behavioral spec from `specification-agent` under `.migra/specs/` (Phase 3)
- Laravel Go implementation in the **target** app (not inside legacy2go)
- Tests in the target app
- Verification under `.migra/verification/<id>/`

# Workflow

Execute **phases in order** (Phase 1 … Phase 7). Inside a phase, complete its steps in order. Do not skip phase gates.

| Phase | Name | Factor | Gate before next phase |
|------:|------|--------|------------------------|
| 1 | Slice setup | — | Endpoint folder + `analysis/` + `graph/` + `plan/` exist; legacy root resolved; `LEGACY-PROJECT.md` present |
| 2 | Endpoint documentation | 1 | `plan/ENDPOINT-DOC.md` status = `approved` |
| 3 | Planning pack | 2 | Spec under `.migra/specs/`; all planning artifacts seeded in `plan/` |
| 4 | Logic parity | 3 | Logic rows tracked; no unexplained gaps for in-scope rules |
| 5 | Response parity | 4 | Response rows tracked; no open `FAIL` without owner/waiver |
| 6 | Passing tests | 5 | Slice tests green (compile ≠ done) |
| 7 | Close-out | — | Review done; report % final; PR/MR opened when requested |

---

## Phase 1 — Slice setup

**Agent:** `discovery-agent`

**Goal:** Lock the endpoint identity, resolve paths, create the artifact folder, and capture shared legacy project context before any factor work.

### Step 1.1 — Confirm the slice

1. Confirm HTTP method + path (or endpoint id) with the user if ambiguous.
2. Assign a stable `endpoint_id` slug (e.g. `POST-api-videos-id-publish`).

### Step 1.2 — Resolve project paths

1. Resolve the legacy Laravel root (see **Legacy path resolution**).
2. Resolve the Laravel Go app from `target.path` in `.migra/config.yaml` when present. The mechanical draft from this tool is the `-o` directory (`generated/`, `queue.json`, `MIGRATION.md`).
3. Confirm `.migra/` knowledge base is available for this project.
4. When `<out>/queue.json` is missing, run `go run ./cmd/legacy2go write <laravel-path> -o <out>`.
5. Read `MIGRATION.md` and the queue item for this endpoint (`source_text`, `depends_on`) before tracing the whole PHP tree. Open PHP when the status is `review` or `manual`, or when the scanner left a note.

### Step 1.3 — Check migration context

1. Read `.migra/PRIORITIES.md` / `ROADMAP.md` / `PROCESS.md` if present.
2. Stop if shared foundations required by this endpoint are missing and not in scope.

### Step 1.4 — Create the endpoint folder

1. **Create** `.migra/migration/` if it does not exist.
2. **Create** `.migra/migration/<endpoint_id>/` if it does not exist.
3. **Create** `.migra/migration/<endpoint_id>/analysis/` if it does not exist.
4. **Create** `.migra/migration/<endpoint_id>/graph/` if it does not exist.
5. **Create** `.migra/migration/<endpoint_id>/plan/` if it does not exist.
6. From here on, write **all** per-endpoint factor files **only** inside `plan/`, and analysis outputs and graphs **only** inside `analysis/` and `graph/`.

### Step 1.5 — Document the legacy Laravel project

Create or refresh the **shared** project overview at `.migra/LEGACY-PROJECT.md` (not inside the endpoint folder). Fill from `LEGACY-PROJECT.md.tmpl`.

1. If `.migra/LEGACY-PROJECT.md` already exists and still matches the resolved legacy root, **reuse** it; refresh only when versions, packages, routes, DB, or run instructions changed.
2. Read `.agents/subagents/discovery-agent.md` and let `discovery-agent` run `project-discovery`, then `laravel-analysis`, `dependency-analysis`, and `database-analysis`. Prefer those skills and deterministic reads of `composer.json` / `composer.lock`, `.env.example`, README, Docker/Sail, `phpunit.xml*`, config, and route files over guessing. The shared overview for this skill is still `.migra/LEGACY-PROJECT.md`.
3. Document at minimum:
   - PHP version constraint and Laravel version
   - Installed Composer packages (`require` and `require-dev`, with locked versions when available)
   - Database driver / version (or Docker image) and related persistence (Redis, queue, cache)
   - Full or summarized **routes inventory** (method, URI, name, action; note route files)
   - How to **run the project locally** (install, env, services, migrate/seed, serve)
   - How to **make an HTTP request** (base URL, auth, example curl/HTTP)
   - How to **run tests** (command, config, filtering tips)
   - Other generally important ops facts (auth stack, queues/scheduler, storage, external services, CI/Docker)
4. Cite evidence and confidence for important claims; mark unknowns as `UNKNOWN`.
5. Do not invent versions, packages, routes, or run commands.

**Phase 1 gate:** Legacy root resolved; `.migra/migration/<endpoint_id>/` with `analysis/`, `graph/`, and `plan/` exists; `.migra/LEGACY-PROJECT.md` exists and covers runtime, packages, routes, DB, local run, requests, and tests.

---

## Phase 2 — Endpoint documentation (Factor 1)

**Agent:** `analysis-agent`

**Goal:** Produce a comprehensive, evidence-backed legacy map. **Hard gate:** no Go code until the doc is **approved**.

### Step 2.1 — Trace the request path

1. Trace route → middleware → controller → FormRequest/validation → policies → services → models/DB → events/jobs/cache/external APIs → response.
2. Prefer deterministic tools and existing analysis skills over guessing.

### Step 2.2 — Run focused analysis skills

Read `.agents/subagents/analysis-agent.md` and let `analysis-agent` run, in order:

1. `endpoint-analysis` — full HTTP path for this endpoint.
2. `dependency-analysis` — collaborator graph.
3. `business-logic-analysis` — rules with confidence.
4. `database-analysis` — tables, queries, writes, transactions.

Write supporting artifacts for **this endpoint only** under:

- `.migra/migration/<id>/analysis/` — analysis JSON/Markdown from the skills above
- `.migra/migration/<id>/graph/` — dependency / call graphs for this endpoint

Do **not** write this endpoint’s analysis or graph into shared `.migra/analysis/` or `.migra/graph/`.

### Step 2.3 — Draft `ENDPOINT-DOC.md`

1. Fill `.migra/migration/<id>/plan/ENDPOINT-DOC.md` from `ENDPOINT-DOC.md.tmpl`.
2. Include at minimum:
   - Call graph with **file + lines + method**
   - Collaborating classes
   - Validation, authorization, business rules (with confidence)
   - Database effects and side effects
   - Success and error response shapes
   - Existing Laravel tests as evidence

### Step 2.4 — Mark uncertainty

1. Mark open questions explicitly.
2. Mark `CONFLICTING` claims explicitly; do not silently pick a side.
3. Set doc status to `draft`.

### Step 2.5 — Human approval (hard gate)

1. Present the draft endpoint doc for human review.
2. Obtain **human approval** (`approved`) before Phase 4.
3. Do **not** write Go until status is `approved`.

### Step 2.6 — Update progress

1. Update `.migra/migration/<id>/plan/report.md` (doc portion toward overall %).

**Phase 2 gate:** `plan/ENDPOINT-DOC.md` exists and status is `approved`.

**Stop:** Do not write Go until the endpoint doc is **approved**.

---

## Phase 3 — Planning pack (Factor 2)

**Agents:** `specification-agent`, then `migration-planner-agent`.

**Goal:** Write the behavioral spec from the approved endpoint doc, then seed plan, checklist, and parity sheets from that spec and the doc.

### Step 3.1 — Confirm folder ready

1. Ensure `.migra/migration/<id>/plan/` exists (from Phase 1).
2. Confirm Phase 2 gate passed (`plan/ENDPOINT-DOC.md` approved).

### Step 3.2 — Behavioral specification

1. Read `.agents/subagents/specification-agent.md`.
2. `specification-agent` runs `business-logic-analysis` against the approved endpoint analysis, then `behavioral-specification`.
3. Write the spec under `.migra/specs/` (JSON plus derived Markdown). Describe behavior, not the Go implementation.
4. The approved `plan/ENDPOINT-DOC.md` is the human gate for this slice. Do not add a second stop, and do not change doc status in this step.

### Step 3.3 — Write the plan

1. Read `.agents/subagents/migration-planner-agent.md`.
2. `migration-planner-agent` reads the spec, then runs `dependency-analysis`, `migration-planning`, `laravel-to-go`, and `go-architecture` at plan level. It does not implement Go.
3. Create or update `plan/plan.md` from `plan.md.tmpl`.
4. Cover prerequisites, Go components, implementation steps, and verification requirements.

### Step 3.4 — Write the checklist

1. Create or update `plan/checklist.md` from `checklist.md.tmpl`.
2. Include detailed gate checklist items for later phases.

### Step 3.5 — Seed logic parity sheet

1. Create or update `plan/logic-parity.md` from `logic-parity.md.tmpl`.
2. Seed rows from the spec and the endpoint doc (business rules, DB effects, side effects).

### Step 3.6 — Seed response parity sheet

1. Create or update `plan/response-parity.md` from `response-parity.md.tmpl`.
2. Seed rows from success and error scenarios in the spec and the endpoint doc.

### Step 3.7 — Baseline the progress report

1. Create or update `plan/report.md` from `report.md.tmpl`.
2. Set baseline % (doc approved ≈ factor 1 complete; planning filled for factor 2).

### Step 3.8 — Structured plan JSON

1. Produce or update structured plan JSON in `plan/` per `.agents/schemas/migration-plan.schema.json` when the planner skill emits it.
2. Keep the Markdown pack for humans and parity tracking. The spec from Step 3.2 stays under `.migra/specs/`.

**Phase 3 gate:** A behavioral spec exists under `.migra/specs/`. `plan/plan.md`, `plan/checklist.md`, `plan/logic-parity.md`, `plan/response-parity.md`, and `plan/report.md` exist and are seeded from that spec and the approved endpoint doc.

---

## Phase 4 — Logic parity (Factor 3)

**Agent:** `migration-agent`

**Goal:** Implement Laravel Go behavior that matches Laravel business rules, DB effects, and side effects. Track each rule in the logic report, `plan/logic-parity.md`.

### Step 4.1 — Align with target architecture

1. Read `.agents/subagents/migration-agent.md` and delegate implementation to `migration-agent`.
2. For this phase it runs `go-architecture` (existing target layout), `laravel-to-go`, then `go-implementation`. It does not start `laravel-end-point-migrate`, `go-migrator`, or later phases.
3. Do not invent a new layout per endpoint.

### Step 4.2 — Implement the endpoint slice

1. Confirm `plan/ENDPOINT-DOC.md` is still `approved`.
2. `migration-agent` implements with `go-implementation` against the approved doc, the plan, the spec, and the `queue.json` item.
3. Start from the generated stub. Replace `501`, echoed form input, and empty `Handle`. Register new jobs, listeners, commands, and migrations in the `All` slice.
4. Preserve observable Laravel behavior; never invent legacy behavior.

### Step 4.3 — Score logic parity rows

1. For each row in `plan/logic-parity.md`, set status `PASS` | `FAIL` | `PARTIAL` | `WAIVED` | `TODO`.
2. Record the Go location for each scored row.
3. Do not mark `PASS` without evidence (code + tests or verification).

### Step 4.4 — Update progress

1. Update `plan/report.md` logic %.

**Phase 4 gate:** In-scope logic rows are scored; unexplained `FAIL` / `CONFLICTING` are not left open.

---

## Phase 5 — Response parity (Factor 4)

**Agent:** `verification-agent`

**Goal:** Match HTTP status, relevant headers, and body for equivalent inputs. The score sheet is `plan/response-parity.md`. The golden test report is `.migra/verification/<id>/response-parity/report.html`. Read `.agents/subagents/verification-agent.md` and delegate the comparison to `verification-agent`. It runs `response-parity` for dual-call tests, field diffs, match percent, and that HTML report, then `behavioral-verification` for non-HTTP effects.

### Step 5.1 — Compare responses

1. `verification-agent` runs `response-parity`: same inputs against legacy and Go; deep-compare fields.
2. Check status, relevant headers, and body/error shape.
3. Produce `.migra/verification/<id>/response-parity/{results.json,report.html}`.

### Step 5.2 — Fill response parity sheet

1. Fill `plan/response-parity.md` for success and error scenarios from `results.json`.
2. Leave no open `FAIL` without owner or waiver.

### Step 5.3 — Broader runtime verification when needed

1. `verification-agent` runs `behavioral-verification` for non-HTTP dimensions (DB, events, jobs, …).
2. Keep HTTP field reports under `.migra/verification/<id>/response-parity/`.

### Step 5.4 — Update progress

1. Update `plan/report.md` response % from the parity run / sheet.

**Phase 5 gate:** Response rows tracked; HTML/JSON parity artifacts present when servers or fixtures were available; no unexplained open `FAIL`.

---

## Phase 6 — Passing tests (Factor 5)

**Agent:** `test-agent`

**Goal:** Generate and run behavioral tests for the slice until green. Compilation alone is failure.

### Step 6.1 — Generate tests

1. Read `.agents/subagents/test-agent.md` and delegate to `test-agent`.
2. It reads the Phase 3 behavioral spec, then runs `test-generation` from legacy tests, the endpoint doc, and that spec. It does not rewrite the spec.
3. Place tests in the **target** Laravel Go app.

### Step 6.2 — Cover behavior, not only compile

1. Cover business rules and error cases from the endpoint doc / parity sheets.
2. Reject “compiles” as success for this factor.

### Step 6.3 — Run until green

1. Run the slice test suite.
2. Fix failures until the suite is green.

### Step 6.4 — Record results

1. Record results on `plan/checklist.md`.
2. Update `plan/report.md` tests %.

**Phase 6 gate:** Slice tests pass; checklist and report reflect Factor 5 complete.

---

## Phase 7 — Close-out

**Agent:** `review-agent`

**Goal:** Finalize progress, review the migration, and hand off (PR/MR + priorities).

### Step 7.1 — Finalize progress report

1. Recalculate **total migrated %** in `plan/report.md`.
2. Suggested weights: doc 15%, plan 10%, logic 30%, response 25%, tests 20%.

### Step 7.2 — Review

1. Read `.agents/subagents/review-agent.md` and delegate the review to `review-agent`.
2. It runs `migration-review`, then `behavioral-verification`, then `go-architecture`.
3. Resolve review findings that block merge for this slice.

### Step 7.3 — Hand off

1. Open PR/MR linking the endpoint folder (doc + plan pack + report) when requested.
2. Update `.migra/PRIORITIES.md` migrated % when applicable.

**Phase 7 gate:** Report finalized; review complete; handoff artifacts linked.

# Rules

1. **Create folders first** — ensure `.migra/migration/<endpoint_id>/`, `analysis/`, `graph/`, and `plan/` exist before writing any per-endpoint artifacts.
2. **Keep factor files in `plan/`** — `ENDPOINT-DOC.md`, `plan.md`, `checklist.md`, `logic-parity.md`, `response-parity.md`, and `report.md` stay under `.migra/migration/<endpoint_id>/plan/`. Analysis and graphs stay under `analysis/` and `graph/`. Do not scatter them under `.migra/docs/endpoints/`, shared `.migra/analysis/`, or shared `.migra/graph/`.
3. **Shared legacy overview** — keep project-wide context in `.migra/LEGACY-PROJECT.md`; reuse across endpoints; refresh when the legacy app changes.
4. **Doc first** — no Go implementation before an **approved** `plan/ENDPOINT-DOC.md`.
5. Never invent legacy behavior.
6. Do not present AI-only claims as `CONFIRMED`.
7. Treat **logic parity** and **response parity** as separate gates; both required.
8. Follow existing target Laravel Go architecture; do not invent a new layout per endpoint.
9. Prefer small, composable outputs other skills can consume.
10. Compilation alone is failure for Factor 5.
11. Update `plan/report.md` whenever a factor gate moves.
12. One endpoint (or tightly scoped domain) per run of this skill.

# Evidence requirements

Every important business rule or behavioral claim must cite evidence (`SOURCE_CODE`, `ROUTE`, `TEST`, `DATABASE`, `RUNTIME_TRACE`, `CONFIGURATION`, `DOCUMENTATION`, or `GIT_HISTORY`) with file and line ranges when possible.

Confidence: `CONFIRMED` | `INFERRED` | `UNKNOWN` | `CONFLICTING`.

# Failure conditions

- Endpoint method/path or project paths missing
- Unable to resolve the legacy Laravel root (`legacy.path` invalid, or the given path has no `artisan` or `composer.json`)
- `.migra/LEGACY-PROJECT.md` missing after Phase 1, or missing required sections (runtime, packages, routes, DB, local run, requests, tests)
- `.migra/migration/<endpoint_id>/` (including `analysis/`, `graph/`, and `plan/`) not created before writing artifacts
- Endpoint analysis or graph written to shared `.migra/analysis/` / `.migra/graph/` instead of the endpoint folder
- Factor Markdown written outside `plan/` (endpoint root, `.migra/docs/endpoints/`, or elsewhere)
- Endpoint doc missing from `plan/`, or not **approved**, while Go code was requested/started
- Planning pack incomplete (no spec under `.migra/specs/`, or missing `plan/ENDPOINT-DOC.md`, `plan/plan.md`, `plan/checklist.md`, `plan/logic-parity.md`, `plan/response-parity.md`, `plan/report.md`)
- A phase ran without reading its subagent file under `.agents/subagents/`
- Logic or response parity left with unexplained `FAIL` / `CONFLICTING`
- Tests failing or only “compiles” claimed as success
- No evidence for a claim marked `CONFIRMED`
- Unable to locate route, controller, or critical collaborators

# Examples

See `testdata/blog`, `.agents/templates/migration-plans/`, and `.agents/docs/migration-workflow.md`.

Invoke as `/laravel-end-point-migrate` with a concrete endpoint (e.g. `POST /api/videos/{id}/publish`).

After this skill has created the endpoint folder, resume the unfinished phases with `/continue-endpoint-migration`. That skill does not restart the slice. It still stops until `plan/ENDPOINT-DOC.md` is `approved`.

