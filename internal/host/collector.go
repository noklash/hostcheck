package host

import (
	"context"
	"fmt"
	"time"

	"github.com/noklash/hostcheck/internal/cpu"
	"github.com/noklash/hostcheck/internal/filesystem"
	"github.com/noklash/hostcheck/internal/memory"
	"github.com/noklash/hostcheck/internal/network"
	"github.com/noklash/hostcheck/internal/process"
)

type Config struct {
	FilesystemPath string
}

// Collect performs one host observation.
//
// It is equivalent to CollectContext with a background context and is kept as
// the convenience entry point for one-shot callers.
func Collect(config Config) Snapshot {
	return CollectContext(context.Background(), config)
}

// CollectContext performs one host observation and stops starting new
// subsystems when ctx is canceled.
//
// The current collectors use blocking kernel interfaces, so cancellation is
// observed between subsystems rather than inside an individual read. A
// canceled collection returns the subsystems that completed and records the
// cancellation as a collection error.
func CollectContext(ctx context.Context, config Config) Snapshot {
	snapshot := Snapshot{
		ObservedAt:    time.Now(),
		Errors:        make([]CollectionError, 0),
		PartialErrors: make([]CollectionError, 0),
	}

	if err := ctx.Err(); err != nil {
		snapshot.Errors = append(snapshot.Errors, CollectionError{
			Subsystem: "collection",
			Err:       err,
		})
		return snapshot
	}

	cpuStat, err := cpu.ReadStat()
	if err != nil {
		snapshot.Errors = append(snapshot.Errors, CollectionError{
			Subsystem: "cpu",
			Err:       err,
		})
	} else {
		snapshot.CPU = &cpuStat
	}

	memInfo, err := memory.ReadMemInfo()
	if err != nil {
		snapshot.Errors = append(snapshot.Errors, CollectionError{
			Subsystem: "memory",
			Err:       err,
		})
	} else {
		snapshot.Memory = &memInfo
	}

	filesystemPath := config.FilesystemPath
	if filesystemPath == "" {
		filesystemPath = "/"
	}

	filesystemStats, err := filesystem.ReadStats(filesystemPath)
	if err != nil {
		snapshot.Errors = append(snapshot.Errors, CollectionError{
			Subsystem: "filesystem",
			Err:       err,
		})
	} else {
		snapshot.Filesystem = &filesystemStats
	}

	if err := ctx.Err(); err != nil {
		snapshot.Errors = append(snapshot.Errors, CollectionError{
			Subsystem: "collection",
			Err:       err,
		})
		return snapshot
	}

	processes, processErrors, err := process.Collect()
	if err != nil {
		snapshot.Errors = append(snapshot.Errors, CollectionError{
			Subsystem: "process",
			Err:       err,
		})
	} else {
		snapshot.Processes = processes

		for _, processError := range processErrors {
			snapshot.PartialErrors = append(
				snapshot.PartialErrors,
				CollectionError{
					Subsystem: "process",
					Err:       processError,
				},
			)
		}
	}

	networkSnapshot, err := network.ReadNetwork()
	if err != nil {
		snapshot.Errors = append(snapshot.Errors, CollectionError{
			Subsystem: "network",
			Err:       err,
		})
	} else {
		snapshot.Network = &networkSnapshot

		for _, interfaceError := range networkSnapshot.Errors {
			snapshot.PartialErrors = append(
				snapshot.PartialErrors,
				CollectionError{
					Subsystem: "network",
					Err: fmt.Errorf(
						"interface %q: %w",
						interfaceError.Name,
						interfaceError.Err,
					),
				},
			)
		}
	}

	return snapshot
}
