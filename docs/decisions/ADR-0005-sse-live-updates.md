# ADR-0005: Server-Sent Events for live updates

- Status: Proposed
- Date: 2026-11-26
- Deciders: Hostcheck engineering
- Related: ADR-0002

## Context

The dashboard must show current host state without requiring the operator to
refresh the page. Most updates flow from the server to the browser: new
samples, health changes, events, and incidents. Client-to-server commands are
infrequent and can use ordinary HTTP requests.

## Problem

Which transport should provide live updates?

## Constraints

- Must work behind a local reverse proxy if the operator adds one.
- Must survive browser reconnect and server restart.
- Must be simple to implement and operate.
- Must not require a separate protocol server or sticky sessions.
- Must not turn the dashboard into a general remote-control channel.
- Must be efficient with many idle clients on a single host.

## Options considered

### A. Polling

The browser requests the current state every few seconds.

Advantages: simplest; works everywhere; easy to cache.

Disadvantages: unnecessary requests; latency tied to the poll interval; wasted
work when nothing changes. Acceptable as a fallback, not as the primary
mechanism.

### B. Server-Sent Events

The server holds an HTTP response open and sends `text/event-stream` messages.

Advantages:

- Native browser support via `EventSource`.
- One-way server-to-client flow matches the data.
- Automatic reconnection with `Last-Event-ID`.
- Works over ordinary HTTP; no upgrade handshake.
- Simple server implementation in Go's standard library.

Disadvantages:

- One-way only; commands use separate HTTP requests.
- Connection limits per browser and proxy buffering must be handled.
- No binary framing (not needed).

### C. WebSockets

A bidirectional, framed connection.

Advantages: low-latency bidirectional communication; mature libraries.

Disadvantages:

- Bidirectional capability is not needed for live telemetry.
- Adds handshake, origin, and connection-management complexity.
- Requires careful proxy configuration.
- Easy to misuse as an RPC channel, expanding the attack surface.

## Decision

Use SSE for live dashboard updates. Use ordinary HTTP requests for commands and
configuration changes. If a future feature demonstrably requires low-latency
bidirectional communication, revisit with a new ADR; do not add WebSockets
preemptively.

SSE requirements:

- Send named events (`sample`, `health`, `event`, `incident`, `heartbeat`).
- Include an event ID derived from a monotonic sequence or stored record ID.
- Send periodic heartbeats to keep proxies and browsers from timing out.
- Bound the number of concurrent streams and close slow clients.
- Authenticate the stream with the same session mechanism as the API.
- Never send process command lines, environment variables, or secrets.
- Reconnect using `Last-Event-ID` and replay only bounded recent history.

Polling remains the fallback when SSE is unavailable.

## Consequences

- The HTTP layer needs a subscriber registry with backpressure and cleanup.
- The API must expose a consistent snapshot endpoint for initial page load and
  reconnection.
- Tests must cover stream framing, reconnect, cancellation, and slow clients.

## Risks and limitations

- Some proxies buffer SSE; the application must send keepalives and document
  proxy requirements.
- Browser connection limits apply per origin; the dashboard should use one
  stream, not one per widget.
- SSE does not replace a durable event log; history comes from the store.

## Conditions that justify revisiting

- A feature requires bidirectional, low-latency interaction that HTTP requests
  cannot serve acceptably.
- SSE cannot be made reliable behind the supported deployment topologies.
