package process

import "fmt"

// CPUUsage is the fraction of one CPU consumed by a process between two
// observations. A value of 1.0 means one full CPU; values above 1.0 mean the
// process used multiple CPUs concurrently.
type CPUUsage struct {
	PID       int64
	StartTime uint64
	Comm      string
	Fraction  float64
}

// CalculateCPUUsage derives CPU usage for one process instance.
//
// The observations must refer to the same process lifetime. A different start
// time means the PID was reused; that is not an accounting interval and is
// reported as an identity error. The caller should treat the process as new
// rather than as a failure of the host.
func CalculateCPUUsage(previous, current Process) (CPUUsage, error) {
	previousSample := NewSample(previous.Stats, previous.ObservedAt)
	currentSample := NewSample(current.Stats, current.ObservedAt)

	delta, err := DeltaSamples(previousSample, currentSample)
	if err != nil {
		return CPUUsage{}, err
	}

	fraction, err := Utilization(delta)
	if err != nil {
		return CPUUsage{}, err
	}

	return CPUUsage{
		PID:       current.Stats.PID,
		StartTime: current.Stats.StartTime,
		Comm:      current.Stats.Comm,
		Fraction:  fraction,
	}, nil
}

// CPUUsages derives CPU usage for every process instance present in both
// observations.
//
// Processes that appeared between samples have no interval and are omitted.
// Processes that disappeared are omitted. PID reuse is detected by start time;
// a reused PID is treated as a new process, not as the previous one. Counter
// or timestamp inconsistencies for an otherwise matching instance are
// returned as errors so a caller can preserve them explicitly.
func CPUUsages(previous, current []Process) ([]CPUUsage, []ProcessError) {
	previousByKey := make(map[processKey]Process, len(previous))

	for _, proc := range previous {
		previousByKey[proc.key()] = proc
	}

	usages := make([]CPUUsage, 0, len(current))
	errors := make([]ProcessError, 0)

	for _, proc := range current {
		previousProc, ok := previousByKey[proc.key()]
		if !ok {
			// The process is new in this sample or its PID was reused. Either
			// way there is no valid interval for it yet.
			continue
		}

		usage, err := CalculateCPUUsage(previousProc, proc)
		if err != nil {
			errors = append(errors, ProcessError{
				PID: proc.Stats.PID,
				Err: fmt.Errorf("calculate CPU usage: %w", err),
			})
			continue
		}

		usages = append(usages, usage)
	}

	return usages, errors
}

type processKey struct {
	pid       int64
	startTime uint64
}

func (p Process) key() processKey {
	return processKey{
		pid:       p.Stats.PID,
		startTime: p.Stats.StartTime,
	}
}
