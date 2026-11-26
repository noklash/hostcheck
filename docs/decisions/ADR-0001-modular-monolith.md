# ADR-0001: Modular monolith deployed as one binary

- Status: Accepted
- Date: 2026-11-26
- Deciders: Hostcheck engineering
- Related: ADR-0002, ADR-0003, ADR-0004

## Context

Hostcheck currently builds one small Go binary. The platform transition adds a
sampler, health engine, event engine, persistence, HTTP API, and embedded web
application.

The initial product targets a single Linux host. There is no requirement for
independent scaling, multi-language services, or a distributed control plane.
The operational audience expects a simple installation: a package or binary, a
service unit, a configuration file, and a local dashboard.

## Problem

How should the new platform components be packaged and deployed?

## Constraints

- Installation must be simple and reproducible on systemd-based distributions.
- The service must run with minimal privileges.
- The monitoring engine must keep running if the HTTP layer fails.
- The system must not require an external database or message broker.
- The team is small; operational complexity has a high cost.
- Future remote and fleet capability must remain possible without a rewrite.

## Options considered

### A. Modular monolith — one binary, one process

All components are Go packages linked into one executable. The HTTP server,
sampler, health engine, event engine, and store run in one process with
independent lifecycle contexts.

Advantages:

- Simplest installation and upgrade.
- No network boundary between core components.
- One configuration source, one log stream, one service to supervise.
- Compile-time package boundaries are sufficient for the current team.
- Future remote agents can reuse the core packages.

Disadvantages:

- One crash domain; a panic in one component can take down the process.
- Components cannot be scaled independently.
- The binary grows with dependencies.

### B. Multiple local processes

Run the sampler, API, and UI as separate services communicating over local
sockets or HTTP.

Advantages:

- Fault isolation and independent restart.
- Strong process boundaries.

Disadvantages:

- Multiple units, configuration surfaces, and failure modes.
- Local IPC and authentication complexity.
- No demonstrated need at single-host scale.
- Higher installation and support cost.

### C. Microservices or distributed control plane

Separate services for collection, storage, API, and UI, with a message broker
or database.

Advantages:

- Independent scaling and deployment.
- Natural path to multi-host.

Disadvantages:

- Premature for a single-host product.
- Requires infrastructure the target user did not ask to operate.
- Multiplies failure modes and operational burden.

## Decision

Adopt a modular monolith. One binary contains all local components. Package
boundaries enforce responsibility; process boundaries are not used to simulate
architecture.

Components receive independent contexts and run as supervised goroutines within
one application lifecycle. A failure in the HTTP server must not cancel the
sampler. A fatal error in the sampler is a process-level failure.

The binary embeds the built web assets, so installation does not require a
separate static file server.

## Consequences

- The application needs a deliberate lifecycle and error-supervision layer.
- Panic recovery and per-component error reporting are mandatory.
- The binary size and memory footprint must be measured.
- Remote agents and fleet management will reuse packages, not spawn local
  services prematurely.

## Risks and limitations

- A process-wide crash affects monitoring and UI together.
- Shared memory and shared database access require disciplined ownership.
- The monolith can become a tangle if package boundaries are not enforced.

## Conditions that justify revisiting

- A demonstrated need to scale collection and API independently.
- A component with a fundamentally different runtime or security boundary.
- Multi-host operation that cannot be served by a separate agent binary reusing
  the same packages.
