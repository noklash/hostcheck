# Development Status

This file is the live engineering ledger for the transition of Hostcheck from a
one-shot Linux inspection CLI into a self-hosted Linux infrastructure
monitoring and reliability platform.

It records what is implemented, what is not, what was validated, and what comes
next. It is updated as part of each engineering milestone.

Last updated: 2026-11-26.

## Current phase

**Phase 0 — Repository assessment and baseline stabilization: complete.**

**M1 — Continuous monitoring engine: complete.**

**M2 — Configuration and state model: next.**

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

## Completed milestones

### M0 — Baseline stabilization

- Corrected link-speed collection for interfaces that report `-1` in
  `/sys/class/net/<name>/speed`.
- Removed host-specific assertions from the default test suite.
- Added unit coverage for speed parsing.
- Produced the Phase 0 assessment, target architecture, initial ADRs, and
  testing strategy.

### M1 — Continuous monitoring engine

Implemented:

- `internal/sampler`: fixed-interval sampling loop with context cancellation,
  immediate first sample, interval overrun counting, and atomic statistics.
- CPU utilization derived from consecutive `/proc/stat` samples. Counter
  regressions, zero deltas, and missing observations produce an explicit
  unavailable state, never zero.
- Process CPU sampling integrated into the host observation path. Process
  identity is PID plus start time, so PID reuse is not treated as an accounting
  interval.
- Per-element failure containment:
  - an unreadable process is skipped and recorded in
    `Snapshot.PartialErrors`;
  - an unreadable network interface is skipped and recorded in
    `Network.Errors`;
  - a health policy for an interface that could not be observed is now
    unassessable rather than critical.
- Context-aware host collection entry point, `host.CollectContext`.
- `hostcheck watch` diagnostic mode with human-readable and newline-delimited
  JSON output. The one-shot CLI remains the default.
- Tests for scheduling, cancellation, CPU counter resets, PID reuse, process
  counter regressions, partial collection, and watch formatting.
- Benchmarks for live collection, process usage derivation, and sampler
  overhead. Results are in `docs/engineering/performance.md`.
- Architecture documentation in `docs/architecture/monitoring-engine.md`.

Evidence:

```text
go test ./...          PASS
go test -race ./...    PASS
go vet ./...           PASS
go build ./...         PASS
go run ./cmd/hostcheck --json
  status=ok, coverage=complete
go run ./cmd/hostcheck watch --interval 1s (short manual run)
  samples emitted, graceful SIGINT shutdown
```

## Outstanding work

1. Configuration model, validation, and `config validate` command.
2. Health policy loading from configuration, including CPU utilization.
3. SQLite persistence, migrations, retention, and historical queries.
4. systemd service, installation, upgrade, and uninstallation.
5. HTTP server, JSON API, SSE stream, and embedded web application.
6. Event detection, incident lifecycle, and notifications.
7. Security hardening: localhost binding, authentication, CSRF, audit log.
8. Context-aware individual readers so a blocked kernel read can be canceled.
9. Packaging, CI, and operational documentation.

## Known limitations

- Sampling uses `time.Ticker`; a collector slower than the interval consumes
  the pending tick immediately and increments the overrun counter.
- `publish` is synchronous. A slow publisher delays subsequent samples. The
  future store and SSE publishers must use bounded, non-blocking paths.
- `CollectContext` checks cancellation between subsystems. Individual readers
  still use blocking syscalls and are not interruptible.
- CPU utilization is available in `sampler.Sample` but is not yet evaluated by
  the health engine. `health.CPUUtilizationPolicy` remains unreachable.
- `USER_HZ` is assumed to be 100. Environments with a different clock ticks
  value are not handled.
- Filesystem observation still covers one path.
- There is no configuration file, persistent store, HTTP interface, web
  application, event model, incident model, or service installer.
- Several network tests are live-host integration checks. They skip when a
  fixture is absent rather than validating synthetic sysfs/route fixtures.
- There is no CI, packaging, or release process.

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

Last validated on 2026-11-26 against the M1 working tree.

| Check | Result |
| --- | --- |
| `gofmt` / `go fmt` | Clean |
| `go test ./...` | Pass |
| `go test -race ./...` | Pass |
| `go vet ./...` | Pass |
| `go build ./...` | Pass |
| One-shot JSON smoke test | Pass (`status=ok`, `coverage=complete`) |
| Watch mode smoke test | Pass (samples emitted, clean SIGINT shutdown) |
| Benchmarks | Recorded in `docs/engineering/performance.md` |
| Installation test | Not applicable yet |
| Upgrade test | Not applicable yet |
| Load / long-duration test | Not yet performed |

## Next implementation milestone

**M2 — Configuration and state model.**

Deliverables:

- `internal/config`: TOML loading, defaults, validation, and explicit types for
  sampling, health policies, server bind address, and retention.
- `hostcheck config validate` and `hostcheck config show` commands.
- CLI and sampler wired to validated configuration without changing default
  one-shot behavior.
- Health policies loaded from configuration, including CPU utilization across
  samples.
- A stable configuration schema with an explicit version and documented
  defaults.
- Tests for defaults, malformed files, invalid thresholds, unknown keys, and
  file permissions.
- Documentation: configuration reference and lifecycle notes.

Acceptance criteria:

1. A default configuration can be generated and validated.
2. Invalid configuration fails with a key-specific error and a non-zero exit
   code.
3. Unknown keys are rejected.
4. Thresholds, interval, and bind address are validated with explicit bounds.
5. The one-shot CLI and its exit codes are unchanged.
6. CPU utilization can be evaluated by the health engine when a policy is
   configured and a previous sample exists.
7. `go test ./...`, `go test -race ./...`, `go vet ./...`, and `go build ./...`
   pass.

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
