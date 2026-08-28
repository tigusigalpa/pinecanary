# Contributing

Thanks for helping PineCanary improve. The project compares live Pine Script behavior; it must never become a trading executor, generic webhook relay, broker integration, or infrastructure watchdog.

## Before opening a pull request

1. Keep changes focused and document observable behavior.
2. Add or update tests for contract, storage, and comparison changes.
3. Run `gofmt -w` on changed Go files, then `go test ./...`, `go vet ./...`, and `go build ./cmd/pinecanary`.
4. Do not include webhook URLs, capability tokens, credentials, local SQLite files, or real market-account data.

Issues should include the PineCanary version, command or request used, expected result, and redacted output. Security-sensitive reports belong to the address in [SECURITY.md](SECURITY.md), not public issues.

By submitting a contribution, you agree that it is licensed under Apache-2.0.
