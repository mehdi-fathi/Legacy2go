# Concepts

## Evidence

A citable fact supporting a claim (source lines, routes, tests, DB, runtime traces, etc.).

## Confidence

| Level | Meaning |
|-------|---------|
| `CONFIRMED` | Strong evidence; safe to treat as known behavior |
| `INFERRED` | Reasonable deduction; not proven |
| `UNKNOWN` | Not established |
| `CONFLICTING` | Sources disagree; must be flagged |

AI-only claims without evidence must not be marked `CONFIRMED`.

## Behavioral specification

Structured description of observable behavior. Canonical form is JSON; Markdown is for humans.

## Migration plan

Ordered, risk-aware steps to implement a Laravel behavioral specification in Laravel Go.

## Verification

Comparison of Laravel vs Laravel Go behavior across defined dimensions.

## Incremental migration

Prefer one endpoint or domain at a time. Full-project automatic migration is a non-goal for the MVP.
