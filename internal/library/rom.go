package library

import (
	utils "gear/internal/Utils"
	"gear/internal/builder"
	"gear/internal/model"
	"math"
	"math/rand"
)

func BuildRom(b *builder.CircuitBuilder, cellCount int, position model.Position) *builder.CircuitBuilder {
	gridSize := int(math.Ceil(math.Sqrt(float64(cellCount))))

	currentX := position.X
	currentY := position.Y

	b.AddPort("out", builder.At(currentX+1, currentY+1))
	b.AddPort("in", builder.At(currentX, currentY-1))

	for i := 0; i < int(gridSize); i++ {
		buildHorizontalSet(b, int(gridSize), model.Position{X: currentX, Y: currentY}, i*int(gridSize))

		if i < int(gridSize)-1 {
			b.AddWire(model.Position{X: currentX + 2, Y: currentY + 1}, model.Position{X: currentX + 2, Y: currentY - 2})
			b.AddWire(model.Position{X: currentX + 1, Y: currentY - 1}, model.Position{X: currentX + 1, Y: currentY - 4})
		}

		currentY -= 3
	}

	return b
}

func buildHorizontalSet(b *builder.CircuitBuilder, cellCount int, position model.Position, startIndex int) *builder.CircuitBuilder {
	spacingX := 6
	currentX := position.X
	currentY := position.Y
	for i := startIndex; i < startIndex+cellCount; i++ {
		b.AddConstant(float32(i+1), builder.At(currentX, currentY))
		b.AddConstant(rand.Float32(), builder.At(currentX+4, currentY), builder.Rotation(model.Up))

		b.AddValve(false, builder.At(currentX+3, currentY+1), builder.Rotation(model.Left))

		b.AddFunction(model.FuncEqual, 2, 1, builder.At(currentX+2, currentY))

		if i < startIndex+cellCount-1 {
			b.AddWire(model.Position{X: currentX + 2, Y: currentY + 1}, model.Position{X: currentX + 8, Y: currentY + 1})
			b.AddWire(model.Position{X: currentX + 1, Y: currentY - 1}, model.Position{X: currentX + 7, Y: currentY - 1})
		}
		currentX += spacingX
	}
	return b
}

func BuildRomFacePlate(b *builder.FaceplateBuilder, position model.Position) *builder.FaceplateBuilder {
	b.AddFill(utils.RgbaToHex("rgba(231, 116, 0, 0.27)"), builder.TileAt(position.X, position.Y))
	b.AddLight(utils.RgbaToHex("rgba(12, 126, 240, 0.47)"), builder.TileAt(position.X, position.Y))
	b.AddPin(builder.TileAt(position.X+1, position.Y), builder.TileLabel("right!"))
	b.AddPin(builder.TileAt(position.X-1, position.Y), builder.TileLabel("left!"))

	return b
}
