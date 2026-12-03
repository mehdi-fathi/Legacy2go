---
name: go-migrator
description: Migrates one legacy Laravel HTTP endpoint to Laravel Go. Use when the user says go-migrator, migrate an endpoint, or continue an endpoint migration.
---

# go-migrator

# Purpose

Run one Laravel HTTP endpoint migration to Laravel Go from chat via `/go-migrator`.

Follow `.agents/subagents/go-migrator.md`. That file is the orchestrator. Do not invent a second pipeline.

# When to use

When the user invokes `/go-migrator`, or asks to migrate or continue one endpoint.

# Inputs

- HTTP method + path, or an endpoint id
- `.migra/config.yaml` when present
- Existing `.migra/migration/<endpoint_id>/` when the slice already started

# Outputs

- No folder yet: `laravel-end-point-migrate` from Phase 1, stopping while `plan/ENDPOINT-DOC.md` is `draft`
- Folder already exists: `continue-endpoint-migration` from the first unfinished phase
- Go code only after `plan/ENDPOINT-DOC.md` is `approved`

# Workflow

1. Read `.agents/subagents/go-migrator.md` and follow it.
2. Read `.agents/skills/migration/laravel-end-point-migrate/SKILL.md`.
3. Read `.agents/skills/migration/continue-endpoint-migration/SKILL.md`.
4. Delegate each phase by reading the matching file under `.agents/subagents/` and running that subagent's skills: `discovery-agent`, `analysis-agent`, `specification-agent`, `migration-planner-agent`, `migration-agent`, `test-agent`, `verification-agent`, `review-agent`.

# Rules

1. One endpoint per run.
2. Set doc status to `approved` only when the user explicitly approves that doc in the same request.
3. Do not write Go before `plan/ENDPOINT-DOC.md` is `approved`.
4. Open a PR only when the user asks.

# Evidence requirements

Same as `laravel-end-point-migrate`. Mark claims `CONFIRMED`, `INFERRED`, `UNKNOWN`, or `CONFLICTING`.

# Failure conditions

- More than one endpoint is in scope.
- Legacy root cannot be resolved (`legacy.path`, or the path passed to `legacy2go write`).
- A later phase starts while `plan/ENDPOINT-DOC.md` is still `draft`.

# Examples

```text
/go-migrator GET /api/news
/go-migrator continue GET-api-news
```
