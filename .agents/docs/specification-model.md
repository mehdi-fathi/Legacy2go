# Specification Model

Behavioral specifications describe Laravel **behavior** that Laravel Go must preserve — not Laravel Go implementation details.

## Formats

| Format | Role |
|--------|------|
| JSON | Canonical source of truth |
| Markdown | Human-readable view derived from JSON |

## Project output layout

```text
.migra/
└── specs/
    └── endpoints/
        ├── POST-video-publish.json
        └── POST-video-publish.md
```

## Example (Markdown view)

Template: [`.agents/templates/specifications/endpoint.md.tmpl`](../templates/specifications/endpoint.md.tmpl).

Schema: [`.agents/schemas/specification.schema.json`](../schemas/specification.schema.json).
