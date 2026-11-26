# ADR-0003: SQLite as the initial embedded store

- Status: Proposed
- Date: 2026-11-26
- Deciders: Hostcheck engineering
- Related: ADR-0001, ADR-0002

## Context

The platform needs historical telemetry, health results, events, incidents, and
application metadata. The first installation must not require users to
provision PostgreSQL, Redis, or another external service.

Data volume is modest for a single host but not negligible: a sample every few
seconds with multiple filesystems and process summaries accumulates quickly if
retained indefinitely.

## Problem

Which persistence engine should ship with the first self-hosted release?

## Constraints

- Embedded: no external daemon or account.
- Durable across service restarts and host reboots.
- Supports time-range queries and aggregation.
- Works on a single writer with multiple readers.
- Reasonable binary size and memory footprint.
- Backup and restore must be understandable to an operator.
- Future migration must remain possible.

## Options considered

### A. SQLite with a pure-Go driver (`modernc.org/sqlite`)

Advantages:

- Embedded, transactional, well-understood file format.
- SQL supports time-range queries, rollups, and incident joins.
- Pure Go avoids CGO and simplifies static builds and cross-compilation.
- WAL mode provides concurrent readers with one writer.
- Backup is a file copy or SQLite backup API.

Disadvantages:

- Large dependency and binary size increase.
- Pure-Go implementation may be slower than the C library.
- Write concurrency is limited to one writer.

### B. SQLite with a CGO driver (`mattn/go-sqlite3`)

Advantages: mature and fast; broad ecosystem support.

Disadvantages: requires CGO, complicates static binaries and cross-compilation;
introduces a C toolchain into release builds. Rejected for the first release.

### C. bbolt

Advantages: simple embedded key-value store, pure Go, small API.

Disadvantages: no SQL; time-range queries, rollups, and incident joins must be
implemented manually; schema evolution is the application's problem. Rejected.

### D. PostgreSQL or another external database

Advantages: strong concurrency, mature operational tooling, natural path to
multi-host.

Disadvantages: violates the self-contained installation requirement; requires
the user to operate a database for a single-host product. Rejected for the
first release, retained as a future option behind a storage interface.

## Decision

Use SQLite with a pure-Go driver as the initial store, behind a narrow storage
interface. The schema is owned by the application and evolved with numbered
migrations.

Initial data classes:

- `samples`: host-level resource sample at a point in time.
- `filesystem_samples`: per-mount capacity and inode values.
- `process_samples`: selected process observations.
- `assessments`: health results with coverage and evidence.
- `events`: detected transitions and significant occurrences.
- `incidents`: lifecycle, acknowledgement, and resolution.
- `schema_migrations`: applied migration version.
- `settings` / `metadata`: application-owned configuration metadata.

Retention strategy (initial):

| Data | Resolution | Retention |
| --- | --- | --- |
| Raw samples | configured interval, typically 5–15 s | 24–72 hours |
| Rollups | 1 minute | 30 days |
| Rollups | 1 hour | 1 year |
| Events and incidents | event-driven | 90 days by default, configurable |
| Assessment history | per sample | follows raw sample retention |

The exact numbers are configuration defaults, not universal recommendations.
They must be documented and enforced. The store must refuse unbounded growth.

## Consequences

- The binary grows by the driver and SQLite engine.
- The application needs migration, retention, and vacuum/compaction logic.
- Tests need a temporary database per test; no shared global database.
- The storage package hides SQL from the rest of the application.
- A future PostgreSQL implementation must satisfy the same interface.

## Risks and limitations

- Write contention if multiple goroutines write directly; enforce a single
  writer or a serialized write path.
- Database corruption on power loss is possible without proper sync settings;
  WAL and `synchronous=NORMAL` are a deliberate durability trade-off that must
  be documented.
- Pure-Go driver performance must be benchmarked at expected sample volume.

## Conditions that justify revisiting

- Sustained write rates that SQLite cannot handle on representative hardware.
- Multi-host or centralized deployment.
- A requirement for concurrent writers across processes.
- Benchmark evidence that the pure-Go driver is a material bottleneck.
