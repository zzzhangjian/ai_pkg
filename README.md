# ai_pkg

Shared Go packages extracted from `AI_TTS/backend/pkg`.

## Module

```go
github.com/zzzhangjian/ai_pkg
```

## Packages

- `ai`: LLM chat and voice-text analysis helpers.
- `audio`: DashScope TTS/ASR client and compatibility wrappers.
- `base64util`: Base64 file helpers.
- `database`: GORM PostgreSQL connection helper.
- `fileutil`: File type and path utilities.
- `jsonmap`: JSON map scanner/valuer.
- `jwt`: JWT generation and parsing helpers.
- `media`: Media duration and type utilities.
- `response`: Gin JSON response helpers.
- `utils`: Type conversion helpers.
- `websocket`: WebSocket hub/client helpers.

## Local Development

When developing with `AI_TTS/backend` in the same workspace, use:

```go
replace github.com/zzzhangjian/ai_pkg => ../../ai_pkg
```
