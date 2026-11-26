package sampler

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/noklash/hostcheck/internal/cpu"
	"github.com/noklash/hostcheck/internal/host"
	"github.com/noklash/hostcheck/internal/process"
)

func TestConfigValidate(t *testing.T) {
	if err := (Config{Interval: time.Second}).Validate(); err != nil {
		t.Fatalf("valid config returned error: %v", err)
	}

	for _, interval := range []time.Duration{0, -time.Second} {
		if err := (Config{Interval: interval}).Validate(); err == nil {
			t.Fatalf("interval %s should be invalid", interval)
		}
	}
}

func TestNewDefaultsToHostCollector(t *testing.T) {
	engine, err := New(Config{Interval: time.Second}, nil)
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}

	if engine.collect == nil {
		t.Fatal("New() left the collector nil")
	}
}

func TestCollectOnceFirstSampleHasNoCPUUtilization(t *testing.T) {
	engine := newTestEngine(t, func(int) host.Snapshot {
		return host.Snapshot{
			ObservedAt: time.Unix(100, 0),
			CPU:        &cpu.Stat{User: 100, Idle: 300},
		}
	})

	sample, err := engine.CollectOnce(context.Background())
	if err != nil {
		t.Fatalf("CollectOnce() error = %v", err)
	}

	if sample.CPU.Utilization != nil {
		t.Fatalf("CPU utilization = %v, want nil on first sample", *sample.CPU.Utilization)
	}

	if sample.CPU.Reason == "" {
		t.Fatal("CPU reason is empty on first sample")
	}
}

func TestCollectOnceDerivesCPUUtilization(t *testing.T) {
	responses := []host.Snapshot{
		{
			ObservedAt: time.Unix(100, 0),
			CPU:        &cpu.Stat{User: 100, Idle: 300},
		},
		{
			ObservedAt: time.Unix(110, 0),
			CPU:        &cpu.Stat{User: 200, Idle: 600},
		},
	}

	engine := newTestEngine(t, sequenceCollector(responses))

	if _, err := engine.CollectOnce(context.Background()); err != nil {
		t.Fatalf("first CollectOnce() error = %v", err)
	}

	sample, err := engine.CollectOnce(context.Background())
	if err != nil {
		t.Fatalf("second CollectOnce() error = %v", err)
	}

	if sample.CPU.Utilization == nil {
		t.Fatalf("CPU utilization is nil: %s", sample.CPU.Reason)
	}

	if got, want := *sample.CPU.Utilization, 25.0; got != want {
		t.Fatalf("CPU utilization = %.2f, want %.2f", got, want)
	}

	if sample.CPU.Reason != "" {
		t.Fatalf("CPU reason = %q, want empty", sample.CPU.Reason)
	}
}

func TestCollectOncePreservesCounterResetAsUnavailable(t *testing.T) {
	responses := []host.Snapshot{
		{
			ObservedAt: time.Unix(100, 0),
			CPU:        &cpu.Stat{User: 500, Idle: 500},
		},
		{
			ObservedAt: time.Unix(110, 0),
			CPU:        &cpu.Stat{User: 100, Idle: 900},
		},
	}

	engine := newTestEngine(t, sequenceCollector(responses))

	if _, err := engine.CollectOnce(context.Background()); err != nil {
		t.Fatalf("first CollectOnce() error = %v", err)
	}

	sample, err := engine.CollectOnce(context.Background())
	if err != nil {
		t.Fatalf("second CollectOnce() error = %v", err)
	}

	if sample.CPU.Utilization != nil {
		t.Fatalf("CPU utilization = %v, want nil after counter regression", *sample.CPU.Utilization)
	}

	if !strings.Contains(sample.CPU.Reason, "regressed") {
		t.Fatalf("CPU reason = %q, want a counter regression explanation", sample.CPU.Reason)
	}
}

