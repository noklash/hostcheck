# Phase 0 — Engineering Assessment

- Date: 2026-11-26
- Commit: `dccdbfa4b018b7380b11fc8cf6e0d9e564a5a5c7`
- Environment: Linux 7.0.0-43-generic, `go1.26.8 linux/amd64`
- Scope: repository inspection, baseline validation, target architecture, and
  first-milestone definition.

This document records the state of Hostcheck before the platform transition.
It distinguishes verified behavior from documentation claims. Where the two
disagree, the source code and the executed commands take precedence.

## 1. What Hostcheck is today

Hostcheck is a small, Linux-specific Go program that performs one-shot host
inspection. It reads `/proc`, `statfs`, and rtnetlink, builds a host snapshot,
evaluates a small set of explicit health policies, aggregates the assessments,
and prints either a human-readable report or JSON. It returns an exit code that
reflects the aggregate result.

The application flow is:

```text
/proc, statfs, rtnetlink
          |
          v
   subsystem collectors
          |
          v
      host.Snapshot
          |
          v
  health.EvaluateSnapshot
          |
          v
    health.Aggregate
          |
     +----+----+
     v         v
  text       JSON
```

There is no daemon, scheduler, database, HTTP server, web interface, event
model, notification path, or installer. The product is the CLI.

## 2. Codebase inventory

| Area | Files | Responsibility | Assessment |
| --- | ---: | --- | --- |
| `cmd/hostcheck` | 5 | CLI entry point, text and JSON rendering, exit codes | Thin orchestration, but the renderer is 737 lines and presentation dominates the package |
| `internal/cpu` | 7 | `/proc/stat` parsing, counter deltas, utilization | Correct accounting model; utilization is not wired into snapshot evaluation |
| `internal/memory` | 5 | `/proc/meminfo` parsing, available-capacity derivation | Small and correct |
| `internal/filesystem` | 6 | `statfs` capacity and inode accounting | Correct, but limited to one path per snapshot |
| `internal/process` | 14 | PID enumeration, `/proc/<pid>/stat`, `/proc/<pid>/status`, CPU samples and deltas | Good identity handling; collection is all-or-nothing and reads two files per process per sample |
| `internal/network` | 14 | Interface, address, route, multipath, and statistics collection via sysfs and rtnetlink | Rich observation model; one bad interface aborts the whole observation; statistics are not integrated |
| `internal/host` | 3 | Snapshot model and collection composition | Clear boundary, but sequential, context-free, and all-or-nothing per subsystem |
| `internal/health` | 15 | Policies, assessments, aggregation, coverage | Strongest architectural asset; CPU policy is orphaned |
| `experiments` | 10 | Standalone probes of kernel behavior | Valuable engineering evidence; not part of the product or test suite |
| `docs` | 7 | Subsystem accounting and health documentation | Deep and accurate at the subsystem level; no architecture, ADR, operations, or API structure |

Totals: 97 Go files, 135 test functions, approximately 9,800 lines of Go across
the application and tests.

External dependencies:

- `github.com/jsimonetti/rtnetlink` for netlink route enumeration.
- `golang.org/x/sys` for Linux constants.
- Indirect netlink and socket support.

The dependency set is small and justified by the Linux-native design. No web
framework, ORM, logging framework, or configuration framework is present.

## 3. Capability matrix

Status values: **Implemented**, **Partial**, **Planned**.

