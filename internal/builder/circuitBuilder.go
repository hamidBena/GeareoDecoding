package builder

import (
	"gear/internal/model"
	"strconv"
)

type BaseOption func(*model.ElementCommon)

type CircuitBuilder struct {
	circuit *model.Circuit
	save    *model.SaveFile
}

func NewCircuitBuilder(c *model.Circuit, s *model.SaveFile) *CircuitBuilder {
	return &CircuitBuilder{
		circuit: c,
		save:    s,
	}
}

func (b *CircuitBuilder) addEntity(key string, data model.ElementEntityData) int {
	b.circuit.Elements.LastID++
	entityID := b.circuit.Elements.LastID

	b.circuit.Elements.Entities = append(
		b.circuit.Elements.Entities,
		model.ElementEntity{
			Key:  key,
			ID:   entityID,
			Data: data,
		},
	)

	return entityID
}

func (b *CircuitBuilder) DefaultBaseData() model.ElementCommon {
	return model.ElementCommon{
		Name:     strconv.Itoa(b.circuit.Elements.LastID + 1),
		Layer:    0,
		Rotation: model.Right,
		Position: model.Position{X: 0, Y: 0},
	}
}

func Name(name string) BaseOption {
	return func(b *model.ElementCommon) {
		b.Name = name
	}
}

func At(x, y int) BaseOption {
	return func(b *model.ElementCommon) {
		b.Position = model.Position{X: x, Y: y}
	}
}

func Rotation(dir model.Rotation) BaseOption {
	return func(b *model.ElementCommon) {
		b.Rotation = dir
	}
}

func Layer(layer int) BaseOption {
	return func(b *model.ElementCommon) {
		b.Layer = layer
	}
}
