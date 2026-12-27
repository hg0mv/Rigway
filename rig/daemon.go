package rig

import (
	"bytes"
	"context"
	"fmt"
	"github.com/hg0mv/Rigway/msg"
	"io"
	"log"
	"net"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"sync/atomic"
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
	// OnRestart, if set, runs after rigctld has been started again.
	OnRestart func()

	quiet *atomic.Bool // set while retrying a failing start
}

// Daemon is a rigctld that is started again whenever it exits on its own.
type Daemon struct {
	cancel context.CancelFunc
	done   chan struct{} // closed when the supervisor and rigctld are gone
	Addr   string
}

// process is one run of rigctld.
type process struct {
	cmd  *exec.Cmd
	done chan struct{}
}

// Stop kills rigctld and waits for it to exit, which frees the serial port.
func (d *Daemon) Stop() {
	d.cancel()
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

// muted drops what is written while quiet is set; nil means never.
type muted struct {
	w     io.Writer
	quiet *atomic.Bool
}

func (m *muted) Write(p []byte) (int, error) {
	if m.quiet == nil || !m.quiet.Load() {
		return m.w.Write(p)
	}
	return len(p), nil
}

// restartDelay is the pause before each attempt to start rigctld again.
const restartDelay = time.Second

// StartDaemon launches rigctld and keeps it running until Stop or the end
// of ctx. An error means the first start failed; nothing is retried then.
func StartDaemon(ctx context.Context, cfg DaemonConfig) (*Daemon, error) {
	ctx, cancel := context.WithCancel(ctx)
	p, err := startProcess(ctx, cfg)
	if err != nil {
		cancel()
		return nil, err
	}
	d := &Daemon{cancel: cancel, done: make(chan struct{}), Addr: cfg.addr()}
	go d.supervise(ctx, cfg, p)
	return d, nil
}

// supervise replaces rigctld each time it exits.
func (d *Daemon) supervise(ctx context.Context, cfg DaemonConfig, p *process) {
	defer close(d.done)
	for {
		<-p.done
		if ctx.Err() != nil {
			return
		}
		log.Printf("rigctld stopped unexpectedly (%v), restarting", p.cmd.ProcessState)
		for p = nil; p == nil; {
			select {
			case <-ctx.Done():
				return
			case <-time.After(restartDelay):
			}
			var err error
			if p, err = startProcess(ctx, cfg); err != nil && ctx.Err() == nil {
				log.Printf("radio: %v", err)
			}
		}
		log.Printf("rigctld restarted")
		if cfg.OnRestart != nil {
			cfg.OnRestart()
		}
	}
}

func (cfg DaemonConfig) addr() string { return fmt.Sprintf("127.0.0.1:%d", cfg.Port) }

// startProcess launches rigctld and waits until its port accepts
// connections. If rigctld exits first (wrong port, busy device), the error
// carries the end of its output.
func startProcess(ctx context.Context, cfg DaemonConfig) (*process, error) {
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
	cmd.Stdout = io.MultiWriter(&muted{os.Stderr, cfg.quiet}, out)
	cmd.Stderr = cmd.Stdout
	if err := cmd.Start(); err != nil {
		return nil, msg.Wrap("rig.start_failed", err)
	}
	p := &process{cmd: cmd, done: make(chan struct{})}
	go func() { _ = cmd.Wait(); close(p.done) }()

	deadline := time.Now().Add(10 * time.Second)
	for time.Now().Before(deadline) {
		select {
		case <-p.done:
			line := strings.TrimSpace(string(bytes.ToValidUTF8(out.b, nil)))
			if i := strings.LastIndex(line, "\n"); i >= 0 {
				line = line[i+1:]
			}
			if line == "" {
				return nil, msg.New("rig.exited")
			}
			return nil, msg.New("rig.failed", "detail", line)
		default:
		}
		if c, err := net.DialTimeout("tcp", cfg.addr(), 300*time.Millisecond); err == nil {
			warmUp(c)
			c.Close()
			return p, nil
		}
		time.Sleep(150 * time.Millisecond)
	}
	_ = cmd.Process.Kill()
	<-p.done
	return nil, msg.New("rig.no_answer", "addr", cfg.addr())
}

// warmUp waits for one answer. Hamlib's rigctld may drop connections that
// arrive together before it has given its first. A radio that is off answers
// with an error or not at all; neither stops the start.
func warmUp(c net.Conn) {
	_ = c.SetDeadline(time.Now().Add(3 * time.Second))
	if _, err := io.WriteString(c, "f\n"); err == nil {
		_, _ = c.Read(make([]byte, 64))
	}
}
