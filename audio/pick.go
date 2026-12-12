package audio

import "strings"

// pickDevice returns the index of the device whose name contains match
// (case-insensitive), or -1. PulseAudio/PipeWire "Monitor of …" sources
// loop back what is being played, so they are only chosen if nothing else
// matches: with a radio codec, the real input is the one we want.
func pickDevice(names []string, match string) int {
	m := strings.ToLower(match)
	monitor := -1
	for i, n := range names {
		l := strings.ToLower(n)
		if !strings.Contains(l, m) {
			continue
		}
		if strings.HasPrefix(l, "monitor of ") {
			if monitor < 0 {
				monitor = i
			}
			continue
		}
		return i
	}
	return monitor
}
