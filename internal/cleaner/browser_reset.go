package cleaner

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"

	"sysclean-pro/internal/logger"
	"sysclean-pro/internal/utils"
)

// ═══════════════════════════════════════════════════════════════
//  PERFILES DE NAVEGADOR PARA RESETEO
// ═══════════════════════════════════════════════════════════════

type BrowserProfile struct {
	Name        string
	ID          string
	Description string
	ProfilePath string // ruta base del perfil (resuelta dinámicamente)
	Dangerous   bool   // resetear es destructivo
}

// DefaultBrowserProfiles retorna perfiles para todos los navegadores soportados.
// Las rutas se resuelven dinámicamente buscando en múltiples ubicaciones probables.
func DefaultBrowserProfiles() []BrowserProfile {
	localAppData := os.Getenv("LOCALAPPDATA")
	appData := os.Getenv("APPDATA")
	progFiles := os.Getenv("ProgramFiles")
	progFilesX86 := os.Getenv("ProgramFiles(x86)")

	return []BrowserProfile{
		{
			Name:        "Google Chrome",
			ID:          "chrome",
			Description: "Resetear perfil completo de Chrome",
			ProfilePath: findExistingPath([]string{
				filepath.Join(localAppData, "Google", "Chrome", "User Data"),
			}),
			Dangerous: true,
		},
		{
			Name:        "Microsoft Edge",
			ID:          "edge",
			Description: "Resetear perfil completo de Edge",
			ProfilePath: findExistingPath([]string{
				filepath.Join(localAppData, "Microsoft", "Edge", "User Data"),
			}),
			Dangerous: true,
		},
		{
			Name:        "Mozilla Firefox",
			ID:          "firefox",
			Description: "Resetear perfil completo de Firefox",
			ProfilePath: findExistingPath([]string{
				filepath.Join(localAppData, "Mozilla", "Firefox", "Profiles"),
				filepath.Join(appData, "Mozilla", "Firefox", "Profiles"),
			}),
			Dangerous: true,
		},
		{
			Name:        "Brave Browser",
			ID:          "brave",
			Description: "Resetear perfil completo de Brave",
			ProfilePath: findExistingPath([]string{
				filepath.Join(localAppData, "BraveSoftware", "Brave-Browser", "User Data"),
				filepath.Join(localAppData, "BraveSoftware", "Brave-Browser", "User Data"),
			}),
			Dangerous: true,
		},
		{
			Name:        "Opera",
			ID:          "opera",
			Description: "Resetear perfil completo de Opera",
			ProfilePath: findExistingPath([]string{
				filepath.Join(appData, "Opera Software", "Opera Stable"),
				filepath.Join(localAppData, "Programs", "Opera"),
				filepath.Join(progFiles, "Opera"),
				filepath.Join(progFilesX86, "Opera"),
			}),
			Dangerous: true,
		},
		{
			Name:        "Opera GX",
			ID:          "operagx",
			Description: "Resetear perfil completo de Opera GX",
			ProfilePath: findExistingPath([]string{
				filepath.Join(appData, "Opera Software", "Opera GX Stable"),
				filepath.Join(localAppData, "Programs", "Opera GX"),
				filepath.Join(progFiles, "Opera GX"),
				filepath.Join(progFilesX86, "Opera GX"),
			}),
			Dangerous: true,
		},
	}
}

// findExistingPath busca en una lista de rutas y retorna la primera que exista.
// Si ninguna existe, retorna la primera de la lista (para mostrar error claro).
func findExistingPath(paths []string) string {
	for _, p := range paths {
		if p == "" {
			continue
		}
		if info, err := os.Stat(p); err == nil && info.IsDir() {
			return p
		}
	}
	if len(paths) > 0 {
		return paths[0]
	}
	return ""
}

// ═══════════════════════════════════════════════════════════════
//  RESETEO DE NAVEGADOR
// ═══════════════════════════════════════════════════════════════

// ResetBrowser elimina TODO el perfil del navegador (cache, cookies, historial, extensiones, configuraciones)
func ResetBrowser(bp *BrowserProfile, log *logger.Logger) (uint64, error) {
	if bp.ProfilePath == "" {
		return 0, fmt.Errorf("ruta de perfil vacia para %s", bp.Name)
	}

	// Verificar que el perfil realmente existe antes de intentar resetear
	if _, err := os.Stat(bp.ProfilePath); os.IsNotExist(err) {
		return 0, fmt.Errorf("%s no parece estar instalado (no se encontro %s)", bp.Name, bp.ProfilePath)
	}

	if log != nil {
		log.Info(fmt.Sprintf("Iniciando reseteo completo de %s", bp.Name))
	}

	// Calcular tamaño antes de borrar
	totalSize := dirSize(bp.ProfilePath)

	// Intentar cerrar procesos del navegador primero
	killBrowserProcess(bp.ID)

	// Renombrar carpeta en lugar de borrar directamente (mas seguro, permite recuperacion manual)
	backupPath := bp.ProfilePath + ".old"
	os.RemoveAll(backupPath) // eliminar backup anterior si existe

	if err := os.Rename(bp.ProfilePath, backupPath); err != nil {
		// Si no se puede renombrar (archivos en uso), intentar borrar directamente con forceRemoveDir
		freed, rmErr := forceRemoveDir(bp.ProfilePath, log)
		if rmErr != nil {
			return 0, fmt.Errorf("no se pudo resetear %s: rename=%v, remove=%v", bp.Name, err, rmErr)
		}
		if log != nil {
			log.Success(fmt.Sprintf("%s reseteado completamente. Liberado: %s", bp.Name, utils.FormatBytes(freed)))
		}
		return freed, nil
	}

	// Crear perfil limpio vacio para que el navegador funcione al reiniciar
	os.MkdirAll(bp.ProfilePath, 0755)

	if log != nil {
		log.Success(fmt.Sprintf("%s reseteado completamente. Perfil anterior movido a .old. Liberado: %s", bp.Name, utils.FormatBytes(totalSize)))
	}
	return totalSize, nil
}

func killBrowserProcess(browserID string) {
	procs := map[string][]string{
		"chrome":  {"chrome.exe"},
		"edge":    {"msedge.exe"},
		"firefox": {"firefox.exe"},
		"brave":   {"brave.exe"},
		"opera":   {"opera.exe"},
		"operagx": {"opera_gx.exe", "opera.exe"},
	}

	for _, procName := range procs[browserID] {
		if procName != "" {
			exec.Command("taskkill", "/F", "/IM", procName).Run()
		}
	}
}
