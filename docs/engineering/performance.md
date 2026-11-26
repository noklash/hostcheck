# Performance Measurements

Status: initial M1 measurements.

These numbers are evidence from one environment, not a claim about all Linux
hosts. They were produced with:

```text
goos: linux
goarch: amd64
cpu: Intel(R) Core(TM) i5-4300U CPU @ 1.90GHz
GOMAXPROCS: 4
Go: go1.26.8
Date: 2026-11-26
Command: go test -run '^$' -bench . -benchtime 100x ./internal/host ./internal/process ./internal/sampler
```

## Results

| Benchmark | ns/op | Notes |
| --- | ---: | --- |
| `BenchmarkCollect` | 18,537,257 | Live one-shot host observation, including all subsystem reads |
| `BenchmarkCollectContextCanceled` | 1,016 | Already-canceled context short circuit |
| `BenchmarkCPUUsages` | 313,946 | 1,000 processes, synthetic samples |
| `BenchmarkCollectOnce` | 1,531 | Synthetic collector; derivation overhead only |

## Interpretation

A full host observation on this machine took about 18.5 ms. At a 5-second
interval this is approximately 0.37% of one CPU core for collection, before
storage and serialization costs. This is a rough estimate from elapsed time;
it is not a direct CPU-time measurement.

Derivation is cheap compared with collection: matching and deriving CPU usage
for 1,000 processes cost about 0.31 ms per sample. The sampler's own overhead
with a synthetic collector is negligible.

## Limitations

- The live benchmark includes process enumeration, which is sensitive to the
  number of processes and filesystem cache state.
- Network route decoding uses rtnetlink and may behave differently on hosts
  with many routes or namespaces.
- No allocation figures were collected in this run.
- No sustained-service measurement, memory growth test, or database write
  benchmark exists yet.
- The default sampling interval is not yet configuration-driven; `watch`
  defaults to 5 seconds.

## Actions

- Re-run benchmarks on a representative server with a large process count.
- Add allocation benchmarks before introducing persistence.
- Measure steady-state memory and CPU under a long-running `watch` session.
- Re-evaluate the sampling interval once retention and rollups are implemented.
