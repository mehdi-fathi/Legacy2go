---
name: laravel-analysis
description: >-
  Inventories Laravel structures (routes, controllers, models, events, jobs, migrations). Use after project discovery on a Laravel app targeted for Laravel Go migration.
---

# laravel-analysis

# Purpose

Analyze Laravel-specific structures (routes, controllers, middleware, FormRequests, policies, services, Eloquent models, events, jobs, migrations, tests, and related artifacts). Prefer deterministic code analysis for facts.

# When to use

After project discovery on a Laravel/PHP application targeted for Laravel Go migration.

# Inputs

- Path to the project or relevant `.migra/` artifacts
- Optional focus scope (endpoint, module, domain)
- Legacy Laravel root from `.migra/config.yaml` `legacy.path`, or the path passed to `legacy2go write`

# Outputs

Write Markdown under `.migra/legacy-analysis/laravel-analysis/` so later skills can understand Laravel structures without re-inventorying the app.

```text
.migra/legacy-analysis/laravel-analysis/
├── laravel-analysis-general.md   # routes, models, jobs, events, migrations
└── <endpoint-id>.md              # only when this run is scoped to one endpoint
```

`<endpoint-id>` is the HTTP method plus the path (`GET-api-posts`). Always update `laravel-analysis-general.md`. Add or update an endpoint file only when the run is scoped to one endpoint, and list that file in the general table.

Understanding notes live under `.migra/legacy-analysis/`. Plans stay under `.migra/migration/`. Verification stays under `.migra/verification/`.

# Workflow

1. Read `.migra/legacy-analysis/laravel-analysis/` and `project-discovery-general.md` before scanning again.
2. Confirm the legacy root contains `artisan`. Use `legacy.path` or the `legacy2go write` path.
3. Gather deterministic facts (prefer code over guessing).
4. Record evidence for each important claim.
5. Assign confidence: `CONFIRMED`, `INFERRED`, `UNKNOWN`, or `CONFLICTING`.
6. Update `laravel-analysis-general.md`. If the run is scoped to one endpoint, also write `<endpoint-id>.md` and link it from the general file.

# Rules

1. Never invent legacy behavior.
2. Do not present AI-only claims as `CONFIRMED`.
3. Prefer small, composable outputs that other skills can consume.
4. Follow existing target architecture when migration-related.
5. Keep `laravel-analysis-general.md` consistent with any endpoint files in that folder.

# Evidence requirements

Every important business rule or behavioral claim must cite evidence (`SOURCE_CODE`, `ROUTE`, `TEST`, `DATABASE`, `RUNTIME_TRACE`, `CONFIGURATION`, `DOCUMENTATION`, or `GIT_HISTORY`).

# Failure conditions

- Required inputs missing
- Conflicting evidence without a `CONFLICTING` flag
- No evidence for a claim marked `CONFIRMED`
- Unable to locate the relevant entry points or symbols

# Examples

See `testdata/blog`, the repo root `AGENTS.md`, and `.agents/CATALOG.md`.


# legacy2go scan

Before re-reading the whole PHP tree, run `go run ./cmd/legacy2go write <laravel-path> -o <out>` and read `<out>/inventory.json`, `<out>/plan.json`, `<out>/queue.json`, and `<out>/MIGRATION.md`. Each queue item includes `source_text` and `depends_on`. `generate` is a mechanical mapping. `review` still needs the PHP behavior. `manual` was not given a finished Go file. Use those files as evidence, then open the PHP the scanner could not interpret. Shapes for the target app are in the repo root `AGENTS.md`.

