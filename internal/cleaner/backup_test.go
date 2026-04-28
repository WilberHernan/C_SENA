package cleaner

import (
	"os"
	"path/filepath"
	"testing"
)

func TestBackupManager(t *testing.T) {
	bm, err := NewBackupManager()
	if err != nil {
		t.Fatalf("NewBackupManager() error = %v", err)
	}
	defer bm.Cleanup()

	if bm.BackupPath() == "" {
		t.Error("BackupPath() should not be empty")
	}

	// Crear archivo temporal de prueba
	tmpDir := t.TempDir()
	srcFile := filepath.Join(tmpDir, "test.txt")
	content := []byte("hello backup")
	if err := os.WriteFile(srcFile, content, 0644); err != nil {
		t.Fatalf("failed to create test file: %v", err)
	}

	// Backup del archivo
	size, err := bm.BackupModule("testmod", []string{srcFile})
	if err != nil {
		t.Errorf("BackupModule() error = %v", err)
	}
	if size == 0 {
		t.Error("BackupModule() size = 0, want > 0")
	}

	// Verificar que existe en backup
	backupFile := filepath.Join(bm.BackupPath(), "testmod", "test.txt")
	if _, err := os.Stat(backupFile); os.IsNotExist(err) {
		t.Errorf("backup file not found: %s", backupFile)
	}
}

func TestBackupManagerCleanup(t *testing.T) {
	bm, err := NewBackupManager()
	if err != nil {
		t.Fatalf("NewBackupManager() error = %v", err)
	}

	path := bm.BackupPath()
	if err := bm.Cleanup(); err != nil {
		t.Errorf("Cleanup() error = %v", err)
	}

	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Error("Cleanup() did not remove backup directory")
	}
}
