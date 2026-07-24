package storage

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"syscall"
)

const localBackupsDir = "/backups"

func safeLocalPath(basePath, relativeFilePath string) (string, error) {
	base := filepath.Clean(basePath)
	if !filepath.IsAbs(base) || base == string(filepath.Separator) {
		return "", fmt.Errorf("local destination must be an absolute directory other than /")
	}
	relative := filepath.Clean(strings.TrimPrefix(relativeFilePath, "/"))
	if relative == "." || relative == ".." || strings.HasPrefix(relative, ".."+string(filepath.Separator)) {
		return "", fmt.Errorf("invalid relative backup path")
	}
	fullPath := filepath.Join(base, relative)
	rel, err := filepath.Rel(base, fullPath)
	if err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return "", fmt.Errorf("backup path escapes local destination")
	}
	return fullPath, nil
}

func (Client) LocalTest(basePath string) error {
	probeDir := filepath.Clean(basePath)
	if !filepath.IsAbs(probeDir) || probeDir == string(filepath.Separator) {
		return fmt.Errorf("local destination must be an absolute directory other than /")
	}
	if err := os.MkdirAll(probeDir, 0750); err != nil {
		return fmt.Errorf("cannot create local destination %s: %w", probeDir, err)
	}
	probe, err := os.CreateTemp(probeDir, ".pgvault-test-*")
	if err != nil {
		return fmt.Errorf("local destination is not writable: %w", err)
	}
	name := probe.Name()
	if closeErr := probe.Close(); closeErr != nil {
		return closeErr
	}
	if err := os.Remove(name); err != nil {
		return fmt.Errorf("cannot clean local destination test: %w", err)
	}
	return nil
}

func (c Client) LocalUpload(relativeFilePath string, fileReader io.Reader) (int64, error) {
	return c.LocalUploadAt(localBackupsDir, relativeFilePath, fileReader)
}

func (Client) LocalUploadAt(basePath, relativeFilePath string, fileReader io.Reader) (int64, error) {
	fullPath, err := safeLocalPath(basePath, relativeFilePath)
	if err != nil {
		return 0, err
	}
	dir := filepath.Dir(fullPath)
	if err := os.MkdirAll(dir, 0750); err != nil {
		return 0, fmt.Errorf("failed to create directory %s: %w", dir, err)
	}
	file, err := os.Create(fullPath)
	if err != nil {
		return 0, fmt.Errorf("failed to create file %s: %w", fullPath, err)
	}
	defer file.Close()
	if _, err = io.Copy(file, fileReader); err != nil {
		_ = file.Close()
		_ = os.Remove(fullPath)
		return 0, fmt.Errorf("failed to write file %s: %w", fullPath, err)
	}
	info, err := file.Stat()
	if err != nil {
		return 0, fmt.Errorf("failed to get file info %s: %w", fullPath, err)
	}
	return info.Size(), nil
}

func (c Client) LocalDelete(relativeFilePath string) error {
	return c.LocalDeleteAt(localBackupsDir, relativeFilePath)
}

func (Client) LocalDeleteAt(basePath, relativeFilePath string) error {
	fullPath, err := safeLocalPath(basePath, relativeFilePath)
	if err != nil {
		return err
	}
	if err := os.Remove(fullPath); err != nil {
		return fmt.Errorf("failed to delete file %s: %w", fullPath, err)
	}
	return nil
}

func (c Client) LocalGetFullPath(relativeFilePath string) string {
	path, _ := c.LocalGetFullPathAt(localBackupsDir, relativeFilePath)
	return path
}

func (Client) LocalGetFullPathAt(basePath, relativeFilePath string) (string, error) {
	return safeLocalPath(basePath, relativeFilePath)
}

// LocalCapacity returns total, used and available bytes for the filesystem containing basePath.
func (Client) LocalCapacity(basePath string) (total, used, available int64, err error) {
	var stat syscall.Statfs_t
	if err = syscall.Statfs(filepath.Clean(basePath), &stat); err != nil {
		return 0, 0, 0, fmt.Errorf("cannot inspect local destination capacity: %w", err)
	}
	total = int64(stat.Blocks) * int64(stat.Bsize)
	available = int64(stat.Bavail) * int64(stat.Bsize)
	used = total - int64(stat.Bfree)*int64(stat.Bsize)
	return total, used, available, nil
}
