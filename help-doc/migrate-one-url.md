# Migrate one URL

Finish a single URL before you start the next one. This page follows `POST /posts` from the sample app in `testdata/blog`.

The same steps work for any other URL. Swap the method and path.

## What the PHP URL does

`routes/web.php` registers `POST /posts` as `posts.store`. The controller is `PostController@store`.

A signed-in, verified user sends `title`, `body`, and an optional `excerpt`. `StorePostRequest` requires `title` (max 255, unique in `posts`) and `body`, and allows `excerpt` up to 200 characters. The action creates a post and redirects to `posts.show`.

That is the behavior the Go URL has to keep.

## Step 1. Find the URL in the draft

```bash
go run ./cmd/legacy2go write testdata/blog -o out
```

In `out/queue.json` this URL is two rows:

| id | status | where it goes |
| --- | --- | --- |
| `routes:POST /posts:routes/web.php` | `review` | `routes/web.go` → `posts.Store` |
| `handlers:PostController@store:...` | `review` | `handlers/posts/posts.go` |

The validation struct is a separate row, `StorePostRequest`, and its status is `generate`. The rules are already translated. The handler body is not.

Open `out/generated/handlers/posts/posts.go`. The draft `Store` checks the form and sends it back as JSON:

```go
func Store(r *web.Request) *web.Response {
    in, err := r.Validate[StorePost]()
    if err != nil {
        return web.Fail(err)
    }
    return web.JSON(in)
}
```

That compiles. It does not create a post, and it does not redirect. Treat it as unfinished.

## Step 2. Ask for this URL only

In Cursor, with this repository's agent skills loaded:

```text
/go-migrator POST /posts
```

One URL per run. The agent reads the PHP for this route, then writes notes under `.migra/migration/POST-posts/`:

```text
.migra/migration/POST-posts/
├── analysis/
├── graph/
└── plan/
    └── ENDPOINT-DOC.md
```

`ENDPOINT-DOC.md` is a short map of the URL: route, middleware, form request, model, redirect, and errors, with file names and line numbers.

## Step 3. Approve the map

Read `plan/ENDPOINT-DOC.md`. If a rule is missing or wrong, say so and let the agent correct the file.

When the map matches the PHP, reply with a clear approval, for example:

```text
/continue-endpoint-migration POST /posts
The endpoint doc is approved.
```

Until you approve it, no Go behavior is written. The draft from step 1 can already be in the app. The approval gates the rest of the work.

## Step 4. Read the plan

Approval continues the same URL. The agent fills `plan/`:

| File | What you check |
| --- | --- |
| `plan.md` | Files it will touch, and what has to exist first |
| `checklist.md` | The gates for this URL |
| `logic-parity.md` | The logic report: each rule, database write, and side effect |
| `response-parity.md` | The cases you will compare (success and validation errors) |
| `report.md` | How far this URL has gotten |

For `POST /posts` the logic report should list at least:

- guest or unverified user cannot store
- `title` required, max 255, unique
- `body` required
- `excerpt` optional, max 200
- a row is inserted in `posts`
- the browser is redirected to the new post

Each row starts as `TODO`.

## Step 5. Let the handler do the real work

The agent edits the Laravel for Go app, starting from the copied draft. `Store` should save the post and redirect. The shape, from the Laravel for Go writing guide, looks like this:

```go
func Store(r *web.Request) *web.Response {
    form, err := r.Validate[StorePost]()
    if err != nil {
        return web.Fail(err)
    }

    post := models.Post{Title: form.Title, Body: form.Body, Excerpt: form.Excerpt}
    if err := model.Create(r, &post); err != nil {
        return web.Fail(err)
    }

    return web.RedirectRoute("posts.show", "post", &post)
}
```

Confirm the redirect call in the target app's installed docs before you keep it. Run:

```bash
.agents/skills/writing-laravel-go-apps/scripts/docs-path.sh
```

The PHP route sits in an `auth` and `verified` group. Put this route in the matching authenticated group in `routes/web.go`. Session auth is `auth.Session[models.User]{}` on the web group in `bootstrap/app.go`.

Before the agent writes a framework call, it should open the installed doc for that call. If the doc does not show the call, leave a note in `plan.md` instead of guessing.

## Step 6. Leave the logic report as a checklist

`plan/logic-parity.md` was seeded in step 4. Leave the rows at `TODO` until a test or a captured response exists. Marking `PASS` from reading the Go file is a guess.

`POST /posts` has no job or mail. A URL that queues work or sends mail gets a row for that side effect too. Use `WAIVED` only when you accept a difference, and write why.

## Step 7. Compare the HTTP response

Use two apps that have the same schema, including the skeleton users table. Start each case from a clean database, or the "duplicate title" case depends on whatever was left behind. Ignore fields that are supposed to differ: CSRF tokens, session cookies, and timestamps.

Call the same inputs on PHP and on Laravel for Go.

| Case | What should match |
| --- | --- |
| Valid title and body | same redirect target, and the new row exists |
| Missing title | validation error on `title` |
| Duplicate title | validation error on `title` |
| Guest | redirect to login (this route is behind `auth`) |

The score sheet is `plan/response-parity.md`. The field-by-field page is the golden test report:

```text
.migra/verification/POST-posts/response-parity/report.html
```

Legacy responses are the expected values. A case is `PASS` when the status matches and the compared fields match. Do not type in a percentage you did not measure.

## Step 8. Add a feature test

In the Laravel for Go app, add a test under `tests/feature/`. Use `tests.New(t)`, sign in with `client.ActingAs`, post the form, and assert the redirect and the database row. Follow that app's `testing-laravel-go-apps` skill.

```bash
go test ./tests/feature -run Posts
```

A green compile is not this step. The test has to fail if the post is not saved.

After this test and the golden report exist, go back to `plan/logic-parity.md` and set each row to `PASS`, `FAIL`, `PARTIAL`, or `WAIVED`. `PASS` needs the test name or the report path written in the notes.

## Step 9. Check the URL yourself

Run both apps and submit the form once in the browser, or with curl. You want the same status and the same place the browser lands. Then look at `plan/report.md`. This URL is done when:

- the endpoint doc is approved
- the logic report has no open failure
- the golden test report has no open failure
- the feature test passes
- `Store` no longer returns the form as JSON

## Another URL from the same controller

`GET /posts` is two routes. The web route is a Blade page (`review`). The API route is JSON (`generate`) and should stay JSON. The draft sends both through `posts.Index` and names both `posts.index`. Changing `Index` to an Inertia page would break the API, and the duplicate name clashes. Keep `posts.Index` for the API. Add a page handler for the web route, render it with `inertia.Render("Posts/Index", ...)`, and put the React page at `resources/js/pages/Posts/Index.tsx`. Give the two routes different names.

`POST /posts/{post}/publish` is a custom action. The draft puts it in `handlers/postspublish`. Rename that package to a domain name such as `handlers/publishedposts`, and keep the action as `Store`. It also has the `admin` middleware, so that check has to be ported with the URL.

Use a new folder per URL (`GET-posts`, `POST-posts-post-publish`). Do not mix their notes.
