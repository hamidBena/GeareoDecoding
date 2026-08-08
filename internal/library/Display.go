package library

import (
	utils "gear/internal/Utils"
	"gear/internal/builder"
	"gear/internal/model"
	"strconv"
)

func BuildDisplay(b *builder.CircuitBuilder, cellCount int, position model.Position) *builder.CircuitBuilder {
	currentX := position.X
	currentY := position.Y

	brightnessStep := 1.0 / float64(cellCount*cellCount)
	var currentBrightness float32 = 0.0

	for i := 0; i < cellCount; i++ {
		for j := 0; j < cellCount; j++ {
			b.AddConstant(currentBrightness, builder.At(currentX+j, currentY+i))
			b.AddPort(strconv.Itoa(i*cellCount+j), builder.At(currentX+j, currentY+i))
			currentBrightness += float32(brightnessStep)
		}
	}

	return b
}

func BuildDisplayFacePlate(b *builder.FaceplateBuilder, cellCount int, position model.Position) *builder.FaceplateBuilder {
	b.AddFill(utils.RgbaToHex("rgba(231, 116, 0, 0.27)"), builder.TileAt(position.X, position.Y))
	b.AddLight(utils.RgbaToHex("rgba(12, 126, 240, 0.47)"), builder.TileAt(position.X, position.Y))
	b.AddPin(builder.TileAt(position.X+1, position.Y), builder.TileLabel("right!"))
	b.AddPin(builder.TileAt(position.X-1, position.Y), builder.TileLabel("left!"))
	for i := 0; i < cellCount; i++ {
		for j := 0; j < cellCount; j++ {
			b.AddLight(utils.RgbaToHex("rgba(255, 0, 0, 0.03)"), builder.TileAt(position.X+j, position.Y+i), builder.TileLabel(strconv.Itoa(i*cellCount+j)))
			b.AddLight(utils.RgbaToHex("rgba(0, 255, 0, 0.07)"), builder.TileAt(position.X+j, position.Y+i), builder.TileLabel(strconv.Itoa(i*cellCount+j)))
			b.AddLight(utils.RgbaToHex("rgba(0, 0, 255, 0.01)"), builder.TileAt(position.X+j, position.Y+i), builder.TileLabel(strconv.Itoa(i*cellCount+j)))
			b.AddFill(utils.RgbaToHex("rgba(231, 116, 0, 0.27)"), builder.TileAt(position.X+j, position.Y+i))
		}
	}
	return b
}
