package rig

import (
	"context"
	"fmt"
	"net"
	"os"
	"os/exec"
	"strconv"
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

// StartDaemon launches rigctld and waits until its port accepts connections.
func StartDaemon(ctx context.Context, cfg DaemonConfig) (*exec.Cmd, string, error) {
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
	cmd.Stdout, cmd.Stderr = os.Stderr, os.Stderr
	if err := cmd.Start(); err != nil {
		return nil, "", fmt.Errorf("rigctld indítása: %w", err)
	}
	addr := fmt.Sprintf("127.0.0.1:%d", cfg.Port)
	deadline := time.Now().Add(10 * time.Second)
	for time.Now().Before(deadline) {
		if c, err := net.DialTimeout("tcp", addr, 300*time.Millisecond); err == nil {
			c.Close()
			return cmd, addr, nil
		}
		time.Sleep(150 * time.Millisecond)
	}
	_ = cmd.Process.Kill()
	return nil, "", fmt.Errorf("rigctld nem válaszol: %s", addr)
}
