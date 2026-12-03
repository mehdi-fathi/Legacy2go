# Evidence Model

Evidence is fundamental. Claims about Laravel behavior require evidence.

## Example

```json
{
  "type": "SOURCE_CODE",
  "file": "app/Services/VideoService.php",
  "line_start": 142,
  "line_end": 148,
  "symbol": "VideoService::publish",
  "description": "Checks video processing status"
}
```

## Types

`SOURCE_CODE` · `ROUTE` · `TEST` · `DATABASE` · `RUNTIME_TRACE` · `CONFIGURATION` · `DOCUMENTATION` · `GIT_HISTORY`

## Confidence

`CONFIRMED` · `INFERRED` · `UNKNOWN` · `CONFLICTING`

Schema: [`.agents/schemas/evidence.schema.json`](../schemas/evidence.schema.json).
