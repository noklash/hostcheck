package main

import (
	"encoding/json"
	"fmt"
	"io"
	"sort"
	"strings"
	"time"

	"github.com/noklash/hostcheck/internal/host"
	"github.com/noklash/hostcheck/internal/memory"
	"github.com/noklash/hostcheck/internal/process"
	"github.com/noklash/hostcheck/internal/sampler"
)

const maxWatchProcesses = 5

type watchJSONSample struct {
	ObservedAt                 string             `json:"observed_at"`
	CPUUtilizationPercent      *float64           `json:"cpu_utilization_percent"`
	CPUUnavailableReason       string             `json:"cpu_unavailable_reason,omitempty"`
	MemoryAvailablePercent     *float64           `json:"memory_available_percent"`
	FilesystemAvailablePercent *float64           `json:"filesystem_available_percent"`
	ProcessCount               int                `json:"process_count"`
	TopProcessCPU              []process.CPUUsage `json:"top_process_cpu"`
	Errors                     []string           `json:"errors"`
	CollectionDuration         string             `json:"collection_duration"`
}

func writeWatchSample(
	w io.Writer,
	sample sampler.Sample,
	jsonOutput bool,
) error {
	if jsonOutput {
		encoder := json.NewEncoder(w)
		encoder.SetEscapeHTML(false)
		return encoder.Encode(toWatchJSON(sample))
	}

	_, err := fmt.Fprintln(w, formatWatchHuman(sample))
	return err
}

func toWatchJSON(sample sampler.Sample) watchJSONSample {
	output := watchJSONSample{
		ObservedAt:            sample.ObservedAt.Format(time.RFC3339),
		CPUUtilizationPercent: sample.CPU.Utilization,
		CPUUnavailableReason:  sample.CPU.Reason,
		ProcessCount:          len(sample.Snapshot.Processes),
		TopProcessCPU:         topProcessCPU(sample.ProcessCPU, maxWatchProcesses),
		Errors:                watchErrors(sample),
		CollectionDuration:    sample.CollectionDuration.String(),
	}

	if sample.Snapshot.Memory != nil {
		if percent, err := memory.AvailablePercent(*sample.Snapshot.Memory); err == nil {
			output.MemoryAvailablePercent = &percent
		}
	}

	if sample.Snapshot.Filesystem != nil {
		if percent, err := sample.Snapshot.Filesystem.AvailablePercent(); err == nil {
			output.FilesystemAvailablePercent = &percent
		}
	}

	return output
}

func formatWatchHuman(sample sampler.Sample) string {
	var builder strings.Builder

	builder.WriteString(sample.ObservedAt.Format(time.RFC3339))

	if sample.CPU.Utilization != nil {
		fmt.Fprintf(&builder, " cpu=%.2f%%", *sample.CPU.Utilization)
	} else {
		fmt.Fprintf(
			&builder,
			" cpu=unavailable reason=%q",
			sample.CPU.Reason,
		)
	}

	if sample.Snapshot.Memory != nil {
		if percent, err := memory.AvailablePercent(*sample.Snapshot.Memory); err == nil {
			fmt.Fprintf(&builder, " mem_avail=%.2f%%", percent)
		}
	}

	if sample.Snapshot.Filesystem != nil {
		if percent, err := sample.Snapshot.Filesystem.AvailablePercent(); err == nil {
			fmt.Fprintf(&builder, " fs_avail=%.2f%%", percent)
		}
	}

	fmt.Fprintf(&builder, " processes=%d", len(sample.Snapshot.Processes))
	fmt.Fprintf(&builder, " process_cpu=%d", len(sample.ProcessCPU))
	fmt.Fprintf(&builder, " duration=%s", sample.CollectionDuration)

	if errors := watchErrors(sample); len(errors) > 0 {
		fmt.Fprintf(&builder, " errors=%d", len(errors))
	}

	return builder.String()
}

func watchErrors(sample sampler.Sample) []string {
	errors := make([]string, 0)

	appendCollectionErrors := func(items []host.CollectionError) {
		for _, item := range items {
			errors = append(errors, fmt.Sprintf("%s: %v", item.Subsystem, item.Err))
		}
	}

	appendCollectionErrors(sample.Snapshot.Errors)
	appendCollectionErrors(sample.Snapshot.PartialErrors)
	appendCollectionErrors(sample.DerivationErrors)

	return errors
}

func topProcessCPU(
	usages []process.CPUUsage,
	limit int,
) []process.CPUUsage {
	if limit <= 0 || len(usages) == 0 {
		return []process.CPUUsage{}
	}

	sorted := append([]process.CPUUsage(nil), usages...)
	sort.Slice(sorted, func(i, j int) bool {
		if sorted[i].Fraction == sorted[j].Fraction {
			return sorted[i].PID < sorted[j].PID
		}
		return sorted[i].Fraction > sorted[j].Fraction
	})

	if len(sorted) > limit {
		sorted = sorted[:limit]
	}

	return sorted
}
