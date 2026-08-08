package operations

import (
	"fmt"
	"path/filepath"

	"gear/internal/dialogs"
	"gear/internal/embedder"
	"gear/internal/storage"
)

func RunExportCircuit(reader dialogs.InputReader, transfer *embedder.CircuitTransfer) error {
	fmt.Println("Select SOURCE save file...")
	sourcePath, err := dialogs.OpenSaveFile()
	if err != nil || sourcePath == "" {
		return fmt.Errorf("source selection cancelled")
	}

	sourceSave, err := storage.LoadSaveFile(sourcePath)
	if err != nil {
		return fmt.Errorf("error loading source save: %w", err)
	}

	circuitName, err := dialogs.PromptText(reader, "Enter circuit name to export")
	if err != nil {
		return err
	}

	fmt.Println("Choose export file path...")
	exportPath, err := dialogs.SaveOutputFile()
	if err != nil || exportPath == "" {
		return fmt.Errorf("export path selection cancelled")
	}

	if err := transfer.ExportCircuitToJSON(sourceSave, circuitName, exportPath); err != nil {
		return err
	}

	fmt.Printf("Exported circuit '%s' to %s\n", circuitName, exportPath)
	return nil
}

func RunImportCircuit(reader dialogs.InputReader, transfer *embedder.CircuitTransfer) error {
	fmt.Println("Select TARGET save file...")
	targetPath, err := dialogs.OpenSaveFile()
	if err != nil || targetPath == "" {
		return fmt.Errorf("target selection cancelled")
	}

	targetSave, err := storage.LoadSaveFile(targetPath)
	if err != nil {
		return fmt.Errorf("error loading target save: %w", err)
	}

	fmt.Println("Select CIRCUIT json files to import...")
	importPaths, err := dialogs.OpenSaveFiles()
	if err != nil || len(importPaths) == 0 {
		return fmt.Errorf("import file selection cancelled")
	}

	var importErrors []error
	for _, importPath := range importPaths {
		// Option A: prompt per-file for a new name
		newName, err := dialogs.PromptOptionalText(reader, "Enter new name for "+filepath.Base(importPath))
		if err != nil {
			return err
		}

		_, err = transfer.ImportCircuitFromJSON(targetSave, importPath, newName)
		if err != nil {
			importErrors = append(importErrors, fmt.Errorf("%s: %w", importPath, err))
			continue // continue importing remaining files
		}
		fmt.Printf("Imported %s\n", filepath.Base(importPath))
	}

	// Save the target once after all imports
	if err := storage.SaveFormattedFile(targetPath, targetSave); err != nil {
		return fmt.Errorf("failed to save target file: %w", err)
	}

	if len(importErrors) > 0 {
		// return aggregated error or log them — here we return one error summarizing failures
		return fmt.Errorf("some imports failed: %v", importErrors)
	}
	return nil
}
