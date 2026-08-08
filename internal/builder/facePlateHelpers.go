package builder

import (
	"strconv"

	"gear/internal/model"
)

type FaceplateBuilder struct {
	faceplate *model.Faceplate
}

func NewFaceplate(fp *model.Faceplate) *FaceplateBuilder {
	return &FaceplateBuilder{
		faceplate: fp,
	}
}

func (b *FaceplateBuilder) GetFaceplate() *model.Faceplate {
	return b.faceplate
}

func (b *FaceplateBuilder) DefaultTileBaseData() model.TileCommon {
	return model.TileCommon{
		Name:     strconv.Itoa(b.faceplate.Tiles.LastID + 1),
		Label:    "",
		Rotation: 0,
		Position: model.Position{X: 0, Y: 0},
	}
}

func (b *FaceplateBuilder) applyTileOptions(opts ...TileOption) model.TileCommon {
	base := b.DefaultTileBaseData()
	for _, opt := range opts {
		opt(&base)
	}
	return base
}

func (b *FaceplateBuilder) addTileEntity(key string, data model.TileEntityData) int {
	b.faceplate.Tiles.LastID++
	entityID := b.faceplate.Tiles.LastID

	b.faceplate.Tiles.Entities = append(
		b.faceplate.Tiles.Entities,
		model.TileEntity{
			Key:  key,
			ID:   entityID,
			Data: data,
		},
	)

	return entityID
}

// ---------------------------------------------------------------------
// Tile Entity Constructors
// ---------------------------------------------------------------------

func (b *FaceplateBuilder) AddFill(color string, opts ...TileOption) int {
	return b.addTileEntity(model.KeyFill, model.FillData{
		TileCommon: b.applyTileOptions(opts...),
		Color:      color,
	})
}

func (b *FaceplateBuilder) AddPin(opts ...TileOption) int {
	return b.addTileEntity(model.KeyPin, model.PinData{
		TileCommon: b.applyTileOptions(opts...),
	})
}

func (b *FaceplateBuilder) AddLight(color string, opts ...TileOption) int {
	return b.addTileEntity(model.KeyLight_FP, model.TileLightData{
		TileCommon: b.applyTileOptions(opts...),
		Color:      color,
	})
}
