package app

import (
	"fmt"
	"time"

	"github.com/charmbracelet/bubbles/progress"
	"github.com/charmbracelet/bubbles/spinner"
	tea "github.com/charmbracelet/bubbletea"

	"sysclean-pro/internal/cleaner"
	"sysclean-pro/internal/ui"
)

// ═══════════════════════════════════════════════════════════════
//  UPDATE PRINCIPAL
// ═══════════════════════════════════════════════════════════════

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		return m.handleKey(msg)

	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		m.prog.Width = msg.Width - 20
		if m.prog.Width < 20 {
			m.prog.Width = 20
		}

	case adminMsg:
		return m.handleAdminMsg(msg)

	case scanDoneMsg:
		return m.handleScanDone(msg)

	case cleanDoneMsg:
		return m.handleCleanDone(msg)

	case browserResetDoneMsg:
		return m.handleBrowserResetDone(msg)

	case spinner.TickMsg:
		var cmd tea.Cmd
		m.spinner, cmd = m.spinner.Update(msg)
		return m, cmd

	case progress.FrameMsg:
		progressModel, cmd := m.prog.Update(msg)
		m.prog = progressModel.(progress.Model)
		return m, cmd

	case tickMsg:
		return m, nil
	}

	return m, nil
}

// ═══════════════════════════════════════════════════════════════
//  HANDLERS DE TECLADO
// ═══════════════════════════════════════════════════════════════

func (m model) handleKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "q", "esc":
		switch m.state {
		case stateDashboard:
			if m.isScanning || m.isWorking {
				return m, nil
			}
			m.logger.Close()
			return m, tea.Quit
		case stateError:
			m.logger.Close()
			return m, tea.Quit
		case stateAdvancedProfile, stateConfirmDanger, stateConfirmResetBrowser:
			m.state = stateDashboard
			m.advancedCursor = 0
			return m, nil
		}

	case "up", "k":
		if m.state == stateDashboard && m.isScanning {
			return m, nil
		}
		m.handleUp()

	case "down", "j":
		if m.state == stateDashboard && m.isScanning {
			return m, nil
		}
		m.handleDown()

	case " ":
		if m.state == stateDashboard && m.isScanning {
			return m, nil
		}
		m.handleSpace()

	case "enter":
		return m.handleEnter()

	case "s":
		if m.state == stateDashboard && !m.isScanning && !m.isWorking {
			return m.startScan()
		}

	case "c":
		if m.state == stateDashboard && !m.isScanning && !m.isWorking {
			return m.startClean()
		}

	case "a":
		if m.state == stateDashboard && !m.isScanning && !m.isWorking {
			m.state = stateAdvancedProfile
			m.advancedCursor = 0
			return m, nil
		}

	case "d":
		if m.state == stateDashboard {
			m.showDebug = !m.showDebug
			return m, nil
		}
	}

	return m, nil
}

func (m *model) handleUp() {
	switch m.state {
	case stateDashboard:
		if m.cursor > 0 {
			m.cursor--
		}
	case stateAdvancedProfile:
		if m.advancedCursor > 0 {
			m.advancedCursor--
		}
	}
}

func (m *model) handleDown() {
	switch m.state {
	case stateDashboard:
		maxCursor := len(m.modules) + 1 // módulos + Escanear + Limpiar
		if m.cursor < maxCursor {
			m.cursor++
		}
	case stateAdvancedProfile:
		maxCursor := len(m.browsers) + 1 // navegadores + botón volver
		if m.advancedCursor < maxCursor {
			m.advancedCursor++
		}
	}
}

func (m *model) handleSpace() {
	switch m.state {
	case stateDashboard:
		if m.cursor < len(m.modules) {
			m.modules[m.cursor].Selected = !m.modules[m.cursor].Selected
		}
	}
}

