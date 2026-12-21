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
	greeterLog  = "/var/lib/noctalia-greeter/greeter.log"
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
	// The greeter needs GPU and input devices; harmless if it already has them.
	_ = r.Run(ctx, "usermod", "-aG", "video,input", user)
	conf := fmt.Sprintf("[terminal]\nvt = 1\n\n[default_session]\ncommand = %q\nuser = %q\n", sessionCommand(ctx), user)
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
	if err := installWatchdog(r, user, prev); err != nil {
		return err
	}
	if prev != "" && prev != "greetd.service" {
		if err := r.Run(ctx, "systemctl", "disable", prev); err != nil {
			return err
		}
	}
	if err := r.Run(ctx, "systemctl", "daemon-reload"); err != nil {
		return err
	}
	return r.Run(ctx, "systemctl", "enable", "--force", "greetd.service")
}

// sessionCommand returns the greetd session command. It always sends the
// greeter's log (including wlroots messages) to a file in the greeter's state
// directory so a failed start can be diagnosed. In a virtual machine it also
// allows wlroots software rendering and avoids hardware cursors, which commonly
// leave a blank screen on virtual GPUs.
func sessionCommand(ctx context.Context) string {
	env := []string{"NOCTALIA_GREETER_LOG=" + greeterLog, "WLR_LOG=info"}
	if exec.CommandContext(ctx, "systemd-detect-virt", "--quiet").Run() == nil {
		env = append(env, "WLR_RENDERER_ALLOW_SOFTWARE=1", "WLR_NO_HARDWARE_CURSORS=1")
	}
	return "env " + strings.Join(env, " ") + " " + sessionBin
}

const (
	watchdogBin  = "/usr/libexec/noctalia-install-watchdog"
	fallbackUnit = "/etc/systemd/system/noctalia-install-fallback.service"
	greetdDrop   = "/etc/systemd/system/greetd.service.d/noctalia-watchdog.conf"
)

// watchdogScript returns a root-run script that gives up on the greeter and
// restores the previous login method if no greeter is running and nobody is
// logged in. With "now" it skips the check (used when greetd hits its restart limit).
func watchdogScript(greeterUser, prevDM string) string {
	return fmt.Sprintf(`#!/bin/sh
# Installed by noctalia-install. Falls back to the previous login if the greeter never came up.
GREETER_USER=%q
PREV_DM=%q
if [ "${1:-}" != "now" ]; then
  pgrep -f 'bin/noctalia-greeter' >/dev/null 2>&1 && exit 0
  loginctl --no-legend list-sessions 2>/dev/null | awk -v u="$GREETER_USER" '$3 != u' | grep -q . && exit 0
fi
logger -t noctalia-install "greeter did not start; falling back to the previous login"
mkdir -p /var/lib/noctalia-install && date > /var/lib/noctalia-install/fell-back
systemctl disable greetd.service
systemctl stop greetd.service
if [ -n "$PREV_DM" ] && [ "$PREV_DM" != "greetd.service" ]; then
  systemctl enable "$PREV_DM"
  systemctl start --no-block "$PREV_DM"
else
  systemctl start --no-block getty@tty1.service
fi
`, greeterUser, prevDM)
}

func installWatchdog(r Runner, greeterUser, prevDM string) error {
	fallbackSvc := "[Unit]\nDescription=Noctalia greeter fallback\n\n[Service]\nType=oneshot\nExecStart=" + watchdogBin + " now\n"
	drop := "[Unit]\nOnFailure=noctalia-install-fallback.service\n\n[Service]\n" +
		"ExecStartPost=-/usr/bin/systemd-run --quiet --on-active=45 --unit=noctalia-install-watchdog " + watchdogBin + "\n"
	fmt.Fprintf(r.Log, "install greeter watchdog (%s, %s, %s)\n", watchdogBin, fallbackUnit, greetdDrop)
	if r.DryRun {
		return nil
	}
	files := []struct {
		path, body string
		mode       os.FileMode
	}{
		{watchdogBin, watchdogScript(greeterUser, prevDM), 0o755},
		{fallbackUnit, fallbackSvc, 0o644},
		{greetdDrop, drop, 0o644},
	}
	for _, f := range files {
		if err := os.MkdirAll(filepath.Dir(f.path), 0o755); err != nil {
			return err
		}
		if err := os.WriteFile(f.path, []byte(f.body), f.mode); err != nil {
			return err
		}
	}
	return nil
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
	if !r.DryRun {
		for _, f := range []string{watchdogBin, fallbackUnit, greetdDrop} {
			_ = os.Remove(f)
		}
		_ = r.Run(ctx, "systemctl", "daemon-reload")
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
