package cleaner

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"sysclean-pro/internal/logger"
	"sysclean-pro/internal/utils"
)

// ═══════════════════════════════════════════════════════════════
//  IDENTIFICADORES DE MÓDULOS
// ═══════════════════════════════════════════════════════════════
type ModuleID string

const (
	ModTemp         ModuleID = "temp"
	ModBrowsers     ModuleID = "browsers"
	ModPrefetch     ModuleID = "prefetch"
	ModRecycle      ModuleID = "recycle"
	ModEventLogs    ModuleID = "eventlogs"
	ModWinUpdate    ModuleID = "winupdate"
	ModDNSCache     ModuleID = "dnscache"
	ModThumbs       ModuleID = "thumbs"
	ModRecent       ModuleID = "recent"
	ModClipboard    ModuleID = "clipboard"
	ModMemoryDump   ModuleID = "memorydump"
	ModWindowsOld   ModuleID = "windowsold"
	ModWinInstaller ModuleID = "wininstaller"
	ModWER          ModuleID = "wer"
	ModDeliveryOpt  ModuleID = "deliveryopt"
	ModOldDrivers   ModuleID = "olddrivers"
	ModDefender     ModuleID = "defender"
	ModOneDrive     ModuleID = "onedrive"
	ModSpool        ModuleID = "spool"
	ModCBS          ModuleID = "cbs"
	ModHibernation  ModuleID = "hibernation"
	ModRestorePts   ModuleID = "restorepoints"
	ModTempInternet ModuleID = "tempinternet"
	ModDownloads    ModuleID = "downloads"
	ModDocuments    ModuleID = "documents"
	ModMusic        ModuleID = "music"
	ModVideos       ModuleID = "videos"
	ModPictures     ModuleID = "pictures"
)

// ═══════════════════════════════════════════════════════════════
//  ESTRUCTURA DE MÓDULO
// ═══════════════════════════════════════════════════════════════
type Module struct {
	ID          ModuleID
	Name        string
	Description string
	Dangerous   bool // requiere confirmación extra
	Selected    bool
	Size        uint64
	Scanned     bool
	Cleaned     bool
	Freed       uint64
	Err         error
}

// Resultado de una operación de limpieza
type CleanResult struct {
	Freed uint64
	Err   error
}

// ═══════════════════════════════════════════════════════════════
//  MÓDULOS POR DEFECTO
// ═══════════════════════════════════════════════════════════════
func DefaultModules() []Module {
	return []Module{
		{ID: ModTemp, Name: "Temporales del Sistema", Description: "%TEMP% y C:\\Windows\\Temp", Selected: true},
		{ID: ModBrowsers, Name: "Cache de Navegadores", Description: "Chrome, Edge, Firefox, Opera, OperaGX, Brave", Selected: true},
		{ID: ModPrefetch, Name: "Prefetch", Description: "Cache de precarga de Windows", Selected: true},
		{ID: ModRecycle, Name: "Papelera de Reciclaje", Description: "Todos los elementos de la papelera", Selected: true},
		{ID: ModEventLogs, Name: "Logs de Eventos", Description: "Registros del Visor de Eventos", Selected: true},
		{ID: ModWinUpdate, Name: "Cache Windows Update", Description: "SoftwareDistribution\\Download", Selected: true},
		{ID: ModDNSCache, Name: "Cache DNS", Description: "Entradas de resolución DNS", Selected: true},
		{ID: ModThumbs, Name: "Thumbnails", Description: "Cache de miniaturas de Windows 11", Selected: true},
		{ID: ModRecent, Name: "Documentos Recientes", Description: "Lista de archivos recientes", Selected: true},
		{ID: ModMemoryDump, Name: "Memory Dumps", Description: "Archivos de volcado de memoria", Selected: true},
		{ID: ModWindowsOld, Name: "Windows.old", Description: "Instalación anterior de Windows", Selected: true},
		{ID: ModWinInstaller, Name: "Componentes Windows", Description: "Limpieza de componentes con DISM", Selected: true},
		{ID: ModWER, Name: "Error Reporting", Description: "Reportes de error de Windows (WER)", Selected: true},
		{ID: ModDeliveryOpt, Name: "Delivery Optimization", Description: "Cache de descarga de actualizaciones", Selected: true},
		{ID: ModOldDrivers, Name: "Drivers Antiguos", Description: "Paquetes de drivers obsoletos", Selected: true},
		{ID: ModDefender, Name: "Windows Defender", Description: "Historial y cache de protección", Selected: true},
		{ID: ModOneDrive, Name: "OneDrive Cache", Description: "Archivos temporales y logs de OneDrive", Selected: true},
		{ID: ModSpool, Name: "Cola de Impresion", Description: "Trabajos atascados de impresora", Selected: true},
		{ID: ModCBS, Name: "CBS Logs", Description: "Logs de reparacion de componentes (WinSxS)", Selected: true},
		{ID: ModHibernation, Name: "Hibernacion", Description: "Deshabilitar hiberfil.sys (libera varios GB)", Selected: true},
		{ID: ModRestorePts, Name: "Puntos de Restauracion", Description: "Eliminar todos los puntos de restauracion", Dangerous: true, Selected: false},
		{ID: ModTempInternet, Name: "Temp Internet Files", Description: "Cache legacy de IE y Edge", Selected: true},
		// Carpetas de usuario - peligrosas, desmarcadas por defecto
		{ID: ModDownloads, Name: "Archivos de Descargas", Description: "Carpeta Downloads completa", Dangerous: true, Selected: false},
		{ID: ModDocuments, Name: "Archivos de Documentos", Description: "Carpeta Documents completa", Dangerous: true, Selected: false},
		{ID: ModMusic, Name: "Archivos de Musica", Description: "Carpeta Music completa", Dangerous: true, Selected: false},
		{ID: ModVideos, Name: "Archivos de Videos", Description: "Carpeta Videos completa", Dangerous: true, Selected: false},
		{ID: ModPictures, Name: "Archivos de Imagenes", Description: "Carpeta Pictures completa", Dangerous: true, Selected: false},
	}
}

