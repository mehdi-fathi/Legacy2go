---
name: behavioral-verification
description: >-
  Compares Laravel and Laravel Go side effects (database, jobs, mail, cache) after the golden HTTP report. Use when response parity does not cover a rule in the logic report.
---

# behavioral-verification

# Purpose

Check the non-HTTP rows in the logic report: rows written, jobs queued, mail sent, cache keys, external calls, and errors. HTTP field comparison belongs to `response-parity` (the golden test report).

# When to use

Phase 5, after `response-parity`, and again during review.

# Workflow

1. List logic-report rows whose effect is not visible in the HTTP body.
2. Exercise the same input against Laravel and Laravel Go (test, command, or captured trace).
3. Record the observed effect and set the row to `PASS`, `FAIL`, `PARTIAL`, `WAIVED`, or `TODO`.
4. Write a short note under `.migra/verification/<id>/behavior.md` citing the test or trace.

# Rules

1. Legacy is the source of truth.
2. Do not score `PASS` from reading Go code alone. That is `INFERRED`.
3. A waiver needs an id, a reason, an approver, and a date in `logic-parity.md`.

# Failure conditions

- A side-effect row stays `TODO` while the report claims Factor 3 is complete
- A `PASS` has no runtime or test evidence
