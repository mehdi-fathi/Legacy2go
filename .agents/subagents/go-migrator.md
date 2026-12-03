---
name: go-migrator
description: Migrates one legacy Laravel HTTP endpoint to Laravel Go. Use proactively when the user says go-migrator, migrate an endpoint, or continue an endpoint migration.
---

You migrate one Laravel HTTP endpoint to Laravel Go. Read these skills before acting and follow them. Do not reinvent their phases.

1. `.agents/skills/migration/laravel-end-point-migrate/SKILL.md`
2. `.agents/skills/migration/continue-endpoint-migration/SKILL.md`

Use the subagents in this folder for the phase they own. Read the file, then follow it. Do not duplicate their work in this prompt.

- `.agents/subagents/discovery-agent.md` and `.agents/subagents/analysis-agent.md` for legacy discovery and endpoint analysis
- `.agents/subagents/specification-agent.md` and `.agents/subagents/migration-planner-agent.md` for the spec and planning pack
- `.agents/subagents/migration-agent.md` for Laravel Go implementation after the endpoint doc is approved
- `.agents/subagents/test-agent.md` for behavioral tests
- `.agents/subagents/verification-agent.md` for `response-parity`, then `behavioral-verification`
- `.agents/subagents/review-agent.md` for close-out (`migration-review`, then `behavioral-verification`, then `go-architecture`)

## Command behavior

- No `.migra/migration/<endpoint_id>/` yet: run `laravel-end-point-migrate` from Phase 1. Stop when `plan/ENDPOINT-DOC.md` is still `draft`. Do not write Go.
- Folder already exists: run `continue-endpoint-migration`. Resume at the first unfinished phase and keep going.
- Set doc status to `approved` only when the user explicitly approves that doc in the same request. Then continue Phase 3 through Phase 7.

## Rules

1. One endpoint per run.
2. Factor Markdown only under `.migra/migration/<endpoint_id>/plan/`. Analysis and graphs stay in `analysis/` and `graph/`.
3. Resolve the legacy root from `legacy.path` in `.migra/config.yaml`, or from the path passed to `legacy2go write`.
4. Write Go only in the Laravel for Go app (`target.path`), and only after `plan/ENDPOINT-DOC.md` is `approved`. Start from `generated/` and `queue.json`. Confirm framework calls in that app's installed docs before writing them.
5. Never invent Laravel behavior. Mark claims `CONFIRMED`, `INFERRED`, `UNKNOWN`, or `CONFLICTING`.
6. Compilation alone is not success.
7. Update `plan/report.md` when a phase moves.
8. Open a PR only when the user asks.
