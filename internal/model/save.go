package model

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

// ---------------------------------------------------------------------
// Root
// ---------------------------------------------------------------------

type SaveFile struct {
	Version  string   `json:"version"`
	Parts    Parts    `json:"parts"`
	Camera   Camera   `json:"camera"`
	Settings Settings `json:"settings"`
	Hub      Hub      `json:"hub"`
	Selector Selector `json:"selector"`
	Path     string
}

// Camera is the root/world camera. Circuit-level cameras use the smaller
// CircuitCamera type below (they only carry px/py/zoom).
type Camera struct {
	Px   float64 `json:"px"`
	Py   float64 `json:"py"`
	Pz   float64 `json:"pz"`
	Rx   float64 `json:"rx"`
	Ry   float64 `json:"ry"`
	Rz   float64 `json:"rz"`
	Zoom float64 `json:"zoom"`
}

type CircuitCamera struct {
	Px   float64 `json:"px"`
	Py   float64 `json:"py"`
	Zoom float64 `json:"zoom"`
}

// Position is an integer grid coordinate, used throughout circuit elements
// and tiles ("position": {"x": -2, "y": 3}).
type Position struct {
	X int `json:"x"`
	Y int `json:"y"`
}

// Selector shows up in several places (root, per-circuit, faceplate) with
// the same shape. Only "value" is seen in the sample; using a pointer with
// omitempty means we don't invent a "value": 0 that wasn't there before.
type Selector struct {
	Items []SelectorItem `json:"items"`
}

type SelectorItem struct {
	Value *int `json:"value,omitempty"`
}

// ---------------------------------------------------------------------
// parts (world-placed entities)
// ---------------------------------------------------------------------

type Parts struct {
	LastID   int           `json:"lastId"`
	Entities []WorldEntity `json:"entities"`
}

// WorldEntityData is the marker interface for anything that can live in
// WorldEntity.Data. Add isWorldEntityData() to any new type you introduce.
type WorldEntityData interface {
	isWorldEntityData()
}

type WorldEntity struct {
	Key  string
	ID   int
	Data WorldEntityData
}

// WorldCircuitData is the "circuit" block as placed in the 3D world
// (distinct from the in-diagram circuit *reference* block, see
// CircuitRefData below).
type WorldCircuitData struct {
	CircuitID   string                 `json:"circuitId"`
	Speed       float64                `json:"speed"`
	Transmitter Transmitter            `json:"transmitter"`
	Channel     int                    `json:"channel"`
	Name        string                 `json:"name"`
	C           []float64              `json:"_c"`
	M           map[string]interface{} `json:"_m"`
	Bridge      []interface{}          `json:"bridge"`
}

func (WorldCircuitData) isWorldEntityData() {}

type Transmitter struct {
	Mode   int     `json:"mode"`
	Range  float64 `json:"range"`
	Offset float64 `json:"offset"`
	// Targets is null in the sample and its populated shape is unknown;
	// interface{} round-trips null <-> null safely either way.
	Targets interface{} `json:"targets"`
}

func (e *WorldEntity) UnmarshalJSON(b []byte) error {
	var raw struct {
		Key  string          `json:"key"`
		ID   int             `json:"id"`
		Data json.RawMessage `json:"data"`
	}
	if err := json.Unmarshal(b, &raw); err != nil {
		return err
	}
	e.Key, e.ID = raw.Key, raw.ID

	switch raw.Key {
	case "circuit":
		var d WorldCircuitData
		if err := json.Unmarshal(raw.Data, &d); err != nil {
			return fmt.Errorf("world entity %d (circuit): %w", raw.ID, err)
		}
		e.Data = d
	default:
		// Unknown key: preserve whatever it is so we never lose data.
		var d GenericEntityData
		if err := json.Unmarshal(raw.Data, &d); err != nil {
			return fmt.Errorf("world entity %d (%s): %w", raw.ID, raw.Key, err)
		}
		e.Data = d
	}
	return nil
}

func (e WorldEntity) MarshalJSON() ([]byte, error) {
	return json.Marshal(struct {
		Key  string          `json:"key"`
		ID   int             `json:"id"`
		Data WorldEntityData `json:"data"`
	}{e.Key, e.ID, e.Data})
}

// ---------------------------------------------------------------------
// settings
// ---------------------------------------------------------------------

