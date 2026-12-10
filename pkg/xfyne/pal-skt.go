package xfyne

import (
	"encoding/json"
	"fmt"
)

// .sketchpalette is a json

type SketchPalette struct {
	CompatibleVersion string `json:"compatibleVersion"`
	PluginVersion     string `json:"pluginVersion"`
	Colors            []struct {
		Red   float64 `json:"red"`
		Green float64 `json:"green"`
		Blue  float64 `json:"blue"`
		Alpha int     `json:"alpha"`
	} `json:"colors"`
}

func (sp *SketchPalette) ToColorEntries() []ColorEntry {
	entries := make([]ColorEntry, len(sp.Colors))

	for i, c := range sp.Colors {
		entries[i] = ColorEntry{}
		entries[i].Hex = fmt.Sprintf("0x%02x%02x%02x", int(c.Red*255.), int(c.Green*255.), int(c.Blue*255.))
	}

	return entries
}

func UnmarshalSketchPalette(data []byte) ([]ColorEntry, error) {
	pal := &SketchPalette{}
	err := json.Unmarshal(data, pal)
	if err != nil {
		return nil, err
	}
	return pal.ToColorEntries(), nil
}
