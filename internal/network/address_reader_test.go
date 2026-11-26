package network

import (
	"net"
	"testing"
)

func TestReadAddresses(t *testing.T) {
	addresses, err := ReadAddresses("lo")
	if err != nil {
		t.Fatalf("ReadAddresses(lo): %v", err)
	}

	expected := []Address{
		{
			IP:        net.ParseIP("127.0.0.1"),
			PrefixLen: 8,
			Scope:     254,
		},
		{
			IP:        net.ParseIP("::1"),
			PrefixLen: 128,
			Scope:     254,
		},
	}

	assertAddresses(t, addresses, expected)
}

// TestReadAddressesNonLoopback verifies address enumeration for a real
// interface without asserting host-specific addresses or interface names.
func TestReadAddressesNonLoopback(t *testing.T) {
	names, err := EnumerateInterfaces()
	if err != nil {
		t.Fatalf("EnumerateInterfaces() error = %v", err)
	}

	tested := 0

	for _, name := range names {
		if name == "lo" {
			continue
		}

		addresses, err := ReadAddresses(name)
		if err != nil {
			t.Logf("skipping interface %q: %v", name, err)
			continue
		}

		// An interface may legitimately have no addresses.
		if len(addresses) == 0 {
			continue
		}

		tested++

		for i, address := range addresses {
			if address.IP == nil {
				t.Errorf("%s address %d is nil", name, i)
				continue
			}

			if address.IP.To4() != nil && address.PrefixLen > 32 {
				t.Errorf(
					"%s address %d has IPv4 prefix length %d",
					name,
					i,
					address.PrefixLen,
				)
			}

			if address.IP.To4() == nil && address.PrefixLen > 128 {
				t.Errorf(
					"%s address %d has IPv6 prefix length %d",
					name,
					i,
					address.PrefixLen,
				)
			}
		}
	}

	if tested == 0 {
		t.Skip("no non-loopback interface with addresses on this host")
	}
}

func assertAddresses(t *testing.T, got, want []Address) {
	t.Helper()

	if len(got) != len(want) {
		t.Fatalf("got %d addresses, want %d", len(got), len(want))
	}

	for i, expected := range want {
		actual := got[i]

		if !actual.IP.Equal(expected.IP) {
			t.Errorf(
				"address %d IP = %s, want %s",
				i,
				actual.IP,
				expected.IP,
			)
		}

		if actual.PrefixLen != expected.PrefixLen {
			t.Errorf(
				"address %d prefix = %d, want %d",
				i,
				actual.PrefixLen,
				expected.PrefixLen,
			)
		}

		if actual.Scope != expected.Scope {
			t.Errorf(
				"address %d scope = %d, want %d",
				i,
				actual.Scope,
				expected.Scope,
			)
		}
	}
}
