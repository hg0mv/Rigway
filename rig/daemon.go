package rig

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"net"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"time"
)

// DaemonConfig describes how to start a private rigctld for the radio.
type DaemonConfig struct {
	Binary  string // path to rigctld, default "rigctld"
	Model   int    // Hamlib model number (1 = dummy)
	Device  string // serial device, e.g. /dev/ttyUSB0
	Speed   int    // serial speed, 0 = Hamlib default
	PTTType string // e.g. RIG, DTR, RTS
	Port    int    // internal TCP port
}

// Daemon is a running rigctld.
type Daemon struct {
	cmd  *exec.Cmd
	done chan struct{}
	Addr string
}

// Stop kills rigctld and waits for it to exit, which frees the serial port.
func (d *Daemon) Stop() {
	_ = d.cmd.Process.Kill()
	<-d.done
}

// tail keeps the last bytes written to it, for error messages.
type tail struct{ b []byte }

func (t *tail) Write(p []byte) (int, error) {
	t.b = append(t.b, p...)
	if len(t.b) > 2048 {
		t.b = t.b[len(t.b)-2048:]
	}
	return len(p), nil
}

// StartDaemon launches rigctld and waits until its port accepts
// connections. If rigctld exits first (wrong port, busy device), the error
// carries the end of its output.
func StartDaemon(ctx context.Context, cfg DaemonConfig) (*Daemon, error) {
	bin := cfg.Binary
	if bin == "" {
		bin = "rigctld"
	}
	args := []string{"-m", strconv.Itoa(cfg.Model), "-T", "127.0.0.1", "-t", strconv.Itoa(cfg.Port)}
	if cfg.Device != "" {
		args = append(args, "-r", cfg.Device)
	}
	if cfg.Speed > 0 {
		args = append(args, "-s", strconv.Itoa(cfg.Speed))
	}
	if cfg.PTTType != "" {
		args = append(args, "-P", cfg.PTTType)
	}
	cmd := exec.CommandContext(ctx, bin, args...)
	out := &tail{}
	cmd.Stdout = io.MultiWriter(os.Stderr, out)
	cmd.Stderr = cmd.Stdout
	if err := cmd.Start(); err != nil {
		return nil, fmt.Errorf("rigctld indítása: %w", err)
	}
	d := &Daemon{cmd: cmd, done: make(chan struct{}), Addr: fmt.Sprintf("127.0.0.1:%d", cfg.Port)}
	go func() { _ = cmd.Wait(); close(d.done) }()

	deadline := time.Now().Add(10 * time.Second)
	for time.Now().Before(deadline) {
		select {
		case <-d.done:
			msg := strings.TrimSpace(string(bytes.ToValidUTF8(out.b, nil)))
			if i := strings.LastIndex(msg, "\n"); i >= 0 {
				msg = msg[i+1:]
			}
			if msg == "" {
				msg = "a rigctld kilépett"
			}
			return nil, fmt.Errorf("rigctld: %s", msg)
		default:
		}
		if c, err := net.DialTimeout("tcp", d.Addr, 300*time.Millisecond); err == nil {
			c.Close()
			return d, nil
		}
		time.Sleep(150 * time.Millisecond)
	}
	d.Stop()
	return nil, fmt.Errorf("rigctld nem válaszol: %s", d.Addr)
}
