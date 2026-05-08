# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

### Changed

- `providers/openai` now delegates to **`github.com/sashabaranov/go-openai`** for Chat Completions (fewer custom HTTP/JSON paths; same `model.ChatModel` API).

## [0.1.0] - TBD

### Added

- Initial public packages: `message`, `model`, `prompt`, `chain`, `agent`, `team`, `api`, `history`, `tools`, `errs`
- Providers: `providers/openai`, `providers/anthropic`, `providers/ollama`, `providers/factory`
- Examples under [`examples/`](examples/)
- Structured HTTP errors: [`errs.HTTPError`](errs/http.go) (use `errors.As`)
- GitHub Actions CI: tests + vet (+ golangci-lint when configured)

[Unreleased]: https://github.com/aa-nadim/go-agent-sdk/compare/v0.1.0...HEAD
[0.1.0]: https://github.com/aa-nadim/go-agent-sdk/releases/tag/v0.1.0
