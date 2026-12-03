---
name: go-implementation
description: >-
  Finishes one approved Laravel endpoint in a Laravel for Go app, starting from legacy2go stubs and the installed go.laravel.com docs. Use after the endpoint doc is approved. Scores the logic report.
---

# go-implementation

# Purpose

Replace the generated stub for one endpoint so the Laravel for Go app matches the approved endpoint doc. The logic report is `plan/logic-parity.md`.

# When to use

Phase 4, after `plan/ENDPOINT-DOC.md` is `approved` and the planning pack exists.

# Inputs

- Approved `plan/ENDPOINT-DOC.md`, `plan/plan.md`, spec under `.migra/specs/`
- `<out>/queue.json` item for this endpoint (`source_text`, `depends_on`)
- Laravel for Go app at `target.path`, including its `.agents/skills/` and installed docs
- `go-architecture` and `laravel-to-go`

# Workflow

1. Confirm the doc status is `approved`. Do not write Go for a `draft`.
2. In the target app, run `.agents/skills/writing-laravel-go-apps/scripts/docs-path.sh` and read the guide for each API this slice will call. Read the skill that owns that area (`database-and-models`, `validation-and-input`, `auth-and-authorization`, `queues-and-workflows`, `inertia-frontend`).
3. If `<out>/generated/` is missing, run `go run ./cmd/legacy2go write <laravel-path> -o <out>` from this module.
4. Merge new files from `generated/` into the Laravel for Go app. Do not replace skeleton files. Append to `migrations.All`, `jobs.All`, `listeners.All`, `commands.All`, and `workflows.All`. The skeleton `migrations.All` already creates users, cache, and jobs; replacing it drops login and breaks foreign keys. Add routes beside the existing ones and keep route names unique across `web.go` and `api.go`. A handler shared by a page and a JSON API stays JSON; the page gets its own handler. Wire workflows through `bootstrap.Options`.
5. Implement only this endpoint. Replace unfinished stubs: a web `Index` / `Show` that returns JSON instead of `inertia.Render`, a `Store` that echoes input, `web.Abort(http.StatusNotImplemented)`, and `return nil` from a job.
6. Port in this order when this slice needs them: migrations, models, factories, validation, routes, handlers, jobs, mail, notifications, events and listeners, workflows, authorization, commands, then the Inertia page.
7. For each row in `plan/logic-parity.md`, set `PASS`, `FAIL`, `PARTIAL`, `WAIVED`, or `TODO`, and record the Go file. `PASS` needs the code plus a test or a verification note.
8. In the target app, run `gofmt -w` on the files you touched, `go vet ./...`, and the feature tests for this slice. If a page changed, run `npm run types:check`.

# Rules

1. Preserve observable Laravel behavior. Do not invent a rule that is not in the doc.
2. Do not rewrite PHP line by line, and do not guess a framework method.
3. One endpoint per run.
4. Compilation alone is not done.
5. Leave Livewire, Filament, Sanctum, Passport, Horizon, Telescope, Cashier, and Spatie packages as warnings. Rebuild the UI as Inertia v3 pages. Session auth and social login are framework features. Token auth and billing are application code in `services`.
6. Generate new jobs and migrations with `laravel make:job` and `laravel make:migration` when the CLI is available (`go run . make:job` otherwise), so the `All` slice is updated. If you write the file by hand, register it yourself.

# Failure conditions

- Go was written while the endpoint doc was not `approved`
- A framework call was written without the installed doc
- A stub users can hit remains (`501`, echoed form input, empty `Handle`, JSON left on a page that was a view)
- A new job, listener, command, workflow, or migration is missing from its `All` slice
- A logic-report row is `PASS` without evidence
