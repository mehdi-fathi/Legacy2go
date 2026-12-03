---
name: dependency-analysis
description: >-
  Builds Laravel dependency graphs (endpoint to service to model to DB, events, jobs). Use after discovery or endpoint analysis before specification or planning.
---

# dependency-analysis

# Purpose

Build dependency relationships (endpoint → controller → service → repository → model → database, and service → event → listener → job).

# When to use

After discovery or endpoint analysis, and before specification or migration planning.

# Inputs

- Path to the project or relevant `.migra/` artifacts
- Optional focus scope (endpoint, module, domain)

# Outputs

Write Markdown under `.migra/legacy-analysis/dependency-analysis/` so later skills can understand legacy collaborators without re-reading the PHP.

```text
.migra/legacy-analysis/dependency-analysis/
├── dependency-analysis-general.md   # shared services, models, events, and jobs
└── <endpoint-id>.md                 # one file per endpoint, e.g. GET-api-posts.md
```

`<endpoint-id>` is the HTTP method plus the path (`GET-api-posts`). Read the folder first. Create or update the endpoint file for the scope, then refresh `dependency-analysis-general.md` so its endpoint table and shared picture still match every sibling file.

Each endpoint file records the chain from route to controller, service, model, database, events, and jobs, with evidence and confidence. The general file is the big picture, not a copy of every endpoint.

Understanding notes live under `.migra/legacy-analysis/`. Plans stay under `.migra/migration/`. Verification stays under `.migra/verification/`.

# Workflow

1. Read `.migra/legacy-analysis/dependency-analysis/` and the matching `endpoint-analysis` notes before tracing code again.
2. Gather deterministic facts (prefer code over guessing).
3. Record evidence for each important claim.
4. Assign confidence: `CONFIRMED`, `INFERRED`, `UNKNOWN`, or `CONFLICTING`.
5. Write or update `<endpoint-id>.md` for the endpoint in scope.
6. Update `dependency-analysis-general.md` from all endpoint files in that folder.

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

