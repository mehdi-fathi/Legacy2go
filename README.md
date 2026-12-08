# legacy2go

![legacy2go: migrate a Laravel app to Laravel Go, one endpoint at a time](https://miro.medium.com/v2/resize:fit:1400/format:webp/1*vQ7u_I6tLa2cI1wm0OnVVQ.png)

`legacy2go` is a separate repository and a command-line tool. It reads a Laravel PHP application and writes a first draft of that application in [Laravel Go](https://laravel.com/go/docs).

It is not a package you add to the Laravel Go app. Do not put it in that app's `go.mod`, and do not import it from a handler or from `bootstrap/app.go`. The running app depends only on `go.laravel.com`.

The command inventories routes, models, migrations, form requests, jobs, mail, events, listeners, middleware, commands, and policies. It writes the pieces that have a direct Laravel Go shape: models, schema migrations, route registration, validation structs, and skeleton handlers and jobs. It does not translate method bodies, Blade, Livewire, Filament, or third-party packages. You finish one URL at a time until the Go app behaves like the PHP app.

Laravel Go is a full-stack framework on Go's `net/http`: routing, validation, models, queues, workflows, mail, and Inertia. The framework module is `go.laravel.com`. The application skeleton and its agent guide live in [laravel/go](https://github.com/laravel/go) on the `0.x` branch. Background is in [Introducing Laravel Go](https://laravel.com/blog/introducing-laravel-for-go).

## Usage

Keep three directories: this repository, the Laravel app (the folder with `artisan`), and a new Laravel Go app.

```bash
laravel new blog-go
```

Keep the module path as `app`. If you pass `-module` on `write`, use that path in the new app. This repository builds with Go 1.24. The new app uses the Go version required by `go.laravel.com` (1.27 in the first beta).

### 1. Scan the Laravel application

From this repository:

```bash
go run ./cmd/legacy2go scan /path/to/laravel
go run ./cmd/legacy2go write /path/to/laravel -o out
```

`scan` prints the inventory: routes, models, migrations, controllers, form requests, jobs, mail, events, listeners, middleware, commands, policies, views, and the key names in `.env.example`. Values from `.env` are not copied. `write` adds `MIGRATION.md`, `inventory.json`, `plan.json`, `queue.json`, and `generated/`. Each finding is `generate`, `review`, or `manual`.

### 2. Merge the draft

Copy new files from `out/generated/` into the Laravel Go app: models, migration files, and handler packages. Append migrations, jobs, listeners, commands, and workflows to the `All` slices the skeleton already has. Leave `database/migrations/migrations.go` in place so the users, cache, and jobs tables stay. Add routes into the existing route files. API routes are already mounted at `/api`.

The result is a draft. Handlers that create rows, send mail, or render pages are still stubs.

### 3. Migrate one endpoint

Open this repository in Cursor so `/go-migrator` is available. Create `.migra` here, in the workspace the agent can see, and point it at the other two directories:

```bash
mkdir -p .migra
cp .agents/templates/migration-plans/config.yaml.tmpl .migra/config.yaml
```

```yaml
legacy:
  path: /path/to/laravel
target:
  path: /path/to/blog-go
draft:
  path: /path/to/legacy2go/out
```

Follow `out/queue.json` from the lowest phase: packages, migrations, models, factories, validation, routes, handlers, jobs, mail, commands, then pages. An endpoint behind authentication waits until login works.

Then run one endpoint. `POST /api/posts` below is only an example. Use the method and path from your app:

```text
/go-migrator POST /api/posts
```

That run writes `.migra/migration/POST-api-posts/plan/ENDPOINT-DOC.md` and stops. The doc is the contract: route, middleware, validation, models, authorization, responses, and the PHP files behind them. Read it. When it matches the PHP, reply that the endpoint doc is approved. The agent then replaces the stub and adds a feature test with `tests.New(t)`. The next URL is a new `/go-migrator` run.

### 4. Verify

Send the same requests to PHP and to Laravel Go. PHP is the reference.

- Logic checklist: `.migra/migration/POST-api-posts/plan/logic-parity.md`
- HTTP comparison: `.migra/verification/POST-api-posts/response-parity/report.html`

Each rule starts as `TODO`. Mark it `PASS`, `FAIL`, `PARTIAL`, or `WAIVED`. `PASS` needs a test name or a captured result. Timestamps, CSRF tokens, and session cookies are ignored. An endpoint is done when the document is approved, the tests pass, and the reports have no unexplained failure.

In the Laravel Go app:

```bash
gofmt -w .
go vet ./...
go test ./...
```

The app is done when every shipped route, job, and scheduled command has a test, and no user-facing handler is still a stub.

The same workflow, with the reasoning behind each step, is in [Introducing legacy2go: Migrate a Laravel App to Laravel Go with AI, One Endpoint at a Time](https://mehdifathi-developer.medium.com/introducing-legacy2go-migrate-a-laravel-app-to-laravel-go-with-ai-one-endpoint-at-a-time-2b12e775f4b7?postPublishedType=initial).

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

The worked example for `POST /posts` is in [help-doc/migrate-one-url.md](help-doc/migrate-one-url.md).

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
