package xfyne

import (
	"fmt"

	"github.com/xyproto/palgen"
)

func LoadRgbCmykPalette() (colorEntries []ColorEntry, err error) {
	colorEntries = append(colorEntries, ColorEntry{Hex: "#000000", Name: "MAX_BLACK"})
	colorEntries = append(colorEntries, ColorEntry{Hex: "#FF0000", Name: "MAX_RED"})
	colorEntries = append(colorEntries, ColorEntry{Hex: "#00FF00", Name: "MAX_GREEN"})
	colorEntries = append(colorEntries, ColorEntry{Hex: "#0000FF", Name: "MAX_BLUE"})
	colorEntries = append(colorEntries, ColorEntry{Hex: "#FFFF00", Name: "MAX_YELLOW"})
	colorEntries = append(colorEntries, ColorEntry{Hex: "#00FFFF", Name: "MAX_CYAN"})
	colorEntries = append(colorEntries, ColorEntry{Hex: "#FF00FF", Name: "MAX_MATENTA"})
	colorEntries = append(colorEntries, ColorEntry{Hex: "#FFFFFF", Name: "MAX_WHITE"})

	colorEntries = append(colorEntries, ColorEntry{Hex: "#444444", Name: "50PCT_BLACK"})
	colorEntries = append(colorEntries, ColorEntry{Hex: "#880000", Name: "50PCT_RED"})
	colorEntries = append(colorEntries, ColorEntry{Hex: "#008800", Name: "50PCT_GREEN"})
	colorEntries = append(colorEntries, ColorEntry{Hex: "#000088", Name: "50PCT_BLUE"})
	colorEntries = append(colorEntries, ColorEntry{Hex: "#888800", Name: "50PCT_YELLOW"})
	colorEntries = append(colorEntries, ColorEntry{Hex: "#008888", Name: "50PCT_CYAN"})
	colorEntries = append(colorEntries, ColorEntry{Hex: "#880088", Name: "50PCT_MATENTA"})
	colorEntries = append(colorEntries, ColorEntry{Hex: "#888888", Name: "50PCT_WHITE"})
	return colorEntries, nil
}

func LoadBasicPalette() (colorEntries []ColorEntry, err error) {
	for _, rgb := range palgen.BasicPalette16 {
		entry := ColorEntry{Hex: fmt.Sprintf("#%02X%02X%02X", int(rgb[0]), rgb[1], rgb[2])}
		colorEntries = append(colorEntries, entry)
	}
	return colorEntries, nil
}

func LoadGeneralPalette() (colorEntries []ColorEntry, err error) {
	for _, rgb := range palgen.GeneralPalette256 {
		entry := ColorEntry{Hex: fmt.Sprintf("#%02X%02X%02X", int(rgb[0]), rgb[1], rgb[2])}
		colorEntries = append(colorEntries, entry)
	}
	return colorEntries, nil
}
