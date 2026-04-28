package main

import (
	"fmt"
	"os"
	"runtime/debug"
	"syscall"
	"unsafe"

	tea "github.com/charmbracelet/bubbletea"

	"sysclean-pro/internal/app"
)

func setConsoleSize() {
	kernel32 := syscall.NewLazyDLL("kernel32.dll")
	getStdHandle := kernel32.NewProc("GetStdHandle")
	setConsoleScreenBufferSize := kernel32.NewProc("SetConsoleScreenBufferSize")
	setConsoleWindowInfo := kernel32.NewProc("SetConsoleWindowInfo")

	// STD_OUTPUT_HANDLE = -11
	stdOut, _, _ := getStdHandle.Call(uintptr(^uint32(10)))
	if stdOut == 0 {
		return
	}

	// 1160x620 px / fuente 8x16 = 145x39
	cols := int16(145)
	lines := int16(39)

	// SetConsoleScreenBufferSize
	size := struct{ X, Y int16 }{X: cols, Y: lines}
	setConsoleScreenBufferSize.Call(stdOut, uintptr(*(*int32)(unsafe.Pointer(&size))))

	// SetConsoleWindowInfo
	type smallRect struct {
		Left, Top, Right, Bottom int16
	}
	rect := smallRect{Left: 0, Top: 0, Right: cols - 1, Bottom: lines - 1}
	setConsoleWindowInfo.Call(stdOut, 1, uintptr(unsafe.Pointer(&rect)))
}

func main() {
	// Intentar setear tamaño de consola
	setConsoleSize()

	// Capturar cualquier panic y mostrarlo en pantalla antes de cerrar
	defer func() {
		if r := recover(); r != nil {
			fmt.Println("Error critico - SysClean Pro se cerro inesperadamente")
			fmt.Printf("Panic: %v\n\n", r)
			fmt.Println("Stack trace:")
			fmt.Println(string(debug.Stack()))
			fmt.Println("\nPresiona ENTER para cerrar esta ventana...")
			fmt.Scanln()
			os.Exit(1)
		}
	}()

	m := app.NewModel()

	p := tea.NewProgram(m, tea.WithAltScreen())
	if _, err := p.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "Error ejecutando la aplicacion: %v\n", err)
		fmt.Println("\nPresiona ENTER para cerrar...")
		fmt.Scanln()
		os.Exit(1)
	}
}
