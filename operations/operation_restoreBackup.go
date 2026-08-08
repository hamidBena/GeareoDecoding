package operations

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"gear/internal/dialogs"
)

func RunRestoreBackup(reader dialogs.InputReader) error {
	fmt.Println("Select save file to restore...")
	savePath, err := dialogs.OpenSaveFile()
	if err != nil || savePath == "" {
		return fmt.Errorf("selection cancelled")
	}

	// Determine backups directory: prefer <projectsRoot>/backups/<project>
	candidate := savePath
	saveDir := filepath.Dir(candidate)
	projectName := filepath.Base(saveDir)

	// search up for a folder named "projects"
	projectsRoot := ""
	dirScan := saveDir
	for {
		if filepath.Base(dirScan) == "projects" {
			projectsRoot = dirScan
			break
		}
		parent := filepath.Dir(dirScan)
		if parent == dirScan {
			break
		}
		dirScan = parent
	}
	var backupDir string
	if projectsRoot != "" {
		backupDir = filepath.Join(projectsRoot, "backups", projectName)
	} else {
		backupDir = filepath.Join(saveDir, "backups")
	}

	entries, err := os.ReadDir(backupDir)
	if err != nil {
		if os.IsNotExist(err) {
			return fmt.Errorf("no backups found for this save")
		}
		return fmt.Errorf("failed to read backups directory: %w", err)
	}

	baseNoExt := strings.TrimSuffix(filepath.Base(savePath), filepath.Ext(savePath))
	ext := filepath.Ext(savePath)
	prefix := baseNoExt + ".backup."

	var matches []string
	for _, e := range entries {
		name := e.Name()
		if strings.HasPrefix(name, prefix) && strings.HasSuffix(name, ext) {
			matches = append(matches, name)
		}
	}

	if len(matches) == 0 {
		return fmt.Errorf("no backups found for %s", filepath.Base(savePath))
	}

	// Sort newest first (timestamped names sort oldest->newest).
	sort.Sort(sort.Reverse(sort.StringSlice(matches)))

	fmt.Println("Available backups:")
	for i, name := range matches {
		fmt.Printf("%d) %s\n", i+1, name)
	}

	choice, err := dialogs.PromptInt(reader, "Enter number of backup to restore")
	if err != nil {
		return err
	}
	if choice < 1 || choice > len(matches) {
		return fmt.Errorf("invalid selection")
	}

	selected := matches[choice-1]
	selectedPath := filepath.Join(backupDir, selected)

	// Make a pre-restore backup of the current save so the user can undo.
	if _, err := os.Stat(savePath); err == nil {
		data, err := os.ReadFile(savePath)
		if err != nil {
			return fmt.Errorf("failed to read current save for pre-backup: %w", err)
		}
		ts := time.Now().Format("20060102_150405")
		preName := fmt.Sprintf("%s.prerestore.%s%s", baseNoExt, ts, ext)
		prePath := filepath.Join(backupDir, preName)
		if err := os.WriteFile(prePath, data, 0644); err != nil {
			return fmt.Errorf("failed to write pre-restore backup: %w", err)
		}
	}

	// Perform atomic restore: write to temp then rename.
	bdata, err := os.ReadFile(selectedPath)
	if err != nil {
		return fmt.Errorf("failed to read selected backup: %w", err)
	}
	tmpPath := savePath + ".tmp"
	if err := os.WriteFile(tmpPath, bdata, 0644); err != nil {
		return fmt.Errorf("failed to write temp restore file: %w", err)
	}
	if err := os.Rename(tmpPath, savePath); err != nil {
		return fmt.Errorf("failed to move restored file into place: %w", err)
	}

	fmt.Printf("Restored %s -> %s\n", selected, filepath.Base(savePath))
	return nil
}