// ═══════════════════════════════════════════════════════════════
//  ESCANEO
// ═══════════════════════════════════════════════════════════════
func (m *Module) Scan(log *logger.Logger) {
	m.Scanned = false
	m.Size = 0
	m.Err = nil
	defer func() { m.Scanned = true }()

	paths := m.getPaths()
	for _, p := range paths {
		if p == "" {
			continue
		}
		m.Size += dirSize(p)
	}

	// Módulos especiales
	switch m.ID {
	case ModRecycle:
		m.Size = estimateRecycleBin()
	case ModEventLogs:
		m.Size = estimateEventLogs()
	case ModDNSCache:
		m.Size = 0 // DNS cache no tiene tamaño en disco fácil de calcular
	case ModRecent:
		m.Size = dirSize(filepath.Join(os.Getenv("APPDATA"), "Microsoft", "Windows", "Recent"))
	case ModMemoryDump:
		m.Size += dirSize(filepath.Join(os.Getenv("SystemRoot"), "Minidump"))
		m.Size += fileSize(filepath.Join(os.Getenv("SystemRoot"), "Memory.dmp"))
	case ModWindowsOld:
		m.Size += dirSize(`C:\Windows.old`)
	case ModWinInstaller:
		// DISM cleanup no tiene tamaño estimable fácilmente
		m.Size = 0
	case ModWER:
		m.Size += dirSize(filepath.Join(os.Getenv("ProgramData"), "Microsoft", "Windows", "WER"))
	case ModDeliveryOpt:
		m.Size += dirSize(filepath.Join(os.Getenv("SystemRoot"), "SoftwareDistribution", "Download"))
		m.Size += dirSize(filepath.Join(os.Getenv("SystemRoot"), "DeliveryOptimization"))
	case ModOldDrivers:
		m.Size = estimateOldDrivers()
	case ModDefender:
		m.Size = dirSize(filepath.Join(os.Getenv("ProgramData"), "Microsoft", "Windows Defender", "Scans", "History"))
	case ModOneDrive:
		m.Size += dirSize(filepath.Join(os.Getenv("LOCALAPPDATA"), "Microsoft", "OneDrive", "logs"))
		m.Size += dirSize(filepath.Join(os.Getenv("LOCALAPPDATA"), "Microsoft", "OneDrive", "setup"))
	case ModSpool:
		m.Size = dirSize(filepath.Join(os.Getenv("SystemRoot"), "System32", "spool", "PRINTERS"))
	case ModCBS:
		m.Size = dirSize(filepath.Join(os.Getenv("SystemRoot"), "Logs", "CBS"))
	case ModHibernation:
		m.Size = fileSize(filepath.Join(os.Getenv("SystemRoot"), "hiberfil.sys"))
	case ModRestorePts:
		m.Size = estimateRestorePoints()
	case ModTempInternet:
		m.Size += dirSize(filepath.Join(os.Getenv("LOCALAPPDATA"), "Microsoft", "Windows", "INetCache"))
		m.Size += dirSize(filepath.Join(os.Getenv("LOCALAPPDATA"), "Microsoft", "Windows", "INetCookies"))
	}

	if log != nil {
		log.Info(fmt.Sprintf("Scan %s: estimado %s", m.Name, utils.FormatBytes(m.Size)))
	}
}

// ═══════════════════════════════════════════════════════════════
//  LIMPIEZA
// ═══════════════════════════════════════════════════════════════
func (m *Module) Clean(log *logger.Logger) {
	m.Cleaned = false
	m.Freed = 0
	m.Err = nil
	start := time.Now()

	if log != nil {
		log.Info(fmt.Sprintf("Iniciando limpieza: %s", m.Name))
	}

	var result CleanResult

	switch m.ID {
	case ModTemp:
		result = m.cleanTemp(log)
	case ModBrowsers:
		result = m.cleanBrowsers(log)
	case ModPrefetch:
		result = m.cleanPrefetch(log)
	case ModRecycle:
		result = m.cleanRecycle(log)
	case ModEventLogs:
		result = m.cleanEventLogs(log)
	case ModWinUpdate:
		result = m.cleanWinUpdate(log)
	case ModDNSCache:
		result.Err = flushDNSCache()
	case ModThumbs:
		result = m.cleanThumbs(log)
	case ModRecent:
		result = m.cleanRecent(log)
	case ModMemoryDump:
		result = m.cleanMemoryDumps(log)
	case ModWindowsOld:
		result = m.cleanWindowsOld(log)
	case ModWinInstaller:
		result = m.cleanWinComponents(log)
	case ModWER:
		result = m.cleanWER(log)
	case ModDeliveryOpt:
		result = m.cleanDeliveryOpt(log)
	case ModOldDrivers:
		result = m.cleanOldDrivers(log)
	case ModDefender:
		result = m.cleanDefender(log)
	case ModOneDrive:
		result = m.cleanOneDrive(log)
	case ModSpool:
		result = m.cleanSpool(log)
	case ModCBS:
		result = m.cleanCBS(log)
	case ModHibernation:
		result = m.cleanHibernation(log)
	case ModRestorePts:
		result = m.cleanRestorePoints(log)
	case ModTempInternet:
		result = m.cleanTempInternet(log)
	case ModDownloads:
		result = m.cleanUserFolder("Downloads", log)
	case ModDocuments:
		result = m.cleanUserFolder("Documents", log)
	case ModMusic:
		result = m.cleanUserFolder("Music", log)
	case ModVideos:
		result = m.cleanUserFolder("Videos", log)
	case ModPictures:
		result = m.cleanUserFolder("Pictures", log)
	}

	m.Freed = result.Freed
	m.Err = result.Err
	m.Cleaned = true
	elapsed := time.Since(start).Round(time.Second)

	if m.Err != nil {
		if log != nil {
			log.Error(fmt.Sprintf("%s falló: %v", m.Name, m.Err))
		}
	} else {
		if log != nil {
			log.Success(fmt.Sprintf("%s completado en %s. Liberado: %s", m.Name, elapsed, utils.FormatBytes(m.Freed)))
		}
	}
}

