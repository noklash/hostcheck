package host

import (
	"time"

	"github.com/noklash/hostcheck/internal/cpu"
	"github.com/noklash/hostcheck/internal/filesystem"
	"github.com/noklash/hostcheck/internal/memory"
	"github.com/noklash/hostcheck/internal/network"
	"github.com/noklash/hostcheck/internal/process"
)

// Snapshot is one host observation.
//
// ObservedAt is the start of the collection window. Subsystems are read
// sequentially, so the snapshot is a best-effort representation of the host
// during collection rather than an atomic instant.
//
// Derived measurements such as CPU utilization are added by the sampling
// engine in sampler.Sample; they do not belong in this raw observation model.
type Snapshot struct {
	ObservedAt time.Time

	CPU        *cpu.Stat
	Memory     *memory.MemInfo
	Filesystem *filesystem.Stats
	Processes  []process.Process
	Network    *network.Network

	// Errors records subsystem-level collection failures.
	Errors []CollectionError

	// PartialErrors records per-element failures within an otherwise
	// successful subsystem. For example, one unreadable process does not make
	// the whole process observation unavailable.
	PartialErrors []CollectionError
}

// CollectionError identifies a subsystem failure.
//
// Err is not serialized; callers should present it as an error, not as a
// measurement.
type CollectionError struct {
	Subsystem string
	Err       error
}
