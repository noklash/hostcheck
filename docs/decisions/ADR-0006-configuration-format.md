# ADR-0006: TOML configuration

- Status: Proposed
- Date: 2026-11-26
- Deciders: Hostcheck engineering
- Related: ADR-0004

## Context

Hostcheck currently has no configuration file. Thresholds are compile-time
defaults. The platform needs configurable sampling, retention, bind address,
authentication, expected interfaces and routes, and notification settings.

Operators edit this file by hand. It must be readable, commentable, and
validated with actionable errors. It must not become an arbitrary scripting
surface.

## Problem

Which configuration format should the product use?

## Constraints

- Human-edited and reviewable.
- Comments and explicit grouping.
- Strict validation with unknown-key rejection where practical.
- Stable schema with a version or migration path.
- Minimal dependency footprint.
- No executable content.

## Options considered

### A. JSON

Advantages: standard library; universally understood; strict by default.

Disadvantages: no comments; noisy for nested policy configuration; trailing
commas are errors; poor hand-editing experience.

### B. YAML

Advantages: comments; widely used in operations.

Disadvantages: large dependency surface; implicit typing pitfalls; ambiguous
parsing behavior; the security history of some parsers is a concern for a
root-owned configuration file.

### C. TOML

Advantages:

- Comments and clear table structure.
- Explicit scalar types; less ambiguity than YAML.
- Readable for nested policy and notification configuration.
- Small, mature Go implementations.

Disadvantages:

- One extra dependency.
- Less familiar than YAML to some operators.
- Nested arrays of tables can be verbose.

### D. Environment variables only

Advantages: container-friendly; no file format.

Disadvantages: poor for structured policies and lists; no comments; hard to
review and diff. Rejected as the primary format; a small set of overrides may
be accepted for packaging.

## Decision

Use TOML as the primary configuration format at
`/etc/hostcheck/config.toml`. Load it with a small, well-maintained TOML
library and validate it into explicit Go structs.

Rules:

- Reject unknown keys unless a documented extension namespace is used.
- Reject invalid ranges, durations, and addresses with errors naming the key.
- Provide a `hostcheck config validate` command.
- Do not rewrite the file on startup; configuration is operator-owned.
- A minimal environment-variable override set may be supported for packaging,
  but it must be documented and limited.
- Configuration secrets, if introduced, must not be world-readable; prefer
  references to systemd credentials or environment files over inline secrets.

Initial shape:

```toml
[server]
bind = "127.0.0.1:8080"

[sampling]
interval = "10s"
timeout = "5s"

[retention]
raw = "72h"
minute_rollup = "720h"
hourly_rollup = "8760h"

[health.memory]
degraded_below_percent = 20
critical_below_percent = 10

[health.filesystem]
degraded_below_percent = 20
critical_below_percent = 10

[[health.network_interfaces]]
name = "eth0"
require_carrier = true
```

## Consequences

- Adds a TOML dependency; it must be justified and pinned.
- Configuration parsing and validation become a tested package.
- Documentation must include a complete reference and examples.
- Schema changes require defaults and migration behavior.

## Risks and limitations

- TOML's nested array syntax is unfamiliar to some operators.
- Strict unknown-key rejection can break older configurations after upgrades;
  the upgrade documentation must explain changes.

## Conditions that justify revisiting

- Configuration becomes machine-generated at a scale where JSON or an API is
  more appropriate.
- The TOML dependency becomes unmaintained or introduces a security issue.
- A configuration management integration requires a different format.
