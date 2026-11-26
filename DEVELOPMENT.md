# Development Status

This file is the live engineering ledger for the transition of Hostcheck from a
one-shot Linux inspection CLI into a self-hosted Linux infrastructure
monitoring and reliability platform.

It records what is implemented, what is not, what was validated, and what comes
next. It is updated as part of each engineering milestone.

Last updated: 2026-11-26.

## Current phase

**Phase 0 — Repository assessment and baseline stabilization: complete.**

**Phase 1 — Continuous monitoring engine: next.**

The product direction is a modular monolith: one binary, one systemd service,
one local dashboard, local SQLite storage, and no dependency on a cloud account
or an external AI service.

## Baseline

| Item | Value |
| --- | --- |
| Repository | `github.com/noklash/hostcheck` |
| Commit assessed | `dccdbfa4b018b7380b11fc8cf6e0d9e564a5a5c7` |
| Go toolchain | `go1.26.8 linux/amd64` |
| Module Go version | `go 1.25.0` |
| Go files | 97 |
| Test functions | 135 |
| README | 1,879 lines |
| Subsystem documentation | 7,181 lines across 7 documents |

## Completed milestones

### M0 — Baseline stabilization

Scope:

- Corrected link-speed collection for interfaces that report `-1` in
  `/sys/class/net/<name>/speed`. Linux uses `-1` to mean "unknown or not
  applicable"; Hostcheck previously treated it as a parse failure and aborted
  the entire network observation.
- Removed host-specific assertions from the default test suite. Tests that
  previously required interfaces such as `enp0s3` or routes such as
  `10.0.2.0/24` now assert invariants and skip when the fixture is absent.
- Added unit coverage for speed parsing, including the `-1` case.

Evidence:

```text
go test ./...          PASS
go test -race ./...    PASS
go vet ./...           PASS
go build ./...         PASS
```

Known limitation after M0: several network tests are integration checks against
the live host. On a host without the historical development-VM fixtures they
skip instead of validating the corresponding kernel behavior. Synthetic
fixtures and explicit integration-test gating are part of the testing strategy.

## Outstanding work

1. Continuous sampling engine with configurable interval and graceful shutdown.
2. CPU utilization and process CPU utilization derived across samples.
3. Partial-collection semantics for individual interfaces and processes.
4. Configuration model and validation.
5. SQLite persistence, migrations, retention, and aggregation.
6. systemd service, installation, upgrade, and uninstallation.
7. HTTP server, JSON API, SSE stream, and embedded web application.
8. Event detection, incident lifecycle, and notifications.
9. Security hardening: localhost binding, authentication, CSRF, audit log.
10. Packaging, CI, benchmarks, and operational documentation.

## Known limitations

- `host.Collect` is one-shot and sequential. It has no context, no per-subsystem
  timeout, and no per-element error containment.
- `network.ReadNetwork` fails the whole network observation if one interface
  cannot be read. `process.Collect` fails the whole process observation if one
  non-vanishing process cannot be read.
- The host snapshot contains raw process observations but not process CPU
  samples. `process.Sample`, `process.DeltaSamples`, and
  `process.Utilization` exist but are not integrated.
- CPU utilization policy exists in `internal/health/cpu.go` but is not reachable
  from `health.SnapshotPolicy`; single-snapshot CPU utilization is therefore
  not evaluated.
- Network interface statistics are collected by `network.ReadStatistics` but
  are not part of `network.Network` or the host snapshot.
- Filesystem observation covers one path, defaulting to `/`. Mount enumeration
  and per-mount policy are not implemented.
- There is no daemon, configuration file, persistent store, HTTP interface, web
  application, event model, incident model, notification channel, or service
  installer.
- The CLI parses global flags only and has no administrative subcommands.
- There are no benchmarks, no CI pipeline, and no packaging metadata in the
  repository.
- Several network tests depend on live kernel state. They are now honest about
  skipping, but they do not yet exercise deterministic synthetic interfaces.

## Architectural decisions

| ADR | Decision | Status |
| --- | --- | --- |
| [ADR-0001](docs/decisions/ADR-0001-modular-monolith.md) | Modular monolith deployed as one binary | Accepted |
| [ADR-0002](docs/decisions/ADR-0002-monitoring-engine.md) | Monitoring engine independent of HTTP, in-process | Accepted |
| [ADR-0003](docs/decisions/ADR-0003-sqlite-storage.md) | SQLite as initial embedded store | Proposed |
| [ADR-0004](docs/decisions/ADR-0004-service-and-privileges.md) | systemd service with least privilege | Proposed |
| [ADR-0005](docs/decisions/ADR-0005-sse-live-updates.md) | SSE for live dashboard updates | Proposed |
| [ADR-0006](docs/decisions/ADR-0006-configuration-format.md) | TOML configuration | Proposed |

## Test and validation status

Last validated on 2026-11-26 against commit `dccdbfa` plus M0 changes.

| Check | Result |
| --- | --- |
| `gofmt` / `go fmt` | Clean |
| `go test ./...` | Pass |
| `go test -race ./...` | Pass |
| `go vet ./...` | Pass |
| `go build ./...` | Pass |
| Real host smoke test (`go run ./cmd/hostcheck --json`) | Pass (`status=ok`, `coverage=complete`) |
| Installation test | Not applicable yet |
| Upgrade test | Not applicable yet |
| Load / resource test | Not yet performed |

## Next implementation milestone

**M1 — Continuous monitoring engine.**

Deliverables:

- `internal/sampler`: fixed-interval sampling loop with context cancellation,
  monotonic scheduling, bounded collection, and graceful shutdown.
- CPU utilization derived from consecutive `/proc/stat` samples, with counter
  reset and regression handling.
- Process CPU sampling integrated into the host observation path without
  changing the one-shot CLI contract.
- Per-collector and per-element failure containment so one unavailable
  interface or process does not erase the rest of the observation.
- A `hostcheck watch` (or equivalent) diagnostic mode that prints samples to
  stdout. The default `hostcheck` one-shot behavior remains unchanged.
- Tests for scheduling, cancellation, counter resets, PID reuse, partial
  collection, and utilization math.
- Benchmarks for CPU, process, and network collection.
- Documentation of the sampling and derivation semantics.

Acceptance criteria:

1. Sampling runs at the configured interval with no unbounded goroutines and
   stops promptly on context cancellation.
2. CPU utilization is computed only from valid deltas; a counter reset yields an
   unavailable measurement, never zero.
3. A failed interface or process read does not delete successful observations
   from the same sample, and the failure is represented explicitly.
4. Process identity is protected by PID plus start time.
5. `go test ./...`, `go test -race ./...`, `go vet ./...`, and `go build ./...`
   pass.
6. The one-shot CLI output and exit-code contract are unchanged.
7. Measured overhead is recorded for an idle host and a representative busy
   host.

## Working rules

- Inspection before modification; specification before significant features.
- Preserve the existing observation → derivation → policy → assessment →
  aggregation boundaries.
- Update code, tests, and documentation in the same logical change.
- Record validation results truthfully; a passing local suite is not a
  production-readiness claim.
- Pause before destructive changes, major dependency commitments,
  security-sensitive design, or changes that could compromise existing
  behavior.
