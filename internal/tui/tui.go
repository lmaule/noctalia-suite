// Package tui is the full-screen installer interface.
package tui

import (
	"bytes"
	"context"
	"fmt"
	"strings"

	"github.com/charmbracelet/bubbles/spinner"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/lmaule/noctalia-suite/internal/backend"
	"github.com/lmaule/noctalia-suite/internal/distro"
)

type screen int

const (
	scWelcome screen = iota
	scComponents
	scTerminal
	scReview
	scInstall
	scDone
)

var (
	accent = lipgloss.Color("141")
	dim    = lipgloss.Color("244")
	ok     = lipgloss.Color("78")
	bad    = lipgloss.Color("203")
	box    = lipgloss.NewStyle().Border(lipgloss.RoundedBorder()).BorderForeground(accent).Padding(1, 3)
	title  = lipgloss.NewStyle().Bold(true).Foreground(accent)
	hint   = lipgloss.NewStyle().Foreground(dim)
)

type component struct {
	pkg, desc string
	on        bool
}

type step struct {
	label string
	run   func(ctx context.Context, r backend.Runner, b backend.Backend) error
	state int // 0 pending, 1 running, 2 done, 3 failed
}

type stepDone struct{ err error }

// Model is the Bubble Tea model.
type Model struct {
	info   distro.Info
	dry    bool
	sc     screen
	cursor int
	comps  []component
	term   int // index into terms; 0 = none
	terms  []string
	steps  []step
	cur    int
	log    bytes.Buffer
	err    error
	spin   spinner.Model
	w, h   int
}

// New creates the installer model.
func New(info distro.Info, dry bool) Model {
	s := spinner.New()
	s.Spinner = spinner.Dot
	s.Style = lipgloss.NewStyle().Foreground(accent)
	return Model{
		info: info, dry: dry, spin: s,
		comps: []component{
			{backend.Noctalia, "desktop shell", true},
			{backend.Umbriel, "Wayland compositor", true},
			{backend.Luciole, "companion component", true},
			{backend.Greeter, "login screen (replaces your display manager)", true},
		},
		terms: append([]string{"none"}, backend.Terminals...),
		term:  1,
	}
}

func (m Model) Init() tea.Cmd { return m.spin.Tick }

func (m Model) supported() bool {
	return m.info.Family == distro.Arch || m.info.Family == distro.Fedora
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.w, m.h = msg.Width, msg.Height
	case spinner.TickMsg:
		var c tea.Cmd
		m.spin, c = m.spin.Update(msg)
		return m, c
	case stepDone:
		if msg.err != nil {
			m.steps[m.cur].state, m.err = 3, msg.err
			m.sc = scDone
			return m, nil
		}
		m.steps[m.cur].state = 2
		m.cur++
		if m.cur >= len(m.steps) {
			m.sc = scDone
			return m, nil
		}
		return m, m.runStep()
	case tea.KeyMsg:
		return m.key(msg)
	}
	return m, nil
}

func (m Model) key(k tea.KeyMsg) (tea.Model, tea.Cmd) {
	s := k.String()
	if s == "ctrl+c" || (s == "q" && m.sc != scInstall) {
		return m, tea.Quit
	}
	n := 0
	switch m.sc {
	case scComponents:
		n = len(m.comps)
	case scTerminal:
		n = len(m.terms)
	}
	switch s {
	case "up", "k":
		if m.cursor > 0 {
			m.cursor--
		}
	case "down", "j":
		if m.cursor < n-1 {
			m.cursor++
		}
	case " ":
		switch m.sc {
		case scComponents:
			// the core four are required unless the user opts out of the greeter
			if m.comps[m.cursor].pkg == backend.Greeter {
				m.comps[m.cursor].on = !m.comps[m.cursor].on
			}
		case scTerminal:
			m.term = m.cursor
		}
	case "esc":
		if m.sc > scWelcome && m.sc < scInstall {
			m.sc--
			m.cursor = 0
		}
	case "enter":
		switch m.sc {
		case scWelcome:
			if !m.supported() {
				return m, tea.Quit
			}
			m.sc, m.cursor = scComponents, 0
		case scComponents:
			m.sc, m.cursor = scTerminal, m.term
		case scTerminal:
			m.term = m.cursor
			m.sc = scReview
		case scReview:
			return m.startInstall()
		case scDone:
			return m, tea.Quit
		}
	}
	return m, nil
}

