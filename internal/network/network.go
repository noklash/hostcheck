package network

import (
	"fmt"
	"time"
)

// InterfaceError records an interface that was enumerated but could not be
// observed completely.
type InterfaceError struct {
	Name string
	Err  error
}

type Network struct {
	ObservedAt time.Time
	Interfaces []Interface
	Routes     []Route

	// Errors records per-interface failures. A failure for one interface does
	// not make the rest of the network observation unavailable.
	Errors []InterfaceError
}

// InterfaceError returns the collection error recorded for name, if any.
func (n Network) InterfaceError(name string) error {
	for _, interfaceError := range n.Errors {
		if interfaceError.Name == name {
			return interfaceError.Err
		}
	}

	return nil
}

func ReadNetwork() (Network, error) {
	observedAt := time.Now()

	names, err := EnumerateInterfaces()
	if err != nil {
		return Network{}, fmt.Errorf("enumerate interfaces: %w", err)
	}

	interfaces := make([]Interface, 0, len(names))
	interfaceErrors := make([]InterfaceError, 0)

	for _, name := range names {
		iface, err := ReadInterface(name)
		if err != nil {
			interfaceErrors = append(interfaceErrors, InterfaceError{
				Name: name,
				Err:  fmt.Errorf("read interface: %w", err),
			})
			continue
		}

		addresses, err := ReadAddresses(name)
		if err != nil {
			// The interface itself is usable; preserve it without addresses
			// and record the address failure.
			interfaceErrors = append(interfaceErrors, InterfaceError{
				Name: name,
				Err:  fmt.Errorf("read addresses: %w", err),
			})
		} else {
			iface.Addresses = addresses
		}

		interfaces = append(interfaces, iface)
	}

	routes, err := ReadRoutes()
	if err != nil {
		return Network{}, fmt.Errorf("read routes: %w", err)
	}

	return Network{
		ObservedAt: observedAt,
		Interfaces: interfaces,
		Routes:     routes,
		Errors:     interfaceErrors,
	}, nil
}
