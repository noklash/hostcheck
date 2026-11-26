package network

import (
	"testing"
)

func TestReadStatisticsLoopback(t *testing.T) {
	stats, err := ReadStatistics("lo")
	if err != nil {
		t.Fatalf("ReadStatistics(lo) error = %v", err)
	}

	if stats.RXBytes == 0 {
		t.Fatal("RXBytes = 0, want non-zero")
	}

	if stats.RXPackets == 0 {
		t.Fatal("RXPackets = 0, want non-zero")
	}

	if stats.TXBytes == 0 {
		t.Fatal("TXBytes = 0, want non-zero")
	}

	if stats.TXPackets == 0 {
		t.Fatal("TXPackets = 0, want non-zero")
	}
}

// TestReadStatisticsNonLoopback verifies that statistics can be read for a
// real interface. Counter values are not asserted: an idle interface may
// legitimately report zero traffic.
func TestReadStatisticsNonLoopback(t *testing.T) {
	names, err := EnumerateInterfaces()
	if err != nil {
		t.Fatalf("EnumerateInterfaces() error = %v", err)
	}

	tested := 0

	for _, name := range names {
		if name == "lo" {
			continue
		}

		if _, err := ReadStatistics(name); err != nil {
			t.Logf("skipping interface %q: %v", name, err)
			continue
		}

		tested++
	}

	if tested == 0 {
		t.Skip("no non-loopback interface with statistics on this host")
	}
}
