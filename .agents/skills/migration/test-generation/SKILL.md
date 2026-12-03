---
name: test-generation
description: >-
  Writes Laravel for Go feature tests for one migrated endpoint using tests.New, HTTP calls, and subsystem fakes. Use after implementation. Do not test the framework.
---

# test-generation

# Purpose

Add feature tests that lock the spec, the logic report, and the golden response scenarios. Follow the target app's `testing-laravel-go-apps` skill and `<docs>/testing.md`.

# When to use

Phase 6, after the endpoint is implemented. The golden HTTP compare itself belongs to `response-parity`.

# Inputs

- Spec under `.migra/specs/`
- `plan/logic-parity.md` and `plan/response-parity.md`
- Existing Laravel PHPUnit or Pest tests for this route, as evidence
- Laravel for Go app at `target.path`

# Workflow

1. List success, auth failure, and documented error cases from the spec. Do not invent cases that contradict the endpoint doc.
2. Put tests in `tests/feature/` (`package feature_test`). Build the client with `tests.New(t)`. Keep `laraveltest.RefreshDatabase` in `tests/tests.go`.
3. Send HTTP the way the route works: `client.Post` / `url.Values` for web and Inertia forms, `client.PostJSON` and `client.GetJSON` for JSON APIs. Sign in with `client.ActingAs(&user)`. Use `.WithToken` for bearer tokens.
4. Create rows with factories (`client.Create(factories.User)`). Do not hardcode auto-increment ids. Do not mock the query builder.
5. Fake side effects before the request, and keep the first handle: `queuetest.New`, `mailtest.New`, `notificationtest.New`, `eventtest.New`, `httpclienttest.New`, `broadcasttest.New`. Assert with `AssertPushed`, `AssertQueued`, `AssertDatabaseHas`, and Inertia's `AssertInertia` when the response is a page.
6. Call a job directly with `client.Attempt(...).AssertSucceeded()`. Do not invoke `schedule:run`. Move time with `client.Travel` or `client.TravelTo`, and keep production code on `date.Now(ctx)`.
7. For each endpoint, cover the boundaries that apply: guest (`redirect` to login on web, `401` on API), forbidden or cross-tenant (`403`, or `404` when the other tenant must not learn the row exists), invalid input, and the happy path (response plus database or dispatched work).
8. Run `go test ./tests/feature -run <Name>` until green. Record the command on `plan/checklist.md`.

# Rules

1. A test that only compiles does not close Factor 5.
2. Test the application, not the framework. Do not re-test built-in validation rules, route registration, or the queue worker.
3. Treat legacy tests as evidence of intended behavior.
4. Keep captured legacy responses for `response-parity`. Put that dual-call harness under `tests/parity` in the Laravel for Go app, not under `internal/`.

# Failure conditions

- No test covers a `PASS` row in the logic report
- Tests were added outside `tests/feature` or `tests/parity`
- Failures were left red while the report says Factor 5 is complete