| Capability | Status | Evidence |
| --- | --- | --- |
| CPU accounting collection | Implemented | `internal/cpu` |
| CPU utilization from deltas | Partial | Math implemented; not reachable from host evaluation |
| Memory collection and policy | Implemented | `internal/memory`, `internal/health/memory.go` |
| Filesystem capacity and inode policy | Implemented | One path only |
| Process enumeration and state policy | Implemented | `/proc/<pid>/stat` and `status` |
| Process CPU sampling and PID-reuse detection | Partial | Types and deltas exist; not integrated |
| Process memory observation | Implemented | `VmSize`, `VmRSS`, `RssAnon`, `RssFile`, `RssShmem` |
| Network interface and address observation | Implemented | sysfs and `net.Interface` |
| Network route and multipath observation | Implemented | rtnetlink |
| Network interface statistics | Partial | Reader exists; not part of `Network` or snapshots |
| Explicit health policies | Implemented | Memory, filesystem, inode, process, interface, route |
| Explainable assessments with evidence | Implemented | `Assessment` model |
| Availability versus health distinction | Implemented | `Unassessable` is not critical |
| Coverage reporting | Implemented | `Complete`, `Partial`, `Unavailable` |
| Human-readable output | Implemented | `cmd/hostcheck/output.go` |
| Structured JSON output | Implemented | `cmd/hostcheck/json.go` |
| Exit-code contract | Implemented | `main.go` |
| Continuous sampling | Planned | No scheduler |
| Historical telemetry | Planned | No store |
| Configuration file | Planned | Hard-coded defaults |
| HTTP API and web dashboard | Planned | None |
| Events and incidents | Planned | None |
| Alerting and notifications | Planned | None |
| systemd installation and management | Planned | None |
| Remote / multi-host management | Planned | Deliberately deferred |
| AI-assisted investigation | Planned | Deliberately deferred |

## 4. Architectural strengths

1. **The observation pipeline is genuinely separated.** Collectors do not
   encode thresholds, and policies do not read the kernel. This is the right
   foundation for a monitoring engine.
2. **Availability and health are distinct.** An unassessable observation does
   not become critical. This prevents the most common monitoring failure:
   confusing "I cannot see it" with "it is broken."
3. **Assessments are explainable.** Reasons and evidence are first-class, not
   log lines bolted onto a status code.
4. **Coverage is explicit.** A critical result with partial coverage is
   distinguishable from a critical result with complete coverage.
5. **Raw counters are preserved.** CPU and process accounting retain kernel
   units; derivation is separate and testable.
6. **Process identity is handled correctly.** PID reuse is detected with the
   process start time, and counter regression is rejected.
7. **CPU accounting semantics are sound.** Guest time is excluded from the
   utilization total to avoid double counting, and iowait is counted as idle
   rather than busy.
8. **The codebase is dependency-light.** The Linux interfaces are used
   directly; there is no framework masking their semantics.
9. **Subsystem documentation is unusually strong.** The repository records
   kernel behavior, experiments, and limitations.
10. **The tests target parsing, derivation, policy boundaries, and failure
    modes**, not just happy paths.

These strengths should survive the platform transition. They are the reason the
product can be built without replacing the core.

## 5. Technical debt and limitations

### 5.1 Defects found during baseline validation

**Network collection aborted on valid Linux values.** Linux reports `-1` in
`/sys/class/net/<name>/speed` when speed is unknown or not applicable (common
for virtual and loopback interfaces). `readOptionalUint` used `ParseUint` and
returned an error, which caused `ReadNetwork` to fail and erased the entire
network observation. This also caused two `internal/host` tests to fail.

Status: fixed in M0. `readOptionalSpeed` now treats non-positive speeds as an
absent observation, and `parseSpeed` has unit coverage.

**Tests encoded development-VM fixtures.** `enp0s3`, `enp0s25`, `10.0.2.0/24`,
a specific IPv6 default route, and fixed speed/duplex values were asserted by
default tests. The suite therefore failed on any other Linux host. This
contradicted the README's claim of deterministic tests.

Status: mitigated in M0. Default tests now assert invariants and skip when a
live fixture is absent. This is honest but not yet a complete solution:
synthetic fixtures and an explicit integration-test gate remain outstanding.

### 5.2 Structural limitations

1. **One-shot collection only.** `host.Collect` runs once, sequentially, with no
   context, deadline, cancellation, or per-subsystem timeout.