func TestCollectOnceZeroDeltaIsUnavailable(t *testing.T) {
	stat := cpu.Stat{User: 100, Idle: 300}
	engine := newTestEngine(t, sequenceCollector([]host.Snapshot{
		{ObservedAt: time.Unix(100, 0), CPU: &stat},
		{ObservedAt: time.Unix(110, 0), CPU: &stat},
	}))

	if _, err := engine.CollectOnce(context.Background()); err != nil {
		t.Fatalf("first CollectOnce() error = %v", err)
	}

	sample, err := engine.CollectOnce(context.Background())
	if err != nil {
		t.Fatalf("second CollectOnce() error = %v", err)
	}

	if sample.CPU.Utilization != nil {
		t.Fatal("zero counter delta must not produce a utilization value")
	}

	if !strings.Contains(sample.CPU.Reason, "total delta is zero") {
		t.Fatalf("CPU reason = %q, want a zero-delta explanation", sample.CPU.Reason)
	}
}

func TestCollectOnceDerivesProcessCPU(t *testing.T) {
	previousTime := time.Unix(100, 0)
	currentTime := previousTime.Add(time.Second)

	engine := newTestEngine(t, sequenceCollector([]host.Snapshot{
		{
			ObservedAt: previousTime,
			Processes: []process.Process{
				newProcess(10, 500, 100, 0, previousTime),
			},
		},
		{
			ObservedAt: currentTime,
			Processes: []process.Process{
				newProcess(10, 500, 150, 0, currentTime),
			},
		},
	}))

	if _, err := engine.CollectOnce(context.Background()); err != nil {
		t.Fatalf("first CollectOnce() error = %v", err)
	}

	sample, err := engine.CollectOnce(context.Background())
	if err != nil {
		t.Fatalf("second CollectOnce() error = %v", err)
	}

	if len(sample.ProcessCPU) != 1 {
		t.Fatalf("ProcessCPU length = %d, want 1", len(sample.ProcessCPU))
	}

	if got, want := sample.ProcessCPU[0].Fraction, 0.5; got != want {
		t.Fatalf("process CPU fraction = %.3f, want %.3f", got, want)
	}
}

func TestCollectOnceTreatsPIDReuseAsNewProcess(t *testing.T) {
	previousTime := time.Unix(100, 0)
	currentTime := previousTime.Add(time.Second)

	engine := newTestEngine(t, sequenceCollector([]host.Snapshot{
		{
			ObservedAt: previousTime,
			Processes: []process.Process{
				newProcess(10, 500, 100, 0, previousTime),
			},
		},
		{
			ObservedAt: currentTime,
			Processes: []process.Process{
				newProcess(10, 900, 100, 0, currentTime),
			},
		},
	}))

	if _, err := engine.CollectOnce(context.Background()); err != nil {
		t.Fatalf("first CollectOnce() error = %v", err)
	}

	sample, err := engine.CollectOnce(context.Background())
	if err != nil {
		t.Fatalf("second CollectOnce() error = %v", err)
	}

	if len(sample.ProcessCPU) != 0 {
		t.Fatalf("ProcessCPU length = %d, want 0 after PID reuse", len(sample.ProcessCPU))
	}

	if len(sample.DerivationErrors) != 0 {
		t.Fatalf("PID reuse should not be an error: %v", sample.DerivationErrors)
	}
}

func TestCollectOncePreservesProcessCounterRegression(t *testing.T) {
	previousTime := time.Unix(100, 0)
	currentTime := previousTime.Add(time.Second)

	engine := newTestEngine(t, sequenceCollector([]host.Snapshot{
		{
			ObservedAt: previousTime,
			Processes: []process.Process{
				newProcess(10, 500, 100, 0, previousTime),
			},
		},
		{
			ObservedAt: currentTime,
			Processes: []process.Process{
				newProcess(10, 500, 50, 0, currentTime),
			},
		},
	}))

	if _, err := engine.CollectOnce(context.Background()); err != nil {
		t.Fatalf("first CollectOnce() error = %v", err)
	}

	sample, err := engine.CollectOnce(context.Background())
	if err != nil {
		t.Fatalf("second CollectOnce() error = %v", err)
	}

	if len(sample.ProcessCPU) != 0 {
		t.Fatalf("ProcessCPU length = %d, want 0 after counter regression", len(sample.ProcessCPU))
	}

	if len(sample.DerivationErrors) != 1 {
		t.Fatalf("DerivationErrors length = %d, want 1", len(sample.DerivationErrors))
	}

	if sample.DerivationErrors[0].Subsystem != "process_cpu" {
		t.Fatalf(
			"DerivationErrors subsystem = %q, want process_cpu",
			sample.DerivationErrors[0].Subsystem,
		)
	}
}

