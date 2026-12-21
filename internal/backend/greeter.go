package backend

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// Noctalia Greeter is a greetd greeter: there is no noctalia-greeter.service.
// Steps follow docs/user/installation.md in noctalia-dev/noctalia-greeter.
const (
	stateDir    = "/var/lib/noctalia-install"
	dmLink      = "/etc/systemd/system/display-manager.service"
	greetdConf  = "/etc/greetd/config.toml"
	sessionBin  = "/usr/bin/noctalia-greeter-session"
	setupHelper = "noctalia-greeter-apply-appearance"
)

func greeterUser() string {
	if exec.Command("id", "greetd").Run() == nil { // Fedora ships a greetd user
		return "greetd"
	}
	return "greeter" // Arch: the user is created below if missing
}

// EnableGreeter points greetd at noctalia-greeter-session and makes greetd the
// display manager from the next boot. The old display manager is only disabled
// (not stopped) so the running session survives until reboot.
func EnableGreeter(ctx context.Context, r Runner) error {
	user := greeterUser()
	prev := ""
	if t, err := filepath.EvalSymlinks(dmLink); err == nil {
		prev = filepath.Base(t)
	}
	if !r.DryRun {
		if err := os.MkdirAll(stateDir, 0o755); err != nil {
			return err
		}
		if err := os.WriteFile(filepath.Join(stateDir, "previous-dm"), []byte(prev), 0o644); err != nil {
			return err
		}
		if b, err := os.ReadFile(greetdConf); err == nil {
			if err := os.WriteFile(filepath.Join(stateDir, "greetd-config.toml.bak"), b, 0o644); err != nil {
				return err
			}
		}
	}
	if user == "greeter" {
		_ = r.Run(ctx, "useradd", "-r", "-s", "/usr/bin/nologin", "-d", "/var/lib/noctalia-greeter", "greeter")
	}
	conf := fmt.Sprintf("[terminal]\nvt = 1\n\n[default_session]\ncommand = %q\nuser = %q\n", sessionBin, user)
	fmt.Fprintf(r.Log, "write %s\n%s", greetdConf, conf)
	if !r.DryRun {
		if err := os.MkdirAll(filepath.Dir(greetdConf), 0o755); err != nil {
			return err
		}
		if err := os.WriteFile(greetdConf, []byte(conf), 0o644); err != nil {
			return err
		}
	}
	if err := r.Run(ctx, "systemd-tmpfiles", "--create", "noctalia-greeter.conf"); err != nil {
		return err
	}
	if err := r.Run(ctx, "env", "GREETER_USER="+user, setupHelper, "--setup-system"); err != nil {
		return err
	}
	if prev != "" && prev != "greetd.service" {
		if err := r.Run(ctx, "systemctl", "disable", prev); err != nil {
			return err
		}
	}
	return r.Run(ctx, "systemctl", "enable", "--force", "greetd.service")
}

// RollbackGreeter restores the display manager and greetd config saved by EnableGreeter.
func RollbackGreeter(ctx context.Context, r Runner) error {
	b, err := os.ReadFile(filepath.Join(stateDir, "previous-dm"))
	if err != nil {
		return fmt.Errorf("no saved display manager found: %w", err)
	}
	prev := strings.TrimSpace(string(b))
	if err := r.Run(ctx, "systemctl", "disable", "greetd.service"); err != nil {
		return err
	}
	if old, err := os.ReadFile(filepath.Join(stateDir, "greetd-config.toml.bak")); err == nil && !r.DryRun {
		if err := os.WriteFile(greetdConf, old, 0o644); err != nil {
			return err
		}
	}
	if prev == "" {
		return nil
	}
	return r.Run(ctx, "systemctl", "enable", "--force", prev)
}
