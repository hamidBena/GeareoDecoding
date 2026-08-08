package builder

import (
	"gear/internal/model"
)

type TileOption func(*model.TileCommon)

func NewFaceplateBuilder(fp *model.Circuit) *FaceplateBuilder {
	return &FaceplateBuilder{
		faceplate: &fp.Faceplate,
	}
}

func TileName(name string) TileOption {
	return func(t *model.TileCommon) {
		t.Name = name
	}
}

func TileLabel(label string) TileOption {
	return func(t *model.TileCommon) {
		t.Label = label
	}
}

func TileAt(x, y int) TileOption {
	return func(t *model.TileCommon) {
		t.Position = model.Position{X: x, Y: y}
	}
}

func TileRotation(rotation int) TileOption {
	return func(t *model.TileCommon) {
		t.Rotation = rotation
	}
}
