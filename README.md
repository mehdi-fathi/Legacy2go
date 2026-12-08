# legacy2go

![legacy2go: migrate a Laravel app to Laravel Go, one endpoint at a time](https://miro.medium.com/v2/resize:fit:1400/format:webp/1*vQ7u_I6tLa2cI1wm0OnVVQ.png)

`legacy2go` is a separate repository and a command-line tool. It reads a Laravel PHP application and writes a first draft of that application in [Laravel Go](https://laravel.com/go/docs).

It is not a package you add to the Laravel Go app. Do not put it in that app's `go.mod`, and do not import it from a handler or from `bootstrap/app.go`. The running app depends only on `go.laravel.com`.

The command inventories routes, models, migrations, form requests, jobs, mail, events, listeners, middleware, commands, and policies. It writes the pieces that have a direct Laravel Go shape: models, schema migrations, route registration, validation structs, and skeleton handlers and jobs. It does not translate method bodies, Blade, Livewire, Filament, or third-party packages. You finish one URL at a time until the Go app behaves like the PHP app.

Laravel Go is a full-stack framework on Go's `net/http`: routing, validation, models, queues, workflows, mail, and Inertia. The framework module is `go.laravel.com`. The application skeleton and its agent guide live in [laravel/go](https://github.com/laravel/go) on the `0.x` branch. Background is in [Introducing Laravel Go](https://laravel.com/blog/introducing-laravel-for-go).

## Usage

Keep three folders: this repository, the Laravel app (the folder with `artisan`), and a new Laravel Go app from `laravel new`.

```bash
go run ./cmd/legacy2go scan /path/to/laravel
go run ./cmd/legacy2go write /path/to/laravel -o out
```

1. Copy new files from `out/generated/` into the Laravel Go app. Append migrations, jobs, listeners, and commands to the `All` slices already in the skeleton.
2. Copy `.agents/templates/migration-plans/config.yaml.tmpl` to `.migra/config.yaml`. Set `legacy.path`, `target.path`, and `draft.path`.
3. Follow `out/queue.json` from the lowest phase. In Cursor, run `/go-migrator` for one endpoint and approve its endpoint doc before the agent writes behavior.
4. In the Laravel Go app, run `gofmt -w .`, `go vet ./...`, and `go test ./...`.

One endpoint per run. The app is done when every shipped route, job, and scheduled command has a test, and no user-facing handler is still a stub.

## Migrate one URL

Example: `POST /posts`.

1. From this repository, run `go run ./cmd/legacy2go write /path/to/laravel -o out`.
2. In the Laravel Go app, merge the new files. Append to `migrations.All` and the route files. Do not replace the skeleton users, cache, or jobs migrations.
3. Finish anything this URL needs first, such as the posts table and login.
4. In Cursor, run `/go-migrator POST /posts`.
5. Read `.migra/migration/POST-posts/plan/ENDPOINT-DOC.md`. If it matches the PHP, reply that the endpoint doc is approved.
6. Let the agent replace the stub so `Store` saves the post and redirects, the same way PHP does.
7. Compare the same requests on PHP and Laravel Go. Check the logic report and the golden test report.
8. Add a feature test with `tests.New(t)` and run it. The URL is done when that test passes and the stub is gone.

Open [help-doc/guide.html](help-doc/guide.html) in a browser for the full walkthrough. The worked example for one URL is in [help-doc/migrate-one-url.md](help-doc/migrate-one-url.md).

For more about this tool and how to use it, read [Introducing legacy2go: Migrate a Laravel App to Laravel Go with AI, One Endpoint at a Time](https://mehdifathi-developer.medium.com/introducing-legacy2go-migrate-a-laravel-app-to-laravel-go-with-ai-one-endpoint-at-a-time-2b12e775f4b7?postPublishedType=initial).

## Run the command

This repository builds with Go 1.24. A Laravel Go application uses the Go version required by `go.laravel.com` (1.27 in the first beta). Use that newer toolchain inside the app.

```bash
go run ./cmd/legacy2go scan /path/to/laravel
go run ./cmd/legacy2go write /path/to/laravel -o out
```

`-module` defaults to `app`, which is the module path of a new Laravel Go application. The sample application in this repo is `testdata/blog`:

```bash
go run ./cmd/legacy2go write testdata/blog -o out
```

`scan` prints counts. `write` creates:

| File | Contents |
| --- | --- |
| `MIGRATION.md` | Every finding, marked generate, review, or manual |
| `inventory.json` | The scanned PHP application |
| `plan.json` | The same classification as the Markdown plan |
| `queue.json` | That plan in port order, with the PHP source for each step and what it depends on |
| `generated/` | Go files to merge into a Laravel Go app |

The scanner also records Blade views, Inertia pages, seeders, factories, notifications, observers, enums, config keys, and the key names in `.env.example`. It does not copy environment values. `queue.json` is the work list: one item at a time, lowest `phase` first.

Create the Laravel Go app separately with `laravel new`. Copy new files from `generated/` into it, and append migrations, jobs, listeners, and commands to the `All` slice the skeleton already has. Do not replace `database/migrations/migrations.go` or the route files. The skeleton lists the users, cache, and jobs tables, and a web page and an API route can share a generated name. `laravel new` is not invoked by this tool.

## What the generated Go is

Generated models and migrations follow the schema and struct shapes in the Laravel Go docs. A `belongsTo` relation becomes a `model:"belongs_to"` field. A `foreignId()->constrained()->cascadeOnDelete()` column becomes `table.ForeignID(...).Constrained().CascadeOnDelete()`.

Generated handlers are stubs:

- `Index` and `Show` run a typed query when the matching model exists, and return JSON.
- `Store` and `Update` validate the form request and echo the struct.
- Anything else returns `501`.
- A queued job's `Handle` returns `nil`.
- PHP middleware is recorded in the plan and is not attached to the Go route.

A web page that rendered a Blade view still needs `inertia.Render`. A global scope, accessor, polymorphic relation, closure route, or `DB::statement` is called out in `MIGRATION.md` instead of being silently dropped.

## Status

| Status | Meaning |
| --- | --- |
| generate | The mapping is mechanical. Read it, then keep it. |
| review | A file was written, or a route was registered, and behavior still has to be ported. |
| manual | No faithful Go file was written. Mail, events, listeners, policies, commands, channels, closures, and unsupported packages land here. |

## Where Laravel code goes

| Laravel PHP | Laravel Go |
| --- | --- |
| `routes/web.php` | `routes/web.go` |
| `routes/api.php` | `routes/api.go` (the `/api` prefix is added by the framework) |
| `routes/channels.php` | `routes/channels.go` |
| `app/Http/Controllers/PostController.php` | `handlers/posts` |
| `app/Models/Post.php` | `models/post.go` |
| `database/migrations` | `database/migrations` |
| `app/Http/Requests` | a struct with a `Rules` method beside the handler |
| `app/Jobs` | `jobs`, listed in `jobs.All` |
| `app/Mail` | `mails` |
| `app/Events`, `app/Listeners` | `events`, `listeners`, listeners listed in `listeners.All` |
| `app/Http/Middleware` | `middleware/` for reusable HTTP middleware. Session auth is `auth.Session[models.User]{}` on `m.Web`. A feature check stays in the package that owns it |
| `app/Policies` | abilities beside the model, or `policies/` |
| `app/Console/Commands` | `commands`, listed in `commands.All` |
| `app/Providers`, `config/` | `bootstrap/app.go`, `services/services.go`, and `.env` |
| Blade, Livewire, Filament | an Inertia page in `resources/js/pages/` |

Resource actions stay `Index`, `Show`, `Create`, `Store`, `Edit`, `Update`, and `Destroy`. A custom controller verb becomes its own handler package. Rename that package to a domain noun when the generated name is only a hint (`postspublish` should often become `publishedposts`). A page and a JSON API that share one handler must be split. Give them different route names.

## Tests

```bash
go test ./...
```

The fixture in `testdata/blog` is a small Laravel 11-style app used to lock the scanner and the generator.

Agents porting an application, or changing this repository, should read [AGENTS.md](AGENTS.md) before editing.
