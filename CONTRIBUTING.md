# Contributing

## Requirements

- Go **1.22+** (see [`go.mod`](go.mod)).

## Checks (run before pushing)

From the repository root:

```bash
go test ./...
go vet ./...
```

Optional local lint (matches CI when configured):

```bash
golangci-lint run
```

## CI

GitHub Actions runs tests and vet on push and pull requests (see [`.github/workflows/ci.yml`](.github/workflows/ci.yml)).

## Module path

Imports use `github.com/aa-nadim/go-agent-sdk/...`. If you fork, update `module` in `go.mod` and all imports to match your canonical GitHub path before tagging releases.
