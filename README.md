# golem

[![CI](https://github.com/rhajizada/golem/actions/workflows/ci.yml/badge.svg)](https://github.com/rhajizada/golem/actions/workflows/ci.yml)
![Go](https://img.shields.io/badge/Go-1.26+-blue.svg)
![License](https://img.shields.io/badge/License-MIT-green.svg)

Typed Go client for Minecraft Java RCON built on top of `github.com/gorcon/rcon`.

## Compatibility

`golem` sends plain Minecraft commands by default, such as `difficulty`, `time query time`, and `whitelist list`.

This is the compatibility baseline for the library because plain commands work on:

- Vanilla
- Fabric
- Paper

## Testing

Fast tests:

```bash
go test ./...
```

Integration tests against a live vanilla server container:

```bash
go test -tags=integration ./...
```

Or via `make`:

```bash
make test
```