func TestRunStopsOnCancellation(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	engine := newTestEngine(t, func(int) host.Snapshot {
		return host.Snapshot{
			ObservedAt: time.Now(),
			CPU:        &cpu.Stat{User: 1},
		}
	})

	samples := make(chan Sample, 4)
	publish := func(sample Sample) {
		samples <- sample
		cancel()
	}

	if err := engine.Run(ctx, publish); err != nil {
		t.Fatalf("Run() error = %v", err)
	}

	if len(samples) != 1 {
		t.Fatalf("published samples = %d, want 1", len(samples))
	}

	if got := engine.Stats().Samples; got != 1 {
		t.Fatalf("Stats().Samples = %d, want 1", got)
	}
}

func TestRunReturnsContextErrorBeforeCollection(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	engine := newTestEngine(t, func(int) host.Snapshot {
		t.Fatal("collector must not run for a canceled context")
		return host.Snapshot{}
	})

	if err := engine.Run(ctx, nil); !errors.Is(err, context.Canceled) {
		t.Fatalf("Run() error = %v, want context.Canceled", err)
	}
}

func TestRunPublishesOnEachInterval(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()

	calls := make(chan struct{}, 4)
	engine := newTestEngineWithInterval(t, 10*time.Millisecond, func(call int) host.Snapshot {
		calls <- struct{}{}
		if call == 1 {
			cancel()
		}
		return host.Snapshot{
			ObservedAt: time.Now(),
			CPU:        &cpu.Stat{User: uint64(call)},
		}
	})

	if err := engine.Run(ctx, nil); err != nil {
		t.Fatalf("Run() error = %v", err)
	}

	if got := engine.Stats().Samples; got < 2 {
		t.Fatalf("Stats().Samples = %d, want at least 2", got)
	}

	if len(calls) < 2 {
		t.Fatalf("collector calls = %d, want at least 2", len(calls))
	}
}

func newTestEngine(
	t *testing.T,
	collect func(int) host.Snapshot,
) *Engine {
	t.Helper()
	return newTestEngineWithInterval(t, time.Hour, collect)
}

func newTestEngineWithInterval(
	t *testing.T,
	interval time.Duration,
	collect func(int) host.Snapshot,
) *Engine {
	t.Helper()

	callCount := 0

	engine, err := New(Config{Interval: interval}, func(
		ctx context.Context,
		config host.Config,
	) host.Snapshot {
		if err := ctx.Err(); err != nil {
			return host.Snapshot{}
		}

		call := callCount
		callCount++
		return collect(call)
	})
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}

	return engine
}

// sequenceCollector returns snapshots in order and repeats the last one when
// the sequence is exhausted. Repeated final snapshots are useful for tests
// that call CollectOnce more than the number of configured responses.
func sequenceCollector(responses []host.Snapshot) func(int) host.Snapshot {
	return func(call int) host.Snapshot {
		if len(responses) == 0 {
			return host.Snapshot{}
		}

		if call < len(responses) {
			return responses[call]
		}

		return responses[len(responses)-1]
	}
}

func newProcess(
	pid int64,
	startTime uint64,
	utime uint64,
	stime uint64,
	observedAt time.Time,
) process.Process {
	return process.Process{
		Stats: process.Stats{
			PID:       pid,
			StartTime: startTime,
			UTime:     utime,
			STime:     stime,
		},
		ObservedAt: observedAt,
	}
}
