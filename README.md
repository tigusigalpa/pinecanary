# PineCanary

[![CI](https://github.com/tigusigalpa/pinecanary/actions/workflows/ci.yml/badge.svg)](https://github.com/tigusigalpa/pinecanary/actions/workflows/ci.yml)

PineCanary is a self-hosted live behavioral regression and canary-testing lab for Pine Script. Run a baseline and candidate side by side, correlate their closed-bar observations, and see where server-side alert behavior diverges.

It is not a trading bot, broker/exchange executor, market-data collector, backtester, webhook relay, service watchdog, or TradingView browser automation tool. PineCanary compares behavior; it does not prove profitability.

## Milestone 1

The initial vertical slice provides strict observation ingest, SQLite durability, manifest/config validation, canonical decimal comparison, deterministic decision semantics, authenticated per-variant endpoints, deduplication, pairing, and CLI diff inspection.

Build and run a local demo:

```powershell
go build -o pinecanary.exe ./cmd/pinecanary
./pinecanary.exe project create ema-cross
./pinecanary.exe variant create ema-cross --name baseline --manifest examples/manifests/baseline.json
./pinecanary.exe variant create ema-cross --name candidate --manifest examples/manifests/candidate.json
./pinecanary.exe run start ema-cross --baseline baseline --candidate candidate --grace 30s
./pinecanary.exe serve --config pinecanary.yaml
```

Copy each printed webhook URL only into its corresponding TradingView alert. In another shell, send the supplied JSON files to their respective URLs, then run:

```powershell
./pinecanary.exe diff list latest
```

The example returns a `baseline_signal_only` difference. The runtime uses one SQLite file (`./data/pinecanary.db`) and applies its embedded schema migration on startup.

## Contract and comparison

Both scripts emit exactly one observation only on a confirmed closed bar, including `decision: "none"`. Manifest inputs are deterministically canonicalized and SHA-256 hashed by the server. Numbers are strictly parsed as decimal strings: `63842.70` and `63842.7` are exact-equal, while raw forms remain stored for provenance.

Decisions are the closed enum `none`, `enter_long`, `enter_short`, `exit_long`, and `exit_short`. `enter_long` against `enter_short` is `direction_conflict`; `exit_long` against `enter_short` is `decision_drift`. The current exact profile also reports changed metric keys or values as `metric_drift`.

The JSON contracts are published as [manifest v1](schema/manifest-v1.schema.json) and [observation v1](schema/observation-v1.schema.json). See [security notes](docs/security.md) before exposing the ingest endpoint. A live pair consumes two technical alerts for every symbol/timeframe. Create the two alerts manually with the TradingView condition **Any alert() function call**; changing a script or its inputs requires recreating its alert.

## Limitations and roadmap

`relative_only` behavior has no basis for claiming a bar existed when both variants are silent. The server finalizes one-sided slots after their configured grace deadline and preserves append-only revisions if the other observation arrives late. Reports, replay, gates, UI and alert lifecycle tracking follow in later milestones.

Numeric comparison profiles are YAML files. The bundled [example profile](examples/comparison.yaml) demonstrates exact comparison, absolute/relative tolerances, price basis points, and ignored metrics. Set `comparison.profile_file` and `comparison.numeric_profile` in `pinecanary.yaml` to enable one.

PineCanary is an independent open-source project, not affiliated with, endorsed by, or sponsored by TradingView. “TradingView” is used descriptively only.

The source is licensed under [Apache-2.0](LICENSE). Contributions are welcome under the guidelines in [CONTRIBUTING.md](CONTRIBUTING.md).
