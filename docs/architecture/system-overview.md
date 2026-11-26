# System Overview

Status: target architecture; only the observation pipeline and one-shot CLI are
implemented today. Items marked **planned** are not present in the repository.

## Purpose

Hostcheck is a self-hosted Linux infrastructure monitoring and reliability
platform. It runs as a local system service, observes the host continuously,
evaluates configurable health policies, records significant events and
incidents, and presents operational state through a local web application.

It does not require a cloud account, a commercial AI service, or an external
database. The first release is intentionally a single-host product.

## Deployment model

```text
Operating system
      |
      v
hostcheck.service (systemd)
      |
      +-- monitoring engine
      +-- health engine
      +-- event engine
      +-- SQLite store
      +-- HTTP server
              |
              v
       http://127.0.0.1:8080
```

One binary, one service, one local data directory.

Planned filesystem layout:

| Path | Purpose |
| --- | --- |
| `/usr/local/bin/hostcheck` | Executable |
| `/etc/hostcheck/config.toml` | Configuration |
| `/var/lib/hostcheck/hostcheck.db` | Persistent telemetry and incidents |
| `/var/log/hostcheck/` | Optional dedicated logs; journald is preferred |
| `/lib/systemd/system/hostcheck.service` (or distro equivalent) | Service unit |

The service runs as a dedicated unprivileged user. Current collectors read
`/proc`, sysfs, and `statfs`, which do not require root on a normal Linux host.
Any future collector that requires elevated access must document the specific
operation and use the narrowest available privilege mechanism.

## Component model

### Collectors (implemented)

Collectors read a single Linux interface and preserve the kernel's units and
semantics. They do not decide health and do not know about HTTP, storage, or
configuration presentation.

Current packages:

- `internal/cpu`: aggregate CPU accounting from `/proc/stat`.
- `internal/memory`: memory accounting from `/proc/meminfo`.
- `internal/filesystem`: capacity and inode statistics from `statfs`.
- `internal/process`: process statistics and memory from `/proc/<pid>`.
- `internal/network`: interfaces, addresses, routes, multipath, statistics.

### Sampling engine (implemented)

The sampler owns time. It collects at a configured interval, holds the previous
sample needed for delta-based measurements, preserves partial results, and
stops cleanly on context cancellation. Per-collector timeouts are not yet
implemented because the current readers use blocking syscalls.

It is independent of the HTTP server. A dashboard failure cannot stop host
monitoring.

### Health engine (partially implemented)

The health engine evaluates explicit policies against observations and emits
assessments with availability, status, reason, and evidence. Aggregation
combines assessments into a host-level result and reports coverage.

Current policies: memory capacity, filesystem capacity, inode availability,
process state, expected network interfaces, expected routes.

Planned: CPU utilization across samples, process CPU utilization, filesystem
per-mount policies, service expectations, configurable threshold sets.

The distinction between **unassessable** and **unhealthy** is permanent. A
failed observation must never be silently converted into a healthy or critical
measurement.

### Event engine (planned)

Detects transitions between health states, records events, deduplicates
repeated conditions, and manages incident lifecycle: open, acknowledged,
resolved. Incidents carry the evidence that produced them.

An incident is not a repeated alert. It has identity, state, timestamps, and a
resolution path.

### Store (planned)

SQLite is the initial embedded store. The schema separates raw samples,
aggregated rollups, events, incidents, and configuration metadata. Retention is
enforced by the application, not left to unbounded growth.

See [ADR-0003](../decisions/ADR-0003-sqlite-storage.md).

### HTTP API and web application (planned)

The HTTP server exposes the current state, historical series, health
assessments, events, incidents, and configuration. The dashboard is a React and
TypeScript application built with Vite and embedded into the binary.

Default binding is `127.0.0.1`. Remote access requires explicit configuration
and authentication. The API never executes arbitrary shell commands.

### CLI (implemented, to be extended)

The CLI remains the administrative and diagnostic interface:

```text
hostcheck check          # one-shot human-readable assessment
hostcheck check --json   # one-shot structured assessment
hostcheck run            # run in the foreground
hostcheck install        # install service and filesystem layout
hostcheck uninstall      # remove service and application files
hostcheck status         # service and application status
hostcheck version        # build metadata
```

`check` preserves today's behavior. `run` is the service entry point. Only
`check` exists today.

## Data flow

```text
kernel interface
      |
      v
collector result (value or explicit error)
      |
      v
timestamped sample
      |
      +--> health evaluation --> assessments --> events --> incidents
      |                                             |
      +--> raw retention ---------------------------+
                                                    |
                                                    v
                                          rollups and queries
                                                    |
                                                    v
                                             API / SSE / UI
```

## Failure philosophy

1. Missing observation is not a health status.
2. Partial observation is reported as partial coverage.
3. A failed collector does not erase successful collectors.
4. A failed dashboard does not stop monitoring.
5. A failed store write is logged and retried; it does not crash the sampler.
6. Shutdown is bounded and flushes state.
7. No component fabricates a zero or a default when a measurement is
   unavailable.

## Explicit non-goals for the first platform release

- Distributed control plane, agents, and fleet management.
- Kubernetes or container orchestration integration.
- Prometheus/Grafana replacement.
- Automatic remediation.
- Cloud dependency.
- AI-based health decisions.

These are deferred until the local single-host product is operationally sound.
