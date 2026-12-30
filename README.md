# LogDog

[![CI](https://github.com/ArnavSaroj/LogDog/actions/workflows/ci.yml/badge.svg?branch=main)](https://github.com/ArnavSaroj/LogDog/actions/workflows/ci.yml)

Distributed log streaming platform in Go with template-based compression and AI monitoring.

## Quick start

Needs Go (version in `go.mod`), `make`, `bash`, `curl`, `tar` and `unzip`.
On Windows use WSL.

```sh
make help       # list targets
make check      # build, vet, race tests (run before opening a PR)
make data-2k    # small Loghub samples with ground truth
make data       # all datasets, see docs/loghub.md
```

## Layout

| Path | Contents |
|---|---|
| `pkg/contracts` | Shared interfaces and in-memory mocks |
| `pkg/protocol`, `pkg/client` | TCP framing and client SDK |
| `internal/` | Storage, parser, broker, cluster, groups, API |
| `cmd/` | `broker`, `cli`, `bench` binaries |
| `ai/`, `web/`, `deploy/` | AI service, dashboard, deployment |
| `scripts/` | Tooling |

## Contributing

Branch from `main`, open a pull request, and merge only when CI is green.
