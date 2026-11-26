# ADR-0002: Monitoring engine independent of HTTP

- Status: Accepted
- Date: 2026-11-26
- Deciders: Hostcheck engineering
- Related: ADR-0001

## Context

Hostcheck must become a continuously running service. The most common failure
mode in monitoring products is coupling collection to the presentation layer:
when the dashboard blocks, restarts, or crashes, monitoring stops.

The existing health model already distinguishes observations from assessments.
CPU and process utilization require consecutive samples, so the engine must own
interval state independent of any request.

## Problem

Where should the sampling loop live, and what must it not depend on?

## Constraints

- Sampling must continue while no client is connected.
- A slow or failed HTTP handler must not delay collection.
- Graceful shutdown must cancel collection promptly.
- Collection must be bounded in time and resources.
- The one-shot CLI must remain available.
- Tests must be able to drive the engine deterministically.

## Options considered

### A. Sampling inside the HTTP request path

Compute observations when a dashboard client asks for them.

Advantages: no background loop, no stored latest state.

Disadvantages: no samples when nobody is watching; utilization is unavailable
or inaccurate; request latency includes collection; a slow collector blocks
clients. Rejected.

### B. Sampling in an in-process supervisor, independent of HTTP

A sampler goroutine owns a ticker, previous-sample state, and a latest-sample
snapshot. The HTTP layer reads published state and the store.

Advantages:

- Monitoring continues without clients.
- Utilization is computed from real intervals.
- HTTP latency is independent of collection.
- One lifecycle and one configuration source.
- Testable with an injectable clock and collector.

Disadvantages:

- Concurrency and state publication must be designed carefully.
- A process-wide failure still affects both components.

### C. Separate collector daemon

Run collection in a separate process and communicate over IPC.

Advantages: fault isolation.

Disadvantages: installation and IPC complexity without a demonstrated need.
Deferred until the monolith cannot meet a real requirement.

## Decision

Adopt option B. The sampler is an in-process component with its own lifecycle
context. It publishes immutable samples through a concurrency-safe snapshot
holder and optionally persists them through the store. It does not import the
HTTP package, and the HTTP package does not import collectors.

The sampler must:

- use a monotonic clock for scheduling and interval math;
- hold the previous sample needed for delta measurements;
- apply a per-collection timeout;
- preserve partial results and per-element errors;
- cancel promptly on shutdown;
- report collection duration and failures;
- never fabricate a measurement when a delta is invalid.

## Consequences

- A new `internal/sampler` package owns scheduling and sample state.
- Health evaluation consumes the latest complete or partial sample.
- The store is written by the sampler or by a dedicated consumer; the HTTP layer
  does not write telemetry.
- The dashboard reads the latest published sample for live values and the store
  for history.

## Risks and limitations

- An unbounded queue between sampler and store could grow; the design must use
  a bounded buffer and explicit drop accounting.
- A blocked store write must not block collection; writes need a deadline and
  a non-blocking or bounded path.
- The latest-sample holder must not leak mutable slices to readers.

## Conditions that justify revisiting

- Collection must continue even when the main process is unhealthy.
- Different collectors require isolated privilege or fault domains.
- Multi-host agents require a network-facing collection boundary.
