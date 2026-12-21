package tui

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/lmaule/noctalia-suite/internal/distro"
)

func press(m tea.Model, keys ...string) tea.Model {
	for _, k := range keys {
		kt := tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(k)}
		switch k {
		case "enter":
			kt = tea.KeyMsg{Type: tea.KeyEnter}
		case " ":
			kt = tea.KeyMsg{Type: tea.KeySpace, Runes: []rune(" ")}
		}
		m, _ = m.Update(kt)
	}
	return m
}

func TestDryRunFlow(t *testing.T) {
	m := New(distro.Parse("ID=fedora\nVERSION_ID=44\nPRETTY_NAME=\"Fedora Linux 43\"\n"), true)
	var tm tea.Model = m
	tm = press(tm, "enter", "enter", "enter", "enter") // welcome, components, terminal, review
	mm := tm.(Model)
	if mm.sc != scInstall || len(mm.steps) != 7 { // prepare + 4 + terminal + greeter
		t.Fatalf("screen=%v steps=%d", mm.sc, len(mm.steps))
	}
	// run all steps synchronously
	for mm.sc == scInstall {
		msg := mm.runStep()()
		tm, _ = mm.Update(msg)
		mm = tm.(Model)
	}
	if mm.err != nil || !strings.Contains(mm.log.String(), "terra-release") {
		t.Fatalf("err=%v log=%s", mm.err, mm.log.String())
	}
}

func TestUnsupportedQuits(t *testing.T) {
	m := New(distro.Parse("ID=debian\n"), true)
	_, cmd := m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	if cmd == nil {
		t.Fatal("expected quit")
	}
}
