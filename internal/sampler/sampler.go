// Package sampler provides continuous host observation with interval-based
// sampling and derived measurements.
//
// The sampler owns time and previous-sample state. It does not know about the
// HTTP server, storage schema, or presentation layer.
package sampler

import (
	"context"
	"fmt"
	"sync/atomic"
	"time"

	"github.com/noklash/hostcheck/internal/cpu"
	"github.com/noklash/hostcheck/internal/host"
	"github.com/noklash/hostcheck/internal/process"
)

// Config controls the sampling loop.
type Config struct {
	// Interval is the time between collection starts.
	Interval time.Duration

	// FilesystemPath is the path observed by the filesystem collector. An
	// empty value means "/".
	FilesystemPath string
}

// Validate reports whether the configuration can drive a sampling loop.
func (c Config) Validate() error {
	if c.Interval <= 0 {
		return fmt.Errorf("sampling interval must be positive: got %s", c.Interval)
	}

	return nil
}

// Collector observes one host snapshot. It is a function so tests can drive
// the sampler without reading the live kernel.
type Collector func(ctx context.Context, config host.Config) host.Snapshot

// CPUState describes the aggregate CPU utilization derived from two samples.
//
// Utilization is nil whenever no valid accounting interval exists. Reason
// explains why; it is empty when Utilization is available.
type CPUState struct {
	Utilization *float64
	Reason      string
}

// Sample is one host observation plus the measurements derived from the
// relationship between it and the previous observation.
type Sample struct {
	ObservedAt         time.Time
	Snapshot           host.Snapshot
	CPU                CPUState
	ProcessCPU         []process.CPUUsage
	CollectionDuration time.Duration
	DerivationErrors   []host.CollectionError
}

// Stats describes the observed behavior of a sampling engine.
type Stats struct {
	Samples       uint64
	Overruns      uint64
	LastDuration  time.Duration
	TotalDuration time.Duration
}

// Engine runs the sampling loop and holds previous-sample state.
//
// An Engine is not safe for concurrent calls to CollectOnce or Run. Stats is
// safe to read concurrently.
type Engine struct {
	config   Config
	collect  Collector
	previous *host.Snapshot

	samples       atomic.Uint64
	overruns      atomic.Uint64
	lastDuration  atomic.Int64
	totalDuration atomic.Int64
}

// New creates a sampling engine. A nil collector uses host.CollectContext.
func New(config Config, collect Collector) (*Engine, error) {
	if err := config.Validate(); err != nil {
		return nil, err
	}

	if collect == nil {
		collect = host.CollectContext
	}

	return &Engine{
		config:  config,
		collect: collect,
	}, nil
}

// CollectOnce performs one observation and derives interval-based
// measurements. It does not wait for the next interval.
func (e *Engine) CollectOnce(ctx context.Context) (Sample, error) {
	if err := ctx.Err(); err != nil {
		return Sample{}, err
	}

	started := time.Now()
	snapshot := e.collect(ctx, host.Config{
		FilesystemPath: e.config.FilesystemPath,
	})
	duration := time.Since(started)

	sample := Sample{
		ObservedAt:         snapshot.ObservedAt,
		Snapshot:           snapshot,
		CollectionDuration: duration,
		DerivationErrors:   make([]host.CollectionError, 0),
	}

	sample.CPU = deriveCPU(e.previous, &snapshot)

	if e.previous != nil {
		usages, errors := process.CPUUsages(
			e.previous.Processes,
			snapshot.Processes,
		)
		sample.ProcessCPU = usages

		for _, err := range errors {
			sample.DerivationErrors = append(
				sample.DerivationErrors,
				host.CollectionError{
					Subsystem: "process_cpu",
					Err:       err,
				},
			)
		}
	}

	previous := snapshot
	e.previous = &previous

	e.samples.Add(1)
	e.lastDuration.Store(int64(duration))
	e.totalDuration.Add(int64(duration))
	if duration > e.config.Interval {
		e.overruns.Add(1)
	}

	return sample, nil
}

// Run collects immediately and then at each configured interval until ctx is
// canceled. A canceled context returns nil; other errors are returned to the
// caller.
//
// publish is called synchronously. It must not block indefinitely: a slow
// consumer delays subsequent samples. Persistence and live-stream publishing
// will use bounded, non-blocking paths in later milestones.
func (e *Engine) Run(ctx context.Context, publish func(Sample)) error {
	if err := ctx.Err(); err != nil {
		return err
	}

	ticker := time.NewTicker(e.config.Interval)
	defer ticker.Stop()

	for {
		sample, err := e.CollectOnce(ctx)
		if err != nil {
			if ctx.Err() != nil {
				return nil
			}
			return err
		}

		if publish != nil {
			publish(sample)
		}

		select {
		case <-ctx.Done():
			return nil
		case <-ticker.C:
		}
	}
}

// Stats returns a snapshot of the engine's counters.
func (e *Engine) Stats() Stats {
	return Stats{
		Samples:       e.samples.Load(),
		Overruns:      e.overruns.Load(),
		LastDuration:  time.Duration(e.lastDuration.Load()),
		TotalDuration: time.Duration(e.totalDuration.Load()),
	}
}

func deriveCPU(previous, current *host.Snapshot) CPUState {
	if previous == nil {
		return CPUState{Reason: "no previous CPU sample"}
	}

	if previous.CPU == nil {
		return CPUState{Reason: "previous CPU observation is unavailable"}
	}

	if current.CPU == nil {
		return CPUState{Reason: "current CPU observation is unavailable"}
	}

	delta, err := current.CPU.Delta(*previous.CPU)
	if err != nil {
		return CPUState{
			Reason: fmt.Sprintf("CPU utilization is unavailable: %v", err),
		}
	}

	utilization, err := cpu.Utilization(delta)
	if err != nil {
		return CPUState{
			Reason: fmt.Sprintf("CPU utilization is unavailable: %v", err),
		}
	}

	return CPUState{Utilization: &utilization}
}
