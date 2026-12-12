//go:build !windows

package setup

import (
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
)

// Port is a serial port the wizard can offer.
type Port struct {
	Path  string `json:"path"`
	Label string `json:"label"`
}

// SerialPorts lists likely radio serial ports. On Linux the stable
// /dev/serial/by-id names come first: they tell which chip and interface
// it is (an FT-891 shows a CP2105 with if00 = Enhanced/CAT, if01 = Standard).
func SerialPorts() []Port {
	var ports []Port
	seen := map[string]bool{}
	add := func(path, label string) {
		if !seen[path] {
			seen[path] = true
			ports = append(ports, Port{Path: path, Label: label})
		}
	}
	if runtime.GOOS == "linux" {
		byID, _ := filepath.Glob("/dev/serial/by-id/*")
		sort.Strings(byID)
		for _, p := range byID {
			target, err := filepath.EvalSymlinks(p)
			label := filepath.Base(p)
			if err == nil {
				label += " → " + target
				seen[target] = true // the by-id name is preferred over ttyUSBn
			}
			add(p, label)
		}
	}
	patterns := []string{"/dev/ttyUSB*", "/dev/ttyACM*"}
	if runtime.GOOS == "darwin" {
		patterns = []string{"/dev/cu.*"}
	}
	for _, pat := range patterns {
		m, _ := filepath.Glob(pat)
		sort.Strings(m)
		for _, p := range m {
			if strings.Contains(p, "Bluetooth") {
				continue
			}
			if _, err := os.Stat(p); err == nil {
				add(p, p)
			}
		}
	}
	return ports
}
