package remote

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

// The phone page computes the same values in JavaScript (web/pairing.test.js
// reads the same file).
func TestVectors(t *testing.T) {
	raw, err := os.ReadFile("testdata/mac.json")
	if err != nil {
		t.Fatal(err)
	}
	var v struct{ Secret, Station, Offer, OfferMAC, Answer, AnswerMAC string }
	if err := json.Unmarshal(raw, &v); err != nil {
		t.Fatal(err)
	}
	if got := Station(v.Secret); got != v.Station || len(got) != 22 {
		t.Errorf("Station = %q", got)
	}
	if got := OfferMAC(v.Secret, v.Offer); got != v.OfferMAC {
		t.Errorf("OfferMAC = %q", got)
	}
	if got := AnswerMAC(v.Secret, v.OfferMAC, v.Answer); got != v.AnswerMAC {
		t.Errorf("AnswerMAC = %q", got)
	}
}

func TestNewSecret(t *testing.T) {
	a, b := NewSecret(), NewSecret()
	if a == b || len(a) != 43 {
		t.Errorf("secrets %q, %q", a, b)
	}
}

func TestSettingsFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "sub", "remote.json")
	s, err := Load(path)
	if err != nil || s.Enabled || s.Secret != "" || s.Server != DefaultServer || s.STUN != DefaultSTUN {
		t.Fatalf("without a file: %+v, %v", s, err)
	}
	s.Enabled, s.Secret, s.TURN = true, NewSecret(), "turn:relay.example:3478"
	if err := s.Save(path); err != nil {
		t.Fatal(err)
	}
	if fi, err := os.Stat(path); err != nil || fi.Mode().Perm() != 0o600 {
		t.Errorf("mode: %v %v", fi.Mode(), err)
	}
	if got, err := Load(path); err != nil || got != s {
		t.Errorf("read back %+v, %v", got, err)
	}
}
