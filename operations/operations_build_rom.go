package operations

import (
	"fmt"

	"gear/internal/builder"
	"gear/internal/dialogs"
	"gear/internal/library"
	"gear/internal/model"
	"gear/internal/storage"
)

func RunBuildRom(reader dialogs.InputReader) error {
	fmt.Println("Select SOURCE save file...")
	savePath, err := dialogs.OpenSaveFile()
	if err != nil || savePath == "" {
		return fmt.Errorf("selection cancelled")
	}

	save, err := storage.LoadSaveFile(savePath)
	if err != nil {
		return fmt.Errorf("error loading save: %w", err)
	}

	if len(save.Hub.Circuits) == 0 {
		return fmt.Errorf("save contains no circuits")
	}

	fmt.Println("Available circuits:")
	for i := range save.Hub.Circuits {
		fmt.Printf("  - %s\n", save.Hub.Circuits[i].Name)
	}

	circuitName, err := dialogs.PromptText(reader, "Enter target circuit name")
	if err != nil {
		return err
	}

	targetCircuit, ok := save.GetCircuitByName(circuitName)
	if !ok {
		return fmt.Errorf("target circuit not found: %s", circuitName)
	}

	cellCount, err := dialogs.PromptInt(reader, "How many cells should be generated")
	if err != nil {
		return err
	}
	if cellCount <= 0 {
		return fmt.Errorf("cell count must be greater than zero")
	}

	insertRom(targetCircuit, save, cellCount, model.Position{X: 0, Y: 10})

	if err := storage.SaveFormattedFile(savePath, save); err != nil {
		return fmt.Errorf("failed to save updated file: %w", err)
	}

	fmt.Printf("Inserted Rom build with %d cell(s) into '%s'.\n", cellCount, targetCircuit.Name)
	return nil
}

func insertRom(circuit *model.Circuit, save *model.SaveFile, cellCount int, position model.Position) {
	circuitBuilder := builder.NewCircuitBuilder(circuit, save)
	library.BuildRom(circuitBuilder, cellCount, position)

	FPBuilder := builder.NewFaceplateBuilder(circuit)
	library.BuildRomFacePlate(FPBuilder, model.Position{X: 0, Y: 0})
}
