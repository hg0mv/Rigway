package version

import (
	"runtime/debug"
	"testing"
)

func TestFormat(t *testing.T) {
	info := func(kv ...string) *debug.BuildInfo {
		b := &debug.BuildInfo{}
		for i := 0; i < len(kv); i += 2 {
			b.Settings = append(b.Settings, debug.BuildSetting{Key: kv[i], Value: kv[i+1]})
		}
		return b
	}
	const rev = "bbca969f0e1d2c3b4a5968778695a4b3c2d1e0f1"
	for want, b := range map[string]*debug.BuildInfo{
		"0.1.0":                 nil,
		"0.1.0 (bbca969)":       info("vcs.revision", rev, "vcs.modified", "false"),
		"0.1.0 (bbca969-dirty)": info("vcs.revision", rev, "vcs.modified", "true"),
	} {
		if got := format("0.1.0", b); got != want {
			t.Errorf("%q, want %q", got, want)
		}
	}
	if got := format("0.1.0", info("vcs.revision", "abc")); got != "0.1.0 (abc)" {
		t.Errorf("short revision: %q", got)
	}
}
