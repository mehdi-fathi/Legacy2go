# Start a migration

This guide moves a Laravel PHP app to a [Laravel for Go](https://github.com/laravel/go) app, one URL at a time.

You need three separate folders:

1. This repository. It is a command you run with `go run ./cmd/legacy2go`. It is not a library inside the Laravel Go app. Do not add it to that app's `go.mod`.
2. The old Laravel app (the folder that contains `artisan`).
3. A new Laravel for Go app, created with `laravel new`. That app depends only on `go.laravel.com`.

The draft is a starting point. Handlers that create rows, send mail, or render pages are still empty until you finish them. The worked example is [Migrate one URL](migrate-one-url.md): `POST /posts` from `testdata/blog`.

## 1. Scan the PHP app

From this repository:

```bash
go run ./cmd/legacy2go scan /path/to/laravel
go run ./cmd/legacy2go write /path/to/laravel -o out
```

Try it on the sample app:

```bash
go run ./cmd/legacy2go write testdata/blog -o out
```

`write` creates `out/`:

| File | What it is |
| --- | --- |
| `MIGRATION.md` | A readable list of everything found |
| `queue.json` | The same list in the order you should port it |
| `generated/` | Go files to copy into the new app |

Each item has a status:

| Status | Meaning |
| --- | --- |
| `generate` | Safe to keep. Example: a model, a migration, a validation struct. |
| `review` | A file or route exists, and the behavior still has to be written. Example: `POST /posts`. |
| `manual` | Nothing finished was written. Example: a closure route, mail, an event. |

Open `out/MIGRATION.md` and read it before you read the generated Go.

## 2. Create the Laravel for Go app

In another folder:

```bash
laravel new blog-go
```

The module path should stay `app`, which matches the generated files. If you used `-module` on `write`, use that path instead.

This tool builds with Go 1.24. The new app uses the Go version required by `go.laravel.com` (1.27 in the first beta). Use that newer toolchain inside the new app.

## 3. Merge the draft

Copy **new** files from `out/generated/` into the app: a new model, a new migration file, a new handler package.

Do not replace a skeleton file with the generated one. The generated `migrations.go` only lists tables found in the PHP app. The skeleton `migrations.All` already creates users, cache, and jobs. Replacing that file removes the users table, and a `posts.user_id` foreign key then has nothing to point at. Session login breaks with it.

Append instead:

- each new migration → `migrations.All`, after the skeleton entries
- each new job → `jobs.All`
- each new listener → `listeners.All`
- each new command → `commands.All`
- each new workflow → `workflows.All`, and wire it in `bootstrap/app.go`

Add routes into the existing `routes/web.go` and `routes/api.go`. Keep the skeleton welcome route and `Fallback`. Route names must be unique. The sample draft names both the web page and the API list `posts.index`. Rename one of them when you merge.

`generate` is safe to keep after you read it. `review` means the file was written and a note still applies. In the sample, `create_posts_table` is `review` because the PHP migration also has a raw SQL statement. Read that note in `MIGRATION.md` before you trust the file.

Check the new app with:

```bash
gofmt -w .
go vet ./...
go test ./...
```

## 4. Point the migration notes at both apps

Open Cursor on **this** repository so `/go-migrator` is available. The new app has its own skills (`writing-laravel-go-apps` and the rest). Those describe framework calls. They do not run this migration.

Create `.migra/config.yaml` in this repository, which is the workspace the agent can see. Start from `.agents/templates/migration-plans/config.yaml.tmpl`:

```yaml
project:
  name: blog

legacy:
  type: laravel
  path: /path/to/laravel

target:
  language: go
  framework: laravel-go
  path: /path/to/blog-go

draft:
  path: /path/to/legacy2go/out

database:
  type: mysql

ai:
  provider: cursor
```

Do not put secrets in this file.

## 5. Finish foundations, then one URL

`out/queue.json` is already in dependency order. `phase` 0 is packages, then migrations, models, factories, validation, routes, handlers, jobs and mail, commands, and pages.

Walk it from the lowest phase. Keep `generate` items. Read every `review` note. A URL is not first when a lower phase it depends on is still open.

`POST /posts` in the sample is behind `auth` and `verified`. The users table and login have to work before that URL can be checked. The skeleton ships the users migration. Keep it.

Then stay on one URL until it behaves like PHP. The steps are in [Migrate one URL](migrate-one-url.md). The copied app is a draft. Do not point users at it while handlers still echo form input or return JSON for a page.

## 6. When the app is done

Every shipped URL, job, and scheduled command has a test. Every `All` list contains the new values. Items marked `review` or `manual` are either implemented or explicitly dropped. No user-facing handler still returns `501`, echoes the form back, or has an empty `Handle`.

Framework calls come from the new app, not from memory. In that app, read `.agents/skills/writing-laravel-go-apps/SKILL.md` and run `.agents/skills/writing-laravel-go-apps/scripts/docs-path.sh`. Those docs match the installed `go.laravel.com` version.
