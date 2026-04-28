package app

import (
	"time"

	"github.com/charmbracelet/bubbles/progress"
	"github.com/charmbracelet/bubbles/spinner"
	tea "github.com/charmbracelet/bubbletea"

	"sysclean-pro/internal/cleaner"
	"sysclean-pro/internal/logger"
	"sysclean-pro/internal/ui"
)

// ═══════════════════════════════════════════════════════════════
//  ESTADOS DE LA APLICACIÓN
// ═══════════════════════════════════════════════════════════════
type state int

const (
	stateAdmin state = iota
	stateDashboard
	stateScanning
	stateCleaning
	stateConfirmDanger
	stateAdvancedProfile
	stateResettingBrowser
	stateConfirmResetBrowser
	stateError
)

func (s state) String() string {
	switch s {
	case stateAdmin:
		return "ADMIN_CHECK"
	case stateDashboard:
		return "DASHBOARD"
	case stateScanning:
		return "SCANNING"
	case stateCleaning:
		return "CLEANING"
	case stateConfirmDanger:
		return "CONFIRM_DANGER"
	case stateAdvancedProfile:
		return "ADVANCED_PROFILE"
	case stateResettingBrowser:
		return "RESETTING_BROWSER"
	case stateConfirmResetBrowser:
		return "CONFIRM_RESET_BROWSER"
	case stateError:
		return "ERROR"
	default:
		return "UNKNOWN"
	}
}

// ═══════════════════════════════════════════════════════════════
//  MENSAJES CUSTOM
// ═══════════════════════════════════════════════════════════════
type adminMsg struct {
	ok  bool
	err error
}

type scanDoneMsg struct {
	idx int
	mod cleaner.Module
}

type cleanDoneMsg struct {
	idx int
	mod cleaner.Module
}

type logMsg string

type tickMsg time.Time

// ═══════════════════════════════════════════════════════════════
//  MODELO PRINCIPAL
// ═══════════════════════════════════════════════════════════════
type model struct {
	state         state
	modules       []cleaner.Module
	cursor        int
	logger        *logger.Logger
	spinner       spinner.Model
	prog          progress.Model
	logLines      []string
	width         int
	height        int
	err           error
	currentIdx    int
	totalFreed    uint64
	isWorking     bool
	isScanning    bool // true mientras escanea inline en el dashboard
	showDebug     bool // true muestra panel de log con tecla D
	previousState state // para volver de confirmación

	// Advanced Profile section
	advancedCursor  int
	browsers        []cleaner.BrowserProfile
	selectedBrowser int
}

func NewModel() model {
	log := logger.New()

	s := spinner.New()
	s.Spinner = spinner.Dot
	s.Style = ui.SpinnerStyle

	p := progress.New(progress.WithDefaultGradient())
	p.Width = 40
	p.ShowPercentage = true

	return model{
		state:           stateAdmin,
		modules:         cleaner.DefaultModules(),
		logger:          log,
		spinner:         s,
		prog:            p,
		logLines:        []string{},
		browsers:        cleaner.DefaultBrowserProfiles(),
		selectedBrowser: -1,
	}
}

func (m model) Init() tea.Cmd {
	return tea.Batch(
		m.spinner.Tick,
		checkAdminCmd(),
	)
}
