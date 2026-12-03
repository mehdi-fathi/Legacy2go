---
name: endpoint-analysis
description: >-
  Traces one Laravel HTTP endpoint from route through controller, services, DB, and side effects. Use when analyzing or migrating a single endpoint.
---

# endpoint-analysis

# Purpose

Given an HTTP method and path, discover the full endpoint surface: route, controller, middleware, validation, authorization, services, repositories, models, database effects, events, jobs, cache, external APIs, response, errors, and tests.

# When to use

When migrating or specifying a single endpoint.

# Inputs

- HTTP method + path (or endpoint id)
- Path to the project or relevant `.migra/` artifacts
- Optional focus scope (endpoint, module, domain)
- Legacy Laravel root from `.migra/config.yaml` `legacy.path`, or the path passed to `legacy2go write`

# Outputs

Write Markdown under `.migra/legacy-analysis/endpoint-analysis/` so later skills can understand the legacy HTTP surface without re-reading the PHP.

```text
.migra/legacy-analysis/endpoint-analysis/
├── endpoint-analysis-general.md   # shared middleware, auth, response, and error patterns
└── <endpoint-id>.md               # one file per endpoint, e.g. GET-api-posts.md
```

`<endpoint-id>` is the HTTP method plus the path (`GET-api-posts`). Read the folder first. Create or update the endpoint file for the scope, then refresh `endpoint-analysis-general.md` so its endpoint table and shared picture still match every sibling file.

Each endpoint file records route, controller, middleware, validation, authorization, services, models, database effects, events, jobs, response, errors, and tests, with evidence and confidence. The general file is the big picture, not a copy of every endpoint.

Understanding notes live under `.migra/legacy-analysis/`. Plans stay under `.migra/migration/`. Verification stays under `.migra/verification/`.

# Workflow

1. Read `.migra/legacy-analysis/endpoint-analysis/` before tracing code again.
2. Resolve the legacy root (`legacy.path` or the `legacy2go write` path) and analyze routes and controllers there.
3. Gather deterministic facts (prefer code and tests over guessing).
4. Record evidence for each important claim.
5. Assign confidence: `CONFIRMED`, `INFERRED`, `UNKNOWN`, or `CONFLICTING`.
6. Write or update `<endpoint-id>.md` for the endpoint in scope.
7. Update `endpoint-analysis-general.md` from all endpoint files in that folder.

# Rules

1. Never invent legacy behavior.
2. Do not present AI-only claims as `CONFIRMED`.
3. Prefer small, composable outputs that other skills can consume.
4. Follow existing target architecture when migration-related.
5. Keep the general file consistent with the endpoint files. Do not leave an endpoint file out of the general table.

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

