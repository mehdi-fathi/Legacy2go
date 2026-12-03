# legacy2go agent guide

Use this file when scanning a Laravel PHP application, finishing its port to Laravel Go, or changing this repository. This repository is a standalone command (`go run ./cmd/legacy2go`). Do not add it to the Laravel Go app's `go.mod` and do not import it from that app. Laravel Go's own application guide is the `AGENTS.md` and `.agents/skills/` shipped in [laravel/go](https://github.com/laravel/go) (`0.x`). Prefer those, and the Markdown docs installed with `go.laravel.com`, over this file when they disagree.

## Sources of truth

- Announcement: <https://laravel.com/blog/introducing-laravel-for-go>
- Framework repository: <https://github.com/laravel/go>
- Documentation: <https://laravel.com/go/docs>
- Installed docs, once the target app depends on `go.laravel.com`: the `writing-laravel-go-apps` skill's docs path. Do not invent a method because Laravel PHP or another Go web framework has one.

Laravel Go is idiomatic Go on `net/http`. `*web.Request` embeds `*http.Request` and is a `context.Context`. Shared clients are built once in `services.New` and read with `services.From(ctx)`. There is no service container and no facade.

## Porting an application

1. Run `go run ./cmd/legacy2go write <laravel-path> -o out`.
2. Port from `out/queue.json`, lowest `phase` first. Each item includes `source_text` (the PHP or template to port) and `depends_on` (item ids that should already exist). Do not ask the model to reread the whole application. `generate` is a mechanical mapping. `review` still needs the PHP behavior. `manual` was not given a finished Go file. `MIGRATION.md` is the same list for a person.
3. Create the Laravel Go app with `laravel new`. Merge new files from `generated/` into it. Append to each `All` slice and to the route files. Do not replace the skeleton `migrations.All`, or the users, cache, and jobs tables disappear. The module path is `app` unless `-module` said otherwise.
4. Port in this order: migrations, models, validation, routes, handlers, jobs, mail, events and listeners, authorization, commands, then the UI.
5. Replace every stub. `Index` / `Show` JSON, a `Store` that echoes input, `web.Abort(http.StatusNotImplemented)`, and `return nil` from a job are unfinished.
6. Register new jobs, listeners, commands, and migrations in the `All` slice that owns them. A job that is not listed fails on dispatch. A listener that is not listed never runs, and nothing warns you.
7. In the target app, run `gofmt`, `go vet ./...`, and `go test ./...`.

## AI skills

Endpoint work uses `.agents/skills/` and `.agents/subagents/`. Cursor loads the same files through `.cursor/skills` and `.cursor/agents`. The catalog is `.agents/CATALOG.md`.

Start one endpoint with `/go-migrator`. The logic report is `.migra/migration/<id>/plan/logic-parity.md`. The golden test report is `.migra/verification/<id>/response-parity/report.html`. Templates are in `.agents/templates/migration-plans/`.

Those skills finish behavior on top of `write`. They do not replace `queue.json`. Framework calls come from the target app's `.agents/skills/writing-laravel-go-apps` skill and the docs found by `docs-path.sh`. That installed guide wins when it disagrees with this file.

Do not port by rewriting PHP line by line. Keep the HTTP behavior, the schema, and the authorization rules. Leave Eloquent magic, facades, and Blade behind.

## Status and artifacts

| PHP | Generated? | Go destination |
| --- | --- | --- |
| Eloquent model | yes, struct | `models/<snake>.go` |
| `Schema::create` / `Schema::table` | yes, when the blueprint parses | `database/migrations`, plus `migrations.All` |
| `routes/web.php`, `routes/api.php` | registration only | `routes/web.go`, `routes/api.go` |
| Closure, `Route::view`, `Route::redirect` | no | a handler or an Inertia page |
| `routes/channels.php` | no | `routes/channels.go` |
| Controller action | stub | `handlers/<resource>` |
| Custom verb such as `publish` | stub in its own package | rename to a domain noun; action is `Store`, `Show`, `Update`, or `Destroy` |
| Form request | yes, when rules are string rules | struct plus `Rules()` beside that handler |
| Job | struct only | `jobs`, listed in `jobs.All` |
| Mailable, event, listener, command, policy, middleware | no | see the plan item's target |

`routes/api.go` is mounted at `/api`. Do not prefix those paths again.

PHP route middleware is a note, not a Go call. Session auth is one `auth.Session[models.User]{}` on `m.Web` in `bootstrap/app.go`. Reusable HTTP middleware lives in the target app's `middleware/` package (alias that import when the file also imports `go.laravel.com/middleware`). A feature check such as `billing.Subscribed` stays a function in the package that owns it.

## Shapes to write

Handlers take `*web.Request` and return `*web.Response`. Fail with `web.Fail(err)`.

```go
func Store(r *web.Request) *web.Response {
    form, err := r.Validate[StorePost]()
    if err != nil {
        return web.Fail(err)
    }

    post := models.Post{Title: form.Title}
    if err := model.Create(r, &post); err != nil {
        return web.Fail(err)
    }
    return web.RedirectRoute("posts.show", "post", &post)
}
```

Validation is a struct plus `Rules`. Field pointers are the rules, so a misspelled field does not compile. `nullable` is a pointer. `sometimes` is `validation.Sometimes[T]`.

```go
func (f *StorePost) Rules() validation.Rules {
    return validation.For(f,
        rule.Field(&f.Title, rule.Required, rule.Max(255), model.Unique[models.Post]()),
        rule.Field(&f.Body, rule.Required),
    )
}
```

Models are plain structs. Nullable columns are pointers. Relations are tags, not methods, and they do not query until `With` loads them. A missing related model is a plan note; add the model before adding the field.

```go
type Post struct {
    ID     int64  `json:"id"`
    UserID int64  `json:"user_id"`
    Title  string `json:"title"`
    User   *User  `json:"user,omitzero" model:"belongs_to"`
}
```

Query in the handler with `model.Query[models.Post]()`. Load a route parameter with `model.FromRoute[models.Post](r, "post")`. Read the signed-in user with `models.CurrentUser(r)`. Do not add a repository.

Migrations are functions in `package migrations` that take `context.Context`. `schema.Create` and `schema.Alter` pick the SQL for PostgreSQL, MySQL, MariaDB, and SQLite. Raw PHP `DB::statement` stays a reviewed `db.Exec` or is deleted if the schema builder already covers it.

Jobs are structs. A model field tagged `queue:"model"` stores the id and reloads the row before `Handle`.

```go
type PublishPost struct {
    Post models.Post `queue:"model"`
}

func (j PublishPost) Handle(ctx context.Context) error {
    return nil
}
```

Mailables live in `mails` and their `Build` method returns a `mail.Message`. Events are structs; broadcast only when the PHP event did. Listeners are functions listed in `listeners.All`. Policies become `auth.Ability` checks. Commands are listed in `commands.All` and scheduled from `commands/schedule.go`.

Config that used to live in `config/*.php` and service providers moves to `.env`, the `configure` function in `bootstrap/app.go`, or a field on `services.Services` constructed in `services.New`.

## Conventions that keep the port idiomatic

- Match the files already in the Laravel Go app before adding a new package.
- Resource handlers use only `Index`, `Show`, `Create`, `Store`, `Edit`, `Update`, and `Destroy`. A new action is a new package under `handlers/`.
- Pass `context.Context` first. From a handler, pass `r`.
- Eager-load with `With`. Do not hide a query in an accessor or a global scope. A PHP global scope becomes an explicit query helper the caller opts into.
- Authorize after validation, not instead of it. Prefer a 404 when revealing that a row exists would cross a tenant boundary.
- Read the clock with `date.Now(ctx)`, not `time.Now()`, so tests can move time.
- Put JSON names in `json` tags. `encoding/json/v2` matches them exactly.
- Keep domain actions as functions in `actions/` when a handler, job, and command share them. One function, `context.Context` first, no empty struct.
- Feature tests use `tests.New(t)` and HTTP calls (`client.Get`, `client.Post`). Fake the queue or mailer. Do not test the framework.

## Packages that do not port

Livewire, Filament, Sanctum, Passport, Horizon, Telescope, Cashier, and Spatie packages are warnings. Rebuild the UI in Inertia or views. Session auth and social login (Google, GitHub, Microsoft) are in the framework. Token auth and billing are application code in `services`. Queues and OpenTelemetry replace Horizon and Telescope.

## Working in this module

| Path | Role |
| --- | --- |
| `extract/` | Walks the PHP tree and parses routes, models, migrations, and classes |
| `mapping/` | The only place a PHP construct becomes a Laravel Go call |
| `plan/` | Marks each finding generate, review, or manual |
| `emit/` | Writes `generated/` |
| `report/` | Writes `MIGRATION.md` |
| `testdata/blog` | The fixture `go test` runs |

The parser is structural, not a PHP interpreter. String rules, blueprint chains, and relationship calls are recognized. `Rule::` objects, heredocs, and macros usually become a note. When you teach it a new shape, add a fixture or a table test and keep the emitted call in `mapping/`. If the Laravel Go docs do not show that call, leave a note instead of guessing the method name.

```bash
go test ./...
gofmt -w .
go run ./cmd/legacy2go write testdata/blog -o /tmp/legacy2go-out
```

## Done

A port is done when the target app's tests cover each shipped route, queued job, and scheduled command; every `All` list contains the new values; plan items marked review or manual are either implemented or explicitly dropped; and no generated stub (`501`, echoed form input, or empty `Handle`) remains on a path users can hit.
