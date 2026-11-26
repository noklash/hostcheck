package process

import "time"

// Process represents a point-in-time process observation collected from
// multiple Linux /proc interfaces.
//
// Memory is nil for kernel threads because they do not have userspace
// memory accounting in /proc/<pid>/status.
//
// ObservedAt records when this process was read. It is the timestamp used for
// interval-based CPU accounting and is intentionally per process: enumeration
// and reads happen at slightly different times.
type Process struct {
	Stats      Stats
	Kthread    bool
	Memory     *Memory
	ObservedAt time.Time
}
