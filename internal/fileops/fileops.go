package fileops

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

type FileOps struct {
	workingDir string
}

func New(workingDir string) (*FileOps, error) {
	absPath, err := filepath.Abs(workingDir)
	if err != nil {
		return nil, fmt.Errorf("error getting absolute path: %w", err)
	}

	return &FileOps{
		workingDir: absPath,
	}, nil
}

func (f *FileOps) Read(path string) (string, error) {
	fullPath := f.resolvePath(path)
	data, err := os.ReadFile(fullPath)
	if err != nil {
		return "", fmt.Errorf("error reading file %s: %w", path, err)
	}
	return string(data), nil
}

func (f *FileOps) Write(path, content string) error {
	fullPath := f.resolvePath(path)

	// Create directory if it doesn't exist
	dir := filepath.Dir(fullPath)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return fmt.Errorf("error creating directory: %w", err)
	}

	if err := os.WriteFile(fullPath, []byte(content), 0644); err != nil {
		return fmt.Errorf("error writing file %s: %w", path, err)
	}
	return nil
}

func (f *FileOps) Append(path, content string) error {
	fullPath := f.resolvePath(path)

	file, err := os.OpenFile(fullPath, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		return fmt.Errorf("error opening file %s: %w", path, err)
	}
	defer file.Close()

	if _, err := file.WriteString(content); err != nil {
		return fmt.Errorf("error appending to file %s: %w", path, err)
	}
	return nil
}

func (f *FileOps) Delete(path string) error {
	fullPath := f.resolvePath(path)
	if err := os.Remove(fullPath); err != nil {
		return fmt.Errorf("error deleting file %s: %w", path, err)
	}
	return nil
}

func (f *FileOps) Exists(path string) bool {
	fullPath := f.resolvePath(path)
	_, err := os.Stat(fullPath)
	return err == nil
}

func (f *FileOps) List(path string) ([]string, error) {
	fullPath := f.resolvePath(path)
	entries, err := os.ReadDir(fullPath)
	if err != nil {
		return nil, fmt.Errorf("error reading directory %s: %w", path, err)
	}

	var files []string
	for _, entry := range entries {
		files = append(files, entry.Name())
	}
	return files, nil
}

func (f *FileOps) Copy(src, dst string) error {
	srcPath := f.resolvePath(src)
	dstPath := f.resolvePath(dst)

	sourceFile, err := os.Open(srcPath)
	if err != nil {
		return fmt.Errorf("error opening source file: %w", err)
	}
	defer sourceFile.Close()

	// Create directory if it doesn't exist
	dir := filepath.Dir(dstPath)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return fmt.Errorf("error creating directory: %w", err)
	}

	destFile, err := os.Create(dstPath)
	if err != nil {
		return fmt.Errorf("error creating destination file: %w", err)
	}
	defer destFile.Close()

	if _, err := io.Copy(destFile, sourceFile); err != nil {
		return fmt.Errorf("error copying file: %w", err)
	}

	return nil
}

func (f *FileOps) resolvePath(path string) string {
	if filepath.IsAbs(path) {
		return path
	}
	return filepath.Join(f.workingDir, path)
}

func (f *FileOps) FindFiles(pattern string) ([]string, error) {
	var matches []string

	err := filepath.Walk(f.workingDir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}

		if info.IsDir() {
			// Skip common directories
			if strings.HasPrefix(info.Name(), ".") && info.Name() != "." {
				return filepath.SkipDir
			}
			if info.Name() == "node_modules" || info.Name() == "vendor" {
				return filepath.SkipDir
			}
		}

		if !info.IsDir() {
			matched, err := filepath.Match(pattern, filepath.Base(path))
			if err != nil {
				return err
			}
			if matched {
				relPath, err := filepath.Rel(f.workingDir, path)
				if err != nil {
					return err
				}
				matches = append(matches, relPath)
			}
		}

		return nil
	})

	if err != nil {
		return nil, fmt.Errorf("error walking directory: %w", err)
	}

	return matches, nil
}
