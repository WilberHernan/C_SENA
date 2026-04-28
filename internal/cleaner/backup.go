package cleaner

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// BackupManager maneja copias de seguridad antes de limpiezas destructivas
type BackupManager struct {
	basePath string
}

// NewBackupManager crea un nuevo gestor de backups
func NewBackupManager() (*BackupManager, error) {
	tempDir := os.TempDir()
	backupDir := filepath.Join(tempDir, "SysCleanPro_Backup", time.Now().Format("20060102_150405"))
	if err := os.MkdirAll(backupDir, 0755); err != nil {
		return nil, fmt.Errorf("no se pudo crear directorio de backup: %w", err)
	}
	return &BackupManager{basePath: backupDir}, nil
}

// BackupPath retorna la ruta base del backup
func (bm *BackupManager) BackupPath() string {
	return bm.basePath
}

// BackupModule realiza un backup de los archivos de un módulo
// Solo respalda archivos, no carpetas vacías
func (bm *BackupManager) BackupModule(modID ModuleID, sourcePaths []string) (int64, error) {
	modBackupDir := filepath.Join(bm.basePath, string(modID))
	if err := os.MkdirAll(modBackupDir, 0755); err != nil {
		return 0, err
	}

	var totalSize int64
	var errors []string

	for _, srcPath := range sourcePaths {
		if srcPath == "" {
			continue
		}
		info, err := os.Stat(srcPath)
		if err != nil {
			continue // Si no existe, no hay nada que respaldar
		}

		if info.IsDir() {
			size, err := bm.backupDir(srcPath, modBackupDir)
			if err != nil {
				errors = append(errors, err.Error())
			}
			totalSize += size
		} else {
			dst := filepath.Join(modBackupDir, filepath.Base(srcPath))
			size, err := bm.copyFile(srcPath, dst)
			if err != nil {
				errors = append(errors, err.Error())
			}
			totalSize += size
		}
	}

	if len(errors) > 0 {
		return totalSize, fmt.Errorf("errores de backup: %s", strings.Join(errors, "; "))
	}
	return totalSize, nil
}

func (bm *BackupManager) backupDir(srcDir, backupDir string) (int64, error) {
	var totalSize int64
	return totalSize, filepath.Walk(srcDir, func(path string, info os.FileInfo, err error) error {
		if err != nil || info.IsDir() {
			return nil
		}

		rel, err := filepath.Rel(srcDir, path)
		if err != nil {
			return nil
		}
		dst := filepath.Join(backupDir, rel)
		if err := os.MkdirAll(filepath.Dir(dst), 0755); err != nil {
			return err
		}
		size, err := bm.copyFile(path, dst)
		if err == nil {
			totalSize += size
		}
		return nil
	})
}

func (bm *BackupManager) copyFile(src, dst string) (int64, error) {
	srcFile, err := os.Open(src)
	if err != nil {
		return 0, err
	}
	defer srcFile.Close()

	dstFile, err := os.Create(dst)
	if err != nil {
		return 0, err
	}
	defer dstFile.Close()

	n, err := io.Copy(dstFile, srcFile)
	if err != nil {
		return n, err
	}
	return n, dstFile.Sync()
}

// Cleanup elimina los archivos de backup (llamar al finalizar exitosamente)
func (bm *BackupManager) Cleanup() error {
	return os.RemoveAll(bm.basePath)
}
