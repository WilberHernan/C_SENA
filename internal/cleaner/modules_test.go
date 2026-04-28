package cleaner

import (
	"os"
	"path/filepath"
	"testing"

	"sysclean-pro/internal/logger"
	"sysclean-pro/internal/utils"
)

func TestDirSize(t *testing.T) {
	dir := t.TempDir()
	// Crear archivos
	os.WriteFile(filepath.Join(dir, "a.txt"), []byte("hello"), 0644)
	os.WriteFile(filepath.Join(dir, "b.txt"), []byte("world!!"), 0644)

	size := dirSize(dir)
	if size != 12 {
		t.Errorf("dirSize() = %d, want 12", size)
	}
}

func TestForceRemoveDir(t *testing.T) {
	dir := t.TempDir()
	subdir := filepath.Join(dir, "sub")
	os.MkdirAll(subdir, 0755)
	os.WriteFile(filepath.Join(dir, "a.txt"), []byte("hello"), 0644)
	os.WriteFile(filepath.Join(subdir, "b.txt"), []byte("world"), 0644)

	freed, err := forceRemoveDir(dir, nil)
	if err != nil {
		t.Errorf("forceRemoveDir() error = %v", err)
	}
	if freed != 10 {
		t.Errorf("forceRemoveDir() freed = %d, want 10", freed)
	}

	// Verificar que quedó vacío (forceRemoveDir recrea la carpeta)
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatalf("ReadDir error = %v", err)
	}
	if len(entries) != 0 {
		t.Errorf("expected empty dir, got %d entries", len(entries))
	}
}

func TestModuleScanAndClean(t *testing.T) {
	// Crear directorio temporal que simula temp
	tempDir := t.TempDir()
	os.WriteFile(filepath.Join(tempDir, "temp1.tmp"), []byte("temp content"), 0644)

	// Sobreescribir TEMP para la prueba
	oldTemp := os.Getenv("TEMP")
	os.Setenv("TEMP", tempDir)
	defer os.Setenv("TEMP", oldTemp)

	log := logger.New()
	defer log.Close()

	mod := Module{ID: ModTemp, Name: "Test Temp"}
	mod.Scan(log)

	if !mod.Scanned {
		t.Error("mod.Scanned should be true")
	}
	if mod.Size == 0 {
		t.Error("mod.Size should be > 0")
	}

	mod.Clean(log)
	if !mod.Cleaned {
		t.Error("mod.Cleaned should be true")
	}
	if mod.Freed == 0 {
		t.Error("mod.Freed should be > 0")
	}
}

func TestFormatBytesInUtils(t *testing.T) {
	// Verificar que utils.FormatBytes funciona correctamente
	if utils.FormatBytes(1024) != "1.00 KB" {
		t.Error("utils.FormatBytes(1024) should be 1.00 KB")
	}
}
