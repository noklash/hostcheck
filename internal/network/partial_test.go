package network

import (
	"errors"
	"testing"
)

func TestNetworkInterfaceError(t *testing.T) {
	recorded := errors.New("permission denied")
	observation := Network{
		Errors: []InterfaceError{
			{Name: "eth0", Err: recorded},
		},
	}

	if got := observation.InterfaceError("eth0"); !errors.Is(got, recorded) {
		t.Fatalf("InterfaceError(eth0) = %v, want %v", got, recorded)
	}

	if got := observation.InterfaceError("lo"); got != nil {
		t.Fatalf("InterfaceError(lo) = %v, want nil", got)
	}
}
