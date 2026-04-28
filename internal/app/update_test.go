package app

import (
	"testing"

	tea "github.com/charmbracelet/bubbletea"
)

func TestModelNavigation(t *testing.T) {
	m := NewModel()

	// Ir directo a dashboard saltando auto-scan
	m.state = stateDashboard

	tests := []struct {
		name     string
		key      string
		expected int
	}{
		{"down from 0", "down", 1},
		{"down again", "down", 2},
		{"up", "up", 1},
		{"up to top", "up", 0},
		{"up at top stays", "up", 0},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			newModel, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(tt.key)})
			m = newModel.(model)
			if m.cursor != tt.expected {
				t.Errorf("cursor = %d, want %d", m.cursor, tt.expected)
			}
		})
	}
}

func TestModelSelection(t *testing.T) {
	m := NewModel()

	// Ir directo a dashboard
	m.state = stateDashboard

	// El primer módulo viene seleccionado por defecto
	if !m.modules[0].Selected {
		t.Error("first module should start selected by default")
	}

	// Deseleccionar con espacio
	newModel, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(" ")})
	m = newModel.(model)

	if m.modules[0].Selected {
		t.Error("first module should be unselected after space")
	}
}

func TestAdminFail(t *testing.T) {
	m := NewModel()

	newModel, _ := m.Update(adminMsg{ok: false, err: tea.ErrProgramKilled})
	m = newModel.(model)

	if m.state != stateError {
		t.Errorf("expected stateError, got %v", m.state)
	}
	if m.err == nil {
		t.Error("expected error to be set")
	}
}

func TestHasSelected(t *testing.T) {
	m := NewModel()
	if !m.hasSelected() {
		t.Error("hasSelected() should be true initially (defaults selected)")
	}

	// Deseleccionar todos
	for i := range m.modules {
		m.modules[i].Selected = false
	}
	if m.hasSelected() {
		t.Error("hasSelected() should be false after deselecting all")
	}
}

func TestHasDangerousSelected(t *testing.T) {
	m := NewModel()
	if m.hasDangerousSelected() {
		t.Error("hasDangerousSelected() should be false initially")
	}

	// Marcar un módulo peligroso
	for i := range m.modules {
		if m.modules[i].Dangerous {
			m.modules[i].Selected = true
			break
		}
	}

	if !m.hasDangerousSelected() {
		t.Error("hasDangerousSelected() should be true after selecting dangerous module")
	}
}

func TestFindNextSelected(t *testing.T) {
	m := NewModel()
	// Deseleccionar todos primero
	for i := range m.modules {
		m.modules[i].Selected = false
	}
	m.modules[1].Selected = true
	m.modules[3].Selected = true

	if got := m.findNextSelected(-1); got != 1 {
		t.Errorf("findNextSelected(-1) = %d, want 1", got)
	}
	if got := m.findNextSelected(1); got != 3 {
		t.Errorf("findNextSelected(1) = %d, want 3", got)
	}
	if got := m.findNextSelected(3); got != -1 {
		t.Errorf("findNextSelected(3) = %d, want -1", got)
	}
}
