package audio

import "strings"

// pickDevice returns the index of the device whose name contains match
// (case-insensitive), or -1. If nothing matches, trailing words of match
// are dropped one by one: the wizard saves the full capture name, e.g.
// "PCM2902 Audio Codec Analóg monó", while the same card's playback side is
// "PCM2902 Audio Codec Analóg sztereó". PulseAudio/PipeWire "Monitor of …" sources
// loop back what is being played, so they are only chosen if nothing else
// matches: with a radio codec, the real input is the one we want.
func pickDevice(names []string, match string) int {
	words := strings.Fields(match)
	for n := len(words); n > 0; n-- {
		if i := pickExact(names, strings.Join(words[:n], " ")); i >= 0 {
			return i
		}
	}
	return -1
}

func pickExact(names []string, match string) int {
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
