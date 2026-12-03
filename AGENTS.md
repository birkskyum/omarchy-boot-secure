# Working on omarchy-boot-secure

`omarchy-boot-secure` manages opt-in UEFI Secure Boot setup, teardown, and
verification for Omarchy on x86_64 and aarch64. Read README.md first.

## Principles

- **Standard library only.** Keep `go.mod` free of external dependencies.
  CI tools live in `tools/go.mod` and run with `go tool -modfile=tools/go.mod`.
- **Fail closed on firmware and signature state.** Never silently overwrite a
  custom `/etc/initcpio/post/sbctl`, never weaken the pinned Root CA check,
  and never disable Secure Boot entries while firmware Secure Boot is still
  enforced unless `--force` is passed.
- **Keep it small and flat.** Direct, obvious Go over layers and wrappers.

## Checks

Run before pushing:

```sh
go test -race -shuffle=on ./...
golangci-lint run
go tool -modfile=tools/go.mod govulncheck ./...
go tool -modfile=tools/go.mod actionlint
```
