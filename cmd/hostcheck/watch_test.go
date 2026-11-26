package main

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/noklash/hostcheck/internal/cpu"
	"github.com/noklash/hostcheck/internal/filesystem"
	"github.com/noklash/hostcheck/internal/host"
	"github.com/noklash/hostcheck/internal/memory"
	"github.com/noklash/hostcheck/internal/process"
	"github.com/noklash/hostcheck/internal/sampler"
)

func TestFormatWatchHumanWithCPUUtilization(t *testing.T) {
	utilization := 25.0
	sample := sampler.Sample{
		ObservedAt:         time.Unix(100, 0),
		CPU:                sampler.CPUState{Utilization: &utilization},
		CollectionDuration: 12 * time.Millisecond,
		Snapshot: host.Snapshot{
			Memory:     &memory.MemInfo{Total: 100, Available: 25},
			Filesystem: &filesystem.Stats{BlocksTotal: 100, BlocksAvailable: 50},
		},
	}

	line := formatWatchHuman(sample)

	for _, want := range []string{
		"cpu=25.00%",
		"mem_avail=25.00%",
		"fs_avail=50.00%",
		"duration=12ms",
	} {
		if !strings.Contains(line, want) {
			t.Fatalf("formatWatchHuman() = %q, want it to contain %q", line, want)
		}
	}
}

func TestFormatWatchHumanWithoutCPUUtilization(t *testing.T) {
	sample := sampler.Sample{
		ObservedAt: time.Unix(100, 0),
		CPU: sampler.CPUState{
			Reason: "no previous CPU sample",
		},
	}

	line := formatWatchHuman(sample)

	if !strings.Contains(line, "cpu=unavailable") {
		t.Fatalf("formatWatchHuman() = %q, want unavailable CPU", line)
	}

	if !strings.Contains(line, "no previous CPU sample") {
		t.Fatalf("formatWatchHuman() = %q, want the CPU reason", line)
	}
}

func TestToWatchJSONIncludesErrorsAndTopProcesses(t *testing.T) {
	utilization := 10.0
	sample := sampler.Sample{
		ObservedAt: time.Unix(100, 0),
		CPU:        sampler.CPUState{Utilization: &utilization},
		Snapshot: host.Snapshot{
			CPU:       &cpu.Stat{User: 1},
			Processes: []process.Process{{}, {}, {}},
			Errors: []host.CollectionError{
				{Subsystem: "memory", Err: errTest},
			},
		},
		ProcessCPU: []process.CPUUsage{
			{PID: 1, Fraction: 0.1},
			{PID: 2, Fraction: 0.9},
		},
	}

	output := toWatchJSON(sample)

	if output.CPUUtilizationPercent == nil || *output.CPUUtilizationPercent != 10 {
		t.Fatalf("CPU utilization = %v, want 10", output.CPUUtilizationPercent)
	}

	if output.ProcessCount != 3 {
		t.Fatalf("ProcessCount = %d, want 3", output.ProcessCount)
	}

	if len(output.Errors) != 1 {
		t.Fatalf("Errors = %v, want one error", output.Errors)
	}

	if len(output.TopProcessCPU) != 2 || output.TopProcessCPU[0].PID != 2 {
		t.Fatalf("TopProcessCPU = %v, want PID 2 first", output.TopProcessCPU)
	}
}

func TestWriteWatchSampleJSONIsOneLine(t *testing.T) {
	sample := sampler.Sample{
		ObservedAt: time.Unix(100, 0),
		CPU:        sampler.CPUState{Reason: "no previous CPU sample"},
	}

	var buffer bytes.Buffer
	if err := writeWatchSample(&buffer, sample, true); err != nil {
		t.Fatalf("writeWatchSample() error = %v", err)
	}

	if strings.Count(buffer.String(), "\n") != 1 {
		t.Fatalf("JSON watch output is not one line: %q", buffer.String())
	}

	var decoded map[string]any
	if err := json.Unmarshal(buffer.Bytes(), &decoded); err != nil {
		t.Fatalf("JSON watch output is invalid: %v", err)
	}

	if decoded["cpu_unavailable_reason"] != "no previous CPU sample" {
		t.Fatalf("decoded CPU reason = %v", decoded["cpu_unavailable_reason"])
	}
}

func TestTopProcessCPUDoesNotMutateInput(t *testing.T) {
	usages := []process.CPUUsage{
		{PID: 1, Fraction: 0.1},
		{PID: 2, Fraction: 0.9},
	}

	got := topProcessCPU(usages, 2)

	if got[0].PID != 2 {
		t.Fatalf("topProcessCPU()[0].PID = %d, want 2", got[0].PID)
	}

	if usages[0].PID != 1 {
		t.Fatalf("topProcessCPU() mutated its input: %v", usages)
	}
}

var errTest = errTestType{}

type errTestType struct{}

func (errTestType) Error() string { return "test error" }
