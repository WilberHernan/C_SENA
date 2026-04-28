package admin

import (
	"fmt"
	"unsafe"

	"golang.org/x/sys/windows"
)

const (
	tokenElevationType = 18 // TokenElevationType
)

type tokenElevationTypeValue int32

const (
	tokenElevationTypeDefault tokenElevationTypeValue = 1
	tokenElevationTypeFull    tokenElevationTypeValue = 2
	tokenElevationTypeLimited tokenElevationTypeValue = 3
)

// IsAdmin verifica si el proceso actual tiene privilegios de administrador elevados.
// Usa golang.org/x/sys/windows en lugar de syscall (deprecated).
func IsAdmin() (bool, error) {
	// Obtener handle del proceso actual
	hProc := windows.CurrentProcess()

	// Abrir token del proceso
	var hToken windows.Token
	err := windows.OpenProcessToken(hProc, windows.TOKEN_QUERY, &hToken)
	if err != nil {
		return false, fmt.Errorf("OpenProcessToken failed: %w", err)
	}
	defer hToken.Close()

	// Obtener información de elevación
	var elevation tokenElevationTypeValue
	var retLen uint32

	err = windows.GetTokenInformation(
		hToken,
		uint32(tokenElevationType),
		(*byte)(unsafe.Pointer(&elevation)),
		uint32(unsafe.Sizeof(elevation)),
		&retLen,
	)
	if err != nil {
		return false, fmt.Errorf("GetTokenInformation failed: %w", err)
	}

	return elevation == tokenElevationTypeFull, nil
}
