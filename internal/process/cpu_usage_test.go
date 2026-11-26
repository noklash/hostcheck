package process

import (
	"strings"
	"testing"
	"time"
)

func TestCalculateCPUUsage(t *testing.T) {
	previous := processAt(42, 500, 100, 25, time.Unix(100, 0), "worker")
	current := processAt(42, 500, 150, 25, time.Unix(101, 0), "worker")

	usage, err := CalculateCPUUsage(previous, current)
	if err != nil {
		t.Fatalf("CalculateCPUUsage() error = %v", err)
	}

	if usage.PID != 42 {
		t.Fatalf("PID = %d, want 42", usage.PID)
	}

	if usage.Comm != "worker" {
		t.Fatalf("Comm = %q, want worker", usage.Comm)
	}

	if got, want := usage.Fraction, 0.5; got != want {
		t.Fatalf("Fraction = %.4f, want %.4f", got, want)
	}
}

func TestCalculateCPUUsageRejectsPIDReuse(t *testing.T) {
	previous := processAt(42, 500, 100, 0, time.Unix(100, 0), "old")
	current := processAt(42, 900, 100, 0, time.Unix(101, 0), "new")

	_, err := CalculateCPUUsage(previous, current)
	if err == nil || !strings.Contains(err.Error(), "identity changed") {
		t.Fatalf("CalculateCPUUsage() error = %v, want identity error", err)
	}
}

func TestCalculateCPUUsageRejectsCounterRegression(t *testing.T) {
	previous := processAt(42, 500, 100, 0, time.Unix(100, 0), "worker")
	current := processAt(42, 500, 90, 0, time.Unix(101, 0), "worker")

	_, err := CalculateCPUUsage(previous, current)
	if err == nil || !strings.Contains(err.Error(), "moved backwards") {
		t.Fatalf("CalculateCPUUsage() error = %v, want counter regression", err)
	}
}

func TestCPUUsagesSkipsNewAndExitedProcesses(t *testing.T) {
	previousTime := time.Unix(100, 0)
	currentTime := previousTime.Add(time.Second)

	previous := []Process{
		processAt(10, 100, 100, 0, previousTime, "stay"),
		processAt(11, 100, 100, 0, previousTime, "exit"),
	}
	current := []Process{
		processAt(10, 100, 150, 0, currentTime, "stay"),
		processAt(12, 100, 10, 0, currentTime, "new"),
	}

	usages, errors := CPUUsages(previous, current)
	if len(errors) != 0 {
		t.Fatalf("errors = %v, want none", errors)
	}

	if len(usages) != 1 {
		t.Fatalf("usages length = %d, want 1", len(usages))
	}

	if usages[0].PID != 10 {
		t.Fatalf("usage PID = %d, want 10", usages[0].PID)
	}
}

func processAt(
	pid int64,
	startTime uint64,
	utime uint64,
	stime uint64,
	observedAt time.Time,
	comm string,
) Process {
	return Process{
		Stats: Stats{
			PID:       pid,
			Comm:      comm,
			StartTime: startTime,
			UTime:     utime,
			STime:     stime,
		},
		ObservedAt: observedAt,
	}
}
