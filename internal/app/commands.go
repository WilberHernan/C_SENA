package app

import (
	"time"

	tea "github.com/charmbracelet/bubbletea"

	"sysclean-pro/internal/admin"
)

// ═══════════════════════════════════════════════════════════════
//  COMANDOS
// ═══════════════════════════════════════════════════════════════

func checkAdminCmd() tea.Cmd {
	return func() tea.Msg {
		ok, err := admin.IsAdmin()
		return adminMsg{ok: ok, err: err}
	}
}

func scanModuleCmd(m *model, idx int) tea.Cmd {
	return func() tea.Msg {
		mod := &m.modules[idx]
		mod.Scan(m.logger)
		return scanDoneMsg{idx: idx, mod: *mod}
	}
}

func cleanModuleCmd(m *model, idx int) tea.Cmd {
	return func() tea.Msg {
		mod := &m.modules[idx]
		mod.Clean(m.logger)
		return cleanDoneMsg{idx: idx, mod: *mod}
	}
}

func waitCmd(d time.Duration) tea.Cmd {
	return tea.Tick(d, func(t time.Time) tea.Msg { return tickMsg(t) })
}