type Settings struct {
	Data SettingsData `json:"data"`
}

type SettingsData struct {
	Advanced               bool    `json:"advanced"`
	Scene                  string  `json:"scene"`
	CollisionDetectionMode int     `json:"collisionDetectionMode"`
	PhysicsSteps           int     `json:"physicsSteps"`
	DynamicPhysicsStep     bool    `json:"dynamicPhysicsStep"`
	Limitless              bool    `json:"limitless"`
	HandleGrid             float64 `json:"handleGrid"`
	MoveGrid               float64 `json:"moveGrid"`
	RotateGrid             float64 `json:"rotateGrid"`
}

// ---------------------------------------------------------------------
// hub / channels / circuits
// ---------------------------------------------------------------------

type Hub struct {
	LastID   int       `json:"lastId"`
	Channels []Channel `json:"channels"`
	Circuits []Circuit `json:"circuits"`
}

type Channel struct {
	ID       int    `json:"id"`
	Name     string `json:"name"`
	Color    string `json:"color"`
	Keyboard bool   `json:"keyboard"`
	Global   bool   `json:"global"`
	IsLocked bool   `json:"isLocked"`
}

// Circuit is a wiring diagram. Note its ID is a string (UUID), unlike the
// integer IDs used by entities.
type Circuit struct {
	ID             string        `json:"id"`
	Name           string        `json:"name"`
	Elements       Elements      `json:"elements"`
	Camera         CircuitCamera `json:"camera"`
	TicksPerSecond int           `json:"ticksPerSecond"`
	Layer          int           `json:"layer"`
	Behind         int           `json:"behind"`
	Ahead          int           `json:"ahead"`
	Selector       Selector      `json:"selector"`
	Faceplate      Faceplate     `json:"faceplate"`
}

type Elements struct {
	LastID   int             `json:"lastId"`
	Entities []ElementEntity `json:"entities"`
}

// ---------------------------------------------------------------------
// circuit elements (the blocks inside a wiring diagram)
// ---------------------------------------------------------------------

// ElementEntityData is the marker interface for anything that can live in
// ElementEntity.Data.
type ElementEntityData interface {
	isElementEntityData()
}

type ElementEntity struct {
	Key  string
	ID   int
	Data ElementEntityData
}

// ElementCommon holds the fields shared by (almost) every element type.
// It's embedded anonymously so its fields flatten into the parent struct's
// JSON, matching the flat shape the game actually writes.
type ElementCommon struct {
	Layer    int      `json:"layer"`
	Position Position `json:"position"`
	Rotation Rotation `json:"rotation"`
	Name     string   `json:"name"`
}

type ToggleData struct {
	Value bool `json:"value"`
	ElementCommon
}

func (ToggleData) isElementEntityData() {}

type ButtonData struct {
	Color string `json:"color"`
	ElementCommon
	// IsDebug only appeared on one button in the sample; pointer +
	// omitempty means we don't add it to buttons that never had it.
	IsDebug *bool `json:"isDebug,omitempty"`
}

func (ButtonData) isElementEntityData() {}

type FuncData struct {
	Func     FunctionType `json:"func"`
	InCount  int          `json:"inCount"`
	OutCount int          `json:"outCount"`
	Flip     bool         `json:"flip"`
	ElementCommon
}

func (FuncData) isElementEntityData() {}

type LightData struct {
	Color string `json:"color"`
	ElementCommon
}

func (LightData) isElementEntityData() {}

type CurveData struct {
	Curve CurveCurve `json:"curve"`
	ElementCommon
}

func (CurveData) isElementEntityData() {}

type CurveCurve struct {
	Keys []CurveKey `json:"keys"`
}

type CurveKey struct {
	Time       float64 `json:"time"`
	Value      float64 `json:"value"`
	InTangent  float64 `json:"inTangent"`
	OutTangent float64 `json:"outTangent"`
	InWeight   float64 `json:"inWeight"`
	OutWeight  float64 `json:"outWeight"`
	Mode       int     `json:"mode"`
}

type PortData struct {
	Label string `json:"label"`
	ElementCommon
}

func (PortData) isElementEntityData() {}

type BusData struct {
	Size int  `json:"size"`
	Flip bool `json:"flip"`
	ElementCommon
}

func (BusData) isElementEntityData() {}

