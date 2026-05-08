# go-agent-sdk

[![CI](https://github.com/aa-nadim/go-agent-sdk/actions/workflows/ci.yml/badge.svg)](https://github.com/aa-nadim/go-agent-sdk/actions/workflows/ci.yml)

Small **Go** library (v0): shared chat types, a `ChatModel` interface, three provider clients (**OpenAI**, **Anthropic**, **Ollama**) plus **`providers/factory`** to swap them from config/env, text/template prompts, and composable helpers (`chain`, `agent`, **`team`** multi-agent pipeline).

The design is organized around **four fundamentals** (see table below): **API structs** (`api`), **Messages** (`message`), **History** (`history`), and **Tools** (`tools`).

## Documentation

| Resource | Description |
|----------|-------------|
| This README | Overview, quickstarts, options matrix |
| [CONTRIBUTING.md](CONTRIBUTING.md) | Local checks, CI, forking / module path |
| [CHANGELOG.md](CHANGELOG.md) | Release notes |
| `go doc` | e.g. `go doc github.com/aa-nadim/go-agent-sdk/errs` |

## Four fundamentals

| Fundamental | Package | What it is |
|-------------|---------|------------|
| **API structs** | `api` | `GenerateRequest` / `GenerateResponse` — one call’s inputs/outputs in addition to `model.Options` / `model.ChatResult`. |
| **Messages** | `message` | `Message`, `Role`, `ToolCall` / `ToolCalls` (OpenAI tool loop uses these). |
| **History** | `history` | `Buffer` (and `History` interface) — append turns and read `[]message.Message`. |
| **Tools** | `tools` | `Definition`, `Handler`, `Registry`, `ModelToolDefinitions()` for `Options.Tools`. |

**Agent loop:** package `agent` provides `Run(ctx, model, registry, history, opts, cfg)` — builds `opts.Tools` from the registry when empty, calls OpenAI (or any `ChatModel` that fills `ChatResult.ToolCalls`), executes tools, and repeats until plain text or `MaxSteps`.

Providers still implement **non-streaming** `Generate` only. **OpenAI** sends `tools` / `tool_choice` when `Options.Tools` is non-empty and parses assistant `tool_calls`. **Anthropic** and **Ollama** clients currently **ignore** `Options.Tools` / `ToolChoice` (extend similarly later).

## Install

```bash
go get github.com/aa-nadim/go-agent-sdk
```

Replace the module path if you fork or rename the module in `go.mod`.

## Dependencies

| Module | Used by |
|--------|---------|
| [`github.com/sashabaranov/go-openai`](https://github.com/sashabaranov/go-openai) | `providers/openai` only (Chat Completions, tools). Other packages use the Go standard library plus this module’s own code. |

## Quickstart

### OpenAI (Chat Completions)

```go
c := openai.New(os.Getenv("OPENAI_API_KEY"))
res, err := c.Generate(ctx, []message.Message{
    {Role: message.RoleUser, Content: "Hi"},
}, model.Options{Model: "gpt-4o-mini", MaxTokens: 256})
```

Run the sample (requires `OPENAI_API_KEY`):

```bash
cd examples/openai && OPENAI_API_KEY=... go run .
```

### Multiple providers (same `ChatModel` interface)

Use **`providers/factory`** so one code path can target OpenAI, Anthropic, or local Ollama:

```bash
# default PROVIDER=openai
OPENAI_API_KEY=... go run ./examples/multi

PROVIDER=anthropic ANTHROPIC_API_KEY=... go run ./examples/multi

PROVIDER=ollama go run ./examples/multi   # optional OLLAMA_BASE_URL / OLLAMA_HOST
```

```go
cfg := factory.ConfigFromEnv()
m, err := factory.New(factory.OpenAI, cfg)
models := factory.Available(cfg) // map[Kind]ChatModel — every backend you have keys/runtime for
```

### Anthropic (Messages API)

```bash
cd examples/anthropic && ANTHROPIC_API_KEY=... go run .
```

### Ollama (local)

Start the Ollama server and pull a model (`ollama pull gemma4:e2b`), then:

```bash
# keep this running in a separate terminal
ollama serve
```

```bash
cd examples/ollama && go run .
```

Optional: `OLLAMA_HOST` (default `http://127.0.0.1:11434`), `OLLAMA_MODEL`.

### Chain (template + model)

```bash
cd examples/chain && OPENAI_API_KEY=... go run .
```

### Agent (tools + OpenAI + `agent.Run`)

Requires tools-capable responses (`providers/openai`). Seed a `history.Buffer` with the user message, register tools, then:

```bash
cd examples/agent && OPENAI_API_KEY=... go run .
```

### Multi-agent pipeline (Master → Summary → Writer)

Package **`team`** runs three **sequential** `Generate` calls (same or different `ChatModel` per your wiring): Master plans, Summary compresses `LongContext` (or the plan if empty), Writer produces the final artifact.

```bash
cd examples/master_summary_writer && OPENAI_API_KEY=... go run .
# optional: USER_GOAL, LONG_CONTEXT, WRITER_CONSTRAINTS, PROVIDER, model env vars
```

## Options compatibility (MVP)

| Option | OpenAI | Anthropic | Ollama |
|--------|--------|-----------|--------|
| `Model` | Yes | Yes | Yes |
| `Temperature` | Yes | Yes | Yes (via `options`) |
| `MaxTokens` | Yes (`max_tokens`) | Yes (`max_tokens`; default 4096 if unset) | Yes (`num_predict`) |
| `Stop` | Yes | Yes (`stop_sequences`) | Yes (`stop` in options) |
| `Stream` | **Ignored** | **Ignored** | **Ignored** |
| `Tools` / `ToolChoice` | Yes (`tools`, `tool_choice`; default choice `auto`) | **Ignored** (for now) | **Ignored** (for now) |

**Streaming:** `Options.Stream` is reserved. `Generate` always performs a single non-streaming request. Token streaming may be added in a later v0 release without changing `Generate` behavior.

**Tool results:** After a tool round, include `message.Message` with `RoleTool`, `ToolCallID`, and `Content` (OpenAI wire format). `agent.Run` does this for you.

## Packages

| Package | Purpose |
|---------|---------|
| `errs` | `HTTPError` — use `errors.As` for HTTP status / API message from providers |
| `agent` | `Run(...)` — tool loop using `ChatResult.ToolCalls` |
| `api` | `GenerateRequest`, `GenerateResponse`, `api.Generate` helper |
| `message` | `Message`, `Role`, `ToolCall`, validation |
| `history` | `Buffer`, `History` — conversation transcript |
| `tools` | `Registry`, `Definition`, `ModelToolDefinitions()` |
| `model` | `ChatModel`, `Options` (+ `Tools`), `ChatResult` (+ `ToolCalls`), `Usage` |
| `prompt` | `Render(template, data)` using `text/template` |
| `chain` | `SimpleChain`: template + optional system message + model + optional `Parse` |
| `team` | `Pipeline` / `NewDefaultPipeline` — Master → Summary → Writer |
| `providers/openai` | OpenAI via [sashabaranov/go-openai](https://github.com/sashabaranov/go-openai) (+ tools) |
| `providers/anthropic` | Anthropic Messages |
| `providers/ollama` | Ollama `/api/chat` |
| `providers/factory` | `New`, `NewFromEnv`, `Available` — OpenAI / Anthropic / Ollama |

## Error handling

- **Validation / usage:** use **`errors.Is`** with **`model.ErrEmptyModel`**, **`model.ErrNoMessages`**, **`model.ErrInvalidMessage`** (and package **`message`** validation errors where returned).
- **HTTP failures from providers:** non-2xx responses wrap **`errs.HTTPError`**. Inspect with **`errors.As`**:

```go
import (
    "errors"

    "github.com/aa-nadim/go-agent-sdk/errs"
)

var he *errs.HTTPError
if errors.As(err, &he) {
    _ = he.StatusCode  // e.g. 401, 429
    _ = he.APIMessage // provider JSON message when parsed
}
```

## Limitations (MVP)

- **`agent.Run`** is built around **`ChatResult.ToolCalls`**. Use **`providers/openai`** for tool loops today; **Anthropic** / **Ollama** adapters do not yet attach tools or parse tool calls (they ignore `Options.Tools`).
- Anthropic and Ollama clients still **reject** `RoleTool` messages in `Generate` validation paths that are not tool-ready — do not feed tool transcripts into those clients until extended.
- Usage/token fields depend on the provider response (Ollama chat returns no usage in this client).

## Development

See **[CONTRIBUTING.md](CONTRIBUTING.md)** for `go test`, `go vet`, `gofmt`, and **GitHub Actions** (`.github/workflows/ci.yml`).

Tests use `httptest` only; no network or API keys required.

## Stability

v0: interfaces may change; pin by version once tagged.
