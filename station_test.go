package main

import (
	"context"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"sync/atomic"
	"testing"
	"time"

	"github.com/hg0mv/Rigway/audio"
	"github.com/hg0mv/Rigway/config"
	"github.com/hg0mv/Rigway/hub"
)

// A page opened while the radio is being retried listens to a placeholder.
// Its event stream must end once the radio is up, so that it reconnects.
func TestPageOpenDuringRetryReconnects(t *testing.T) {
	real, err := exec.LookPath("rigctld")
	if err != nil {
		t.Skip("rigctld nincs telepítve")
	}
	dir := t.TempDir()
	ready := filepath.Join(dir, "ready")
	script := filepath.Join(dir, "rigctld")
	body := "#!/bin/sh\n[ -e " + ready + " ] || { echo 'port foglalt'; exit 1; }\nexec " + real + " \"$@\"\n"
	if err := os.WriteFile(script, []byte(body), 0o700); err != nil {
		t.Fatal(err)
	}
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	port := l.Addr().(*net.TCPAddr).Port
	l.Close()

	current := &handlerSlot{}
	current.Store(http.NotFoundHandler())
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		current.Load().ServeHTTP(w, r)
	}))
	defer srv.Close()
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	o := options{rigctl: script, intPort: port, catAddr: "127.0.0.1:0", poll: 50 * time.Millisecond, configPath: filepath.Join(dir, "config.json")}
	go func() {
		station(ctx, o, config.Station{Model: 1}, current, new(atomic.Pointer[hub.Hub]), new(atomic.Pointer[audio.Engine]), make(chan config.Station, 1))
		close(done)
	}()
	defer func() { cancel(); <-done }()

	time.Sleep(500 * time.Millisecond) // the first attempt has failed
	resp, err := http.Get(srv.URL + "/api/events?id=a")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	ended := make(chan struct{})
	go func() { _, _ = io.Copy(io.Discard, resp.Body); close(ended) }()
	if err := os.WriteFile(ready, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	select {
	case <-ended:
	case <-time.After(10 * time.Second):
		t.Fatal("a folyam a régi, helyettesítő központon maradt")
	}
}