2. **All-or-nothing subsystem collection.** `process.Collect` returns an error
   if any non-vanishing process fails to read; `network.ReadNetwork` returns an
   error if any interface fails. A monitoring product needs partial results
   with explicit per-element errors.
3. **Coarse timestamps.** `Snapshot.ObservedAt` is captured before collection;
   `network.Network.ObservedAt` is captured later. There are no per-subsystem
   timestamps, and no monotonic timestamp for interval math.
4. **No sampling or interval state.** CPU utilization and process CPU
   utilization require two observations. The derivation code exists, but the
   application never holds the previous sample.
5. **CPU policy is orphaned.** `CPUUtilizationPolicy` and
   `EvaluateCPUUtilization` exist, but `health.SnapshotPolicy` has no CPU field,
   so `EvaluateSnapshot` cannot evaluate it.
6. **Process samples are not in the snapshot.** `process.Sample`,
   `process.DeltaSamples`, and `process.Utilization` are implemented and tested
   in isolation, but `host.Snapshot` stores only `[]process.Process`.
7. **Network statistics are dead code.** `ReadStatistics` parses eight sysfs
   counters but nothing calls it and `network.Interface` has no statistics
   field.
8. **Filesystem scope is one path.** The CLI evaluates `/` or a supplied path.
   A host usually has multiple filesystems, inode exhaustion on a specific
   mount, and read-only mounts that matter operationally.
9. **No per-mount or per-process policy targeting.** Policies are global
   thresholds plus explicit interface/route expectations.
10. **No configuration.** Thresholds, interval, retention, bind address, and
    collector selection are compile-time constants or absent.
11. **No lifecycle or observability.** No structured logging, startup/shutdown
    logging, health endpoint for the service itself, version metadata, or
    internal metrics.
12. **CLI is global-flag only.** There are no subcommands for `run`, `check`,
    `install`, `status`, or `config validate`.
13. **Presentation is monolithic.** `cmd/hostcheck/output.go` is 737 lines and
    mixes data formatting with report structure. This is tolerable for one
    command but will not support a web API and multiple views without a
    rendering boundary.
14. **No benchmarks.** Process and network collectors open many files per
    sample; overhead is plausible but unmeasured.
15. **No CI, packaging, or release process.** There is no workflow file,
    Makefile, service unit, install script, or versioned release artifact.
16. **Clock and interval assumptions are untested.** Counter-reset handling
    exists for CPU and process deltas, but wall-clock jumps, suspend/resume, and
    very short intervals are not covered end to end.
17. **Documentation status is implicit.** The README describes the project as
    V1 and lists completion criteria, but there is no implemented/planned/
    deprecated convention and no architecture or operations documentation.

### 5.3 Documentation gaps

The subsystem documents are strong. What is missing is the layer above them:

- No system overview that explains the components and their boundaries.
- No architecture decision records.
- No development setup, testing strategy, concurrency model, or release process.
- No installation, configuration, service management, backup, or upgrade
  documentation.
- No API documentation.
- No explicit implemented/partial/planned status at the feature level.

## 6. Target architecture

The first platform release should be a modular monolith:

```text
Linux kernel interfaces
        |
        v
Collectors (cpu, memory, filesystem, process, network)
        |
        v
Sampler (interval, cancellation, partial results)
        |
        v
Host observation model (timestamped measurements and errors)
        |
        +----------------------------+
        |                            |
        v                            v
Health evaluation                 Event detection
(policies, assessments)           (state transitions)
        |                            |
        +-------------+--------------+
                      |
                      v
               Local persistence
                 (SQLite, WAL)
                      |
          +-----------+-----------+
          |                       |
          v                       v
     HTTP API                 SSE stream
          |                       |
          +-----------+-----------+
                      |
                      v
            Embedded web dashboard
```

Component boundaries:

| Component | Owns | Must not own |
| --- | --- | --- |
| Collectors | Reading kernel interfaces, parsing, preserving units | Thresholds, scheduling, HTTP |
| Sampler | Interval, cancellation, previous-sample state, partial results | Storage schema, presentation |
| Health | Policies, assessments, evidence, aggregation, coverage | Kernel reads, HTTP |
| Events | State-transition detection, deduplication, incident lifecycle | Raw collection |
| Store | Persistence, migrations, retention, queries | Health policy decisions |
| HTTP API | Transport, authentication, serialization, validation | Linux collection |
| Web UI | Presentation, interaction, accessibility | Privileged operations |
| CLI | Installation, administration, diagnostics, automation | Being the primary user experience |

The monitoring engine and the HTTP server are independent. An HTTP failure, a
slow client, or an unavailable dashboard must never stop sampling. The sampler
owns its own context and shutdown path.

The application lifecycle is:

```text
load and validate configuration
        |
        v
open store, run migrations
        |
        v
start sampler ------------------------------+
        |                                    |
        v                                    |
start event processor                        |
        |                                    |
        v                                    |
start HTTP server (best effort)             |
        |                                    |
        v                                    |
wait for signal or fatal error              |
        |                                    |
        v                                    |
cancel context, stop HTTP, flush store <----+
```

## 7. Proposed repository structure

The existing subsystem packages remain where they are. New packages are added
around them rather than replacing them.

```text
hostcheck/
├── cmd/
│   └── hostcheck/              # CLI: run, check, install, status, version
├── internal/
│   ├── app/                    # lifecycle wiring only
│   ├── config/                 # load, validate, defaults
│   ├── sampler/                # interval loop, previous-sample state
│   ├── host/                   # snapshot model and composition
│   ├── cpu/                    # existing collectors
│   ├── memory/
│   ├── filesystem/
│   ├── process/
│   ├── network/
│   ├── health/                 # policies, assessments, aggregation
│   ├── events/                 # transitions, incidents, acknowledgements
│   ├── store/                  # interfaces, SQLite implementation, migrations
│   ├── httpapi/                # HTTP transport, auth, JSON, SSE
│   ├── web/                    # go:embed of built assets
│   ├── service/                # systemd install/uninstall/status helpers
│   └── version/
├── web/                        # React + TypeScript + Vite source
├── deploy/
│   └── systemd/hostcheck.service
├── docs/
│   ├── architecture/
│   ├── decisions/
│   ├── engineering/
│   ├── operations/
│   ├── api/
│   └── research/
├── DEVELOPMENT.md
└── README.md
```

## 8. Roadmap

| Milestone | Outcome | Exit criteria |
| --- | --- | --- |
| M0 | Baseline stabilization | Suite green; valid `-1` speed handled; environment-dependent tests honest |
| M1 | Continuous monitoring engine | Interval sampling, CPU and process utilization, cancellation, partial results, benchmarks |
| M2 | Configuration and state model | Validated config, explicit defaults, sample and health state models |
| M3 | Persistent application | SQLite store, migrations, retention, historical queries |
| M4 | Linux service | systemd unit, dedicated user, install/upgrade/uninstall, journald |
| M5 | HTTP API and live stream | Localhost API, SSE, authentication model, API docs |
| M6 | Web dashboard | Overview, resources, storage, processes, network, health, events, settings |
| M7 | Events and incidents | Transition detection, deduplication, lifecycle, acknowledgement, notification channels |
| M8 | Production hardening | Security review, load and failure tests, backup/restore, upgrade tests, packaging |
| M9 | Distributed and AI expansion | Remote agents, fleet management, evidence-based AI investigation |

M1 through M4 are the critical path to a credible self-hosted product. M5 and M6
make it usable without a terminal. M7 makes it operationally useful. M8 is the
gate for any production claim.

## 9. Risks

