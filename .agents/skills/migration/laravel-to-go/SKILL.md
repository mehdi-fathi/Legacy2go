---
name: laravel-to-go
description: >-
  Maps one Laravel PHP construct onto a Laravel for Go call from the installed go.laravel.com docs. Use during planning and implementation. Leave a note when those docs do not show the call.
---

# laravel-to-go

# Purpose

Map a Laravel construct to a Laravel for Go call without translating PHP line by line. Keep the HTTP behavior, the schema, and the authorization rules.

Confirm every framework call in the target app's installed docs (`writing-laravel-go-apps` → `docs-path.sh`). This table is the port shape. It is not a substitute for that guide.

# When to use

While writing `plan/plan.md`, and again while implementing the slice.

# Inputs

- Approved `plan/ENDPOINT-DOC.md` and the spec under `.migra/specs/`
- The matching `queue.json` item and its `source_text`
- The target app's `.agents/skills/` and installed docs

# Mapping

| PHP | Laravel for Go | This tool |
| --- | --- | --- |
| Eloquent model | struct in `models/`. No embedded base. Nullable columns are pointers. `db:",default"` when the column has a database default. Relations are `model` tags and are not lazy | `generate` |
| `Schema::create` / `Schema::table` | `schema.Create` / `schema.Alter`. Forward-only. Pass `ctx` into every `schema`, `db`, and `model` call | `generate` when the blueprint parses |
| Route registration | `routes/web.go`, `routes/api.go` | registration only |
| Closure, `Route::view`, `Route::redirect` | a handler, or `inertia.Render` for a page | `manual` |
| Controller resource action | handler stub: `Index`, `Show`, `Create`, `Store`, `Edit`, `Update`, `Destroy` | `review` until the body is ported |
| Custom verb | new flat package under `handlers/`, lowercase, no underscores. Action is still one of the seven verbs | `review` |
| String form-request rules | input struct plus `Rules()` beside the handler. Do not validate into the model | `generate` |
| `Rule::` objects, heredocs, macros | a note, then `rule.Func` or `rules/` | not guessed |
| Query string | `r.Query[T]()` or `r.QueryInto`. `r.Validate` does not read the query string | hand-written |
| `sometimes` / partial update | `validation.Sometimes[T]` | hand-written |
| Job class | struct with `Handle(ctx context.Context) error`. Model field tagged `queue:"model"` stores the id and reloads the row. Never put `*web.Request` on a job | `Handle` stays empty until ported |
| Mailable | `mails` | `manual` |
| Notification | `notifications` | `manual` |
| Event, listener | `events`, `listeners`, listener listed in `listeners.All` | `manual` |
| Multi-step durable process | `workflows`, listed in `workflows.All` and wired in `bootstrap.Options` | `manual` |
| Policy | `auth.Ability[models.User]` function in the model file, or `policies/` if that package already exists. Check with `auth.Authorize` | `manual` |
| Middleware | reusable HTTP middleware in `middleware/`. `auth.Session[models.User]{}` is appended to `m.Web` | note, then hand-written |
| Command | `commands`, listed in `commands.All`. Schedule callbacks in `commands/schedule.go` stay thin and call a job or an action | `manual` |
| Config, providers | `.env` read from `services.New`, `bootstrap/app.go`, `services/services.go` | `manual` |
| Blade, Livewire, Filament | Inertia v3 page in `resources/js/pages/`. Root HTML is `resources/views/app.html` | `manual` |
| Global scope, accessor | explicit query the caller opts into | note in `MIGRATION.md` |
| `DB::statement` | reviewed `db.Exec` with bound parameters, or delete when the schema builder already covers it | `review` |

`generate` means keep the mechanical mapping. `review` means a file or route exists and the behavior is still PHP. `manual` means no finished Go file was written.

Web pages return `inertia.Render`. JSON APIs return `web.JSON`. A generated `Index` that only returns JSON is unfinished when the PHP route rendered a view.

# Workflow

1. Find the queue item for this endpoint. Honor `depends_on` and phase order.
2. For each PHP call, open the installed guide and pick the call it shows.
3. If the guide does not show that call, write a note on the plan row. Do not invent the method.
4. Shared behavior used by a handler, a job, and a command goes in `actions/` as one function. `context.Context` is first. No empty struct.

# Rules

1. Never invent legacy behavior.
2. Never invent a Laravel for Go API.
3. JSON names live in `json` tags. `encoding/json/v2` matches them exactly. Secret fields use `json:"-"`.
4. Use `numeric.Decimal` for money. Do not use `float64` for exact decimals.
5. Eager-load with `With`. Use `WithCount` to count. Paginate with a deterministic `OrderBy`.

# Evidence requirements

Mark a mapping `CONFIRMED` only when the PHP source and an installed Laravel for Go doc both support it. Otherwise `INFERRED`, `UNKNOWN`, or `CONFLICTING`.

# Failure conditions

- A Gin, facade, or service-container call was proposed
- A `CONFIRMED` mapping has no PHP evidence or no installed-doc citation
