package model

import (
	"fmt"
)

// ---------------------------------------------------------------------
// Circuits (hub.circuits)
// ---------------------------------------------------------------------

func (s *SaveFile) GetCircuitByID(id string) (*Circuit, bool) {
	for i := range s.Hub.Circuits {
		if s.Hub.Circuits[i].ID == id {
			return &s.Hub.Circuits[i], true
		}
	}
	return nil, false
}

func (s *SaveFile) GetCircuitByName(name string) (*Circuit, bool) {
	for i := range s.Hub.Circuits {
		if s.Hub.Circuits[i].Name == name {
			return &s.Hub.Circuits[i], true
		}
	}
	return nil, false
}

func (s *SaveFile) RemoveCircuitByID(id string) bool {
	for i := range s.Hub.Circuits {
		if s.Hub.Circuits[i].ID == id {
			s.Hub.Circuits = append(s.Hub.Circuits[:i], s.Hub.Circuits[i+1:]...)
			return true
		}
	}
	return false
}

func (s *SaveFile) RemoveCircuitByName(name string) bool {
	for i := range s.Hub.Circuits {
		if s.Hub.Circuits[i].Name == name {
			s.Hub.Circuits = append(s.Hub.Circuits[:i], s.Hub.Circuits[i+1:]...)
			return true
		}
	}
	return false
}

// ---------------------------------------------------------------------
// Channels (hub.channels)
// ---------------------------------------------------------------------

func (s *SaveFile) GetChannelByID(id int) (*Channel, bool) {
	for i := range s.Hub.Channels {
		if s.Hub.Channels[i].ID == id {
			return &s.Hub.Channels[i], true
		}
	}
	return nil, false
}

func (s *SaveFile) GetChannelByName(name string) (*Channel, bool) {
	for i := range s.Hub.Channels {
		if s.Hub.Channels[i].Name == name {
			return &s.Hub.Channels[i], true
		}
	}
	return nil, false
}

func (s *SaveFile) AddChannel(name, color string) *Channel {
	s.Hub.LastID++
	ch := Channel{
		ID:    s.Hub.LastID,
		Name:  name,
		Color: color,
	}
	s.Hub.Channels = append(s.Hub.Channels, ch)
	return &s.Hub.Channels[len(s.Hub.Channels)-1]
}

func (s *SaveFile) RemoveChannelByID(id int) bool {
	for i := range s.Hub.Channels {
		if s.Hub.Channels[i].ID == id {
			s.Hub.Channels = append(s.Hub.Channels[:i], s.Hub.Channels[i+1:]...)
			return true
		}
	}
	return false
}

// ---------------------------------------------------------------------
// World entities (parts.entities)
// ---------------------------------------------------------------------

func (s *SaveFile) GetWorldEntityByID(id int) (*WorldEntity, bool) {
	for i := range s.Parts.Entities {
		if s.Parts.Entities[i].ID == id {
			return &s.Parts.Entities[i], true
		}
	}
	return nil, false
}

// AddWorldEntity appends a new world-level entity, auto-assigning its ID
func (s *SaveFile) AddWorldEntity(key string, data WorldEntityData) *WorldEntity {
	s.Parts.LastID++
	e := WorldEntity{Key: key, ID: s.Parts.LastID, Data: data}
	s.Parts.Entities = append(s.Parts.Entities, e)
	return &s.Parts.Entities[len(s.Parts.Entities)-1]
}

func (s *SaveFile) RemoveWorldEntityByID(id int) bool {
	for i := range s.Parts.Entities {
		if s.Parts.Entities[i].ID == id {
			s.Parts.Entities = append(s.Parts.Entities[:i], s.Parts.Entities[i+1:]...)
			return true
		}
	}
	return false
}

// ---------------------------------------------------------------------
// Circuit elements (circuit.elements.entities)
// ---------------------------------------------------------------------

func (c *Circuit) GetElementByID(id int) (*ElementEntity, bool) {
	for i := range c.Elements.Entities {
		if c.Elements.Entities[i].ID == id {
			return &c.Elements.Entities[i], true
		}
	}
	return nil, false
}

func (c *Circuit) GetElementByName(name string) (*ElementEntity, bool) {
	for i := range c.Elements.Entities {
		if hc, ok := c.Elements.Entities[i].Data.(HasElementCommon); ok {
			if hc.GetElementCommon().Name == name {
				return &c.Elements.Entities[i], true
			}
		}
	}
	return nil, false
}

// returns all elements of a given type, e.g. "toggle".
func (c *Circuit) GetElementsByKey(key string) []*ElementEntity {
	var out []*ElementEntity
	for i := range c.Elements.Entities {
		if c.Elements.Entities[i].Key == key {
			out = append(out, &c.Elements.Entities[i])
		}
	}
	return out
}

// finds the first element sitting on grid cell (x, y).
func (c *Circuit) GetElementAtPosition(x, y int) (*ElementEntity, bool) {
	for i := range c.Elements.Entities {
		if hc, ok := c.Elements.Entities[i].Data.(HasElementCommon); ok {
			pos := hc.GetElementCommon().Position
			if pos.X == x && pos.Y == y {
				return &c.Elements.Entities[i], true
			}
		}
	}
	return nil, false
}

func (c *Circuit) AddElement(key string, data ElementEntityData) *ElementEntity {
	c.Elements.LastID++
	e := ElementEntity{Key: key, ID: c.Elements.LastID, Data: data}
	c.Elements.Entities = append(c.Elements.Entities, e)
	return &c.Elements.Entities[len(c.Elements.Entities)-1]
}

