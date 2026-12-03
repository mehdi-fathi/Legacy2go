---
name: migration-review
description: >-
  Reviews one migrated Laravel Go endpoint before merge: behavior, auth, SQL, All-slice registration, and leftover stubs. Use at close-out.
---

# migration-review

# Purpose

Decide whether this endpoint is safe to merge. The logic report and the golden test report are required inputs.

# When to use

Phase 7, before a PR. Open the PR only when the user asks.

# Checklist

- `plan/ENDPOINT-DOC.md` is `approved`
- Each framework call matches the target app's installed docs (`writing-laravel-go-apps` / `docs-path.sh`), not a guess from Laravel PHP or Gin
- Logic report (`logic-parity.md`) has no unexplained `FAIL` or `CONFLICTING`
- Golden test report exists at `.migra/verification/<id>/response-parity/report.html` when both apps or captured fixtures were available
- Feature tests in `tests/feature` pass, using `tests.New(t)` and the subsystem fakes from `testing-laravel-go-apps`
- No user-facing stub remains (`501`, echoed input, empty `Handle`, JSON left where the PHP route rendered a page)
- New jobs, listeners, commands, workflows, and migrations are in their `All` slice. Workflows are wired in `bootstrap.Options`
- Auth runs after validation. Tenant boundaries hide existence with 404. Secrets use `json:"-"`
- JSON tags match the legacy contract. Nullable columns are pointers. Migrations are forward-only
- Web pages use `inertia.Render` and a page under `resources/js/pages/`
- Packages that do not port (Livewire, Filament, Sanctum, Passport, Horizon, Telescope, Cashier, Spatie) are called out, not half-ported

# Workflow

1. Read `plan/report.md`, the logic report, and the golden test report.
2. Read the Go diff against `AGENTS.md`.
3. Write findings under `.migra/verification/<id>/review.md` with file and line.
4. Recalculate total percent in `plan/report.md` (doc 15%, plan 10%, logic 30%, response 25%, tests 20%).

# Failure conditions

- Review says merge while a stub is still on a path users can hit
- Percent in the report was invented instead of taken from the sheets
