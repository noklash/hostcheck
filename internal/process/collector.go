package process

import (
	"errors"
	"fmt"
	"os"
	"time"
)

// ProcessError records a process that was visible during enumeration but
// could not be observed completely.
//
// A process that disappears between enumeration and a read is normal Linux
// behavior and is not reported as an error. Other failures are preserved so a
// caller can distinguish a partial observation from a complete one.
type ProcessError struct {
	PID int64
	Err error
}

func (e ProcessError) Error() string {
	return fmt.Sprintf("process %d: %v", e.PID, e.Err)
}

func (e ProcessError) Unwrap() error {
	return e.Err
}

// Collect returns process observations for processes visible during
// collection, together with per-process failures.
//
// The /proc filesystem is live and processes may exit between enumeration
// and individual interface reads. A process that disappears during
// collection is skipped without an error. A process that remains visible but
// cannot be read is skipped and recorded in the returned error slice.
//
// Kernel threads are included in the collection. Their Kthread field is true
// and their Memory field is nil because they do not have userspace memory
// accounting.
func Collect() ([]Process, []ProcessError, error) {
	pids, err := ListPIDs()
	if err != nil {
		return nil, nil, fmt.Errorf("enumerate processes: %w", err)
	}

	processes := make([]Process, 0, len(pids))
	processErrors := make([]ProcessError, 0)

	for _, pid := range pids {
		stats, err := ReadStats(pid)
		if err != nil {
			if errors.Is(err, os.ErrNotExist) {
				continue
			}

			processErrors = append(processErrors, ProcessError{
				PID: pid,
				Err: fmt.Errorf("collect stats: %w", err),
			})
			continue
		}

		status, err := ReadStatus(pid)
		if err != nil {
			if errors.Is(err, os.ErrNotExist) {
				continue
			}

			processErrors = append(processErrors, ProcessError{
				PID: pid,
				Err: fmt.Errorf("collect status: %w", err),
			})
			continue
		}

		processes = append(processes, Process{
			Stats:      stats,
			Kthread:    status.Kthread,
			Memory:     status.Memory,
			ObservedAt: time.Now(),
		})
	}

	return processes, processErrors, nil
}