func (m model) handleEnter() (tea.Model, tea.Cmd) {
	switch m.state {
	case stateDashboard:
		if m.isScanning || m.isWorking {
			return m, nil
		}
		if m.cursor < len(m.modules) {
			return m.startSingleScan(m.cursor)
		} else if m.cursor == len(m.modules) {
			return m.startScan()
		} else if m.cursor == len(m.modules)+1 {
			return m.startClean()
		}

	case stateConfirmDanger:
		return m.startCleanConfirmed()

	case stateConfirmResetBrowser:
		return m.startBrowserResetConfirmed()

	case stateAdvancedProfile:
		if m.advancedCursor < len(m.browsers) {
			m.selectedBrowser = m.advancedCursor
			m.previousState = stateAdvancedProfile
			m.state = stateConfirmResetBrowser
			return m, nil
		} else if m.advancedCursor == len(m.browsers) {
			m.state = stateDashboard
			m.advancedCursor = 0
			return m, nil
		}

	case stateError:
		m.logger.Close()
		return m, tea.Quit
	}

	return m, nil
}

// ═══════════════════════════════════════════════════════════════
//  HANDLERS DE MENSAJES
// ═══════════════════════════════════════════════════════════════

func (m model) handleAdminMsg(msg adminMsg) (tea.Model, tea.Cmd) {
	if msg.err != nil || !msg.ok {
		m.state = stateError
		m.err = fmt.Errorf("privilegios de administrador requeridos")
		m.logLines = append(m.logLines, ui.LogErrorStyle.Render("[ERROR] No se detectaron permisos de administrador."))
	} else {
		m.state = stateDashboard
		m.logLines = append(m.logLines, ui.LogOkStyle.Render("[OK] Privilegios de administrador verificados."))
		m.logger.Info("Aplicación iniciada con privilegios de administrador")
	}
	return m, nil
}

func (m model) handleScanDone(msg scanDoneMsg) (tea.Model, tea.Cmd) {
	m.modules[msg.idx] = msg.mod
	m.logLines = append(m.logLines, fmt.Sprintf(
		"%s %s → %s",
		ui.LogSystemStyle.Render("[SCAN]"),
		msg.mod.Name,
		ui.GlowText(ui.FormatBytes(msg.mod.Size)),
	))
	return m.advanceScan()
}

func (m model) handleCleanDone(msg cleanDoneMsg) (tea.Model, tea.Cmd) {
	m.modules[msg.idx] = msg.mod
	m.totalFreed += msg.mod.Freed

	status := ui.LogOkStyle.Render("OK")
	if msg.mod.Err != nil {
		status = ui.LogErrorStyle.Render("FALLO")
	}

	m.logLines = append(m.logLines, fmt.Sprintf(
		"%s %s → %s %s",
		ui.LogSystemStyle.Render("[CLEAN]"),
		msg.mod.Name,
		ui.GlowText(ui.FormatBytes(msg.mod.Freed)),
		status,
	))

	// Actualizar progress bar
	selectedCount := 0
	cleanedCount := 0
	for _, mod := range m.modules {
		if mod.Selected {
			selectedCount++
			if mod.Cleaned {
				cleanedCount++
			}
		}
	}
	var progCmd tea.Cmd
	if selectedCount > 0 {
		progCmd = m.prog.SetPercent(float64(cleanedCount) / float64(selectedCount))
	}

	newM, advanceCmd := m.advanceClean()
	return newM, tea.Batch(progCmd, advanceCmd)
}

// ═══════════════════════════════════════════════════════════════
//  FLUJO DE ESCANEO
// ═══════════════════════════════════════════════════════════════

func (m model) startScan() (tea.Model, tea.Cmd) {
	m.isScanning = true
	m.currentIdx = -1
	m.logLines = append(m.logLines, ui.SubtitleStyle.Render("═══ INICIANDO ESCANEO ═══"))
	return m.advanceScan()
}

func (m model) startSingleScan(idx int) (tea.Model, tea.Cmd) {
	m.isScanning = true
	m.currentIdx = idx
	m.logLines = append(m.logLines, fmt.Sprintf(
		"%s Escaneando %s...",
		ui.LogSystemStyle.Render("[SCAN]"),
		m.modules[idx].Name,
	))
	return m, tea.Batch(
		m.spinner.Tick,
		scanModuleCmd(&m, idx),
		waitCmd(50*time.Millisecond),
	)
}

func (m model) advanceScan() (tea.Model, tea.Cmd) {
	next := m.findNextSelected(m.currentIdx)
	if next == -1 {
		m.isScanning = false
		m.currentIdx = -1
		m.logLines = append(m.logLines, ui.LogOkStyle.Render("═══ ESCANEO COMPLETADO ═══"))
		return m, nil
	}

	m.currentIdx = next
	return m, tea.Batch(
		m.spinner.Tick,
		scanModuleCmd(&m, next),
		waitCmd(50*time.Millisecond),
	)
}

