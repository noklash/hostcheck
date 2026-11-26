package network

import (
	"testing"
)

func TestParseSpeed(t *testing.T) {
	tests := []struct {
		name    string
		value   string
		want    *uint64
		wantErr bool
	}{
		{name: "known speed", value: "1000", want: uint64Ptr(1000)},
		{name: "unknown speed", value: "-1", want: nil},
		{name: "zero speed", value: "0", want: nil},
		{name: "invalid speed", value: "fast", wantErr: true},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got, err := parseSpeed("eth0", test.value)

			if test.wantErr {
				if err == nil {
					t.Fatal("parseSpeed() error = nil, want an error")
				}
				return
			}

			if err != nil {
				t.Fatalf("parseSpeed() error = %v", err)
			}

			switch {
			case test.want == nil && got != nil:
				t.Fatalf("parseSpeed() = %d, want nil", *got)
			case test.want != nil && got == nil:
				t.Fatalf("parseSpeed() = nil, want %d", *test.want)
			case test.want != nil && *got != *test.want:
				t.Fatalf("parseSpeed() = %d, want %d", *got, *test.want)
			}
		})
	}
}

func uint64Ptr(value uint64) *uint64 {
	return &value
}

func TestReadInterfaceLoopback(t *testing.T) {
	iface, err := ReadInterface("lo")
	if err != nil {
		t.Fatalf("ReadInterface(lo) error = %v", err)
	}

	if iface.Index != 1 {
		t.Fatalf("Index = %d, want 1", iface.Index)
	}

	if iface.Name != "lo" {
		t.Fatalf("Name = %q, want %q", iface.Name, "lo")
	}

	if iface.OperState != "unknown" {
		t.Fatalf("OperState = %q, want %q", iface.OperState, "unknown")
	}

	if !iface.Carrier {
		t.Fatal("Carrier = false, want true")
	}

	if iface.MTU != 65536 {
		t.Fatalf("MTU = %d, want 65536", iface.MTU)
	}

	if iface.SpeedMbps != nil {
		t.Fatalf("SpeedMbps = %d, want nil", *iface.SpeedMbps)
	}

	if iface.Duplex != nil {
		t.Fatalf("Duplex = %q, want nil", *iface.Duplex)
	}
}

// TestReadInterfaceNonLoopback verifies that the kernel-reported fields are
// internally consistent for at least one non-loopback interface.
//
// The exact interface name, speed, and duplex are host-specific and therefore
// must not be asserted here. Tests that depend on a particular development VM
// belong in an opt-in integration test rather than in the default suite.
func TestReadInterfaceNonLoopback(t *testing.T) {
	names, err := EnumerateInterfaces()
	if err != nil {
		t.Fatalf("EnumerateInterfaces() error = %v", err)
	}

	tested := 0

	for _, name := range names {
		if name == "lo" {
			continue
		}

		iface, err := ReadInterface(name)
		if err != nil {
			// Some interfaces expose incomplete sysfs attributes. The
			// collector's contract is that a readable interface yields
			// consistent fields; an unreadable one is not a test failure by
			// itself.
			t.Logf("skipping interface %q: %v", name, err)
			continue
		}

		tested++

		if iface.Index == 0 {
			t.Errorf("interface %q has invalid index 0", iface.Name)
		}

		if iface.Name != name {
			t.Errorf("interface name = %q, want %q", iface.Name, name)
		}

		if iface.OperState == "" {
			t.Errorf("interface %q has empty operational state", iface.Name)
		}

		if iface.MTU == 0 {
			t.Errorf("interface %q has zero MTU", iface.Name)
		}

		if iface.SpeedMbps != nil && *iface.SpeedMbps == 0 {
			t.Errorf("interface %q has a non-nil zero speed", iface.Name)
		}

		if iface.Duplex != nil && *iface.Duplex == "" {
			t.Errorf("interface %q has an empty duplex value", iface.Name)
		}
	}

	if tested == 0 {
		t.Skip("no non-loopback interface could be read on this host")
	}
}
