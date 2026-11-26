# Architecture Decision Records

An Architecture Decision Record (ADR) captures a significant technical
decision, the alternatives considered, and the consequences accepted.

ADRs are written before or during implementation, not afterward as
justification. A decision may be revisited only with new evidence, and a
superseding ADR must record why.

## Status values

- **Proposed**: under evaluation; implementation must not depend on it yet.
- **Accepted**: adopted; implementation must follow it.
- **Superseded**: replaced by a later ADR.
- **Deprecated**: no longer recommended, but not yet removed.
- **Rejected**: considered and not adopted.

## Index

| ADR | Title | Status |
| --- | --- | --- |
| [ADR-0001](ADR-0001-modular-monolith.md) | Modular monolith deployed as one binary | Accepted |
| [ADR-0002](ADR-0002-monitoring-engine.md) | Monitoring engine independent of HTTP | Accepted |
| [ADR-0003](ADR-0003-sqlite-storage.md) | SQLite as the initial embedded store | Proposed |
| [ADR-0004](ADR-0004-service-and-privileges.md) | systemd service and least-privilege execution | Proposed |
| [ADR-0005](ADR-0005-sse-live-updates.md) | Server-Sent Events for live updates | Proposed |
| [ADR-0006](ADR-0006-configuration-format.md) | TOML configuration | Proposed |