func (m Model) startInstall() (tea.Model, tea.Cmd) {
	var pkgs []string
	greeter := false
	for _, c := range m.comps {
		if !c.on {
			continue
		}
		pkgs = append(pkgs, c.pkg)
		greeter = greeter || c.pkg == backend.Greeter
	}
	if m.term > 0 {
		pkgs = append(pkgs, m.terms[m.term])
	}
	m.steps = []step{{label: "Prepare package sources", run: func(ctx context.Context, _ backend.Runner, b backend.Backend) error {
		return b.Prepare(ctx)
	}}}
	for _, p := range pkgs {
		p := p
		m.steps = append(m.steps, step{label: "Install " + p, run: func(ctx context.Context, _ backend.Runner, b backend.Backend) error {
			return b.Install(ctx, p)
		}})
	}
	if greeter {
		m.steps = append(m.steps, step{label: "Enable Noctalia Greeter", run: func(ctx context.Context, r backend.Runner, _ backend.Backend) error {
			return backend.EnableGreeter(ctx, r)
		}})
	}
	m.sc, m.cur = scInstall, 0
	return m, m.runStep()
}

func (m *Model) runStep() tea.Cmd {
	m.steps[m.cur].state = 1
	st := m.steps[m.cur]
	info, dry, logBuf := m.info, m.dry, &m.log
	return func() tea.Msg {
		r := backend.Runner{DryRun: dry, Log: logBuf}
		b, err := backend.For(info, r)
		if err != nil {
			return stepDone{err}
		}
		return stepDone{st.run(context.Background(), r, b)}
	}
}

func (m Model) View() string {
	var b strings.Builder
	switch m.sc {
	case scWelcome:
		b.WriteString(title.Render("N O C T A L I A   S U I T E") + "\n")
		b.WriteString(hint.Render("Noctalia · Umbriel · Luciole · Noctalia Greeter") + "\n\n")
		b.WriteString("Detected system\n")
		if m.supported() {
			b.WriteString(fmt.Sprintf("  %s %s\n", lipgloss.NewStyle().Foreground(ok).Render("●"), m.info.Name))
		} else {
			b.WriteString(lipgloss.NewStyle().Foreground(bad).Render(fmt.Sprintf("  ● %s is not supported (Arch and Fedora only)\n", m.info.Name)))
		}
		if m.dry {
			b.WriteString(hint.Render("  dry-run: nothing will be changed\n"))
		}
		b.WriteString("\n" + hint.Render("enter continue/quit   q quit"))
	case scComponents:
		b.WriteString(title.Render("Components") + "\n\n")
		for i, c := range m.comps {
			mark := "[x]"
			if !c.on {
				mark = "[ ]"
			}
			b.WriteString(fmt.Sprintf("%s %s %-18s %s\n", cur(i == m.cursor), mark, c.pkg, hint.Render(c.desc)))
		}
		b.WriteString("\n" + hint.Render("↑/↓ move   space toggle greeter   enter next   esc back"))
	case scTerminal:
		b.WriteString(title.Render("Terminal emulator") + "\n\n")
		for i, t := range m.terms {
			mark := "( )"
			if i == m.term {
				mark = "(●)"
			}
			b.WriteString(fmt.Sprintf("%s %s %s\n", cur(i == m.cursor), mark, t))
		}
		b.WriteString("\n" + hint.Render("↑/↓ move   space select   enter next   esc back"))
	case scReview:
		b.WriteString(title.Render("Review") + "\n\n")
		for _, c := range m.comps {
			if c.on {
				b.WriteString("  • " + c.pkg + "\n")
			}
		}
		if m.term > 0 {
			b.WriteString("  • " + m.terms[m.term] + "\n")
		}
		b.WriteString("\n" + hint.Render("enter install   esc back   q quit"))
	case scInstall, scDone:
		b.WriteString(title.Render("Installing") + "\n\n")
		for _, s := range m.steps {
			icon := map[int]string{0: "○", 1: m.spin.View(), 2: lipgloss.NewStyle().Foreground(ok).Render("✔"), 3: lipgloss.NewStyle().Foreground(bad).Render("✘")}[s.state]
			b.WriteString(icon + " " + s.label + "\n")
		}
		b.WriteString("\n" + hint.Render(tail(m.log.String(), 4)) + "\n")
		if m.sc == scDone {
			if m.err != nil {
				b.WriteString("\n" + lipgloss.NewStyle().Foreground(bad).Render("Failed: "+m.err.Error()))
			} else {
				b.WriteString("\n" + lipgloss.NewStyle().Foreground(ok).Render("✔ Noctalia Suite installed. Reboot to start the greeter."))
			}
			b.WriteString("\n" + hint.Render("enter exit"))
		}
	}
	out := box.Render(b.String())
	if m.w > 0 && m.h > 0 {
		return lipgloss.Place(m.w, m.h, lipgloss.Center, lipgloss.Center, out)
	}
	return out
}

func cur(on bool) string {
	if on {
		return lipgloss.NewStyle().Foreground(accent).Render("›")
	}
	return " "
}

func tail(s string, n int) string {
	lines := strings.Split(strings.TrimRight(s, "\n"), "\n")
	if len(lines) > n {
		lines = lines[len(lines)-n:]
	}
	for i, l := range lines {
		if len(l) > 70 {
			lines[i] = l[:70]
		}
	}
	return strings.Join(lines, "\n")
}