| Risk | Likelihood | Impact | Mitigation |
| --- | --- | --- | --- |
| Web UI becomes network-accessible by default | Medium | High | Bind to `127.0.0.1`; require explicit remote configuration and authentication |
| Privilege creep in collectors | Medium | High | Run unprivileged; document any capability; prefer `/proc` and sysfs access over root |
| SQLite write contention | Low | Medium | Single writer, WAL, batched inserts, bounded retention |
| Telemetry growth | Medium | Medium | Raw short retention, rollups for longer ranges, enforced size limits |
| Process collection cost on large hosts | Medium | Medium | Benchmark, cap per-sample work, cache static fields, sample process detail less often |
| Test suite remains environment-coupled | Medium | Medium | Synthetic fixtures, build-tagged integration tests, CI on supported distributions |
| Scope expansion before the local product is solid | High | High | Enforce milestone gates; defer remote and AI until M9 |
| Documentation drift | Medium | Medium | Update docs in the same change; status labels; review checklist |
| Dependency or supply-chain issue | Low | Medium | Minimal dependencies, pinned versions, vulnerability scanning |
| Accuracy claims outrun evidence | Medium | High | Keep availability and coverage semantics; label derived measurements; no fabricated values |

## 10. Testing and validation strategy

1. **Unit tests** for parsers, derivations, policy boundaries, aggregation, and
   JSON encoding. These must be deterministic and host-independent.
2. **Synthetic fixtures** for `/proc/stat`, `/proc/meminfo`,
   `/proc/<pid>/stat`, `/proc/<pid>/status`, and sysfs values. Refactor readers
   to accept a filesystem root or an `io.Reader` where necessary.
3. **Live integration tests** for `/proc`, `statfs`, sysfs, and rtnetlink,
   explicitly gated by build tag or environment variable and skipped when the
   fixture is absent. Skips must be visible in test output.
4. **Failure injection** for missing files, permission denied, counter resets,
   process exit during collection, PID reuse, malformed records, and partial
   collector failure.
5. **Concurrency tests** under `-race` for the sampler, store, and HTTP server,
   including cancellation and shutdown.
6. **Benchmarks** for CPU, process, network, store insert, and query paths.
   Record results in `docs/engineering/`.
7. **End-to-end tests** in a disposable VM or container with systemd:
   install, start, query API, restart, upgrade, uninstall.
8. **API contract tests** for status codes, JSON shape, auth, and SSE framing.
9. **Frontend tests** with Vitest for logic and Playwright for critical flows,
   plus accessibility checks.
10. **CI matrix** for Ubuntu and Debian, the supported Go version, `go test
    -race`, `go vet`, `go build`, and documentation link checks.

A passing suite is evidence about the tested environment. It is not proof of
correctness on every Linux host. Validation claims in `DEVELOPMENT.md` must
name the environment and the command that produced the result.

## 11. Documentation improvement plan

1. Keep `README.md` as the product overview and shorten it over time.
2. Add architecture documents for the system, lifecycle, monitoring engine,
   data flow, storage, API, and security.
3. Record every significant decision as an ADR, before implementation where
   possible.
4. Add engineering documents for setup, testing, concurrency, coding standards,
   and release process.
5. Add operations documents for installation, configuration, service
   management, troubleshooting, backup/restore, and upgrades.
6. Publish the HTTP API contract and versioning policy.
7. Add status labels (`implemented`, `partial`, `planned`, `deprecated`) to
   user-facing documentation.
8. Update documentation in the same logical change as the implementation.
9. Keep subsystem accounting documentation; link it from the architecture
   overview rather than duplicating it.

## 12. First implementation milestone

**M1 — Continuous monitoring engine.** See `DEVELOPMENT.md` for the full
deliverable and acceptance list.

The first code change after M0 is the sampler. It must not require persistence,
HTTP, or the web UI. It should be testable with a fake clock or an injectable
collector function, and it should preserve the existing one-shot CLI contract.

The central rule for M1: a measurement that cannot be derived must be reported
as unavailable, never as zero. A counter reset, a missed interval, or a
disappeared process is an observation limitation, not a healthy value.
