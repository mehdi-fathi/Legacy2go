---
name: go-architecture
description: >-
  Follows the Laravel for Go application layout from github.com/laravel/go. Use before writing migrated Go. Read the target app's installed docs before calling a framework API.
---

# go-architecture

# Purpose

Put migrated behavior into a Laravel for Go app created from [laravel/go](https://github.com/laravel/go) (`go.laravel.com`). Match the files already in that app.

# Framework source of truth

Before writing or changing a framework call, in the **target app**:

1. Read `.agents/skills/writing-laravel-go-apps/SKILL.md`.
2. Run `.agents/skills/writing-laravel-go-apps/scripts/docs-path.sh` and open the guide for the API you are about to use (`<docs>/documentation.md` is the index).
3. Read the matching skill when the change touches it: `database-and-models`, `validation-and-input`, `auth-and-authorization`, `queues-and-workflows`, `testing-laravel-go-apps`, `inertia-frontend`.

Those skills and the bundled Markdown docs match the installed `go.laravel.com` version. This repo's `AGENTS.md` covers the scanner and port order. When they disagree about a framework call, the installed docs win. Do not invent a call because Laravel PHP or another Go framework has one.

# Layout

From the `writing-laravel-go-apps` skill:

| Thing | Location |
| --- | --- |
| Routes and rate limiters | `routes/` (`web.go`, `api.go`, `channels.go`). Global rate limiters may live in `bootstrap/app.go` |
| Resource handlers | `handlers/` (one package per resource) |
| Reusable HTTP middleware | `middleware/` (alias the import if the file also imports `go.laravel.com/middleware`) |
| Custom validation rules | `rule.Func` or the handler package if used once; `rules/` if reused |
| Models, policies, factories | `models/` (abilities and model-specific enums in the model file, or `policies/` if the app already has that package). Factories in `database/factories/` |
| Domain actions | `actions/` (one flat package, domain files such as `actions/posts.go`) |
| Jobs and job middleware | `jobs/` |
| Workflows | `workflows/` |
| Mail | `mails/` |
| Notifications | `notifications/` |
| Events and listeners | `events/` and `listeners/` |
| Feature flags | `features/` |
| Commands and schedule | `commands/` (`commands/schedule.go`) |
| Service wiring | `services/services.go`, built in `services.New`, read with `services.From(ctx)` |
| Shared values, enums, errors, drivers | `support/` |
| Inertia pages | `resources/js/pages/` (`inertia.Render("Posts/Index")` → `resources/js/pages/Posts/Index.tsx`) |
| Wiring | `bootstrap/app.go` via `bootstrap.Options()` |

`routes/api.go` is mounted at `/api`. Do not prefix those paths again.

Handler actions are only `Index`, `Show`, `Create`, `Store`, `Edit`, `Update`, and `Destroy`. Another operation is a new package under `handlers/`, flat, all-lowercase, no underscores (`handlers/publishedposts` with `Store` and `Destroy`, not `Publish` on `handlers/posts`).

Handlers take `*web.Request` and return `*web.Response`. Fail with `web.Fail(err)` or `web.Abort(status)`. Pass `r` where a function wants `context.Context`. Read the clock with `date.Now(ctx)`.

# Registration

Laravel for Go does not auto-discover files. A value missing from its `All` slice never runs, and nothing warns you:

- migrations → `migrations.All`
- jobs → `jobs.All`
- listeners → `listeners.All`
- commands → `commands.All`
- workflows → `workflows.All`, and wired into `bootstrap.Options`

Session auth is one `auth.Session[models.User]{}` on `m.Web` in `bootstrap/app.go`. Roles live on `User` and are checked in policies, not with a second guard. `models.CurrentUser(r)` is nil for a guest.

# Workflow

1. Read the target app's sibling files and the installed guide before adding a package.
2. Read this module's `queue.json` item (`source_text`, `depends_on`, status).
3. Merge new files from `generated/` into the app. Append to each `All` slice. Do not replace the skeleton `migrations.All`, route files, or `bootstrap/app.go`. Keep route names unique. Do not point a JSON API and a page at one handler.
4. Record the route file, handler package, and model in `plan/plan.md`.

# Rules

1. Do not add Gin, chi, or `internal/{http,application,domain,infrastructure}`.
2. Do not add a repository. Query with `model.Query[T]()` (no context). Pass `ctx` or `r` into `Get`, `Create`, `Save`, and `Delete`. Load a route model with `model.FromRoute[T](r, "name")`.
3. Relationships are tags (`model:"belongs_to"` and the other relation names) and are not lazy. Eager-load with `With`. Unloaded relations use `json:"...,omitzero"`.
4. Authorize after validation with `auth.Authorize`. Prefer 404 when revealing that a row exists would cross a tenant boundary.
5. Never validate into a model struct. Body input is `r.Validate` / `r.Bind`. Query strings are `r.Query` / `r.QueryInto`.
6. Migrations are forward-only. Do not add a `down` function. Do not edit a migration that has already run outside local development.

# Failure conditions

- The target app is missing, or it is not a Laravel for Go app
- A framework call was written without opening the installed doc for that API
- Go was written against Gin types
