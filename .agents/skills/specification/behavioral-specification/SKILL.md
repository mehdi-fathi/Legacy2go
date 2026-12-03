---
name: behavioral-specification
description: >-
  Writes an evidence-backed behavioral spec for one Laravel endpoint. Use after analysis and before the planning pack. Describes behavior, not Laravel Go code.
---

# behavioral-specification

# Purpose

Write what the endpoint does so a later phase can implement it in Laravel Go. The spec is not the Go design.

# When to use

Phase 3, after endpoint analysis and before `migration-planning`.

# Outputs

`.migra/specs/endpoints/<endpoint-id>.json` and a Markdown view next to it. Shape: `.agents/schemas/specification.schema.json` and `.agents/templates/specifications/endpoint.md.tmpl`.

Cover authentication, authorization, preconditions, business rules, database effects, side effects, success response, and error cases.

# Workflow

1. Read `.migra/legacy-analysis/` and `plan/ENDPOINT-DOC.md`.
2. Copy only claims that cite `SOURCE_CODE`, `ROUTE`, `TEST`, `DATABASE`, `RUNTIME_TRACE`, `CONFIGURATION`, `DOCUMENTATION`, or `GIT_HISTORY`.
3. Set confidence: `CONFIRMED`, `INFERRED`, `UNKNOWN`, or `CONFLICTING`.
4. Write JSON first, then the Markdown view from that JSON.

# Rules

1. Do not describe handlers, structs, or routes in Go.
2. Do not mark a guess `CONFIRMED`.
3. A `CONFLICTING` claim stays in the spec with both sides. Do not pick one silently.

# Failure conditions

- Spec contradicts the approved endpoint doc without a `CONFLICTING` flag
- Go implementation appears in this step