// CircuitRefData is the in-diagram *reference* to a circuit (small),
// not to be confused with WorldCircuitData (the world-placed block).
type CircuitRefData struct {
	CircuitID string `json:"circuitId"`
	ElementCommon
}

func (CircuitRefData) isElementEntityData() {}

type ValveData struct {
	Flip bool `json:"flip"`
	ElementCommon
}

func (ValveData) isElementEntityData() {}

type TimeData struct {
	Speed float64 `json:"speed"`
	ElementCommon
}

func (TimeData) isElementEntityData() {}

type ClockData struct {
	Off int `json:"off"`
	On  int `json:"on"`
	ElementCommon
}

func (ClockData) isElementEntityData() {}

type ConstantData struct {
	Value float32 `json:"value"`
	ElementCommon
}

func (ConstantData) isElementEntityData() {}

type DisplayData struct {
	ElementCommon
}

func (DisplayData) isElementEntityData() {}

type ViaData struct {
	ElementCommon
}

func (ViaData) isElementEntityData() {}

type WireData struct {
	End Position `json:"end"`
	ElementCommon
}

func (WireData) isElementEntityData() {}

func (e *ElementEntity) UnmarshalJSON(b []byte) error {
	var raw struct {
		Key  string          `json:"key"`
		ID   int             `json:"id"`
		Data json.RawMessage `json:"data"`
	}
	if err := json.Unmarshal(b, &raw); err != nil {
		return err
	}
	e.Key, e.ID = raw.Key, raw.ID

	var target ElementEntityData
	switch raw.Key {
	case "toggle":
		target = &ToggleData{}
	case "button":
		target = &ButtonData{}
	case "func":
		target = &FuncData{}
	case "light":
		target = &LightData{}
	case "curve":
		target = &CurveData{}
	case "port":
		target = &PortData{}
	case "bus":
		target = &BusData{}
	case "circuit":
		target = &CircuitRefData{}
	case "valve":
		target = &ValveData{}
	case "time":
		target = &TimeData{}
	case "clock":
		target = &ClockData{}
	case "constant":
		target = &ConstantData{}
	case "display":
		target = &DisplayData{}
	case "via":
		target = &ViaData{}
	case "wire":
		target = &WireData{}
	default:
		var d GenericEntityData
		if err := json.Unmarshal(raw.Data, &d); err != nil {
			return fmt.Errorf("element entity %d (%s): %w", raw.ID, raw.Key, err)
		}
		e.Data = d
		return nil
	}

	if err := json.Unmarshal(raw.Data, target); err != nil {
		return fmt.Errorf("element entity %d (%s): %w", raw.ID, raw.Key, err)
	}
	// target is a pointer (e.g. *ToggleData); store the dereferenced value
	// so callers can do a plain type switch on the value type.
	e.Data = derefElementData(target)
	return nil
}

func (e ElementEntity) MarshalJSON() ([]byte, error) {
	return json.Marshal(struct {
		Key  string            `json:"key"`
		ID   int               `json:"id"`
		Data ElementEntityData `json:"data"`
	}{e.Key, e.ID, e.Data})
}

// derefElementData turns the pointer we unmarshaled into back into a plain
// value, so callers see e.g. ToggleData rather than *ToggleData when they
// type-switch on Entity.Data.
func derefElementData(p ElementEntityData) ElementEntityData {
	switch v := p.(type) {
	case *ToggleData:
		return *v
	case *ButtonData:
		return *v
	case *FuncData:
		return *v
	case *LightData:
		return *v
	case *CurveData:
		return *v
	case *PortData:
		return *v
	case *BusData:
		return *v
	case *CircuitRefData:
		return *v
	case *ValveData:
		return *v
	case *TimeData:
		return *v
	case *ClockData:
		return *v
	case *ConstantData:
		return *v
	case *DisplayData:
		return *v
	case *ViaData:
		return *v
	case *WireData:
		return *v
	default:
		return p
	}
}

// ---------------------------------------------------------------------
// faceplate tiles
// ---------------------------------------------------------------------

type Faceplate struct {
	Tiles    Tiles         `json:"tiles"`
	Camera   CircuitCamera `json:"camera"`
	Selector Selector      `json:"selector"`
}

type Tiles struct {
	LastID   int          `json:"lastId"`
	Entities []TileEntity `json:"entities"`
}

