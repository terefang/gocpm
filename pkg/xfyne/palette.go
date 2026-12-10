package xfyne

import (
	"encoding/json"
	"errors"
	"math"
	"os"
	"strings"
)

// goki.dev/colors

func SaveColorPaletteAs(colorEntries []ColorEntry, activeProfile string, path string) error {
	if strings.HasSuffix(path, ".json") {
		return SaveColorPaletteAsJson(colorEntries, activeProfile, path)
	} else if strings.HasSuffix(path, ".act") {
		return SaveColorPaletteAsACT(colorEntries, activeProfile, path)
	} else if strings.HasSuffix(path, ".gpl") {
		return SaveColorPaletteAsGPL(colorEntries, activeProfile, path)
	}
	return nil
}

func LoadColorPaletteFrom(path string) (colorEntries []ColorEntry, err error) {
	if strings.EqualFold(path, "BASIC") {
		return LoadBasicPalette()
	} else if strings.EqualFold(path, "GENERAL") {
		return LoadGeneralPalette()
	} else if strings.HasSuffix(path, ".json") {
		return LoadPaletteJson(path)
	} else if strings.HasSuffix(path, ".act") {
		return LoadPaletteACT(path)
	} else if strings.HasSuffix(path, ".gpl") {
		return LoadPaletteGPL(path)
	} else if strings.HasSuffix(path, ".cpl") {
		return LoadPaletteCPL(path)
	} else if strings.HasSuffix(path, ".skp") {
		return LoadPaletteSKP(path)
	} else if strings.HasSuffix(path, ".hex") {
		return LoadPaletteHEX(path)
	} else if strings.HasSuffix(path, ".jcw") {
		return LoadPaletteJCW(path)
	} else if strings.HasSuffix(path, ".pal") {
		return LoadPalettePAL(path)
	} else if strings.HasSuffix(path, ".sketchpalette") {
		return LoadPaletteSketchPalette(path)
	}
	return nil, nil
}

func LoadPaletteSketchPalette(path string) ([]ColorEntry, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	return UnmarshalSketchPalette(data)
}

func SaveColorPaletteAsJson(colorEntries []ColorEntry, activeProfile string, path string) error {
	data, marshalErr := json.MarshalIndent(colorEntries, "", "  ")
	if marshalErr != nil {
		return marshalErr
	}
	return os.WriteFile(path, data, 0600)
}

func LoadPaletteJson(path string) (colorEntries []ColorEntry, err error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var loaded []ColorEntry
	if unmarshalErr := json.Unmarshal(data, &loaded); unmarshalErr != nil {
		return nil, unmarshalErr
	}
	return loaded, nil
}

func SaveColorPaletteAsACT(colorEntries []ColorEntry, activeProfile string, path string) error {
	data, marshalErr := MarshalACT(colorEntries)
	if marshalErr != nil {
		return marshalErr
	}
	return os.WriteFile(path, data, 0600)
}

func LoadPaletteACT(path string) (colorEntries []ColorEntry, err error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	return UnmarshalACT(data)
}

func SaveColorPaletteAsGPL(colorEntries []ColorEntry, activeProfile string, path string) error {
	data, marshalErr := MarshalGPL(colorEntries)
	if marshalErr != nil {
		return marshalErr
	}
	return os.WriteFile(path, []byte(data), 0600)
}

func LoadPaletteGPL(path string) (colorEntries []ColorEntry, err error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	return UnmarshalGPL(data)
}

func LoadPaletteSKP(path string) (colorEntries []ColorEntry, err error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	return UnmarshalSKP(data)
}

func LoadPaletteHEX(path string) (colorEntries []ColorEntry, err error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	return UnmarshalHEX(data)
}

func LoadPalettePAL(path string) (colorEntries []ColorEntry, err error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	return UnmarshalPAL(data)
}

func LoadPaletteJCW(path string) (colorEntries []ColorEntry, err error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	return UnmarshalJCW(data)
}

func LoadPaletteCPL(path string) (colorEntries []ColorEntry, err error) {

	return nil, errors.New("Unsupported Format: Corel CPL")
}

// RGBToHSV converts normalized RGB channels (r, g, b) into normalized HSV (h, s, v) in [0.0, 1.0].
func RGBToHSV(r, g, b float64) (h, s, v float64) {
	maxC := math.Max(r, math.Max(g, b))
	minC := math.Min(r, math.Min(g, b))
	rangeC := maxC - minC
	v = maxC

	// Achromatic (grey/black/white) color has zero saturation and undefined hue (0.0).
	if minC == maxC {
		return 0.0, 0.0, v
	}

	s = rangeC / maxC

	rc := (maxC - r) / rangeC
	gc := (maxC - g) / rangeC
	bc := (maxC - b) / rangeC

	switch maxC {
	case r:
		h = bc - gc
	case g:
		h = 2.0 + rc - bc
	default:
		h = 4.0 + gc - rc
	}

	// Match Python's ((h / 6.0) % 1.0) behavior for negative dividends.
	h = math.Mod(h/6.0, 1.0)
	if h < 0 {
		h += 1.0
	}

	return h, s, v
}

// HSVToRGB converts normalized HSV components (h, s, v) into normalized RGB channels (r, g, b).
func HSVToRGB(h, s, v float64) (r, g, b float64) {
	if s == 0.0 {
		return v, v, v
	}

	i := int(h * 6.0)
	f := (h * 6.0) - float64(i)
	p := v * (1.0 - s)
	q := v * (1.0 - s*f)
	t := v * (1.0 - s*(1.0-f))

	// Ensure sector index stays within 0..5 even if h is negative.
	i = ((i % 6) + 6) % 6

	switch i {
	case 0:
		return v, t, p
	case 1:
		return q, v, p
	case 2:
		return p, v, t
	case 3:
		return p, q, v
	case 4:
		return t, p, v
	case 5:
		return v, p, q
	default:
		return v, v, v
	}
}