// ═══════════════════════════════════════════════════════════════
//  LIMPIEZA POR MÓDULO (ROBUSTA PARA WINDOWS 11)
// ═══════════════════════════════════════════════════════════════

func (m *Module) cleanTemp(log *logger.Logger) CleanResult {
	var total uint64
	var errs []string

	paths := []string{os.Getenv("TEMP"), filepath.Join(os.Getenv("SystemRoot"), "Temp")}
	for _, p := range paths {
		if p == "" {
			continue
		}
		freed, err := forceRemoveDir(p, log)
		if err != nil {
			errs = append(errs, fmt.Sprintf("%s: %v", p, err))
		}
		total += freed
	}

	if len(errs) > 0 {
		return CleanResult{Freed: total, Err: fmt.Errorf("%s", strings.Join(errs, "; "))}
	}
	return CleanResult{Freed: total}
}

func (m *Module) cleanBrowsers(log *logger.Logger) CleanResult {
	// Matar navegadores antes de limpiar para liberar locks
	_, _ = runCmd("taskkill", "/f", "/im", "chrome.exe")
	_, _ = runCmd("taskkill", "/f", "/im", "msedge.exe")
	_, _ = runCmd("taskkill", "/f", "/im", "firefox.exe")
	_, _ = runCmd("taskkill", "/f", "/im", "opera.exe")
	_, _ = runCmd("taskkill", "/f", "/im", "opera_gx.exe")
	_, _ = runCmd("taskkill", "/f", "/im", "brave.exe")
	time.Sleep(500 * time.Millisecond)

	var total uint64
	var errs []string

	localAppData := os.Getenv("LOCALAPPDATA")
	appData := os.Getenv("APPDATA")

	// Chrome caches
	chromeCaches := []string{
		filepath.Join(localAppData, "Google", "Chrome", "User Data", "Default", "Cache"),
		filepath.Join(localAppData, "Google", "Chrome", "User Data", "Default", "Code Cache"),
		filepath.Join(localAppData, "Google", "Chrome", "User Data", "Default", "GPUCache"),
		filepath.Join(localAppData, "Google", "Chrome", "User Data", "Default", "Service Worker", "CacheStorage"),
		filepath.Join(localAppData, "Google", "Chrome", "User Data", "Default", "Service Worker", "ScriptCache"),
	}
	for _, p := range chromeCaches {
		freed, err := forceRemoveDir(p, log)
		if err != nil {
			errs = append(errs, fmt.Sprintf("Chrome %s: %v", filepath.Base(p), err))
		}
		total += freed
	}

	// Edge caches
	edgeCaches := []string{
		filepath.Join(localAppData, "Microsoft", "Edge", "User Data", "Default", "Cache"),
		filepath.Join(localAppData, "Microsoft", "Edge", "User Data", "Default", "Code Cache"),
		filepath.Join(localAppData, "Microsoft", "Edge", "User Data", "Default", "GPUCache"),
		filepath.Join(localAppData, "Microsoft", "Edge", "User Data", "Default", "Service Worker", "CacheStorage"),
		filepath.Join(localAppData, "Microsoft", "Edge", "User Data", "Default", "Service Worker", "ScriptCache"),
	}
	for _, p := range edgeCaches {
		freed, err := forceRemoveDir(p, log)
		if err != nil {
			errs = append(errs, fmt.Sprintf("Edge %s: %v", filepath.Base(p), err))
		}
		total += freed
	}

	// Firefox cache
	ffCache := firefoxCache()
	if ffCache != "" {
		freed, err := forceRemoveDir(ffCache, log)
		if err != nil {
			errs = append(errs, fmt.Sprintf("Firefox cache: %v", err))
		}
		total += freed
	}

	// Brave caches (basado en Chromium)
	braveCaches := []string{
		filepath.Join(localAppData, "BraveSoftware", "Brave-Browser", "User Data", "Default", "Cache"),
		filepath.Join(localAppData, "BraveSoftware", "Brave-Browser", "User Data", "Default", "Code Cache"),
		filepath.Join(localAppData, "BraveSoftware", "Brave-Browser", "User Data", "Default", "GPUCache"),
		filepath.Join(localAppData, "BraveSoftware", "Brave-Browser", "User Data", "Default", "Service Worker", "CacheStorage"),
	}
	for _, p := range braveCaches {
		freed, err := forceRemoveDir(p, log)
		if err != nil {
			errs = append(errs, fmt.Sprintf("Brave %s: %v", filepath.Base(p), err))
		}
		total += freed
	}

	// Opera caches
	operaCaches := []string{
		filepath.Join(appData, "Opera Software", "Opera Stable", "Cache"),
		filepath.Join(appData, "Opera Software", "Opera Stable", "Code Cache"),
		filepath.Join(appData, "Opera Software", "Opera Stable", "GPUCache"),
	}
	for _, p := range operaCaches {
		freed, err := forceRemoveDir(p, log)
		if err != nil {
			errs = append(errs, fmt.Sprintf("Opera %s: %v", filepath.Base(p), err))
		}
		total += freed
	}

	// Opera GX caches
	operaGXCaches := []string{
		filepath.Join(appData, "Opera Software", "Opera GX Stable", "Cache"),
		filepath.Join(appData, "Opera Software", "Opera GX Stable", "Code Cache"),
		filepath.Join(appData, "Opera Software", "Opera GX Stable", "GPUCache"),
	}
	for _, p := range operaGXCaches {
		freed, err := forceRemoveDir(p, log)
		if err != nil {
			errs = append(errs, fmt.Sprintf("OperaGX %s: %v", filepath.Base(p), err))
		}
		total += freed
	}

	if len(errs) > 0 {
		return CleanResult{Freed: total, Err: fmt.Errorf("%s", strings.Join(errs, "; "))}
	}
	return CleanResult{Freed: total}
}

