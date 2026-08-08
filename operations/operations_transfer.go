package operations

import (
	"fmt"

	"gear/internal/dialogs"
	"gear/internal/embedder"
	"gear/internal/storage"
)

func RunCopyCircuit(reader dialogs.InputReader, transfer *embedder.CircuitTransfer) error {
	fmt.Println("Select SOURCE save file...")
	sourcePath, err := dialogs.OpenSaveFile()
	if err != nil || sourcePath == "" {
		return fmt.Errorf("source selection cancelled")
	}

	fmt.Println("Select TARGET save file...")
	targetPath, err := dialogs.OpenSaveFile()
	if err != nil || targetPath == "" {
		return fmt.Errorf("target selection cancelled")
	}

	sourceSave, err := storage.LoadSaveFile(sourcePath)
	if err != nil {
		return fmt.Errorf("error loading source save: %w", err)
	}
	targetSave, err := storage.LoadSaveFile(targetPath)
	if err != nil {
		return fmt.Errorf("error loading target save: %w", err)
	}

	fmt.Println("Available circuits:")
	for i := range sourceSave.Hub.Circuits {
		fmt.Printf("  - %s\n", sourceSave.Hub.Circuits[i].Name)
	}

	sourceCircuitName, err := dialogs.PromptText(reader, "Enter source circuit name")
	if err != nil {
		return err
	}
	targetCircuitName, err := dialogs.PromptOptionalText(reader, "Enter new circuit name in target")
	if err != nil {
		return err
	}

	srcCircuit, ok := sourceSave.GetCircuitByName(sourceCircuitName)
	if !ok {
		return fmt.Errorf("source circuit not found: %s", sourceCircuitName)
	}

	inserted, err := transfer.CopyCircuitBetweenSaves(sourceSave, targetSave, srcCircuit.ID, targetCircuitName)
	if err != nil {
		return fmt.Errorf("copy failed: %w", err)
	}

	if err := storage.SaveFormattedFile(targetPath, targetSave); err != nil {
		return fmt.Errorf("failed to save target file: %w", err)
	}

	fmt.Printf("Copied circuit into target as '%s'.\n", inserted.Name)
	return nil
}

func RunMoveCircuit(reader dialogs.InputReader, transfer *embedder.CircuitTransfer) error {
	fmt.Println("Select SOURCE save file...")
	sourcePath, err := dialogs.OpenSaveFile()
	if err != nil || sourcePath == "" {
		return fmt.Errorf("source selection cancelled")
	}

	fmt.Println("Select TARGET save file...")
	targetPath, err := dialogs.OpenSaveFile()
	if err != nil || targetPath == "" {
		return fmt.Errorf("target selection cancelled")
	}

	sourceSave, err := storage.LoadSaveFile(sourcePath)
	if err != nil {
		return fmt.Errorf("error loading source save: %w", err)
	}
	targetSave, err := storage.LoadSaveFile(targetPath)
	if err != nil {
		return fmt.Errorf("error loading target save: %w", err)
	}

	// Show circuits in the target to the user
	fmt.Printf("Target save contains %d circuit(s):\n", len(targetSave.Hub.Circuits))
	for i := range targetSave.Hub.Circuits {
		fmt.Printf("  - %s\n", targetSave.Hub.Circuits[i].Name)
	}

	sourceCircuitName, err := dialogs.PromptText(reader, "Enter source circuit name")
	if err != nil {
		return err
	}
	targetCircuitName, err := dialogs.PromptOptionalText(reader, "Enter new circuit name in target")
	if err != nil {
		return err
	}

	// Find the source circuit
	srcCircuit, ok := sourceSave.GetCircuitByName(sourceCircuitName)
	if !ok {
		return fmt.Errorf("source circuit not found: %s", sourceCircuitName)
	}

	// Recursively collect referenced sub-circuit IDs
	seen := map[string]bool{}
	var order []string
	transfer.CollectSubCircuitIDs(srcCircuit, sourceSave, seen, &order)

	// Ask user whether to copy each referenced sub-circuit (in discovered order)
	for _, id := range order {
		sub, ok := sourceSave.GetCircuitByID(id)
		if !ok {
			continue
		}
		prompt := fmt.Sprintf("Circuit '%s' references sub-circuit '%s' (id=%s). Copy it into target?", srcCircuit.Name, sub.Name, id)
		ok, err := dialogs.PromptYesNo(reader, prompt)
		if err != nil {
			return err
		}
		if ok {
			if _, err := transfer.CopyCircuitBetweenSaves(sourceSave, targetSave, sub.Name, ""); err != nil {
				return fmt.Errorf("failed to copy sub-circuit '%s': %w", sub.Name, err)
			}
			fmt.Printf("Copied sub-circuit '%s' into target.\n", sub.Name)
		}
	}

	inserted, err := transfer.CopyCircuitBetweenSaves(sourceSave, targetSave, sourceCircuitName, targetCircuitName)
	if err != nil {
		return fmt.Errorf("move copy step failed: %w", err)
	}

	if ok := sourceSave.RemoveCircuitByName(sourceCircuitName); !ok {
		return fmt.Errorf("move remove step failed: %w", err)
	}

	if err := storage.SaveFormattedFile(targetPath, targetSave); err != nil {
		return fmt.Errorf("failed to save target file: %w", err)
	}
	if err := storage.SaveFormattedFile(sourcePath, sourceSave); err != nil {
		return fmt.Errorf("failed to save source file: %w", err)
	}

	fmt.Printf("Moved circuit '%s' into target as '%s'.\n", sourceCircuitName, inserted.Name)
	return nil
}