// ═══════════════════════════════════════════════════════════════
//  FLUJO DE LIMPIEZA
// ═══════════════════════════════════════════════════════════════

func (m model) startClean() (tea.Model, tea.Cmd) {
	if !m.hasSelected() {
		return m, nil
	}

	if m.hasDangerousSelected() {
		m.previousState = m.state
		m.state = stateConfirmDanger
		return m, nil
	}

	return m.startCleanConfirmed()
}

func (m model) startCleanConfirmed() (tea.Model, tea.Cmd) {
	m.state = stateCleaning
	m.isWorking = true
	m.currentIdx = -1
	m.totalFreed = 0
	for i := range m.modules {
		m.modules[i].Cleaned = false
		m.modules[i].Freed = 0
		m.modules[i].Err = nil
	}
	m.logLines = append(m.logLines, ui.DangerText("═══ INICIANDO LIMPIEZA ═══"))
	progCmd := m.prog.SetPercent(0)
	newM, advanceCmd := m.advanceClean()
	return newM, tea.Batch(progCmd, advanceCmd)
}

func (m model) advanceClean() (tea.Model, tea.Cmd) {
	next := m.findNextSelected(m.currentIdx)
	if next == -1 {
		m.isWorking = false
		m.state = stateDashboard
		m.currentIdx = -1
		m.logLines = append(m.logLines, ui.LogOkStyle.Render("═══ LIMPIEZA COMPLETADA ═══"))
		return m, nil
	}

	m.currentIdx = next
	return m, tea.Batch(
		m.spinner.Tick,
		cleanModuleCmd(&m, next),
		waitCmd(50*time.Millisecond),
	)
}

// ═══════════════════════════════════════════════════════════════
//  FLUJO DE RESETEO DE NAVEGADOR
// ═══════════════════════════════════════════════════════════════

type browserResetDoneMsg struct {
	browser cleaner.BrowserProfile
	freed   uint64
	err     error
}

func resetBrowserCmd(m *model, idx int) tea.Cmd {
	return func() tea.Msg {
		bp := &m.browsers[idx]
		freed, err := cleaner.ResetBrowser(bp, m.logger)
		return browserResetDoneMsg{browser: *bp, freed: freed, err: err}
	}
}

func (m model) startBrowserResetConfirmed() (tea.Model, tea.Cmd) {
	if m.selectedBrowser < 0 || m.selectedBrowser >= len(m.browsers) {
		return m, nil
	}
	m.state = stateResettingBrowser
	m.isWorking = true
	m.logLines = append(m.logLines, ui.DangerText(fmt.Sprintf("═══ RESETEANDO %s ═══", m.browsers[m.selectedBrowser].Name)))
	return m, tea.Batch(
		m.spinner.Tick,
		resetBrowserCmd(&m, m.selectedBrowser),
		waitCmd(100*time.Millisecond),
	)
}

func (m model) handleBrowserResetDone(msg browserResetDoneMsg) (tea.Model, tea.Cmd) {
	m.isWorking = false
	m.totalFreed += msg.freed
	if msg.err != nil {
		m.logLines = append(m.logLines, ui.LogErrorStyle.Render(fmt.Sprintf("[RESET] %s falló: %v", msg.browser.Name, msg.err)))
	} else {
		m.logLines = append(m.logLines, ui.LogOkStyle.Render(fmt.Sprintf("[RESET] %s completado. Liberado: %s", msg.browser.Name, ui.FormatBytes(msg.freed))))
	}
	m.state = stateAdvancedProfile
	m.selectedBrowser = -1
	return m, nil
}

// ═══════════════════════════════════════════════════════════════
//  HELPERS
// ═══════════════════════════════════════════════════════════════

func (m model) hasSelected() bool {
	for _, mod := range m.modules {
		if mod.Selected {
			return true
		}
	}
	return false
}

func (m model) hasDangerousSelected() bool {
	for _, mod := range m.modules {
		if mod.Selected && mod.Dangerous {
			return true
		}
	}
	return false
}

func (m model) findNextSelected(afterIdx int) int {
	for i := afterIdx + 1; i < len(m.modules); i++ {
		if m.modules[i].Selected {
			return i
		}
	}
	return -1
}