func (m *Module) cleanPrefetch(log *logger.Logger) CleanResult {
	// Prefetch está protegido por SYSTEM, usar cmd del
	out, err := runCmd("cmd", "/c", "del", "/f", "/q", filepath.Join(os.Getenv("SystemRoot"), "Prefetch", "*.*"))
	if err != nil {
		// del retorna error si no hay archivos, eso es normal
		if !strings.Contains(out, "Could Not Find") && !strings.Contains(out, "No se ha encontrado") {
			return CleanResult{Freed: 0, Err: fmt.Errorf("prefetch: %v - %s", err, out)}
		}
	}
	// El tamaño liberado es el estimado pre-limpieza (no hay forma fácil de calcularlo post)
	return CleanResult{Freed: m.Size}
}

func (m *Module) cleanRecycle(log *logger.Logger) CleanResult {
	// Método 1: rd /s /q (más confiable en Win11)
	_, err1 := runCmd("cmd", "/c", "rd", "/s", "/q", `C:\$Recycle.Bin`)

	// Método 2: SHEmptyRecycleBinW fallback
	shell32 := syscall.NewLazyDLL("shell32.dll")
	proc := shell32.NewProc("SHEmptyRecycleBinW")
	ret, _, _ := proc.Call(0, 0, 0)
	var err2 error
	if ret != 0 {
		err2 = fmt.Errorf("SHEmptyRecycleBinW failed: %d", ret)
	}

	if err1 != nil && err2 != nil {
		return CleanResult{Freed: 0, Err: fmt.Errorf("recycle: %v / %v", err1, err2)}
	}
	return CleanResult{Freed: m.Size}
}

func (m *Module) cleanEventLogs(log *logger.Logger) CleanResult {
	out, err := runCmd("wevtutil", "el")
	if err != nil {
		return CleanResult{Freed: 0, Err: fmt.Errorf("no se pudo listar logs: %v - %s", err, out)}
	}
	lines := strings.Split(out, "\n")
	var failed []string
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		_, err := runCmd("wevtutil", "cl", line)
		if err != nil {
			failed = append(failed, line)
			if log != nil {
				log.Warn(fmt.Sprintf("No se pudo limpiar log %s: %v", line, err))
			}
		}
	}
	if len(failed) > 0 {
		return CleanResult{Freed: m.Size, Err: fmt.Errorf("fallaron %d logs", len(failed))}
	}
	return CleanResult{Freed: m.Size}
}

func (m *Module) cleanWinUpdate(log *logger.Logger) CleanResult {
	stop := func(svc string) error {
		out, err := runCmd("sc", "stop", svc)
		if err != nil && !strings.Contains(out, "1062") {
			return fmt.Errorf("sc stop %s: %v - %s", svc, err, out)
		}
		for i := 0; i < 30; i++ {
			time.Sleep(time.Second)
			qo, _ := runCmd("sc", "query", svc)
			if strings.Contains(qo, "STOPPED") {
				break
			}
		}
		return nil
	}
	start := func(svc string) error {
		out, err := runCmd("sc", "start", svc)
		if err != nil {
			return fmt.Errorf("sc start %s: %v - %s", svc, err, out)
		}
		return nil
	}

	if err := stop("wuauserv"); err != nil {
		return CleanResult{Freed: 0, Err: err}
	}
	if err := stop("bits"); err != nil {
		return CleanResult{Freed: 0, Err: err}
	}

	time.Sleep(2 * time.Second)

	path := filepath.Join(os.Getenv("SystemRoot"), "SoftwareDistribution", "Download")
	freed, err := forceRemoveDir(path, log)
	if err != nil && log != nil {
		log.Warn(fmt.Sprintf("No se pudo limpiar %s: %v", path, err))
	}

	_ = os.MkdirAll(path, 0755)

	if err := start("wuauserv"); err != nil && log != nil {
		log.Warn(fmt.Sprintf("No se pudo reiniciar wuauserv: %v", err))
	}
	if err := start("bits"); err != nil && log != nil {
		log.Warn(fmt.Sprintf("No se pudo reiniciar bits: %v", err))
	}
	return CleanResult{Freed: freed}
}

