package rig

import (
	"context"
	"time"
)

// StartDaemonRetrying is StartDaemon tried again every delay until it works:
// the radio may be switched off or its port still busy. It returns nil when
// ctx ends first. report gets each failure that differs from the previous
// one, so a radio left unplugged does not fill the log.
func StartDaemonRetrying(ctx context.Context, cfg DaemonConfig, delay time.Duration, report func(error)) *Daemon {
	last := ""
	for ctx.Err() == nil {
		d, err := StartDaemon(ctx, cfg)
		if err == nil {
			return d
		}
		if ctx.Err() != nil {
			break
		}
		if msg := err.Error(); msg != last {
			last = msg
			report(err)
		}
		select {
		case <-ctx.Done():
		case <-time.After(delay):
		}
	}
	return nil
}
