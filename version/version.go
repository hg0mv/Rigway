// Package version says which Rigway this is.
package version

import "runtime/debug"

// Number is the release; change it when making one.
const Number = "0.1.0"

// String is the release with the commit it was built from, as far as the Go
// tool recorded one: "0.1.0 (bbca969)", with "-dirty" for uncommitted changes.
func String() string {
	info, _ := debug.ReadBuildInfo()
	return format(Number, info)
}

func format(number string, info *debug.BuildInfo) string {
	if info == nil {
		return number
	}
	rev, dirty := "", ""
	for _, s := range info.Settings {
		switch s.Key {
		case "vcs.revision":
			rev = s.Value[:min(len(s.Value), 7)]
		case "vcs.modified":
			if s.Value == "true" {
				dirty = "-dirty"
			}
		}
	}
	if rev == "" {
		return number
	}
	return number + " (" + rev + dirty + ")"
}