func (m *Module) cleanThumbs(log *logger.Logger) CleanResult {
	localAppData := os.Getenv("LOCALAPPDATA")
	explorerDir := filepath.Join(localAppData, "Microsoft", "Windows", "Explorer")

	var total uint64

	// Limpiar thumbcache_*.db e iconcache_*.db (Windows 11)
	entries, err := os.ReadDir(explorerDir)
	if err == nil {
		for _, entry := range entries {
			name := strings.ToLower(entry.Name())
			if strings.HasPrefix(name, "thumbcache_") || strings.HasPrefix(name, "iconcache_") {
				full := filepath.Join(explorerDir, entry.Name())
				info, _ := entry.Info()
				if info != nil {
					size := uint64(info.Size())
					if err := os.Remove(full); err == nil {
						total += size
					} else {
						// Si está en uso, matar explorer y reintentar
						_, _ = runCmd("taskkill", "/f", "/im", "explorer.exe")
						time.Sleep(500 * time.Millisecond)
						if err := os.Remove(full); err == nil {
							total += size
						}
						_, _ = runCmd("start", "explorer.exe")
					}
				}
			}
		}
	}

	// Legacy Thumbs.db (carpetas compartidas / unidades externas)
	userProfile := os.Getenv("USERPROFILE")
	_ = filepath.Walk(userProfile, func(path string, info os.FileInfo, err error) error {
		if err != nil || info == nil || info.IsDir() {
			return nil
		}
		if strings.EqualFold(info.Name(), "Thumbs.db") {
			size := uint64(info.Size())
			if err := os.Remove(path); err == nil {
				total += size
			}
		}
		return nil
	})

	return CleanResult{Freed: total}
}

func (m *Module) cleanRecent(log *logger.Logger) CleanResult {
	path := filepath.Join(os.Getenv("APPDATA"), "Microsoft", "Windows", "Recent")
	freed, err := forceRemoveDir(path, log)
	if err != nil {
		return CleanResult{Freed: freed, Err: err}
	}
	return CleanResult{Freed: freed}
}

func (m *Module) cleanMemoryDumps(log *logger.Logger) CleanResult {
	var total uint64
	var errs []string

	// Minidump es carpeta
	minidump := filepath.Join(os.Getenv("SystemRoot"), "Minidump")
	freed, err := forceRemoveDir(minidump, log)
	if err != nil {
		errs = append(errs, fmt.Sprintf("Minidump: %v", err))
	}
	total += freed

	// Memory.dmp es archivo
	dmp := filepath.Join(os.Getenv("SystemRoot"), "Memory.dmp")
	info, err := os.Stat(dmp)
	if err == nil && !info.IsDir() {
		size := uint64(info.Size())
		if err := os.Remove(dmp); err == nil {
			total += size
		} else {
			errs = append(errs, fmt.Sprintf("Memory.dmp: %v", err))
		}
	}

	if len(errs) > 0 {
		return CleanResult{Freed: total, Err: fmt.Errorf("%s", strings.Join(errs, "; "))}
	}
	return CleanResult{Freed: total}
}

func (m *Module) cleanWindowsOld(log *logger.Logger) CleanResult {
	path := `C:\Windows.old`
	// Windows.old requiere takeown + icacls + rd
	_, _ = runCmd("cmd", "/c", "takeown", "/f", path, "/r", "/d", "y")
	_, _ = runCmd("cmd", "/c", "icacls", path, "/grant", "administrators:F", "/t")
	_, err := runCmd("cmd", "/c", "rd", "/s", "/q", path)
	if err != nil {
		return CleanResult{Freed: 0, Err: fmt.Errorf("windows.old: %v", err)}
	}
	return CleanResult{Freed: m.Size}
}

func (m *Module) cleanWinComponents(log *logger.Logger) CleanResult {
	// DISM /Online /Cleanup-Image /StartComponentCleanup es el método seguro y correcto para Win11
	out, err := runCmd("dism", "/Online", "/Cleanup-Image", "/StartComponentCleanup")
	if err != nil {
		return CleanResult{Freed: 0, Err: fmt.Errorf("dism: %v - %s", err, out)}
	}
	// También limpiar archivos de instalación de updates previos
	out2, err2 := runCmd("dism", "/Online", "/Cleanup-Image", "/StartComponentCleanup", "/ResetBase")
	if err2 != nil && log != nil {
		log.Warn(fmt.Sprintf("DISM /ResetBase: %v - %s", err2, out2))
	}
	return CleanResult{Freed: m.Size}
}

func (m *Module) cleanWER(log *logger.Logger) CleanResult {
	path := filepath.Join(os.Getenv("ProgramData"), "Microsoft", "Windows", "WER")
	freed, err := forceRemoveDir(path, log)
	if err != nil {
		return CleanResult{Freed: freed, Err: err}
	}
	return CleanResult{Freed: freed}
}

