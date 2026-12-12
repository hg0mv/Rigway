//go:build windows

package setup

import (
	"sort"

	"golang.org/x/sys/windows/registry"
)

// Port is a serial port the wizard can offer.
type Port struct {
	Path  string `json:"path"`
	Label string `json:"label"`
}

// SerialPorts lists the COM ports Windows knows about.
func SerialPorts() []Port {
	k, err := registry.OpenKey(registry.LOCAL_MACHINE, `HARDWARE\DEVICEMAP\SERIALCOMM`, registry.QUERY_VALUE)
	if err != nil {
		return nil
	}
	defer k.Close()
	names, err := k.ReadValueNames(0)
	if err != nil {
		return nil
	}
	var ports []Port
	for _, n := range names {
		if v, _, err := k.GetStringValue(n); err == nil {
			ports = append(ports, Port{Path: v, Label: v + " (" + n + ")"})
		}
	}
	sort.Slice(ports, func(i, j int) bool { return ports[i].Path < ports[j].Path })
	return ports
}
