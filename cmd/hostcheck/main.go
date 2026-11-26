package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/noklash/hostcheck/internal/health"
	"github.com/noklash/hostcheck/internal/host"
	"github.com/noklash/hostcheck/internal/sampler"
)

const (
	degradedThresholdPercent = 20.0
	criticalThresholdPercent = 10.0
	defaultWatchInterval     = "5s"
)

func main() {
	os.Exit(run(os.Args[1:]))
}

// run dispatches commands while preserving the historical default behavior:
// with no subcommand, hostcheck performs a one-shot check.
func run(args []string) int {
	if len(args) > 0 {
		switch args[0] {
		case "check":
			return runCheck(args[1:])
		case "watch":
			return runWatch(args[1:])
		case "help", "-h", "--help":
			printUsage(os.Stdout)
			return 0
		}
	}

	return runCheck(args)
}

func printUsage(w *os.File) {
	fmt.Fprintln(w, "hostcheck - Linux host health and reliability")
	fmt.Fprintln(w)
	fmt.Fprintln(w, "usage:")
	fmt.Fprintln(w, "  hostcheck [check] [--json]   one-shot health check (default)")
	fmt.Fprintln(w, "  hostcheck watch [--interval D] [--json]")
	fmt.Fprintln(w, "                               continuous diagnostic samples")
	fmt.Fprintln(w, "  hostcheck help               show this help")
}

func runCheck(args []string) int {
	flags := flag.NewFlagSet("check", flag.ContinueOnError)
	jsonOutput := flags.Bool(
		"json",
		false,
		"write the health result as JSON",
	)

	if err := flags.Parse(args); err != nil {
		return 1
	}

	snapshot := host.Collect(host.Config{})

	result, err := health.Evaluate(snapshot, defaultPolicy())
	if err != nil {
		fmt.Fprintf(os.Stderr, "health evaluation failed: %v\n", err)
		return 1
	}

	if *jsonOutput {
		if err := printJSONResult(os.Stdout, snapshot, result); err != nil {
			fmt.Fprintf(os.Stderr, "JSON output failed: %v\n", err)
			return 1
		}
	} else {
		if err := printResult(os.Stdout, snapshot, result); err != nil {
			fmt.Fprintf(os.Stderr, "output failed: %v\n", err)
			return 1
		}
	}

	return exitCode(result)
}

func runWatch(args []string) int {
	flags := flag.NewFlagSet("watch", flag.ContinueOnError)
	interval := flags.Duration("interval", 0, "sampling interval (default "+defaultWatchInterval+")")
	jsonOutput := flags.Bool("json", false, "write newline-delimited JSON samples")

	if err := flags.Parse(args); err != nil {
		return 1
	}

	intervalValue, err := time.ParseDuration(defaultWatchInterval)
	if err != nil {
		fmt.Fprintf(os.Stderr, "invalid default interval: %v\n", err)
		return 1
	}

	intervalSet := false
	flags.Visit(func(setFlag *flag.Flag) {
		if setFlag.Name == "interval" {
			intervalSet = true
		}
	})

	if intervalSet {
		intervalValue = *interval
	}

	engine, err := sampler.New(sampler.Config{Interval: intervalValue}, nil)
	if err != nil {
		fmt.Fprintf(os.Stderr, "invalid watch configuration: %v\n", err)
		return 1
	}

	ctx, stop := signal.NotifyContext(
		context.Background(),
		os.Interrupt,
		syscall.SIGTERM,
	)
	defer stop()

	writeErr := make(chan error, 1)

	publish := func(sample sampler.Sample) {
		if err := writeWatchSample(os.Stdout, sample, *jsonOutput); err != nil {
			select {
			case writeErr <- err:
			default:
			}
			stop()
		}
	}

	if err := engine.Run(ctx, publish); err != nil {
		fmt.Fprintf(os.Stderr, "watch failed: %v\n", err)
		return 1
	}

	select {
	case err := <-writeErr:
		fmt.Fprintf(os.Stderr, "watch output failed: %v\n", err)
		return 1
	default:
	}

	if !*jsonOutput {
		stats := engine.Stats()
		fmt.Fprintf(
			os.Stderr,
			"samples=%d overruns=%d last_duration=%s\n",
			stats.Samples,
			stats.Overruns,
			stats.LastDuration,
		)
	}

	return 0
}

func defaultPolicy() health.SnapshotPolicy {
	return health.SnapshotPolicy{
		Memory: health.MemoryPolicy{
			DegradedBelowPercent: degradedThresholdPercent,
			CriticalBelowPercent: criticalThresholdPercent,
		},
		Filesystem: health.FilesystemPolicy{
			DegradedBelowPercent: degradedThresholdPercent,
			CriticalBelowPercent: criticalThresholdPercent,
		},
		FilesystemInode: health.FilesystemInodePolicy{
			DegradedBelowPercent: degradedThresholdPercent,
			CriticalBelowPercent: criticalThresholdPercent,
		},
	}
}

func exitCode(result health.Result) int {
	switch result.Coverage {
	case health.Unavailable:
		return 1

	case health.Complete, health.Partial:
		switch result.Status {
		case health.OK:
			return 0
		case health.Degraded:
			return 1
		case health.Critical:
			return 2
		}
	}

	return 1
}