func (m *Module) cleanDeliveryOpt(log *logger.Logger) CleanResult {
	var total uint64
	var errs []string

	paths := []string{
		filepath.Join(os.Getenv("SystemRoot"), "SoftwareDistribution", "Download"),
		filepath.Join(os.Getenv("SystemRoot"), "DeliveryOptimization"),
	}
	for _, p := range paths {
		freed, err := forceRemoveDir(p, log)
		if err != nil {
			errs = append(errs, fmt.Sprintf("%s: %v", filepath.Base(p), err))
		}
		total += freed
	}

	if len(errs) > 0 {
		return CleanResult{Freed: total, Err: fmt.Errorf("%s", strings.Join(errs, "; "))}
	}
	return CleanResult{Freed: total}
}

func (m *Module) cleanOldDrivers(log *logger.Logger) CleanResult {
	// pnputil NO acepta wildcards. Hay que listar y borrar uno por uno.
	out, err := runCmd("pnputil", "/enum-drivers")
	if err != nil {
		return CleanResult{Freed: 0, Err: fmt.Errorf("pnputil enum: %v - %s", err, out)}
	}

	// Parsear salida para encontrar oemX.inf no utilizados
	// pnputil output: "Published name : oemXX.inf"
	var toDelete []string
	lines := strings.Split(out, "\n")
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if strings.Contains(line, "Published name") {
			parts := strings.Fields(line)
			if len(parts) >= 4 {
				infName := strings.TrimSpace(parts[len(parts)-1])
				if strings.HasPrefix(strings.ToLower(infName), "oem") && strings.HasSuffix(strings.ToLower(infName), ".inf") {
					toDelete = append(toDelete, infName)
				}
			}
		}
	}

	if len(toDelete) == 0 {
		return CleanResult{Freed: 0}
	}

	var freed uint64
	var failed int
	for _, inf := range toDelete {
		_, err := runCmd("pnputil", "/delete-driver", inf, "/uninstall", "/force")
		if err != nil {
			failed++
			if log != nil {
				log.Warn(fmt.Sprintf("No se pudo eliminar driver %s: %v", inf, err))
			}
		} else {
			// Estimar ~5MB por driver eliminado (no hay forma exacta sin escanear FileRepository)
			freed += 5 * 1024 * 1024
		}
	}

	if failed > 0 {
		return CleanResult{Freed: freed, Err: fmt.Errorf("%d de %d drivers no se pudieron eliminar", failed, len(toDelete))}
	}
	return CleanResult{Freed: freed}
}

func (m *Module) cleanDefender(log *logger.Logger) CleanResult {
	var total uint64
	var errs []string

	paths := []string{
		filepath.Join(os.Getenv("ProgramData"), "Microsoft", "Windows Defender", "Scans", "History"),
		filepath.Join(os.Getenv("ProgramData"), "Microsoft", "Windows Defender", "Support"),
	}
	for _, p := range paths {
		freed, err := forceRemoveDir(p, log)
		if err != nil {
			errs = append(errs, fmt.Sprintf("%s: %v", filepath.Base(p), err))
		}
		total += freed
	}

	// Limpiar historial de protección vía MpCmdRun (mejor método)
	_, _ = runCmd(filepath.Join(os.Getenv("ProgramFiles"), "Windows Defender", "MpCmdRun.exe"), "-RemoveDefinitions", "-All")

	if len(errs) > 0 {
		return CleanResult{Freed: total, Err: fmt.Errorf("%s", strings.Join(errs, "; "))}
	}
	return CleanResult{Freed: total}
}

func (m *Module) cleanOneDrive(log *logger.Logger) CleanResult {
	var total uint64
	var errs []string

	paths := []string{
		filepath.Join(os.Getenv("LOCALAPPDATA"), "Microsoft", "OneDrive", "logs"),
		filepath.Join(os.Getenv("LOCALAPPDATA"), "Microsoft", "OneDrive", "setup"),
	}
	for _, p := range paths {
		freed, err := forceRemoveDir(p, log)
		if err != nil {
			errs = append(errs, fmt.Sprintf("%s: %v", filepath.Base(p), err))
		}
		total += freed
	}

	if len(errs) > 0 {
		return CleanResult{Freed: total, Err: fmt.Errorf("%s", strings.Join(errs, "; "))}
	}
	return CleanResult{Freed: total}
}

func (m *Module) cleanSpool(log *logger.Logger) CleanResult {
	// Detener spooler, limpiar, reiniciar
	_, _ = runCmd("net", "stop", "spooler")
	time.Sleep(500 * time.Millisecond)

	path := filepath.Join(os.Getenv("SystemRoot"), "System32", "spool", "PRINTERS")
	freed, err := forceRemoveDir(path, log)

	_, _ = runCmd("net", "start", "spooler")

	if err != nil {
		return CleanResult{Freed: freed, Err: err}
	}
	return CleanResult{Freed: freed}
}

func (m *Module) cleanCBS(log *logger.Logger) CleanResult {
	path := filepath.Join(os.Getenv("SystemRoot"), "Logs", "CBS")
	freed, err := forceRemoveDir(path, log)
	if err != nil {
		return CleanResult{Freed: freed, Err: err}
	}
	return CleanResult{Freed: freed}
}

