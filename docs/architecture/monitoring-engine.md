# Monitoring Engine

Status: implemented for continuous observation; storage and HTTP integration are
planned.

## Responsibility

The monitoring engine observes the host repeatedly and derives measurements
that require more than one observation. It owns:

- the sampling interval;
- the previous sample used for counter deltas;
- cancellation and shutdown behavior;
- per-sample timestamps and collection duration;
- derived CPU and process utilization;
- explicit representation of unavailable measurements.

It does not own health policy, persistence, HTTP transport, or presentation.

The package is `internal/sampler`. It follows
[ADR-0002](../decisions/ADR-0002-monitoring-engine.md).

## Components

```text
Collector func(ctx, host.Config) -> host.Snapshot
                    |
                    v
               Engine.CollectOnce
                    |
       +------------+------------+
       |                         |
  deriveCPU               process.CPUUsages
       |                         |
       +------------+------------+
                    v
                Sample
                    |
                    v
           Engine.Run -> publish
```

### Collector

`sampler.Collector` is a function type returning a `host.Snapshot`. The default
implementation is `host.CollectContext`. Tests inject a fake collector, so
sampling behavior is deterministic and does not depend on the live kernel.

### Engine

`Engine` holds previous-sample state and atomic counters. `CollectOnce`
performs one observation; `Run` collects immediately and then at each interval
until its context is canceled.

The engine starts one loop goroutine. It does not spawn per-sample goroutines.
If a collection takes longer than the configured interval, the ticker's
pending tick is consumed immediately and the overrun is counted. It does not
create a backlog of goroutines or queued work.

`publish` is called synchronously. It must not block indefinitely; later
milestones will connect it to bounded, non-blocking store and SSE paths.

## Data model

`sampler.Sample` contains:

| Field | Meaning |
| --- | --- |
| `ObservedAt` | Start of the collection window |
| `Snapshot` | Raw subsystem observations and explicit collection errors |
| `CPU` | CPU utilization or an explicit reason it is unavailable |
| `ProcessCPU` | Per-process usage for processes present in both samples |
| `CollectionDuration` | Wall-clock duration of the collection |
| `DerivationErrors` | Errors encountered while deriving measurements |

`CPUState` never represents "unavailable" as zero. `Utilization` is nil unless
a valid accounting interval exists, and `Reason` explains the absence.

## CPU utilization

Linux exposes cumulative CPU counters in clock ticks. Utilization is computed
only from the difference between two samples:

```text
total = user + nice + system + idle + iowait + irq + softirq + steal
busy  = user + nice + system + irq + softirq + steal
utilization = busy / total * 100
```

`guest` and `guest_nice` are excluded from `total` because Linux already
includes them in `user` and `nice`; counting them twice would understate idle
time. `iowait` is included in total but not busy time.

The following conditions make utilization unavailable:

- no previous observation;
- missing CPU observation in either sample;
- any counter regression;
- zero total delta.

A counter regression usually indicates a kernel interface anomaly, a namespace
change, or an unreliable source. It is never treated as a quiet host.

## Process CPU usage

A process instance is identified by PID **and** start time. The start time
distinguishes a reused PID from the process that previously occupied it.

```text
ticks = (utime_current - utime_previous) + (stime_current - stime_previous)
seconds = ticks / USER_HZ
fraction = seconds / elapsed_seconds
```

`USER_HZ` is currently modeled as 100, matching the existing accounting code.
This assumption is inherited from the current implementation and must be
reviewed against environments where `CLK_TCK` differs.

An average above 1.0 is valid: it means the process used several CPUs
concurrently. New processes and processes that exited have no interval and are
omitted. A reused PID is treated as a new process. Counter or timestamp
regressions for the same process instance are recorded in
`DerivationErrors`.

## Partial collection

A subsystem failure is recorded in `Snapshot.Errors`. A per-element failure is
recorded in `Snapshot.PartialErrors` and does not discard the rest of the
observation:

- one unreadable process is skipped and recorded;
- one unreadable network interface is skipped and recorded in
  `network.Network.Errors`;
- an interface that can be read but whose addresses cannot be read is retained
  without addresses and recorded.

Health evaluation uses the distinction. An expected interface that failed to
be observed produces an **unassessable** assessment, not a "missing interface"
critical assessment.

## Cancellation

`CollectContext` checks the context before the process and network stages and
before the first stage. A canceled context stops further subsystem reads and
records `context.Canceled` in `Snapshot.Errors`.

Current collectors use blocking filesystem and netlink reads. They cannot yet
be interrupted inside a single read. This means shutdown is prompt in normal
operation but is not guaranteed if a kernel read blocks indefinitely. Making
individual readers context-aware is outstanding work.

## Diagnostics

```bash
go run ./cmd/hostcheck watch
go run ./cmd/hostcheck watch --interval 10s
go run ./cmd/hostcheck watch --json
```

Human output is one line per sample. JSON output is newline-delimited JSON with
bounded top-process detail. Both modes stop on SIGINT or SIGTERM.

The one-shot `hostcheck` command is unchanged. It has no previous sample, so it
does not report CPU utilization.

## Validation

Tests cover:

- interval validation;
- first-sample absence of CPU utilization;
- valid CPU utilization;
- counter regression and zero-delta handling;
- process CPU derivation;
- PID reuse and process exit;
- process counter regression;
- immediate sample and context cancellation;
- interval-driven publishing;
- partial network failures in health evaluation.

Benchmarks are recorded in [performance.md](performance.md).
