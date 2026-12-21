// Package backend installs packages for a distro family.
package backend

import (
	"context"
	"fmt"
	"io"
	"os"
	"os/exec"
	"strconv"
	"strings"

	"github.com/lmaule/noctalia-suite/internal/distro"
)

// Component identifiers.
const (
	Noctalia = "noctalia"
	Umbriel  = "umbriel"
	Luciole  = "luciole"
	Greeter  = "noctalia-greeter"
)

// Terminals the user can pick.
var Terminals = []string{"ghostty", "kitty", "alacritty"}

// Runner executes commands, or just logs them in dry-run mode.
type Runner struct {
	DryRun bool
	Log    io.Writer
}

// Run executes a command and streams output to the log.
func (r Runner) Run(ctx context.Context, name string, args ...string) error {
	fmt.Fprintf(r.Log, "$ %s %s\n", name, strings.Join(args, " "))
	if r.DryRun {
		return nil
	}
	cmd := exec.CommandContext(ctx, name, args...)
	cmd.Stdout, cmd.Stderr = r.Log, r.Log
	cmd.Env = append(os.Environ(), "LC_ALL=C")
	return cmd.Run()
}

// Backend is a package-manager implementation.
type Backend interface {
	Name() string
	// Prepare refreshes metadata and enables any extra repo needed.
	Prepare(ctx context.Context) error
	Install(ctx context.Context, pkgs ...string) error
}

// For returns the backend for a detected distro.
func For(info distro.Info, r Runner) (Backend, error) {
	switch info.Family {
	case distro.Arch:
		return &pacman{r}, nil
	case distro.Fedora:
		// noctalia is in Fedora's own repos from Fedora 44; Terra only ships noctalia-nightly.
		if v, err := strconv.Atoi(info.VersionID); err != nil || v < 44 {
			return nil, fmt.Errorf("Fedora 44 or newer is required (found %q): noctalia is not in Fedora's official repos before 44", info.VersionID)
		}
		return &dnf{r}, nil
	}
	return nil, fmt.Errorf("unsupported distribution %q: only Arch and Fedora (and derivatives) are supported", info.ID)
}

type pacman struct{ r Runner }

func (p *pacman) Name() string { return "pacman (official repos)" }
func (p *pacman) Prepare(ctx context.Context) error {
	return p.r.Run(ctx, "pacman", "-Sy", "--noconfirm")
}
func (p *pacman) Install(ctx context.Context, pkgs ...string) error {
	return p.r.Run(ctx, "pacman", append([]string{"-S", "--needed", "--noconfirm"}, pkgs...)...)
}

type dnf struct{ r Runner }

func (d *dnf) Name() string { return "dnf (Fedora + Terra)" }

// Prepare adds the Terra repo (provides luciole, umbriel, noctalia-greeter, ghostty).
func (d *dnf) Prepare(ctx context.Context) error {
	return d.r.Run(ctx, "dnf", "install", "-y", "--nogpgcheck",
		"--repofrompath", "terra,https://repos.fyralabs.com/terra$releasever",
		"terra-release")
}
func (d *dnf) Install(ctx context.Context, pkgs ...string) error {
	return d.r.Run(ctx, "dnf", append([]string{"install", "-y"}, pkgs...)...)
}
