# ADR-0004: systemd service and least-privilege execution

- Status: Proposed
- Date: 2026-11-26
- Deciders: Hostcheck engineering
- Related: ADR-0001, ADR-0003

## Context

Hostcheck must install as a normal Linux service, start at boot, survive
restarts, and run without requiring a terminal. The target platforms are
Ubuntu, Debian, and other systemd-based distributions that have been verified.

Monitoring often tempts implementers to run as root. The current collectors
read `/proc`, sysfs, and `statfs`; none of them inherently requires root. Future
collectors may require additional access, but that must be a deliberate,
documented decision rather than a blanket privilege grant.

## Problem

How should the service be installed, supervised, and privileged?

## Constraints

- Boot-time startup and automatic restart.
- Logs available through standard Linux tooling.
- Minimal privileges and a narrow filesystem footprint.
- Safe upgrade and uninstall.
- No secrets in world-readable files.
- systemd is the initial target; other init systems are not required for the
  first release.

## Options considered

### A. systemd service, dedicated user, no root

Install a unit file, create a `hostcheck` system user, and run the process
unprivileged. Configuration in `/etc/hostcheck`, data in `/var/lib/hostcheck`.
Logs go to journald.

Advantages: standard operations, least privilege, simple installation, clear
ownership.

Disadvantages: some future collectors may need extra access; a dedicated user
adds an installation step.

### B. systemd service running as root

Advantages: every collector works without permission work.

Disadvantages: unacceptable blast radius for a network-facing web service; a
web vulnerability becomes host compromise. Rejected.

### C. Container deployment

Advantages: packaging and isolation.

Disadvantages: host monitoring from a container requires broad host mounts and
namespace access; does not match the target user's expectation of a normal
Linux service. Rejected for the first release.

## Decision

Adopt option A.

Service properties:

- `Type=simple` (or `notify` if the application implements readiness
  notification later).
- `Restart=on-failure` with a bounded restart delay.
- `User=hostcheck`, `Group=hostcheck`.
- `NoNewPrivileges=true`.
- `PrivateTmp=true`.
- `ProtectSystem=strict`, `ProtectHome=true`, with explicit writable paths for
  `/var/lib/hostcheck` (and `/var/log/hostcheck` only if dedicated logs are
  enabled).
- `ReadOnlyPaths` / `ReadWritePaths` scoped to what the application needs.
- Memory and task limits set to values justified by measurement, not arbitrary
  guesses.
- Logs to journald by default; no duplicate file logging unless operationally
  required.

Filesystem layout:

```text
/usr/local/bin/hostcheck
/etc/hostcheck/config.toml          # root-owned, readable by hostcheck group
/var/lib/hostcheck/                # hostcheck-owned, mode 0750
/var/lib/hostcheck/hostcheck.db
```

Privilege policy:

1. The default installation runs unprivileged.
2. A collector that needs elevated access must document the exact kernel
   interface, the required permission, and the failure behavior when the
   permission is absent.
3. Prefer Linux capabilities over full root, and apply them to a dedicated
   helper only if the collector cannot be made unprivileged.
4. Any privileged operation must be opt-in and visible in configuration.
5. The HTTP server never performs a privileged operation on behalf of a client.

Installation and removal:

- `hostcheck install` writes the binary, unit, user, directories, and a default
  configuration without overwriting an existing configuration.
- `hostcheck uninstall` stops and disables the service, removes the unit and
  binary, and preserves `/var/lib/hostcheck` unless the operator explicitly
  requests data removal.
- Upgrades replace the binary and unit, run migrations, and restart the
  service. A failed migration must leave the previous database recoverable.

## Consequences

- The installer must handle user creation, ownership, and permissions
  idempotently.
- The web UI is intentionally local by default; remote access requires
  configuration and authentication.
- Some environments may see incomplete observations. The availability model
  already represents that honestly.
- Packaging for distribution repositories is separate from `hostcheck install`
  and must use the same layout.

## Risks and limitations

- `ProtectSystem=strict` can interfere with legitimate collector access;
  integration tests must run under the real unit, not only as a developer.
- A dedicated user may not be able to read some process details when
  `hidepid` is configured; this must surface as partial coverage.
- Uninstall data preservation can surprise users; the command must be explicit.

## Conditions that justify revisiting

- A required collector demonstrably cannot function unprivileged and cannot be
  isolated in a small helper.
- Non-systemd distributions become a supported target.
- Container or Kubernetes deployment becomes a product requirement.
