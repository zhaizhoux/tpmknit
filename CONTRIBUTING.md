# Contributing to tpmknit

Thank you for your interest in contributing to `tpmknit`!

## Guidelines

1. Keep the project **zero external dependencies** (Go 1.22+ standard library only).
2. Add unit tests for new provider tier presets, capacity rules (`TP001`–`TP007`), or CLI flags.
3. Verify locally before opening a pull request:

```bash
gofmt -l .
go vet ./...
go test -count=1 -race -cover ./...
./scripts/smoke.sh
```
