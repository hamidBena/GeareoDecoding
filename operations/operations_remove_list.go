package operations

import (
	"fmt"
	"os"

	"gear/internal/dialogs"
	"gear/internal/embedder"
	"gear/internal/storage"
)

func RunListCircuits() error {
	fmt.Println("Select save file to inspect...")
	savePath, err := dialogs.OpenSaveFile()
	if err != nil || savePath == "" {
		return fmt.Errorf("selection cancelled")
	}

	save, err := storage.LoadSaveFile(savePath)
	if err != nil {
		return fmt.Errorf("load failed: %w", err)
	}

	fmt.Printf("Found %d circuit(s):\n", len(save.Hub.Circuits))
	for i := range save.Hub.Circuits {
		fmt.Printf("  - %s\n", save.Hub.Circuits[i].Name)
	}

	return nil
}

func RunRemoveCircuit(reader dialogs.InputReader) error {
	fmt.Println("Select SOURCE save file...")
	sourcePath, err := dialogs.OpenSaveFile()
	if err != nil || sourcePath == "" {
		return fmt.Errorf("selection cancelled")
	}

	sourceSave, err := storage.LoadSaveFile(sourcePath)
	if err != nil {
		return fmt.Errorf("error loading source save: %w", err)
	}

	circuitName, err := dialogs.PromptText(reader, "Enter circuit name to remove")
	if err != nil {
		return err
	}

	if ok := sourceSave.RemoveCircuitByName(circuitName); !ok {
		return fmt.Errorf("circuit not found in source: %s", circuitName)
	}

	if err := storage.SaveFormattedFile(sourcePath, sourceSave); err != nil {
		return fmt.Errorf("failed to overwrite source file: %w", err)
	}

	fmt.Printf("Removed circuit '%s'.\n", circuitName)
	return nil
}

func RunFormatSave() error {
	fmt.Println("Select JSON file to format...")
	filePath, err := dialogs.OpenSaveFile()
	if err != nil || filePath == "" {
		return fmt.Errorf("selection cancelled")
	}

	raw, err := os.ReadFile(filePath)
	if err != nil {
		return fmt.Errorf("failed to read json file: %w", err)
	}

	formatted, err := embedder.FormatJSONBytes(raw)
	if err != nil {
		return fmt.Errorf("failed to format json file: %w", err)
	}

	if err := os.WriteFile(filePath, formatted, 0644); err != nil {
		return fmt.Errorf("failed to write formatted json: %w", err)
	}

	fmt.Printf("Formatted JSON file: %s\n", filePath)
	return nil
}
