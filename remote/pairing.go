// Package remote lets a paired phone reach Rigway over the internet: a
// signalling script passes one offer and one answer, and WebRTC connects the
// two directly.
package remote

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
)

const (
	DefaultServer = "https://hg0mv.hu/rigway"
	DefaultSTUN   = "stun:stun.l.google.com:19302"
)

// Settings is remote.json.
type Settings struct {
	Enabled  bool   `json:"enabled"`
	Secret   string `json:"secret,omitempty"`
	Server   string `json:"server"`
	STUN     string `json:"stun"`
	TURN     string `json:"turn,omitempty"`
	TURNUser string `json:"turnUser,omitempty"`
	TURNPass string `json:"turnPass,omitempty"`
}

// Load reads the settings; without a file remote access is off.
func Load(path string) (Settings, error) {
	var s Settings
	raw, err := os.ReadFile(path)
	if err == nil {
		err = json.Unmarshal(raw, &s)
	} else if errors.Is(err, fs.ErrNotExist) {
		err = nil
	}
	if s.Server == "" {
		s.Server = DefaultServer
	}
	if s.STUN == "" {
		s.STUN = DefaultSTUN
	}
	return s, err
}

// Save writes the file for its owner only: it holds the pairing secret.
func (s Settings) Save(path string) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}
	raw, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return err
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, raw, 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}

var b64 = base64.RawURLEncoding

// NewSecret makes a pairing secret: 32 random bytes.
func NewSecret() string {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		panic(err) // no randomness, no pairing
	}
	return b64.EncodeToString(b)
}

func mac(key []byte, text string) []byte {
	m := hmac.New(sha256.New, key)
	m.Write([]byte(text))
	return m.Sum(nil)
}

func raw(secret string) []byte {
	b, _ := b64.DecodeString(secret)
	return b
}

// Station is the name under which the signalling server keeps messages. It
// does not give the secret away.
func Station(secret string) string {
	return b64.EncodeToString(mac(raw(secret), "rigway-station-v1")[:16])
}

func signed(secret, text string) string {
	return b64.EncodeToString(mac(mac(raw(secret), "rigway-signal-v1"), text))
}

// OfferMAC proves that an offer, with its certificate fingerprint, comes from
// a paired phone.
func OfferMAC(secret, sdp string) string { return signed(secret, "offer\n1\n"+sdp) }

// AnswerMAC proves that an answer comes from Rigway and belongs to that offer.
func AnswerMAC(secret, offerMAC, sdp string) string {
	return signed(secret, "answer\n1\n"+offerMAC+"\n"+sdp)
}
