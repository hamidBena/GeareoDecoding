package library

import (
	"gear/internal/builder"
	"gear/internal/model"
)

func BuildInnerDisplay(b *builder.CircuitBuilder, cellCount int, position model.Position) *builder.CircuitBuilder {
	buildCollumn(b, position, cellCount, cellCount, 1)

	buildDisplayAndConnectors(b, position, cellCount)

	return b
}

func buildCollumn(b *builder.CircuitBuilder, position model.Position, collumnCount int, collumnSize int, startingIndex int) *builder.CircuitBuilder {
	spacingX := 9
	spacingY := 2

	for i := 0; i < collumnCount; i++ {
		// bus cennector
		b.AddWire(model.Position{X: position.X - 7, Y: position.Y - 4}, model.Position{X: position.X + 2, Y: position.Y - 4}) //adress

		// adressing equal gate
		b.AddFunction(model.FuncEqual, 2, 1, builder.At(position.X-4, position.Y-6), builder.Rotation(model.Up))
		b.AddConstant(float32(i+1), builder.At(position.X-3, position.Y-8), builder.Rotation(model.Up))
		b.AddWire(model.Position{X: position.X - 4, Y: position.Y - 7}, model.Position{X: position.X + 5, Y: position.Y - 7})

		//the collumn of cells
		for j := 0; j < collumnSize; j++ {
			cellIndex := startingIndex + j
			buildCell(b, position, cellIndex)
			position.Y += spacingY
		}

		b.AddWire(model.Position{X: position.X - 1, Y: position.Y}, model.Position{X: position.X + 8, Y: position.Y})          //clk connector
		b.AddWire(model.Position{X: position.X + 1, Y: position.Y - 1}, model.Position{X: position.X + 10, Y: position.Y - 1}) //data in connector

		position.X += spacingX
		position.Y -= spacingY * collumnSize
	}

	return b
}

func buildCell(b *builder.CircuitBuilder, position model.Position, index int) *builder.CircuitBuilder {
	//memory cell
	b.AddCircuit("AnalogMemory", builder.At(position.X, position.Y))

	//enable AND gate
	b.AddFunction(model.FuncAnd, 2, 1, builder.At(position.X-2, position.Y-1))
	b.AddWire(model.Position{X: position.X - 3, Y: position.Y - 2}, model.Position{X: position.X - 4, Y: position.Y - 3})
	b.AddWire(model.Position{X: position.X - 4, Y: position.Y - 3}, model.Position{X: position.X - 4, Y: position.Y - 5})

	//enable EQUAL gate
	b.AddFunction(model.FuncEqual, 2, 1, builder.At(position.X-4, position.Y-1))
	b.AddWire(model.Position{X: position.X - 5, Y: position.Y - 1}, model.Position{X: position.X - 6, Y: position.Y - 1})
	b.AddWire(model.Position{X: position.X - 6, Y: position.Y - 1}, model.Position{X: position.X - 7, Y: position.Y - 2})

	b.AddConstant(float32(index), builder.At(position.X-6, position.Y-2))

	//clk connector
	b.AddWire(model.Position{X: position.X - 1, Y: position.Y}, model.Position{X: position.X - 1, Y: position.Y + 2})

	//adress connector
	b.AddWire(model.Position{X: position.X - 7, Y: position.Y - 2}, model.Position{X: position.X - 7, Y: position.Y - 4})

	//data input connector
	b.AddWire(model.Position{X: position.X + 1, Y: position.Y - 1}, model.Position{X: position.X + 1, Y: position.Y + 1})

	return b
}

func buildDisplayAndConnectors(b *builder.CircuitBuilder, position model.Position, cellCount int) *builder.CircuitBuilder {
	spacingX := 9
	spacingY := 2

	currentX := position.X + 1
	currentY := position.Y

	screenPosition := model.Position{X: 0, Y: 30}

	for i := 0; i < cellCount; i++ {
		for j := 0; j < cellCount; j++ {
			b.AddCircuit("Led", builder.At(screenPosition.X+j, screenPosition.Y+i))
			b.AddWire(model.Position{X: currentX, Y: currentY}, model.Position{X: screenPosition.X + i, Y: screenPosition.Y + j})
			currentY += spacingY
		}
		currentX += spacingX
		currentY = position.Y
	}

	return b
}

func BuildInnerDisplayFacePlate(b *builder.FaceplateBuilder, cellCount int, position model.Position) *builder.FaceplateBuilder {

	return b
}
