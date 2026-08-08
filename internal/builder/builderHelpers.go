package builder

import (
	"gear/internal/model"
)

func (c *CircuitBuilder) GetCircuit() *model.Circuit {
	return c.circuit
}

// Helper to construct base options without duplicating the iteration loop.
func (b *CircuitBuilder) applyBaseOptions(opts ...BaseOption) model.ElementCommon {
	base := b.DefaultBaseData()
	for _, opt := range opts {
		opt(&base)
	}
	return base
}

func (b *CircuitBuilder) AddToggle(value bool, opts ...BaseOption) int {
	return b.addEntity(model.KeyToggle, model.ToggleData{
		ElementCommon: b.applyBaseOptions(opts...),
		Value:         value,
	})
}

func (b *CircuitBuilder) AddButton(color string, opts ...BaseOption) int {
	return b.addEntity(model.KeyButton, model.ButtonData{
		ElementCommon: b.applyBaseOptions(opts...),
		Color:         color,
	})
}

func (b *CircuitBuilder) AddFunction(function model.FunctionType, inCount, outCount int, opts ...BaseOption) int {
	return b.addEntity(model.KeyFunc, model.FuncData{
		ElementCommon: b.applyBaseOptions(opts...),
		Func:          function,
		InCount:       inCount,
		OutCount:      outCount,
	})
}

func (b *CircuitBuilder) AddLight(color string, opts ...BaseOption) int {
	return b.addEntity(model.KeyLight, model.LightData{
		ElementCommon: b.applyBaseOptions(opts...),
		Color:         color,
	})
}

func (b *CircuitBuilder) AddCurve(keys []model.CurveKey, opts ...BaseOption) int {
	return b.addEntity(model.KeyCurve, model.CurveData{
		ElementCommon: b.applyBaseOptions(opts...),
		Curve:         model.CurveCurve{Keys: keys},
	})
}

func (b *CircuitBuilder) AddPort(label string, opts ...BaseOption) int {
	return b.addEntity(model.KeyPort, model.PortData{
		ElementCommon: b.applyBaseOptions(opts...),
		Label:         label,
	})
}

func (b *CircuitBuilder) AddBus(size int, flip bool, opts ...BaseOption) int {
	return b.addEntity(model.KeyBus, model.BusData{
		ElementCommon: b.applyBaseOptions(opts...),
		Size:          size,
		Flip:          flip,
	})
}

func (b *CircuitBuilder) AddCircuit(circuitName string, opts ...BaseOption) int {
	circuit, ok := b.save.GetCircuitByName(circuitName)
	if !ok {
		panic("Requested circuit not found in save: " + circuitName)
	}

	return b.addEntity(model.KeyCircuit, model.CircuitRefData{
		ElementCommon: b.applyBaseOptions(opts...),
		CircuitID:     circuit.ID,
	})
}

func (b *CircuitBuilder) AddValve(flip bool, opts ...BaseOption) int {
	return b.addEntity(model.KeyValve, model.ValveData{
		ElementCommon: b.applyBaseOptions(opts...),
		Flip:          flip,
	})
}

func (b *CircuitBuilder) AddTime(speed float64, opts ...BaseOption) int {
	return b.addEntity(model.KeyTime, model.TimeData{
		ElementCommon: b.applyBaseOptions(opts...),
		Speed:         speed,
	})
}

func (b *CircuitBuilder) AddClock(on, off int, opts ...BaseOption) int {
	return b.addEntity(model.KeyClock, model.ClockData{
		ElementCommon: b.applyBaseOptions(opts...),
		On:            on,
		Off:           off,
	})
}

func (b *CircuitBuilder) AddConstant(value float32, opts ...BaseOption) int {
	return b.addEntity(model.KeyConstant, model.ConstantData{
		ElementCommon: b.applyBaseOptions(opts...),
		Value:         value,
	})
}

func (b *CircuitBuilder) AddDisplay(opts ...BaseOption) int {
	return b.addEntity(model.KeyDisplay, model.DisplayData{
		ElementCommon: b.applyBaseOptions(opts...),
	})
}

func (b *CircuitBuilder) AddVia(opts ...BaseOption) int {
	return b.addEntity(model.KeyVia, model.ViaData{
		ElementCommon: b.applyBaseOptions(opts...),
	})
}

func (b *CircuitBuilder) AddWire(start, end model.Position, opts ...BaseOption) int {
	base := b.applyBaseOptions(opts...)
	base.Position = start

	return b.addEntity(model.KeyWire, model.WireData{
		ElementCommon: base,
		End: model.Position{
			X: end.X - start.X,
			Y: end.Y - start.Y,
		},
	})
}
