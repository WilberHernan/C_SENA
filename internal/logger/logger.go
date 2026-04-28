package logger

import (
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"time"
)

// Logger escribe a archivo de forma thread-safe.
// Si no puede crear el archivo, funciona como no-op para no crashear la app.
type Logger struct {
	mu     sync.Mutex
	file   *os.File
	path   string
	disabled bool
}

// New intenta crear un logger en %APPDATA%, si falla usa %TEMP%, si falla usa cwd.
// Nunca devuelve error — si todo falla, el logger opera en modo no-op.
func New() *Logger {
	paths := []string{}

	if d, err := os.UserConfigDir(); err == nil {
		paths = append(paths, filepath.Join(d, "SysCleanPro", "logs"))
	}
	paths = append(paths, filepath.Join(os.TempDir(), "SysCleanPro", "logs"))
	paths = append(paths, filepath.Join(".", "logs"))

	for _, logDir := range paths {
		_ = os.MkdirAll(logDir, 0755)
		logPath := filepath.Join(logDir, fmt.Sprintf("sysclean_%s.log", time.Now().Format("2006-01-02_15-04-05")))
		f, err := os.Create(logPath)
		if err == nil {
			return &Logger{file: f, path: logPath}
		}
	}

	// Fallback: no-op logger
	return &Logger{disabled: true}
}

func (l *Logger) Path() string {
	if l.disabled {
		return "(logging deshabilitado)"
	}
	return l.path
}

func (l *Logger) Info(msg string)  { l.log("INFO", msg) }
func (l *Logger) Warn(msg string)  { l.log("WARN", msg) }
func (l *Logger) Error(msg string) { l.log("ERROR", msg) }
func (l *Logger) Success(msg string) { l.log("OK", msg) }

func (l *Logger) log(level, msg string) {
	if l.disabled {
		return
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	ts := time.Now().Format("15:04:05")
	line := fmt.Sprintf("[%s] %-5s %s\n", ts, level, msg)
	_, _ = l.file.WriteString(line)
	_ = l.file.Sync()
}

func (l *Logger) Close() error {
	if l.disabled || l.file == nil {
		return nil
	}
	return l.file.Close()
}
