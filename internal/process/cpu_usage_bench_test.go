package process

import (
	"testing"
	"time"
)

func BenchmarkCPUUsages(b *testing.B) {
	const processCount = 1000

	previousTime := time.Unix(100, 0)
	currentTime := previousTime.Add(time.Second)

	previous := make([]Process, 0, processCount)
	current := make([]Process, 0, processCount)

	for i := 0; i < processCount; i++ {
		pid := int64(i + 1)
		previous = append(previous, processAt(pid, 500, 100, 0, previousTime, "worker"))
		current = append(current, processAt(pid, 500, 150, 0, currentTime, "worker"))
	}

	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		usages, _ := CPUUsages(previous, current)
		if len(usages) != processCount {
			b.Fatalf("usages = %d, want %d", len(usages), processCount)
		}
	}
}
