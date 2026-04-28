package ui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"
)

// ═══════════════════════════════════════════════════════════════
//  PALETA MATRIX PRO - Neon Hacker Aesthetic
// ═══════════════════════════════════════════════════════════════
var (
	// Colores base
	MatrixBlack   = lipgloss.Color("#000000")
	MatrixVoid    = lipgloss.Color("#050505")
	MatrixDark    = lipgloss.Color("#0a0f0a")
	MatrixDeep    = lipgloss.Color("#0d1f0d")

	// Verdes neón
	MatrixGreen    = lipgloss.Color("#00FF41")
	MatrixGreenDim = lipgloss.Color("#008F11")
	MatrixGreenDark= lipgloss.Color("#003B00")
	MatrixGreenGlow= lipgloss.Color("#39FF14")

	// Acentos
	MatrixCyan     = lipgloss.Color("#00F0FF")
	MatrixCyanDim  = lipgloss.Color("#008B8B")
	MatrixRed      = lipgloss.Color("#FF0040")
	MatrixRedDim   = lipgloss.Color("#8B0000")
	MatrixYellow   = lipgloss.Color("#FFFF00")
	MatrixYellowDim= lipgloss.Color("#8B8B00")
	MatrixWhite    = lipgloss.Color("#E0FFE0")
	MatrixGray     = lipgloss.Color("#2F4F2F")
	MatrixMuted    = lipgloss.Color("#1a2e1a")
)

// ═══════════════════════════════════════════════════════════════
//  ESTILOS PRINCIPALES
// ═══════════════════════════════════════════════════════════════
var (
	BaseStyle = lipgloss.NewStyle().
		Foreground(MatrixGreenDim).
		Background(MatrixVoid)

	ScreenStyle = lipgloss.NewStyle().
		Background(MatrixVoid).
		Foreground(MatrixGreenDim)

	// Títulos minimalistas centrados sin bordes
	TitleStyle = lipgloss.NewStyle().
		Foreground(MatrixGreen).
		Background(MatrixVoid).
		Bold(true).
		Padding(0, 1).
		Align(lipgloss.Center)

	SubtitleStyle = lipgloss.NewStyle().
		Foreground(MatrixCyan).
		Background(MatrixVoid).
		Bold(true).
		Padding(0, 1)

	HeaderStyle = lipgloss.NewStyle().
		Foreground(MatrixGreenGlow).
		Background(MatrixVoid).
		Bold(true).
		Underline(true)

	// Cajas
	BoxStyle = lipgloss.NewStyle().
		BorderStyle(lipgloss.RoundedBorder()).
		BorderForeground(MatrixGray).
		Background(MatrixDark).
		Padding(1, 2)

	ActiveBoxStyle = lipgloss.NewStyle().
		BorderStyle(lipgloss.RoundedBorder()).
		BorderForeground(MatrixGreen).
		Background(MatrixDeep).
		Padding(1, 2)

	SuccessBoxStyle = lipgloss.NewStyle().
		BorderStyle(lipgloss.RoundedBorder()).
		BorderForeground(MatrixGreenGlow).
		Background(MatrixDeep).
		Padding(1, 2)

	ErrorBoxStyle = lipgloss.NewStyle().
		BorderStyle(lipgloss.RoundedBorder()).
		BorderForeground(MatrixRed).
		Background(MatrixVoid).
		Padding(1, 2)

	WarningBoxStyle = lipgloss.NewStyle().
		BorderStyle(lipgloss.RoundedBorder()).
		BorderForeground(MatrixYellow).
		Background(MatrixVoid).
		Padding(1, 2)

	// Items de lista
	SelectedItemStyle = lipgloss.NewStyle().
		Foreground(MatrixGreenGlow).
		Bold(true)

	UnselectedItemStyle = lipgloss.NewStyle().
		Foreground(MatrixGreenDim)

	DangerItemStyle = lipgloss.NewStyle().
		Foreground(MatrixRed).
		Bold(true)

	MutedStyle = lipgloss.NewStyle().
		Foreground(MatrixGray).
		Background(MatrixVoid)

	// Botones
	ButtonStyle = lipgloss.NewStyle().
		Foreground(MatrixBlack).
		Background(MatrixGreenDim).
		Bold(true).
		Padding(0, 2).
		Margin(0, 1)

	ButtonActiveStyle = lipgloss.NewStyle().
		Foreground(MatrixBlack).
		Background(MatrixGreenGlow).
		Bold(true).
		Padding(0, 2).
		Margin(0, 1)

	ButtonDangerStyle = lipgloss.NewStyle().
		Foreground(MatrixBlack).
		Background(MatrixRedDim).
		Bold(true).
		Padding(0, 2).
		Margin(0, 1)

	ButtonDangerActiveStyle = lipgloss.NewStyle().
		Foreground(MatrixBlack).
		Background(MatrixRed).
		Bold(true).
		Padding(0, 2).
		Margin(0, 1)

	// Logs
	LogInfoStyle  = lipgloss.NewStyle().Foreground(MatrixGreenDim)
	LogOkStyle    = lipgloss.NewStyle().Foreground(MatrixGreenGlow).Bold(true)
	LogWarnStyle  = lipgloss.NewStyle().Foreground(MatrixYellow)
	LogErrorStyle = lipgloss.NewStyle().Foreground(MatrixRed).Bold(true)
	LogSystemStyle= lipgloss.NewStyle().Foreground(MatrixCyan)

	// Progress bar custom
	ProgressFilledStyle = lipgloss.NewStyle().Foreground(MatrixGreenGlow).Background(MatrixGreenDark)
	ProgressEmptyStyle  = lipgloss.NewStyle().Foreground(MatrixGray).Background(MatrixMuted)

	// Spinner / animaciones
	SpinnerStyle = lipgloss.NewStyle().Foreground(MatrixGreenGlow).Bold(true)
)

// ═══════════════════════════════════════════════════════════════
//  HELPERS VISUALES
// ═══════════════════════════════════════════════════════════════

func clampMin(v, min int) int {
	if v < min {
		return min
	}
	return v
}

func MatrixDivider(width int) string {
	return MutedStyle.Render(strings.Repeat("─", clampMin(width, 1)))
}

func MatrixDividerDouble(width int) string {
	return lipgloss.NewStyle().Foreground(MatrixGreenDim).Render(strings.Repeat("═", clampMin(width, 1)))
}

func MatrixHeader(text string, width int) string {
	padding := (width - len(text) - 4) / 2
	if padding < 0 {
		padding = 0
	}
	line := strings.Repeat("═", padding)
	return lipgloss.NewStyle().Foreground(MatrixGreenDim).Render(
		fmt.Sprintf("%s[ %s ]%s", line, text, line),
	)
}

func GlowText(text string) string {
	return lipgloss.NewStyle().
		Foreground(MatrixGreenGlow).
		Background(MatrixVoid).
		Bold(true).
		Render(text)
}

func DangerText(text string) string {
	return lipgloss.NewStyle().
		Foreground(MatrixRed).
		Background(MatrixVoid).
		Bold(true).
		Render(text)
}

func FormatBytes(b uint64) string {
	const unit = 1024
	if b < unit {
		return fmt.Sprintf("%d B", b)
	}
	div, exp := uint64(unit), 0
	for n := b / unit; n >= unit; n /= unit {
		div *= unit
		exp++
	}
	return fmt.Sprintf("%.2f %cB", float64(b)/float64(div), "KMGTPE"[exp])
}
