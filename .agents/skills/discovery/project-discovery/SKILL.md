---
name: project-discovery
description: >-
  Maps a Laravel repository structure (entry points, Composer, DB, queues, caches). Use at the start of a Laravel to Laravel Go migration before deeper analysis.
---

# project-discovery

# Purpose

Understand the structure of a Laravel repository: PHP/Laravel version, entry points, modules, Composer/build/test systems, databases, queues, caches, external services, and configuration. Confirm it is a suitable Laravel → Laravel Go migration source.

# When to use

At the start of a Laravel → Laravel Go migration engagement, before deeper Laravel or endpoint analysis.

# Inputs

- Path to the project or relevant `.migra/` artifacts
- Optional focus scope (endpoint, module, domain)
- Legacy Laravel path from `.migra/config.yaml` when present

# Outputs

Write Markdown under `.migra/legacy-analysis/project-discovery/` so later skills can understand the legacy repository without re-scanning it.

```text
.migra/legacy-analysis/project-discovery/
├── project-discovery-general.md   # stack, entry points, data stores, queues
└── <endpoint-id>.md               # only when this run is scoped to one endpoint
```

`<endpoint-id>` is the HTTP method plus the path (`GET-api-posts`). Always update `project-discovery-general.md`. Add or update an endpoint file only when the run is scoped to one endpoint, and list that file in the general table.

Understanding notes live under `.migra/legacy-analysis/`. Plans stay under `.migra/migration/`. Verification stays under `.migra/verification/`.

# Workflow

1. Read `.migra/legacy-analysis/project-discovery/` before scanning the repo again.
2. Resolve the legacy Laravel root:
   - Prefer `legacy.path` in `.migra/config.yaml`
   - Else the path passed to `go run ./cmd/legacy2go write`
   - The root contains `artisan` or `composer.json`
3. Gather deterministic facts from that path (prefer code and config over guessing).
4. Record evidence for each important claim.
5. Assign confidence: `CONFIRMED`, `INFERRED`, `UNKNOWN`, or `CONFLICTING`.
6. Update `project-discovery-general.md`. If the run is scoped to one endpoint, also write `<endpoint-id>.md` and link it from the general file.

# Rules

1. Never invent legacy behavior.
2. Do not present AI-only claims as `CONFIRMED`.
3. Prefer small, composable outputs that other skills can consume.
4. Follow existing target architecture when migration-related.
5. Resolve the Laravel app from `legacy.path` or the path given to `legacy2go write`. Do not assume a sibling folder name.
6. Keep `project-discovery-general.md` consistent with any endpoint files in that folder.

# Evidence requirements

Every important business rule or behavioral claim must cite evidence (`SOURCE_CODE`, `ROUTE`, `TEST`, `DATABASE`, `RUNTIME_TRACE`, `CONFIGURATION`, `DOCUMENTATION`, or `GIT_HISTORY`).

# Failure conditions

- Required inputs missing
- Configured `legacy.path` or the given Laravel path is missing or is not a Laravel app (`artisan` or `composer.json`)
- Conflicting evidence without a `CONFLICTING` flag
- No evidence for a claim marked `CONFIRMED`
- Unable to locate the relevant entry points or symbols

# Examples

See `testdata/blog`, the repo root `AGENTS.md`, and `.agents/CATALOG.md`.


# legacy2go scan

Before re-reading the whole PHP tree, run `go run ./cmd/legacy2go write <laravel-path> -o <out>` and read `<out>/inventory.json`, `<out>/plan.json`, `<out>/queue.json`, and `<out>/MIGRATION.md`. Each queue item includes `source_text` and `depends_on`. `generate` is a mechanical mapping. `review` still needs the PHP behavior. `manual` was not given a finished Go file. Use those files as evidence, then open the PHP the scanner could not interpret. Shapes for the target app are in the repo root `AGENTS.md`.

