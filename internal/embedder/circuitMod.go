package embedder

import (
	"fmt"

	"gear/internal/model"
)

type CircuitBuilder struct {
	Circuit *model.Circuit
}

func NewBuilder(circuit *model.Circuit) *CircuitBuilder {
	return &CircuitBuilder{Circuit: circuit}
}

// Internal helper to assign ID and create base attributes
func (b *CircuitBuilder) createBase(name string, x, y int, rotation model.Rotation, layer int) (int, model.ElementCommon) {
	b.Circuit.Elements.LastID++
	id := b.Circuit.Elements.LastID
	return id, model.ElementCommon{
		Name:     fmt.Sprintf("%s#%d", name, id),
		Layer:    layer,
		Rotation: rotation,
		Position: model.Position{X: x, Y: y},
	}
}

// --- Placement Functions for All Components ---

func (b *CircuitBuilder) AddToggle(x, y int, initialValue bool) int {
	id, base := b.createBase(model.KeyToggle, x, y, 0, 0)
	b.Circuit.Elements.Entities = append(b.Circuit.Elements.Entities, model.ElementEntity{
		Key: model.KeyToggle,
		ID:  id,
		Data: model.ToggleData{
			ElementCommon: base,
			Value:         initialValue,
		},
	})
	return id
}

func (b *CircuitBuilder) AddButton(x, y int, color string) int {
	id, base := b.createBase(model.KeyButton, x, y, 0, 0)
	b.Circuit.Elements.Entities = append(b.Circuit.Elements.Entities, model.ElementEntity{
		Key: model.KeyButton,
		ID:  id,
		Data: model.ButtonData{
			ElementCommon: base,
			Color:         color,
		},
	})
	return id
}

func (b *CircuitBuilder) AddFuncGate(x, y int, funcType model.FunctionType, inCount, outCount int) int {
	id, base := b.createBase(model.KeyFunc, x, y, 0, 0)
	b.Circuit.Elements.Entities = append(b.Circuit.Elements.Entities, model.ElementEntity{
		Key: model.KeyFunc,
		ID:  id,
		Data: model.FuncData{
			ElementCommon: base,
			Func:          funcType,
			InCount:       inCount,
			OutCount:      outCount,
		},
	})
	return id
}

func (b *CircuitBuilder) AddLight(x, y int, color string) int {
	id, base := b.createBase(model.KeyLight, x, y, 0, 0)
	b.Circuit.Elements.Entities = append(b.Circuit.Elements.Entities, model.ElementEntity{
		Key: model.KeyLight,
		ID:  id,
		Data: model.LightData{
			ElementCommon: base,
			Color:         color,
		},
	})
	return id
}

func (b *CircuitBuilder) AddPort(x, y int, label string) int {
	id, base := b.createBase(model.KeyPort, x, y, 0, 0)
	b.Circuit.Elements.Entities = append(b.Circuit.Elements.Entities, model.ElementEntity{
		Key: model.KeyPort,
		ID:  id,
		Data: model.PortData{
			ElementCommon: base,
			Label:         label,
		},
	})
	return id
}

func (b *CircuitBuilder) AddBus(x, y, size int, flip bool) int {
	id, base := b.createBase(model.KeyBus, x, y, 0, 0)
	b.Circuit.Elements.Entities = append(b.Circuit.Elements.Entities, model.ElementEntity{
		Key: model.KeyBus,
		ID:  id,
		Data: model.BusData{
			ElementCommon: base,
			Size:          size,
			Flip:          flip,
		},
	})
	return id
}

func (b *CircuitBuilder) AddSubCircuit(x, y int, targetCircuitID string) int {
	id, base := b.createBase(model.KeyCircuit, x, y, 0, 0)
	b.Circuit.Elements.Entities = append(b.Circuit.Elements.Entities, model.ElementEntity{
		Key: model.KeyCircuit,
		ID:  id,
		Data: model.CircuitRefData{
			ElementCommon: base,
			CircuitID:     targetCircuitID,
		},
	})
	return id
}

func (b *CircuitBuilder) AddValve(x, y int, flip bool) int {
	id, base := b.createBase(model.KeyValve, x, y, 0, 0)
	b.Circuit.Elements.Entities = append(b.Circuit.Elements.Entities, model.ElementEntity{
		Key: model.KeyValve,
		ID:  id,
		Data: model.ValveData{
			ElementCommon: base,
			Flip:          flip,
		},
	})
	return id
}

func (b *CircuitBuilder) AddClock(x, y, onTicks, offTicks int) int {
	id, base := b.createBase(model.KeyClock, x, y, 0, 0)
	b.Circuit.Elements.Entities = append(b.Circuit.Elements.Entities, model.ElementEntity{
		Key: model.KeyClock,
		ID:  id,
		Data: model.ClockData{
			ElementCommon: base,
			On:            onTicks,
			Off:           offTicks,
		},
	})
	return id
}

func (b *CircuitBuilder) AddConstant(x, y int, value float32) int {
	id, base := b.createBase(model.KeyConstant, x, y, 0, 0)
	b.Circuit.Elements.Entities = append(b.Circuit.Elements.Entities, model.ElementEntity{
		Key: model.KeyConstant,
		ID:  id,
		Data: model.ConstantData{
			ElementCommon: base,
			Value:         value,
		},
	})
	return id
}

func (b *CircuitBuilder) AddDisplay(x, y int) int {
	id, base := b.createBase(model.KeyDisplay, x, y, 0, 0)
	b.Circuit.Elements.Entities = append(b.Circuit.Elements.Entities, model.ElementEntity{
		Key: model.KeyDisplay,
		ID:  id,
		Data: model.DisplayData{
			ElementCommon: base,
		},
	})
	return id
}

func (b *CircuitBuilder) AddVia(x, y, layer int) int {
	id, base := b.createBase(model.KeyVia, x, y, 0, layer)
	b.Circuit.Elements.Entities = append(b.Circuit.Elements.Entities, model.ElementEntity{
		Key: model.KeyVia,
		ID:  id,
		Data: model.ViaData{
			ElementCommon: base,
		},
	})
	return id
}

func (b *CircuitBuilder) AddWire(startX, startY, endX, endY int) int {
	id, base := b.createBase(model.KeyWire, startX, startY, 0, 0)
	b.Circuit.Elements.Entities = append(b.Circuit.Elements.Entities, model.ElementEntity{
		Key: model.KeyWire,
		ID:  id,
		Data: model.WireData{
			ElementCommon: base,
			End:           model.Position{X: endX, Y: endY},
		},
	})
	return id
}