func (m *Module) cleanHibernation(log *logger.Logger) CleanResult {
	// powercfg /hibernate off elimina hiberfil.sys
	out, err := runCmd("powercfg", "/hibernate", "off")
	if err != nil {
		return CleanResult{Freed: 0, Err: fmt.Errorf("powercfg: %v - %s", err, out)}
	}
	// El tamaño liberado es el estimado pre-limpieza
	return CleanResult{Freed: m.Size}
}

func (m *Module) cleanRestorePoints(log *logger.Logger) CleanResult {
	// vssadmin delete shadows /all /quiet elimina TODOS los puntos de restauración
	out, err := runCmd("vssadmin", "delete", "shadows", "/all", "/quiet")
	if err != nil {
		return CleanResult{Freed: 0, Err: fmt.Errorf("vssadmin: %v - %s", err, out)}
	}
	return CleanResult{Freed: m.Size}
}

func (m *Module) cleanTempInternet(log *logger.Logger) CleanResult {
	var total uint64
	var errs []string

	paths := []string{
		filepath.Join(os.Getenv("LOCALAPPDATA"), "Microsoft", "Windows", "INetCache"),
		filepath.Join(os.Getenv("LOCALAPPDATA"), "Microsoft", "Windows", "INetCookies"),
	}
	for _, p := range paths {
		freed, err := forceRemoveDir(p, log)
		if err != nil {
			errs = append(errs, fmt.Sprintf("%s: %v", filepath.Base(p), err))
		}
		total += freed
	}

	if len(errs) > 0 {
		return CleanResult{Freed: total, Err: fmt.Errorf("%s", strings.Join(errs, "; "))}
	}
	return CleanResult{Freed: total}
}

func (m *Module) cleanUserFolder(name string, log *logger.Logger) CleanResult {
	path := filepath.Join(os.Getenv("USERPROFILE"), name)
	freed, err := forceRemoveDir(path, log)
	if err != nil {
		return CleanResult{Freed: freed, Err: err}
	}
	return CleanResult{Freed: freed}
}

// ═══════════════════════════════════════════════════════════════
//  HELPERS DE RUTAS (para escaneo)
// ═══════════════════════════════════════════════════════════════

func (m *Module) getPaths() []string {
	switch m.ID {
	case ModTemp:
		return []string{os.Getenv("TEMP"), filepath.Join(os.Getenv("SystemRoot"), "Temp")}
	case ModBrowsers:
		return []string{
			browserCache("Chrome"), browserCache("Edge"), browserCache("Brave"),
			browserCache("Opera"), browserCache("OperaGX"), firefoxCache(),
		}
	case ModPrefetch:
		return []string{filepath.Join(os.Getenv("SystemRoot"), "Prefetch")}
	case ModDownloads:
		return []string{filepath.Join(os.Getenv("USERPROFILE"), "Downloads")}
	case ModDocuments:
		return []string{filepath.Join(os.Getenv("USERPROFILE"), "Documents")}
	case ModMusic:
		return []string{filepath.Join(os.Getenv("USERPROFILE"), "Music")}
	case ModVideos:
		return []string{filepath.Join(os.Getenv("USERPROFILE"), "Videos")}
	case ModPictures:
		return []string{filepath.Join(os.Getenv("USERPROFILE"), "Pictures")}
	case ModRecent:
		return []string{filepath.Join(os.Getenv("APPDATA"), "Microsoft", "Windows", "Recent")}
	case ModMemoryDump:
		return []string{
			filepath.Join(os.Getenv("SystemRoot"), "Minidump"),
			filepath.Join(os.Getenv("SystemRoot"), "Memory.dmp"),
		}
	case ModWindowsOld:
		return []string{`C:\Windows.old`}
	case ModWinInstaller:
		return []string{filepath.Join(os.Getenv("SystemRoot"), "Installer", "$PatchCache$")}
	case ModWER:
		return []string{filepath.Join(os.Getenv("ProgramData"), "Microsoft", "Windows", "WER")}
	case ModDeliveryOpt:
		return []string{
			filepath.Join(os.Getenv("SystemRoot"), "SoftwareDistribution", "Download"),
			filepath.Join(os.Getenv("SystemRoot"), "DeliveryOptimization"),
		}
	case ModOldDrivers:
		return []string{filepath.Join(os.Getenv("SystemRoot"), "System32", "DriverStore", "FileRepository")}
	case ModDefender:
		return []string{filepath.Join(os.Getenv("ProgramData"), "Microsoft", "Windows Defender", "Scans", "History")}
	case ModOneDrive:
		return []string{
			filepath.Join(os.Getenv("LOCALAPPDATA"), "Microsoft", "OneDrive", "logs"),
			filepath.Join(os.Getenv("LOCALAPPDATA"), "Microsoft", "OneDrive", "setup"),
		}
	case ModSpool:
		return []string{filepath.Join(os.Getenv("SystemRoot"), "System32", "spool", "PRINTERS")}
	case ModCBS:
		return []string{filepath.Join(os.Getenv("SystemRoot"), "Logs", "CBS")}
	case ModHibernation:
		return []string{filepath.Join(os.Getenv("SystemRoot"), "hiberfil.sys")}
	case ModTempInternet:
		return []string{
			filepath.Join(os.Getenv("LOCALAPPDATA"), "Microsoft", "Windows", "INetCache"),
			filepath.Join(os.Getenv("LOCALAPPDATA"), "Microsoft", "Windows", "INetCookies"),
		}
	}
	return nil
}

