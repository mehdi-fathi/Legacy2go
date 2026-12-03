---
name: migration-planning
description: >-
  Seeds the planning pack for one Laravel endpoint (plan, checklist, logic report, golden response sheet, progress). Use after the endpoint doc is approved.
---

# migration-planning

# Purpose

Turn an approved endpoint doc and a behavioral spec into the planning pack under `.migra/migration/<id>/plan/`.

# When to use

Phase 3, after `plan/ENDPOINT-DOC.md` is `approved`.

# Outputs

All of these, filled from `.agents/templates/migration-plans/`:

| File | Role |
| --- | --- |
| `plan.md` | Prerequisites, Laravel Go components, steps |
| `checklist.md` | Gate checklist |
| `logic-parity.md` | Logic report. One row per rule, DB effect, and side effect |
| `response-parity.md` | Golden response sheet. One row per success and error scenario |
| `report.md` | Percent migrated |

# Workflow

1. Read the spec under `.migra/specs/` and the approved endpoint doc.
2. Order work by `queue.json` `depends_on`: migrations and models before handlers.
3. Name the Laravel Go files (`go-architecture`, `laravel-to-go`). Do not write those files in this skill.
4. Seed every logic-report row from a rule that has evidence. Status starts at `TODO`.
5. Seed every golden-response row from a success or error case in the doc. Status starts at `TODO`.
6. Set `report.md` so doc and plan percents match what is actually written.

# Rules

1. Do not implement Go here.
2. Do not mark a row `PASS` during planning.
3. Do not drop a rule because it is hard. Mark it `UNKNOWN` with the missing evidence.

# Failure conditions

- Any of the five files is missing
- A row has no legacy evidence pointer
