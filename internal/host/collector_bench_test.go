package host

import (
	"context"
	"testing"
)

// BenchmarkCollect measures a real host observation. Results are
// environment-dependent and must be recorded with the host details.
func BenchmarkCollect(b *testing.B) {
	for i := 0; i < b.N; i++ {
		snapshot := Collect(Config{})
		if snapshot.CPU == nil {
			b.Fatal("CPU observation was unavailable")
		}
	}
}

func BenchmarkCollectContextCanceled(b *testing.B) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	for i := 0; i < b.N; i++ {
		CollectContext(ctx, Config{})
	}
}
