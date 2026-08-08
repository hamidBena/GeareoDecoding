package embedder

import (
	"crypto/rand"
	"encoding/json"
	"fmt"
	"os"

	"gear/internal/model"
)

type CircuitTransfer struct{}

func NewTransfer() *CircuitTransfer {
	return &CircuitTransfer{}
}

func (t *CircuitTransfer) ExportCircuitToJSON(sourceSave *model.SaveFile, circuitName string, exportFilePath string) error {
	circuit, ok := sourceSave.GetCircuitByName(circuitName)
	if !ok {
		return fmt.Errorf("circuit not found: %s", circuitName)
	}

	seen := map[string]bool{}
	var order []string
	t.CollectSubCircuitIDs(circuit, sourceSave, seen, &order)

	for _, subID := range order {
		subCircuit, ok := sourceSave.GetCircuitByID(subID)
		if !ok {
			return fmt.Errorf("sub-circuit not found: %s", subID)
		}
		subCircuitData, err := MarshalAndFormatJSON(subCircuit)
		if err != nil {
			return fmt.Errorf("failed to serialize sub-circuit %s: %w", subCircuit.Name, err)
		}
		subCircuitFilePath := fmt.Sprintf("%s_%s.json", exportFilePath, subCircuit.Name)
		if err := os.WriteFile(subCircuitFilePath, subCircuitData, 0644); err != nil {
			return fmt.Errorf("failed to write sub-circuit file %s: %w", subCircuitFilePath, err)
		}
	}

	// Serialize and format for readable, multi-line JSON output.
	circuitData, err := MarshalAndFormatJSON(circuit)
	if err != nil {
		return fmt.Errorf("failed to serialize circuit: %w", err)
	}

	return os.WriteFile(exportFilePath, circuitData, 0644)
}

func (t *CircuitTransfer) ImportCircuitFromJSON(targetSave *model.SaveFile, importFilePath string, newName string) (*model.Circuit, error) {
	data, err := os.ReadFile(importFilePath)
	if err != nil {
		return nil, fmt.Errorf("failed to read exported circuit file: %w", err)
	}

	var importedCircuit model.Circuit
	if err := json.Unmarshal(data, &importedCircuit); err != nil {
		return nil, fmt.Errorf("failed to unmarshal circuit data: %w", err)
	}

	if newName != "" {
		importedCircuit.Name = newName
	} else {
		importedCircuit.Name = importedCircuit.Name + "_import"
	}

	targetSave.Hub.Circuits = append(targetSave.Hub.Circuits, importedCircuit)

	return &targetSave.Hub.Circuits[len(targetSave.Hub.Circuits)-1], nil
}

func (t *CircuitTransfer) CopyCircuitBetweenSaves(source *model.SaveFile, target *model.SaveFile, sourceCircuitID string, targetCircuitName string) (*model.Circuit, error) {
	clonedID, err := t.copyCircuitBetweenSaves(source, target, sourceCircuitID, targetCircuitName, make(map[string]string))
	if err != nil {
		return nil, err
	}

	result, ok := target.GetCircuitByID(clonedID)
	if !ok {
		return nil, fmt.Errorf("internal error: cloned circuit %s not found after copy: %s", clonedID, result.Name)
	}
	return result, nil
}

func (t *CircuitTransfer) copyCircuitBetweenSaves(source *model.SaveFile, target *model.SaveFile, sourceCircuitID string, targetCircuitName string, copied map[string]string) (string, error) {
	if id, ok := copied[sourceCircuitID]; ok {
		return id, nil
	}

	srcCircuit, ok := source.GetCircuitByID(sourceCircuitID)
	if !ok {
		return "", fmt.Errorf("source circuit not found: %s", sourceCircuitID)
	}

	// Deep clone
	serialized, err := json.Marshal(srcCircuit)
	if err != nil {
		return "", fmt.Errorf("failed to clone circuit: %w", err)
	}

	var clonedCircuit model.Circuit
	if err := json.Unmarshal(serialized, &clonedCircuit); err != nil {
		return "", fmt.Errorf("failed to clone circuit: %w", err)
	}

	// Rename
	if targetCircuitName != "" {
		clonedCircuit.Name = targetCircuitName
	} else {
		clonedCircuit.Name = srcCircuit.Name + "_Copy"
	}

	sameSave := source.Path == target.Path

	if sameSave {
		clonedCircuit.ID = GenerateUUID()
	}

	copied[sourceCircuitID] = clonedCircuit.ID

	target.Hub.Circuits = append(target.Hub.Circuits, clonedCircuit)

	if !sameSave {
		nestedCircuits, err := t.CheckNestedCircuits(srcCircuit)
		if err != nil {
			return "", err
		}

		for _, nested := range nestedCircuits {
			if _, err := t.copyCircuitBetweenSaves(source, target, nested.ID, "", copied); err != nil {
				return "", err
			}
		}
	}

	return clonedCircuit.ID, nil
}

func (t *CircuitTransfer) CheckNestedCircuits(circuit *model.Circuit) ([]*model.Circuit, error) {
	subCircuits := []*model.Circuit{}
	for _, entity := range circuit.Elements.Entities {
		if entity.Key != "circuit" {
			continue
		}

		data, ok := entity.Data.(model.CircuitRefData)
		if !ok {
			return nil, fmt.Errorf("entity %d has key \"circuit\" but unexpected data type %T", entity.ID, entity.Data)
		}
		if data.CircuitID == "" {
			return nil, fmt.Errorf("entity %d of type \"circuit\" missing circuit id", entity.ID)
		}
		subCircuits = append(subCircuits, &model.Circuit{ID: data.CircuitID})
	}

	return subCircuits, nil
}

func GenerateUUID() string {
	b := make([]byte, 16)
	_, _ = rand.Read(b)

	// Set version (4) and variant (RFC 4122) bits.
	b[6] = (b[6] & 0x0f) | 0x40
	b[8] = (b[8] & 0x3f) | 0x80

	return fmt.Sprintf("%x-%x-%x-%x-%x", b[0:4], b[4:6], b[6:8], b[8:10], b[10:16])
}

func (t *CircuitTransfer) CollectSubCircuitIDs(c *model.Circuit, src *model.SaveFile, seen map[string]bool, order *[]string) {
	for i := range c.Elements.Entities {
		ent := c.Elements.Entities[i]
		if ent.Key != model.KeyCircuit {
			continue
		}

		var id string
		switch v := ent.Data.(type) {
		case model.CircuitRefData:
			id = v.CircuitID
		}

		if id != "" {
			fmt.Printf("Found referenced sub-circuit id: %s\n", id)
		}

		if id == "" || seen[id] {
			continue
		}
		seen[id] = true
		// attempt to find the referenced circuit and recurse
		sub, ok := src.GetCircuitByID(id)
		if !ok {
			continue
		}
		*order = append(*order, id)
		t.CollectSubCircuitIDs(sub, src, seen, order)
	}
}
