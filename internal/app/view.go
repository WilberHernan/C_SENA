package app

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"

	"sysclean-pro/internal/cleaner"
	"sysclean-pro/internal/ui"
)

// View delegates to the correct view based on state.
func (m model) View() string {
	switch m.state {
	case stateAdmin:
		return m.viewAdmin()
	case stateDashboard, stateScanning, stateCleaning:
		return m.viewDashboard()
	case stateConfirmDanger:
		return m.viewConfirmDanger()
	case stateAdvancedProfile:
		return m.viewAdvancedProfile()
	case stateConfirmResetBrowser:
		return m.viewConfirmResetBrowser()
	case stateResettingBrowser:
		return m.viewResettingBrowser()
	case stateError:
		return m.viewError()
	}
	return ""
}

// ═══════════════════════════════════════════════════════════════
//  HELPERS DE LAYOUT RESPONSIVE
// ═══════════════════════════════════════════════════════════════

func (m model) safeW() int {
	if m.width < 20 {
		return 20
	}
	return m.width
}

func (m model) safeH() int {
	if m.height < 10 {
		return 10
	}
	return m.height
}

func (m model) padLine(content string) string {
	return " " + content
}

// ═══════════════════════════════════════════════════════════════
//  ADMIN
// ═══════════════════════════════════════════════════════════════

func (m model) viewAdmin() string {
	w := m.safeW()
	h := m.safeH()

	boxW := min(w-4, 70)
	box := ui.BoxStyle.Width(boxW).Align(lipgloss.Center)

	asciiArt := ui.GlowText(`
   ___  ___  ___   ___ _      _   ___ ___
  / __|/ _ \/ __| / __| |    /_\ / __| _ \
  \__ \ (_) \__ \| (__| |__ / _ \\__ \  _/
  |___/\___/|___/ \___|____/_/ \_\___/_|
`)

	content := fmt.Sprintf(
		"%s\n\n%s\n\n%s",
		asciiArt,
		ui.TitleStyle.Width(boxW).Render("S Y S T E M   C L E A N E R   P R O"),
		fmt.Sprintf("%s %s", m.spinner.View(), ui.MutedStyle.Render("Verificando privilegios de administrador...")),
	)

	return lipgloss.Place(w, h, lipgloss.Center, lipgloss.Center, box.Render(content))
}

// ═══════════════════════════════════════════════════════════════
//  DASHBOARD
// ═══════════════════════════════════════════════════════════════

func (m model) viewDashboard() string {
	w := m.safeW()
	lines := []string{}

	// Header minimalista sin marcos
	lines = append(lines, ui.TitleStyle.Width(w-2).Render("S Y S C L E A N   P R O"))
	lines = append(lines, "")

	// Section title
	lines = append(lines, m.padLine(ui.SubtitleStyle.Render("◄ MÓDULOS DE LIMPIEZA ►")))
	lines = append(lines, m.padLine(ui.MatrixDivider(w-4)))

	// Modules
	for i, mod := range m.modules {
		lines = append(lines, m.padLine(m.renderModuleRow(i, mod)))
	}

	lines = append(lines, m.padLine(ui.MatrixDivider(w-4)))
	lines = append(lines, "")

	// Total
	var total uint64
	for _, mod := range m.modules {
		if mod.Selected && mod.Scanned {
			total += mod.Size
		}
	}
	lines = append(lines, m.padLine(fmt.Sprintf("Total estimado a liberar: %s", ui.GlowText(ui.FormatBytes(total)))))
	lines = append(lines, "")

	// Estado: escaneando, limpiando, o normal
	if m.isScanning {
		lines = append(lines, m.padLine(ui.SubtitleStyle.Render(fmt.Sprintf("%s Escaneando módulos...", m.spinner.View()))))
		lines = append(lines, "")
		lines = append(lines, m.padLine(ui.MutedStyle.Render("Espera a que termine el análisis.")))
	} else if m.isWorking && m.state == stateCleaning {
		lines = append(lines, m.padLine(ui.SubtitleStyle.Render(fmt.Sprintf("%s Limpiando...", m.spinner.View()))))
		lines = append(lines, m.padLine(m.prog.View()))
		lines = append(lines, "")
	} else {
		btnLine := m.renderButtons(w - 4)
		lines = append(lines, m.padLine(btnLine))
		lines = append(lines, "")
		footer := "[↑/↓] Navegar  |  [Espacio] Seleccionar  |  [S] Escanear  |  [C] Limpiar  |  [A] Avanzado"
		if len(m.logLines) > 0 {
			footer += "  |  [D] Debug"
		}
		lines = append(lines, m.padLine(ui.MutedStyle.Render(footer)))
	}

	// Panel de debug
	if m.showDebug && len(m.logLines) > 0 {
		lines = append(lines, "")
		lines = append(lines, m.padLine(ui.SubtitleStyle.Render("◄ DEBUG LOG ►")))
		lines = append(lines, m.padLine(ui.MatrixDivider(w-4)))
		logStart := 0
		if len(m.logLines) > 8 {
			logStart = len(m.logLines) - 8
		}
		for _, line := range m.logLines[logStart:] {
			lines = append(lines, m.padLine(line))
		}
	}

	return ui.ScreenStyle.Render(strings.Join(lines, "\n"))
}

