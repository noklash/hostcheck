package sampler

import (
	"context"
	"testing"
	"time"

	"github.com/noklash/hostcheck/internal/cpu"
	"github.com/noklash/hostcheck/internal/host"
	"github.com/noklash/hostcheck/internal/process"
)

// BenchmarkCollectOnce measures derivation overhead with a synthetic
// collector, excluding kernel read cost.
func BenchmarkCollectOnce(b *testing.B) {
	previousTime := time.Unix(100, 0)
	currentTime := previousTime.Add(time.Second)
	call := 0

	engine, err := New(Config{Interval: time.Second}, func(
		ctx context.Context,
		config host.Config,
	) host.Snapshot {
		call++
		counters := uint64(100 * call)
		return host.Snapshot{
			ObservedAt: previousTime.Add(time.Duration(call) * time.Second),
			CPU:        &cpu.Stat{User: counters, Idle: counters * 3},
			Processes: []process.Process{
				{
					Stats: process.Stats{
						PID:       1,
						StartTime: 500,
						UTime:     counters,
					},
					ObservedAt: currentTime.Add(time.Duration(call) * time.Second),
				},
			},
		}
	})
	if err != nil {
		b.Fatalf("New() error = %v", err)
	}

	ctx := context.Background()

	for i := 0; i < b.N; i++ {
		if _, err := engine.CollectOnce(ctx); err != nil {
			b.Fatalf("CollectOnce() error = %v", err)
		}
	}
}
