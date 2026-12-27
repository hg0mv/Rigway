package audio

import (
	"regexp"
	"strings"
)

// pickDevice returns the index of the device whose name contains match
// (case-insensitive), or -1. If nothing matches, trailing words of match
// are dropped one by one: the wizard saves the full capture name, e.g.
// "PCM2902 Audio Codec Analóg monó", while the same card's playback side is
// "PCM2902 Audio Codec Analóg sztereó". PulseAudio/PipeWire "Monitor of …" sources
// loop back what is being played, so they are only chosen if nothing else
// matches: with a radio codec, the real input is the one we want.
//
// Windows names the two sides by their use first, "Microphone (USB Audio
// CODEC )" and "Speakers (USB Audio CODEC )": such a match is made by the
// card's name in the parentheses alone, so that no other card is taken.
func pickDevice(names []string, match string) int {
	if i := pickExact(names, match); i >= 0 {
		return i
	}
	if want := card(match); want != "" {
		// Windows numbers a card that was plugged in elsewhere ("2- ").
		for _, same := range []func(string) string{strings.ToLower, unnumbered} {
			for i, n := range names {
				if got := card(n); got != "" && same(got) == same(want) {
					return i
				}
			}
		}
		return -1
	}
	words := strings.Fields(match)
	for n := len(words); n > 0; n-- {
		if i := pickExact(names, strings.Join(words[:n], " ")); i >= 0 {
			return i
		}
	}
	return -1
}

// card is the name in the parentheses of a Windows device name, or "".
func card(name string) string {
	open := strings.Index(name, "(")
	if open < 0 || !strings.HasSuffix(name, ")") {
		return ""
	}
	return strings.TrimSpace(name[open+1 : len(name)-1])
}

var number = regexp.MustCompile(`^\d+- *`)

func unnumbered(card string) string { return strings.ToLower(number.ReplaceAllString(card, "")) }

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
