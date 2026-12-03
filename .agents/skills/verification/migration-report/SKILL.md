---
name: migration-report
description: >-
  Builds the HTML migration process report from .migra Markdown (plan, checklist, parity, progress) using the bundled template. Use when the user asks for the migration HTML report, make migration-report, or a sidebar view of endpoint migration status.
---

# migration-report

# Purpose

Generate one self-contained HTML report of the Laravel → Laravel Go migration from the Markdown already under `.migra/`. Do not hand-write the page.

# When to use

- User asks to generate, refresh, or open the migration HTML report
- Plan, checklist, report, or parity Markdown changed and the HTML should match
- User asks to change the report layout, search, or theme

# Inputs

- `.migra/` knowledge base (project Markdown and `.migra/migration/<endpoint-id>/plan/`)
- Template and generator in this skill directory (do not copy them elsewhere)

# Outputs

`.migra/reports/migration.html`

The page has a sidebar (overview, each endpoint, and that endpoint’s documents), search, and a dark/light theme. Each endpoint is its own view. When `.migra/verification/<endpoint-id>/response-parity/report.html` exists, the sidebar includes **Golden test report**, which embeds that report.

# Workflow

1. Confirm `.migra/migration/` has the endpoint folders to include.
2. Regenerate and open the report:

```bash
make migration-report
```

That runs `scripts/migration-report.py` in this skill with `migration-report.html.tmpl`.

3. If `make` is unavailable, run from the repo root:

```bash
python3 .agents/skills/verification/migration-report/scripts/migration-report.py \
  --migra .migra \
  --template .agents/skills/verification/migration-report/migration-report.html.tmpl \
  --out .migra/reports/migration.html
```

4. Layout, search, and theme changes go in `migration-report.html.tmpl` (and the script only if Markdown parsing or navigation data changes). Regenerate after editing. Do not paste a one-off HTML file into `.migra/reports/`.

# Rules

1. Treat `migration-report.html.tmpl` as the general template for every run.
2. Source of truth for content is the Markdown under `.migra/`, not the HTML.
3. Keep the report self-contained (inline CSS, no CDN).
4. Do not invent migration status. Percents and checks come from `report.md` and `checklist.md`.

# Files in this skill

| File | Role |
|------|------|
| `migration-report.html.tmpl` | HTML shell: sidebar, search, dark/light theme |
| `scripts/migration-report.py` | Reads `.migra/` Markdown and fills the template |
