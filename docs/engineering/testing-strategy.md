# Testing Strategy

Status: adopted for the platform transition.

The goal is evidence, not a green checkmark. Tests must distinguish code
correctness from the behavior of the machine running them.

## Test layers

### 1. Pure unit tests

Deterministic, no kernel access, safe on any platform capable of running the Go
toolchain.

Cover:

- Parsers for `/proc/stat`, `/proc/meminfo`, `/proc/<pid>/stat`,
  `/proc/<pid>/status`, and sysfs values.
- Counter deltas, overflow/regression handling, and utilization math.
- Policy boundaries: exactly at a threshold, one unit below, one above.
- Assessment availability and coverage aggregation.
- JSON encoding and API serialization.
- Configuration parsing and validation.
- Retention and rollup calculations.

Pure unit tests must not depend on interface names, IP addresses, routes, or
specific kernel versions.

### 2. Synthetic integration tests

Exercise the collection code against a controlled filesystem tree or an
injected reader. This is the preferred way to test sysfs and procfs behavior
without a particular host.

Examples:

- A temporary directory containing `speed` with `-1`, `1000`, and `0`.
- A process stat record whose `comm` contains spaces and parentheses.
- A meminfo file missing a required field.
- A route message with multipath next hops.

Where a reader currently opens an absolute path, refactor it to accept a root
or an `io.Reader`. Do not introduce a global test hook.

### 3. Live-host integration tests

Exercise the real kernel interfaces. These tests are valuable but inherently
environment-dependent.

Rules:

- Gate them by build tag (`//go:build integration`) or an explicit environment
  variable.
- Skip with a message that names the missing fixture.
- Never assert a development VM's interface name, IP address, or route as if it
  were a product invariant.
- Run them in CI on a controlled runner and in a VM for release validation.

The default `go test ./...` run should pass on any supported Linux host. A skip
must be visible and intentional.

### 4. Failure injection

Test the behavior that matters in production:

- File missing, permission denied, read interrupted.
- Process exits between enumeration and read.
- PID reused between samples (start time changes).
- CPU or process counter resets.
- Clock moves backward or an interval is skipped.
- Store write fails or is slow.
- HTTP client disconnects mid-stream.
- Shutdown during collection.

Assertions focus on explicit unavailability, preserved partial results, and
bounded shutdown, not on log strings alone.

### 5. Concurrency tests

Run the sampler, store writer, and HTTP subscribers under `go test -race`.
Include:

- Concurrent publish and read of the latest sample.
- Slow SSE subscriber and backpressure behavior.
- Cancellation while a collector is blocked.
- Store serialization under concurrent writes.

### 6. Benchmarks

Add benchmarks for:

- CPU stat read and delta.
- Process enumeration per 100/1,000/10,000 processes.
- Network enumeration and route decoding.
- SQLite insert and time-range query.
- JSON serialization of a full sample.

Record representative results in `docs/engineering/performance.md`. Do not
claim a resource overhead without a measured value and environment.

### 7. End-to-end service tests

In a disposable VM or systemd-capable container:

1. Install from the built artifact.
2. Verify user, directories, permissions, and unit file.
3. Start the service and wait for readiness.
4. Query the API and open the dashboard.
5. Restart the service and verify data persistence.
6. Upgrade to a new build and verify migrations.
7. Uninstall and verify the documented data-preservation behavior.

These tests are mandatory before a release is called installable.

### 8. API and UI tests

- API contract tests for status codes, JSON shape, authentication, and error
  envelopes.
- SSE framing, heartbeat, event ID, reconnect, and replay bounds.
- Frontend unit tests for formatting and state logic.
- Playwright tests for the overview, resource views, incident workflow, and
  settings.
- Accessibility checks for keyboard navigation, focus, contrast, and labels.

## Commands

```bash
go fmt ./...
go test ./...
go test -race ./...
go vet ./...
go build ./...
go test -tags=integration ./...
```

## CI requirements

- Linux runner with `/proc` and sysfs available.
- Go version pinned to the module requirement or newer supported version.
- `go test -race` and `go vet` are blocking.
- Integration tests run on a controlled runner with known interfaces/routes.
- Documentation links are checked.
- Dependency vulnerability scan is blocking for high-severity findings.

## Honesty rules

- Do not describe a test as deterministic if it depends on the host.
- Do not report a skipped test as a pass without qualification.
- Do not claim production readiness from unit tests alone.
- Record the environment and exact command for any validation result published
  in `DEVELOPMENT.md`.