// TileCommon: tiles use "label" instead of "layer" — a different shared
// shape than ElementCommon, so it gets its own type.
type TileCommon struct {
	Position Position `json:"position"`
	Rotation int      `json:"rotation"`
	Label    string   `json:"label"`
	Name     string   `json:"name"`
}

type TileEntityData interface {
	isTileEntityData()
}

type TileEntity struct {
	Key  string
	ID   int
	Data TileEntityData
}

type FillData struct {
	Color string `json:"color"`
	TileCommon
}

func (FillData) isTileEntityData() {}

type PinData struct {
	TileCommon
}

func (PinData) isTileEntityData() {}

type TileLightData struct {
	Color string `json:"color"`
	TileCommon
}

func (TileLightData) isTileEntityData() {}

func (e *TileEntity) UnmarshalJSON(b []byte) error {
	var raw struct {
		Key  string          `json:"key"`
		ID   int             `json:"id"`
		Data json.RawMessage `json:"data"`
	}
	if err := json.Unmarshal(b, &raw); err != nil {
		return err
	}
	e.Key, e.ID = raw.Key, raw.ID

	switch raw.Key {
	case "fill":
		var d FillData
		if err := json.Unmarshal(raw.Data, &d); err != nil {
			return fmt.Errorf("tile entity %d (fill): %w", raw.ID, err)
		}
		e.Data = d
	case "pin":
		var d PinData
		if err := json.Unmarshal(raw.Data, &d); err != nil {
			return fmt.Errorf("tile entity %d (pin): %w", raw.ID, err)
		}
		e.Data = d
	case "light":
		var d TileLightData
		if err := json.Unmarshal(raw.Data, &d); err != nil {
			return fmt.Errorf("tile entity %d (light): %w", raw.ID, err)
		}
		e.Data = d
	default:
		var d GenericEntityData
		if err := json.Unmarshal(raw.Data, &d); err != nil {
			return fmt.Errorf("tile entity %d (%s): %w", raw.ID, raw.Key, err)
		}
		e.Data = d
	}
	return nil
}

func (e TileEntity) MarshalJSON() ([]byte, error) {
	return json.Marshal(struct {
		Key  string         `json:"key"`
		ID   int            `json:"id"`
		Data TileEntityData `json:"data"`
	}{e.Key, e.ID, e.Data})
}

// ---------------------------------------------------------------------
// Generic fallback for unrecognized entity keys.
// Implements all three marker interfaces so it can stand in anywhere.
// ---------------------------------------------------------------------

type GenericEntityData map[string]interface{}

func (GenericEntityData) isWorldEntityData()   {}
func (GenericEntityData) isElementEntityData() {}
func (GenericEntityData) isTileEntityData()    {}

// ---------------------------------------------------------------------
// Load / Save helpers
// ---------------------------------------------------------------------

// LoadSaveFile reads and parses a save file from disk.
func LoadSaveFile(path string) (*SaveFile, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("reading save file: %w", err)
	}
	var save SaveFile
	if err := json.Unmarshal(b, &save); err != nil {
		return nil, fmt.Errorf("parsing save file: %w", err)
	}
	return &save, nil
}

// Save serializes the SaveFile and writes it to path, via a temp file +
// atomic rename, keeping a .bak copy of whatever was previously there.
func (s *SaveFile) Save(path string) error {
	data, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return fmt.Errorf("marshaling save file: %w", err)
	}

	dir := filepath.Dir(path)
	tmp, err := os.CreateTemp(dir, "save-*.tmp")
	if err != nil {
		return fmt.Errorf("creating temp file: %w", err)
	}
	tmpPath := tmp.Name()
	defer os.Remove(tmpPath) // no-op once the rename below succeeds

	if _, err := tmp.Write(data); err != nil {
		tmp.Close()
		return fmt.Errorf("writing temp file: %w", err)
	}
	if err := tmp.Close(); err != nil {
		return fmt.Errorf("closing temp file: %w", err)
	}

	if _, err := os.Stat(path); err == nil {
		if err := os.Rename(path, path+".bak"); err != nil {
			return fmt.Errorf("creating backup: %w", err)
		}
	}

	if err := os.Rename(tmpPath, path); err != nil {
		return fmt.Errorf("replacing save file: %w", err)
	}
	return nil
}