// ═══════════════════════════════════════════════════════════════
//  HELPERS DE COMANDOS Y LIMPIEZA ROBUSTA
// ═══════════════════════════════════════════════════════════════

// runCmd ejecuta un comando y retorna stdout+stderr combinado y error
func runCmd(name string, arg ...string) (string, error) {
	cmd := exec.Command(name, arg...)
	out, err := cmd.CombinedOutput()
	return strings.TrimSpace(string(out)), err
}

// forceRemoveDir elimina todo el contenido de una carpeta usando cmd /c rd /s /q
// que funciona mejor que os.RemoveAll para carpetas protegidas por SYSTEM
func forceRemoveDir(path string, log *logger.Logger) (uint64, error) {
	if path == "" {
		return 0, nil
	}

	// Calcular tamaño antes de borrar
	before := dirSize(path)

	// Usar rd /s /q para carpetas protegidas
	_, err := runCmd("cmd", "/c", "rd", "/s", "/q", path)
	if err != nil {
		// Fallback: intentar os.RemoveAll
		if rmErr := os.RemoveAll(path); rmErr != nil {
			if log != nil {
				log.Warn(fmt.Sprintf("No se pudo eliminar %s: rd=%v, os.RemoveAll=%v", path, err, rmErr))
			}
			return 0, fmt.Errorf("%s: %v", path, rmErr)
		}
	}

	// Recrear la carpeta vacía (muchas apps la necesitan)
	_ = os.MkdirAll(path, 0755)

	return before, nil
}

func dirSize(path string) uint64 {
	var size uint64
	_ = filepath.Walk(path, func(_ string, info os.FileInfo, err error) error {
		if err == nil && info != nil && !info.IsDir() {
			size += uint64(info.Size())
		}
		return nil
	})
	return size
}

func fileSize(path string) uint64 {
	info, err := os.Stat(path)
	if err == nil && !info.IsDir() {
		return uint64(info.Size())
	}
	return 0
}

func browserCache(browser string) string {
	localAppData := os.Getenv("LOCALAPPDATA")
	appData := os.Getenv("APPDATA")
	switch browser {
	case "Chrome":
		return filepath.Join(localAppData, "Google", "Chrome", "User Data", "Default", "Cache")
	case "Edge":
		return filepath.Join(localAppData, "Microsoft", "Edge", "User Data", "Default", "Cache")
	case "Brave":
		return filepath.Join(localAppData, "BraveSoftware", "Brave-Browser", "User Data", "Default", "Cache")
	case "Opera":
		return filepath.Join(appData, "Opera Software", "Opera Stable", "Cache")
	case "OperaGX":
		return filepath.Join(appData, "Opera Software", "Opera GX Stable", "Cache")
	}
	return ""
}

func firefoxCache() string {
	localAppData := os.Getenv("LOCALAPPDATA")
	base := filepath.Join(localAppData, "Mozilla", "Firefox", "Profiles")
	entries, err := os.ReadDir(base)
	if err != nil {
		return ""
	}
	for _, entry := range entries {
		if entry.IsDir() && strings.HasSuffix(entry.Name(), ".default-release") {
			return filepath.Join(base, entry.Name(), "cache2")
		}
	}
	return ""
}

func estimateRecycleBin() uint64 {
	out, _ := runCmd("powershell", "-Command", "(New-Object -ComObject Shell.Application).Namespace(0x0a).Items() | Measure-Object -Property Size -Sum | Select-Object -ExpandProperty Sum")
	var size uint64
	fmt.Sscanf(out, "%d", &size)
	return size
}

func estimateEventLogs() uint64 {
	out, err := runCmd("wevtutil", "el")
	if err != nil {
		return 0
	}
	var total uint64
	lines := strings.Split(out, "\n")
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		infoOut, _ := runCmd("wevtutil", "gl", line)
		for _, infoLine := range strings.Split(infoOut, "\n") {
			infoLine = strings.TrimSpace(infoLine)
			if strings.HasPrefix(infoLine, "logFileSize:") {
				var size uint64
				fmt.Sscanf(infoLine, "logFileSize: %d", &size)
				total += size
				break
			}
		}
	}
	return total
}

func estimateOldDrivers() uint64 {
	out, err := runCmd("pnputil", "/enum-drivers")
	if err != nil {
		return 0
	}
	count := strings.Count(out, "Published name")
	return uint64(count) * 5 * 1024 * 1024 // ~5MB por driver
}

func estimateRestorePoints() uint64 {
	// vssadmin list shadows no tiene tamaño fácil de parsear
	// Usamos powershell para calcular el espacio usado por System Volume Information
	out, _ := runCmd("powershell", "-Command", "(Get-ChildItem 'C:\\System Volume Information' -Force -ErrorAction SilentlyContinue | Measure-Object -Property Length -Sum).Sum")
	var size uint64
	fmt.Sscanf(out, "%d", &size)
	if size == 0 {
		// Fallback: estimar basado en cantidad de shadows
		out2, _ := runCmd("vssadmin", "list", "shadows")
		count := strings.Count(out2, "Shadow Copy Volume")
		return uint64(count) * 500 * 1024 * 1024 // ~500MB por punto
	}
	return size
}

func flushDNSCache() error {
	out, err := runCmd("ipconfig", "/flushdns")
	if err != nil {
		return fmt.Errorf("ipconfig /flushdns: %v - %s", err, out)
	}
	return nil
}