func (m model) renderButtons(maxWidth int) string {
	scanBtn := ui.ButtonStyle.Render("[ S ] Escanear")
	cleanBtn := ui.ButtonStyle.Render("[ C ] Limpiar")

	if m.cursor == len(m.modules) {
		scanBtn = ui.ButtonActiveStyle.Render("[ S ] Escanear")
	} else if m.cursor == len(m.modules)+1 {
		cleanBtn = ui.ButtonActiveStyle.Render("[ C ] Limpiar")
	}

	horiz := lipgloss.JoinHorizontal(lipgloss.Top, scanBtn, "  ", cleanBtn)
	if lipgloss.Width(horiz) <= maxWidth {
		return horiz
	}
	return lipgloss.JoinVertical(lipgloss.Left, scanBtn, cleanBtn)
}

func (m model) renderModuleRow(idx int, mod cleaner.Module) string {
	var parts []string

	// Cursor
	if m.cursor == idx && !m.isScanning {
		parts = append(parts, ui.GlowText("> "))
	} else {
		parts = append(parts, "  ")
	}

	// Checkbox or spinner
	if m.isScanning && m.currentIdx == idx {
		parts = append(parts, m.spinner.View())
	} else if mod.Selected {
		parts = append(parts, ui.LogOkStyle.Render("[✓]"))
	} else {
		parts = append(parts, ui.MutedStyle.Render("[ ]"))
	}

	parts = append(parts, " ")

	// Name with style
	nameStyle := ui.UnselectedItemStyle
	if m.cursor == idx {
		nameStyle = ui.SelectedItemStyle
	}
	if mod.Dangerous {
		nameStyle = ui.DangerItemStyle
		if m.cursor == idx {
			nameStyle = ui.DangerItemStyle.Background(ui.MatrixRedDim).Foreground(ui.MatrixBlack)
		}
	}
	parts = append(parts, nameStyle.Render(mod.Name))

	// Status / Size
	var statusStr string
	if m.isWorking && m.currentIdx == idx {
		statusStr = ui.SubtitleStyle.Render(m.spinner.View() + " Limpiando...")
	} else if mod.Cleaned {
		if mod.Err != nil {
			statusStr = ui.LogErrorStyle.Render("FALLO")
		} else {
			statusStr = ui.LogOkStyle.Render("+" + ui.FormatBytes(mod.Freed))
		}
	} else if m.isScanning && m.currentIdx == idx {
		statusStr = ui.SubtitleStyle.Render("...")
	} else if mod.Scanned {
		statusStr = ui.MutedStyle.Render(ui.FormatBytes(mod.Size))
	} else {
		statusStr = ui.MutedStyle.Render("0 B")
	}

	row := strings.Join(parts, "")
	row += "  " + statusStr
	return row
}

