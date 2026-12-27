// Package update says when a newer Rigway is out. It only tells: nothing is
// downloaded or installed, and until it is turned on nothing is asked.
package update

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/hg0mv/Rigway/msg"
)

const (
	latest   = "https://api.github.com/repos/hg0mv/Rigway/releases/latest"
	releases = "https://github.com/hg0mv/Rigway/releases/tag/v"
	every    = 24 * time.Hour
)

// State is what the interface shows. Version and URL are empty unless a newer
// release is known.
type State struct {
	Enabled  bool         `json:"enabled"`
	Checking bool         `json:"checking"` // GitHub is being asked just now
	Version  string       `json:"version"`
	URL      string       `json:"url"`
	Error    *msg.Message `json:"error"`
}

// Checker keeps the answer of the last look.
type Checker struct {
	URL    string // of the latest release; changed by tests
	Client *http.Client

	path, current string

	mu     sync.Mutex
	state  State
	set    int // raised by every Set; a late answer of an earlier one is dropped
	logged string
}

type settings struct {
	Enabled bool `json:"enabled"`
}

// New reads the setting kept at path; current is the running release.
func New(path, current string) *Checker {
	c := &Checker{URL: latest, Client: &http.Client{Timeout: 10 * time.Second}, path: path, current: current}
	var s settings
	raw, err := os.ReadFile(path)
	if err == nil {
		err = json.Unmarshal(raw, &s)
	}
	if err != nil && !os.IsNotExist(err) {
		log.Printf("update check settings: %v (the check is off)", err)
		return c
	}
	c.state.Enabled = s.Enabled
	return c
}

// Run looks at the start and once a day, while turned on.
func (c *Checker) Run(ctx context.Context) {
	t := time.NewTicker(every)
	defer t.Stop()
	for {
		c.check(ctx)
		select {
		case <-ctx.Done():
			return
		case <-t.C:
		}
	}
}

// Set turns the check on or off and keeps that. Turned on, it looks at once,
// without making the caller wait.
func (c *Checker) Set(enabled bool) error {
	raw, err := json.Marshal(settings{enabled})
	if err != nil {
		return err
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if err := os.WriteFile(c.path, raw, 0o600); err != nil {
		return err
	}
	c.set++
	c.state.Enabled, c.state.Checking, c.state.Error = enabled, enabled, nil
	if !enabled {
		c.state.Version, c.state.URL = "", ""
		return nil
	}
	go c.check(context.Background())
	return nil
}

// State is what is known just now.
func (c *Checker) State() State {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.state
}

// check looks once, if turned on.
func (c *Checker) check(ctx context.Context) {
	c.mu.Lock()
	on, set := c.state.Enabled, c.set
	c.state.Checking = on
	c.mu.Unlock()
	if !on {
		return
	}
	version, err := c.ask(ctx)
	c.mu.Lock()
	defer c.mu.Unlock()
	if set != c.set || ctx.Err() != nil {
		return
	}
	c.state.Checking = false
	if err != nil {
		c.state.Error = msg.Wrap("update.failed", err) // what was known stays
		return
	}
	c.state.Error, c.state.Version, c.state.URL = nil, version, ""
	if version == "" {
		return
	}
	c.state.URL = releases + version
	if version != c.logged {
		c.logged = version
		log.Printf("Rigway %s is out: %s", version, c.state.URL)
	}
}

// ask gives the version of the latest release if it is newer, else "".
func (c *Checker) ask(ctx context.Context) (string, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.URL, nil)
	if err != nil {
		return "", err
	}
	req.Header.Set("User-Agent", "Rigway") // nothing about the user
	resp, err := c.Client.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("HTTP %d", resp.StatusCode)
	}
	var r struct {
		Tag        string `json:"tag_name"`
		Draft      bool   `json:"draft"`
		Prerelease bool   `json:"prerelease"`
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, 1<<20)).Decode(&r); err != nil {
		return "", fmt.Errorf("not a release: %w", err)
	}
	if r.Draft || r.Prerelease {
		return "", nil
	}
	if v, ok := newer(r.Tag, c.current); ok {
		return v, nil
	}
	return "", nil
}

var tagForm = regexp.MustCompile(`^v\d{1,6}\.\d{1,6}\.\d{1,6}$`)

// newer says whether the release tag is past current, and gives its version.
func newer(tag, current string) (string, bool) {
	if !tagForm.MatchString(tag) {
		return "", false
	}
	v := strings.TrimPrefix(tag, "v")
	a, b := strings.Split(v, "."), strings.Split(current, ".")
	for i := range a {
		x, _ := strconv.Atoi(a[i])
		y := 0
		if i < len(b) {
			y, _ = strconv.Atoi(b[i])
		}
		if x != y {
			return v, x > y
		}
	}
	return v, false
}