func (c *Circuit) RemoveElementByID(id int) bool {
	for i := range c.Elements.Entities {
		if c.Elements.Entities[i].ID == id {
			c.Elements.Entities = append(c.Elements.Entities[:i], c.Elements.Entities[i+1:]...)
			return true
		}
	}
	return false
}

// ---------------------------------------------------------------------
// Faceplate tiles (circuit.faceplate.tiles.entities)
// ---------------------------------------------------------------------

func (c *Circuit) GetTileByID(id int) (*TileEntity, bool) {
	for i := range c.Faceplate.Tiles.Entities {
		if c.Faceplate.Tiles.Entities[i].ID == id {
			return &c.Faceplate.Tiles.Entities[i], true
		}
	}
	return nil, false
}

func (c *Circuit) GetTileByName(name string) (*TileEntity, bool) {
	for i := range c.Faceplate.Tiles.Entities {
		if hc, ok := c.Faceplate.Tiles.Entities[i].Data.(HasTileCommon); ok {
			if hc.GetTileCommon().Name == name {
				return &c.Faceplate.Tiles.Entities[i], true
			}
		}
	}
	return nil, false
}

func (c *Circuit) AddTile(key string, data TileEntityData) *TileEntity {
	c.Faceplate.Tiles.LastID++
	t := TileEntity{Key: key, ID: c.Faceplate.Tiles.LastID, Data: data}
	c.Faceplate.Tiles.Entities = append(c.Faceplate.Tiles.Entities, t)
	return &c.Faceplate.Tiles.Entities[len(c.Faceplate.Tiles.Entities)-1]
}

func (c *Circuit) RemoveTileByID(id int) bool {
	for i := range c.Faceplate.Tiles.Entities {
		if c.Faceplate.Tiles.Entities[i].ID == id {
			c.Faceplate.Tiles.Entities = append(c.Faceplate.Tiles.Entities[:i], c.Faceplate.Tiles.Entities[i+1:]...)
			return true
		}
	}
	return false
}

type HasElementCommon interface {
	GetElementCommon() ElementCommon
}

func (d ToggleData) GetElementCommon() ElementCommon     { return d.ElementCommon }
func (d ButtonData) GetElementCommon() ElementCommon     { return d.ElementCommon }
func (d FuncData) GetElementCommon() ElementCommon       { return d.ElementCommon }
func (d LightData) GetElementCommon() ElementCommon      { return d.ElementCommon }
func (d CurveData) GetElementCommon() ElementCommon      { return d.ElementCommon }
func (d PortData) GetElementCommon() ElementCommon       { return d.ElementCommon }
func (d BusData) GetElementCommon() ElementCommon        { return d.ElementCommon }
func (d CircuitRefData) GetElementCommon() ElementCommon { return d.ElementCommon }
func (d ValveData) GetElementCommon() ElementCommon      { return d.ElementCommon }
func (d TimeData) GetElementCommon() ElementCommon       { return d.ElementCommon }
func (d ClockData) GetElementCommon() ElementCommon      { return d.ElementCommon }
func (d ConstantData) GetElementCommon() ElementCommon   { return d.ElementCommon }
func (d DisplayData) GetElementCommon() ElementCommon    { return d.ElementCommon }
func (d ViaData) GetElementCommon() ElementCommon        { return d.ElementCommon }
func (d WireData) GetElementCommon() ElementCommon       { return d.ElementCommon }

func (d GenericEntityData) GetElementCommon() ElementCommon {
	var c ElementCommon
	if v, ok := d["name"].(string); ok {
		c.Name = v
	}
	if v, ok := d["rotation"].(float64); ok {
		c.Rotation = Rotation(int(v))
	}
	if v, ok := d["layer"].(float64); ok {
		c.Layer = int(v)
	}
	if pos, ok := d["position"].(map[string]interface{}); ok {
		if x, ok := pos["x"].(float64); ok {
			c.Position.X = int(x)
		}
		if y, ok := pos["y"].(float64); ok {
			c.Position.Y = int(y)
		}
	}
	return c
}

type HasTileCommon interface {
	GetTileCommon() TileCommon
}

func (d FillData) GetTileCommon() TileCommon      { return d.TileCommon }
func (d PinData) GetTileCommon() TileCommon       { return d.TileCommon }
func (d TileLightData) GetTileCommon() TileCommon { return d.TileCommon }

func (d GenericEntityData) GetTileCommon() TileCommon {
	var c TileCommon
	if v, ok := d["name"].(string); ok {
		c.Name = v
	}
	if v, ok := d["label"].(string); ok {
		c.Label = v
	}
	if v, ok := d["rotation"].(float64); ok {
		c.Rotation = int(v)
	}
	if pos, ok := d["position"].(map[string]interface{}); ok {
		if x, ok := pos["x"].(float64); ok {
			c.Position.X = int(x)
		}
		if y, ok := pos["y"].(float64); ok {
			c.Position.Y = int(y)
		}
	}
	return c
}

// String implements fmt.Stringer for a nicer debug print, e.g. when you
// fmt.Println an element while poking around in a REPL/test.
func (e ElementEntity) String() string {
	return fmt.Sprintf("ElementEntity{Key: %q, ID: %d, Data: %+v}", e.Key, e.ID, e.Data)
}
