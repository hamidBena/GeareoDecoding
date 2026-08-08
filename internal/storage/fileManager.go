package storage

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"

	"gear/internal/embedder"
	"gear/internal/model"
)

// LoadSaveFile reads a save file from disk and parses it into a SaveFile struct.
func LoadSaveFile(filePath string) (*model.SaveFile, error) {
	absPath, err := filepath.Abs(filePath)
	if err != nil {
		return nil, fmt.Errorf("failed to resolve path: %w", err)
	}

	data, err := os.ReadFile(absPath)
	if err != nil {
		return nil, fmt.Errorf("failed to read file: %w", err)
	}

	var save model.SaveFile
	if err := json.Unmarshal(data, &save); err != nil {
		return nil, fmt.Errorf("failed to parse save JSON: %w", err)
	}

	save.Path = absPath

	return &save, nil
}

// SaveFormattedFile formats the SaveFile struct as indented JSON and writes it to disk.
func SaveFormattedFile(filePath string, save *model.SaveFile) error {
	rawJSON, err := json.Marshal(save)
	if err != nil {
		return fmt.Errorf("failed to marshal save struct: %w", err)
	}

	prettyJSON, err := embedder.FormatJSONBytes(rawJSON)
	if err != nil {
		return fmt.Errorf("failed to format save JSON: %w", err)
	}

	// Create a timestamped per-project backup of the existing file (if any).
	if err := createProjectBackup(save.Path, filePath); err != nil {
		return err
	}

	// Write atomically: write to a temp file then rename into place.
	tmpPath := filePath + ".tmp"
	if err := os.WriteFile(tmpPath, prettyJSON, 0644); err != nil {
		return fmt.Errorf("failed to write temp output file: %w", err)
	}
	if err := os.Rename(tmpPath, filePath); err != nil {
		return fmt.Errorf("failed to rename temp file into place: %w", err)
	}

	// Prune old backups, keeping the most-recent N for this project.
	max := getMaxBackups()
	baseNoExt := strings.TrimSuffix(filepath.Base(filePath), filepath.Ext(filePath))
	ext := filepath.Ext(filePath)
	// Determine project backup dir (projects/backups/<project>)
	backupDir, _ := backupsDirForSave(save.Path, filePath)
	if err := pruneProjectBackups(backupDir, baseNoExt, ext, max); err != nil {
		return err
	}

	return nil
}

// projectDirFromPaths determines the project directory from the Save.Path
// (preferred) or by falling back to the provided filePath. It returns the
// folder containing the save file (e.g. .../projects/Circuit/display).
// findProjectsRoot searches upward from candidate until it finds a directory
// named "projects" and returns that path. If not found, ok=false.
func findProjectsRoot(candidate string) (projectsRoot string, ok bool) {
	dir := filepath.Dir(candidate)
	for {
		if filepath.Base(dir) == "projects" {
			return dir, true
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			break
		}
		dir = parent
	}
	return "", false
}

// backupsDirForSave returns the per-project backups directory and the
// project name. It prefers the game's projects root if found, resulting
// in: <projectsRoot>/backups/<projectName>. Otherwise it falls back to
// <saveDir>/backups.
func backupsDirForSave(savePath string, filePath string) (string, string) {
	var candidate string
	if savePath != "" {
		candidate = savePath
	} else {
		candidate = filePath
	}
	saveDir := filepath.Dir(candidate)
	projectName := filepath.Base(saveDir)

	if projectsRoot, ok := findProjectsRoot(candidate); ok {
		return filepath.Join(projectsRoot, "backups", projectName), projectName
	}

	return filepath.Join(saveDir, "backups"), projectName
}

// createProjectBackup copies the current file (if it exists) into a
// per-project backups folder with a timestamped name.
func createProjectBackup(savePath string, filePath string) error {
	backupDir, _ := backupsDirForSave(savePath, filePath)
	if err := os.MkdirAll(backupDir, 0755); err != nil {
		return fmt.Errorf("failed to create backup directory: %w", err)
	}

	// Only back up if the file already exists on disk.
	if _, err := os.Stat(filePath); err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return fmt.Errorf("failed to stat file before backup: %w", err)
	}

	data, err := os.ReadFile(filePath)
	if err != nil {
		return fmt.Errorf("failed to read existing file for backup: %w", err)
	}

	baseNoExt := strings.TrimSuffix(filepath.Base(filePath), filepath.Ext(filePath))
	ext := filepath.Ext(filePath)
	timestamp := time.Now().Format("20060102_150405")
	backupName := fmt.Sprintf("%s.backup.%s%s", baseNoExt, timestamp, ext)
	backupPath := filepath.Join(backupDir, backupName)

	if err := os.WriteFile(backupPath, data, 0644); err != nil {
		return fmt.Errorf("failed to write backup file: %w", err)
	}
	return nil
}

// pruneProjectBackups keeps only the most recent `max` backups for the
// given base file name in backupDir. Files are recognized by the
// pattern `<base>.backup.<timestamp><ext>`.
func pruneProjectBackups(backupDir, baseNoExt, ext string, max int) error {
	entries, err := os.ReadDir(backupDir)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return fmt.Errorf("failed to read backup directory: %w", err)
	}

	var matches []string
	prefix := baseNoExt + ".backup."
	for _, e := range entries {
		name := e.Name()
		if strings.HasPrefix(name, prefix) && strings.HasSuffix(name, ext) {
			matches = append(matches, name)
		}
	}

	if len(matches) <= max {
		return nil
	}

	// Sort by name (timestamped format sorts lexicographically oldest->newest).
	sort.Strings(matches)
	removeCount := len(matches) - max
	for i := 0; i < removeCount; i++ {
		rmPath := filepath.Join(backupDir, matches[i])
		if err := os.Remove(rmPath); err != nil {
			return fmt.Errorf("failed to remove old backup %s: %w", rmPath, err)
		}
	}
	return nil
}

// getMaxBackups reads GEAREO_MAX_BACKUPS env var or returns default 8.
func getMaxBackups() int {
	const def = 8
	if v := os.Getenv("GEAREO_MAX_BACKUPS"); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n > 0 {
			return n
		}
	}
	return def
}
