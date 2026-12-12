// Package config stores the station settings chosen in the setup wizard.
package config

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
)

// Station describes the radio and its sound card.
type Station struct {
	Model       int    `json:"model"`       // Hamlib model number; 0 = not configured
	Device      string `json:"device"`      // serial port
	Speed       int    `json:"speed"`       // serial speed, 0 = Hamlib default
	PTTType     string `json:"pttType"`     // RIG, DTR, RTS, NONE
	AudioDevice string `json:"audioDevice"` // part of the sound card name, "test", or ""
}

// Configured reports whether a radio has been chosen.
func (s Station) Configured() bool { return s.Model > 0 }

var validPTT = map[string]bool{"": true, "RIG": true, "DTR": true, "RTS": true, "NONE": true}

// Validate checks the values a browser may send.
func (s Station) Validate() error {
	if s.Model < 1 || s.Model > 1_000_000 {
		return errors.New("érvénytelen rádiómodell")
	}
	if s.Model != 1 && s.Model != 2 && s.Device == "" { // dummy and NET rigctl need no port
		return errors.New("add meg a soros portot")
	}
	if s.Speed < 0 || s.Speed > 1_000_000 {
		return errors.New("érvénytelen sebesség")
	}
	if !validPTT[s.PTTType] {
		return errors.New("érvénytelen PTT-mód")
	}
	if len(s.Device) > 256 || len(s.AudioDevice) > 256 {
		return errors.New("túl hosszú név")
	}
	return nil
}

// DefaultPath is ~/.config/rigway/config.json (or the OS equivalent).
func DefaultPath() string {
	if d, err := os.UserConfigDir(); err == nil {
		return filepath.Join(d, "rigway", "config.json")
	}
	return "rigway.json"
}

// Load reads the file; a missing file gives an empty Station.
func Load(path string) (Station, error) {
	var s Station
	b, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return s, nil
	}
	if err != nil {
		return s, err
	}
	if err := json.Unmarshal(b, &s); err != nil {
		return s, fmt.Errorf("%s: %w", path, err)
	}
	return s, nil
}

// Save writes the file atomically.
func Save(path string, s Station) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}
	b, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return err
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, append(b, '\n'), 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}
