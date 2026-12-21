package backend

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

const (
	stateDir  = "/var/lib/noctalia-install"
	dmLink    = "/etc/systemd/system/display-manager.service"
	greeterSv = "noctalia-greeter.service"
)

// EnableGreeter records the current display manager and switches to the greeter.
func EnableGreeter(ctx context.Context, r Runner) error {
	if prev, err := os.Readlink(dmLink); err == nil && !r.DryRun {
		if err := os.MkdirAll(stateDir, 0o755); err != nil {
			return err
		}
		if err := os.WriteFile(filepath.Join(stateDir, "previous-dm"), []byte(prev), 0o644); err != nil {
			return err
		}
	}
	return r.Run(ctx, "systemctl", "enable", "--force", greeterSv)
}

// RollbackGreeter restores the display manager saved by EnableGreeter.
func RollbackGreeter(ctx context.Context, r Runner) error {
	b, err := os.ReadFile(filepath.Join(stateDir, "previous-dm"))
	if err != nil {
		return fmt.Errorf("no saved display manager found: %w", err)
	}
	unit := filepath.Base(strings.TrimSpace(string(b)))
	if err := r.Run(ctx, "systemctl", "disable", greeterSv); err != nil {
		return err
	}
	return r.Run(ctx, "systemctl", "enable", "--force", unit)
}
