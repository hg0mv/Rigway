// Package setup discovers what the setup wizard offers: Hamlib radio
// models, serial ports and their speeds.
package setup

import (
	"bufio"
	"bytes"
	"context"
	"os/exec"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"
)

// Rig is one entry of `rigctl -l`.
type Rig struct {
	Model  int    `json:"model"`
	Mfg    string `json:"mfg"`
	Name   string `json:"name"`
	Status string `json:"status"`
}

var rigLine = regexp.MustCompile(`^\s*(\d+)\s{2,}(.+?)\s{2,}(.+?)\s{2,}\S+\s{2,}(\S+)`)

// ParseRigList parses the output of `rigctl -l`.
func ParseRigList(out []byte) []Rig {
	var rigs []Rig
	sc := bufio.NewScanner(bytes.NewReader(out))
	for sc.Scan() {
		m := rigLine.FindStringSubmatch(sc.Text())
		if m == nil {
			continue
		}
		n, _ := strconv.Atoi(m[1])
		rigs = append(rigs, Rig{Model: n, Mfg: strings.TrimSpace(m[2]), Name: strings.TrimSpace(m[3]), Status: m[4]})
	}
	return rigs
}

var (
	rigsOnce sync.Once
	rigs     []Rig
	rigsErr  error
)

// Rigs returns the radios Hamlib supports (cached).
func Rigs(rigctl string) ([]Rig, error) {
	rigsOnce.Do(func() {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		out, err := exec.CommandContext(ctx, rigctl, "-l").Output()
		rigs, rigsErr = ParseRigList(out), err
		if len(rigs) > 0 {
			rigsErr = nil
		}
	})
	return rigs, rigsErr
}

// Caps are the serial settings Hamlib knows for a model.
type Caps struct {
	MinSpeed int `json:"minSpeed"`
	MaxSpeed int `json:"maxSpeed"`
}

var speedLine = regexp.MustCompile(`Serial speed:\s*(\d+)\.\.(\d+)`)

// ParseCaps reads the speed range from `rigctl -m N -u`.
func ParseCaps(out []byte) Caps {
	var c Caps
	if m := speedLine.FindSubmatch(out); m != nil {
		c.MinSpeed, _ = strconv.Atoi(string(m[1]))
		c.MaxSpeed, _ = strconv.Atoi(string(m[2]))
	}
	return c
}

// RigCaps asks Hamlib for a model's capabilities.
func RigCaps(rigctl string, model int) Caps {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	out, _ := exec.CommandContext(ctx, rigctl, "-m", strconv.Itoa(model), "-u").Output()
	return ParseCaps(out)
}
