package main

import (
	"context"
	"flag"
	"fmt"
	"os"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/lmaule/noctalia-suite/internal/backend"
	"github.com/lmaule/noctalia-suite/internal/distro"
	"github.com/lmaule/noctalia-suite/internal/tui"
)

func main() {
	dry := flag.Bool("dry-run", false, "print commands without running them")
	rollback := flag.Bool("rollback", false, "restore the previous display manager")
	flag.Parse()

	if os.Geteuid() != 0 && !*dry {
		fmt.Fprintln(os.Stderr, "noctalia-install must run as root (use sudo), or pass --dry-run")
		os.Exit(1)
	}
	if *rollback {
		r := backend.Runner{DryRun: *dry, Log: os.Stdout}
		if err := backend.RollbackGreeter(context.Background(), r); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		return
	}
	info, _ := distro.Detect()
	if _, err := tea.NewProgram(tui.New(info, *dry), tea.WithAltScreen()).Run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