// ═══════════════════════════════════════════════════════════════
//  CONFIRM DANGER
// ═══════════════════════════════════════════════════════════════

func (m model) viewConfirmDanger() string {
	w := m.safeW()
	h := m.safeH()

	var b strings.Builder

	b.WriteString(ui.TitleStyle.Width(w - 2).Render("A D V E R T E N C I A"))
	b.WriteString("\n\n")

	b.WriteString(m.padLine(ui.DangerText("Has seleccionado módulos que borran archivos de usuario.")))
	b.WriteString("\n\n")

	b.WriteString(m.padLine(ui.SubtitleStyle.Render("Módulos afectados:")))
	b.WriteString("\n")
	for _, mod := range m.modules {
		if mod.Selected && mod.Dangerous {
			b.WriteString(m.padLine(ui.DangerText(mod.Name)))
			b.WriteString("\n")
		}
	}

	b.WriteString("\n")
	warnW := min(w-10, 50)
	b.WriteString(m.padLine(ui.WarningBoxStyle.Width(warnW).Render("No hay vuelta atrás. Los archivos no irán a la papelera.")))
	b.WriteString("\n\n")

	b.WriteString(lipgloss.JoinHorizontal(
		lipgloss.Top,
		m.padLine(ui.ButtonDangerActiveStyle.Render("[ Enter ] CONFIRMAR")),
		"  ",
		m.padLine(ui.ButtonStyle.Render("[ ESC ] Cancelar")),
	))

	box := ui.ErrorBoxStyle.Width(w - 6)
	return lipgloss.Place(w, h, lipgloss.Center, lipgloss.Center, box.Render(b.String()))
}

// ═══════════════════════════════════════════════════════════════
//  ADVANCED PROFILE
// ═══════════════════════════════════════════════════════════════

func (m model) viewAdvancedProfile() string {
	w := m.safeW()
	lines := []string{}

	lines = append(lines, ui.TitleStyle.Width(w-2).Render("P E R F I L   A V A N Z A D O"))
	lines = append(lines, m.padLine(ui.MutedStyle.Render("Resetear navegadores completamente  |  [ESC] Volver")))
	lines = append(lines, "")

	lines = append(lines, m.padLine(ui.SubtitleStyle.Render("◄ NAVEGADORES ►")))
	lines = append(lines, m.padLine(ui.MatrixDivider(w-4)))

	for i, browser := range m.browsers {
		cursor := "  "
		if m.advancedCursor == i {
			cursor = ui.GlowText("> ")
		}

		nameStyle := ui.UnselectedItemStyle
		if m.advancedCursor == i {
			nameStyle = ui.SelectedItemStyle
		}

		lines = append(lines, m.padLine(fmt.Sprintf("%s%s", cursor, nameStyle.Render(browser.Name))))
		lines = append(lines, m.padLine(fmt.Sprintf("      %s%s", ui.MutedStyle.Render(browser.Description), ui.DangerText("  Resetea todo: cache, cookies, historial, extensiones, config"))))
	}

	lines = append(lines, m.padLine(ui.MatrixDivider(w-4)))
	lines = append(lines, "")

	backBtn := ui.ButtonStyle.Render("[ ESC ] Volver al Dashboard")
	if m.advancedCursor == len(m.browsers) {
		backBtn = ui.ButtonActiveStyle.Render("[ ESC ] Volver al Dashboard")
	}
	lines = append(lines, m.padLine(backBtn))
	lines = append(lines, "")
	lines = append(lines, m.padLine(ui.MutedStyle.Render("[↑/↓] Navegar  |  [Enter] Resetear  |  El navegador se cerrará forzosamente")))

	return ui.ScreenStyle.Render(strings.Join(lines, "\n"))
}

// ═══════════════════════════════════════════════════════════════
//  CONFIRM RESET BROWSER
// ═══════════════════════════════════════════════════════════════

