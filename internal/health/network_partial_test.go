package health

import (
	"errors"
	"testing"

	"github.com/noklash/hostcheck/internal/network"
	"golang.org/x/sys/unix"
)

func TestEvaluateNetworkInterfaceWithFailedObservation(t *testing.T) {
	observation := network.Network{
		Errors: []network.InterfaceError{
			{
				Name: "eth0",
				Err:  errors.New("permission denied"),
			},
		},
	}

	assessment, err := EvaluateNetworkInterface(
		observation,
		NetworkInterfacePolicy{Name: "eth0", RequireCarrier: true},
	)
	if err != nil {
		t.Fatalf("EvaluateNetworkInterface() error = %v", err)
	}

	if assessment.Availability != Unassessable {
		t.Fatalf(
			"availability = %q, want unassessable",
			assessment.Availability,
		)
	}

	if assessment.Status != "" {
		t.Fatalf("status = %q, want empty for unassessable", assessment.Status)
	}
}

func TestEvaluateNetworkRouteWithFailedInterface(t *testing.T) {
	observation := network.Network{
		Errors: []network.InterfaceError{
			{
				Name: "eth0",
				Err:  errors.New("permission denied"),
			},
		},
	}

	assessment, err := EvaluateNetworkRoute(
		observation,
		NetworkRoutePolicy{
			Family:        unix.AF_INET,
			InterfaceName: "eth0",
		},
	)
	if err != nil {
		t.Fatalf("EvaluateNetworkRoute() error = %v", err)
	}

	if assessment.Availability != Unassessable {
		t.Fatalf(
			"availability = %q, want unassessable",
			assessment.Availability,
		)
	}
}