func (m model) viewConfirmResetBrowser() string {
	w := m.safeW()
	h := m.safeH()

	if m.selectedBrowser < 0 || m.selectedBrowser >= len(m.browsers) {
		return ""
	}
	browser := m.browsers[m.selectedBrowser]

	var b strings.Builder

	b.WriteString(ui.TitleStyle.Width(w - 2).Render("R E S E T E A R   N A V E G A D O R"))
	b.WriteString("\n\n")

	b.WriteString(m.padLine(fmt.Sprintf("Vas a resetear completamente: %s", ui.DangerText(browser.Name))))
	b.WriteString("\n\n")

	b.WriteString(m.padLine("Esto eliminará:"))
	b.WriteString("\n")
	b.WriteString(m.padLine("  • Historial de navegación"))
	b.WriteString("\n")
	b.WriteString(m.padLine("  • Cookies y datos de inicio de sesión"))
	b.WriteString("\n")
	b.WriteString(m.padLine("  • Cache y archivos temporales"))
	b.WriteString("\n")
	b.WriteString(m.padLine("  • Extensiones y configuraciones"))
	b.WriteString("\n")
	b.WriteString(m.padLine("  • Marcadores (si no están sincronizados)"))
	b.WriteString("\n\n")

	b.WriteString(m.padLine(ui.DangerText("El navegador se cerrará forzosamente.")))
	b.WriteString("\n\n")

	b.WriteString(lipgloss.JoinHorizontal(
		lipgloss.Top,
		m.padLine(ui.ButtonDangerActiveStyle.Render("[ Enter ] CONFIRMAR RESETEO")),
		"  ",
		m.padLine(ui.ButtonStyle.Render("[ ESC ] Cancelar")),
	))

	box := ui.ErrorBoxStyle.Width(w - 6)
	return lipgloss.Place(w, h, lipgloss.Center, lipgloss.Center, box.Render(b.String()))
}

// ═══════════════════════════════════════════════════════════════
//  RESETTING BROWSER
// ═══════════════════════════════════════════════════════════════

func (m model) viewResettingBrowser() string {
	w := m.safeW()
	h := m.safeH()

	var b strings.Builder

	b.WriteString(ui.TitleStyle.Width(w - 2).Render("R E S E T E A N D O"))
	b.WriteString("\n\n")

	if m.selectedBrowser >= 0 && m.selectedBrowser < len(m.browsers) {
		browser := m.browsers[m.selectedBrowser]
		b.WriteString(m.padLine(fmt.Sprintf("%s Eliminando perfil de %s...", m.spinner.View(), ui.DangerText(browser.Name))))
	}

	b.WriteString("\n")
	b.WriteString(m.padLine(ui.MutedStyle.Render("No cierres esta ventana. El navegador se reiniciará limpio.")))

	box := ui.ActiveBoxStyle.Width(w - 6)
	return lipgloss.Place(w, h, lipgloss.Center, lipgloss.Center, box.Render(b.String()))
}

// ═══════════════════════════════════════════════════════════════
//  ERROR
// ═══════════════════════════════════════════════════════════════

func (m model) viewError() string {
	w := m.safeW()
	h := m.safeH()

	var b strings.Builder

	b.WriteString(ui.TitleStyle.Width(w - 2).Render("E R R O R   C R I T I C O"))
	b.WriteString("\n\n")

	b.WriteString(m.padLine(ui.LogErrorStyle.Render(m.err.Error())))
	b.WriteString("\n\n")
	b.WriteString(m.padLine("Esta aplicación requiere privilegios de administrador."))
	b.WriteString(m.padLine("Cierra y ejecuta como administrador (Click derecho → Ejecutar como administrador)."))
	b.WriteString("\n")
	b.WriteString(m.padLine(ui.ButtonActiveStyle.Render("[ Enter ] Salir")))

	box := ui.ErrorBoxStyle.Width(min(w-6, 60))
	return lipgloss.Place(w, h, lipgloss.Center, lipgloss.Center, box.Render(b.String()))
}
