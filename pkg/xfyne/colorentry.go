package xfyne

import (
	"fmt"
	"image/color"
	"strings"

	"github.com/lucasb-eyer/go-colorful"
	"github.com/terefang/gocpm/pkg/gocpm"
)

// ColorEntry represents a single color swatch in the palette.
type ColorEntry struct {
	// Hex is the color code in "#rrggbb" format.
	Hex string `json:"hex"`
	// Name is an optional label shown below the hex code on the swatch.
	Name string `json:"name"`
}

// DefaultPalette holds the initial color entries matching the reference screenshot.
func DefaultPalette() []ColorEntry {
	return []ColorEntry{
		{Hex: "#1abc9c", Name: "TURQUOISE"},
		{Hex: "#16a085", Name: "GREEN SEA"},
		{Hex: "#2ecc71", Name: "EMERALD"},
		{Hex: "#27ae60", Name: "NEPHRITIS"},
		{Hex: "#3498db", Name: "PETER RIVER"},
		{Hex: "#2980b9", Name: "BELIZE HOLE"},
		{Hex: "#9b59b6", Name: "AMETHYST"},
		{Hex: "#8e44ad", Name: "WISTERIA"},
		{Hex: "#34495e", Name: "WET ASPHALT"},
		{Hex: "#2c3e50", Name: "MIDNIGHT BLUE"},
		{Hex: "#f1c40f", Name: "SUN FLOWER"},
		{Hex: "#f39c12", Name: "ORANGE"},
		{Hex: "#e67e22", Name: "CARROT"},
		{Hex: "#d35400", Name: "PUMPKIN"},
		{Hex: "#e74c3c", Name: "ALIZARIN"},
		{Hex: "#c0392b", Name: "POMEGRANATE"},
		{Hex: "#ecf0f1", Name: "CLOUDS"},
		{Hex: "#bdc3c7", Name: "SILVER"},
		{Hex: "#95a5a6", Name: "CONCRETE"},
		{Hex: "#7f8c8d", Name: "ASBESTOS"},
		{Hex: "#f3eee6", Name: ""},
		{Hex: "#e5bdb5", Name: ""},
		{Hex: "#81c69d", Name: ""},
		{Hex: "#71ad89", Name: ""},
		{Hex: "#58876b", Name: ""},
		{Hex: "#000000", Name: ""},
		{Hex: "#ffffff", Name: ""},
		{Hex: "#9a8b76", Name: ""},
		{Hex: "#a59789", Name: ""},
	}
}

// ParseHexColor parses a "#rrggbb" or "rrggbb" string into a color.NRGBA value.
func ParseHexColor(hexStr string) (color.NRGBA, error) {
	// Trim surrounding whitespace and leading '#'.
	cleaned := strings.TrimSpace(hexStr)
	cleaned = strings.TrimPrefix(cleaned, "#")

	// Validate exact 6-character hex length.
	if len(cleaned) != 6 {
		return color.NRGBA{}, fmt.Errorf("expected 6 hex digits, got %q", hexStr)
	}

	// Parse red, green, and blue byte values.
	var r, g, b uint8
	n, err := fmt.Sscanf(cleaned, "%02x%02x%02x", &r, &g, &b)
	if err != nil || n != 3 {
		return color.NRGBA{}, fmt.Errorf("invalid hex color %q", hexStr)
	}

	// Return opaque NRGBA color.
	return color.NRGBA{R: r, G: g, B: b, A: 255}, nil
}

func (c *ColorEntry) ToColor() color.Color {
	col, err := ParseHexColor(c.Hex)
	if err != nil {
		return color.NRGBA{}
	}
	return col
}

func (c *ColorEntry) ToRGB() (r int, g int, b int) {
	col, err := ParseHexColor(c.Hex)
	if err != nil {
		return 0, 0, 0
	}
	return int(col.R), int(col.G), int(col.B)
}

func (c *ColorEntry) ToRGBA() (r int, g int, b int, a int) {
	col, err := ParseHexColor(c.Hex)
	if err != nil {
		return 0, 0, 0, 255
	}
	return int(col.R), int(col.G), int(col.B), int(col.A)
}

func (c *ColorEntry) ToNRGBA() color.NRGBA {
	col, err := ParseHexColor(c.Hex)
	if err != nil {
		return color.NRGBA{}
	}
	return col
}

// FormatHexColor converts a color.Color into a lowercase "#rrggbb" string.
func FormatHexColor(c color.Color) string {
	// Convert to NRGBA to obtain unpremultiplied 8-bit channels.
	nrgba := color.NRGBAModel.Convert(c).(color.NRGBA)
	return fmt.Sprintf("#%02x%02x%02x", nrgba.R, nrgba.G, nrgba.B)
}

// ContrastTextColor returns dark or light text color based on relative luminance.
func ContrastTextColor(c color.NRGBA) color.Color {
	return ContrastTextColorDefined(0.55, c, color.NRGBA{R: 34, G: 34, B: 34, A: 255}, color.NRGBA{R: 255, G: 255, B: 255, A: 255})
}

func ContrastTextColorDefined(th float64, c, def1, def2 color.NRGBA) color.Color {
	if ColorToLuminance(c) > th {
		return def1
	}
	return def2
}

func ColorToLuminance(c color.NRGBA) float64 {
	// sRGB relative Luminance

	return ColorToLuminanceDefined(c, 0.2126, 0.7152, 0.0722)
}

func ColorToLuminanceDefined(c color.NRGBA, rpct, gpct, bpct float64) float64 {
	// Compute perceptual luminance on a 0..1 scale.
	luminance := rpct*float64(c.R)/255.0 + gpct*float64(c.G)/255.0 + bpct*float64(c.B)/255.0
	return luminance
}

// FormatCMYKSummary converts a hex string and profile name into a human-readable CMYK readout using gocpm.
func FormatCMYKSummary(hexStr string, profileName string) string {
	// Parse hex color into NRGBA first.
	nrgba, err := ParseHexColor(hexStr)
	if err != nil {
		return "CMYK: enter a valid #rrggbb hex color"
	}

	// Look up the selected CMYK profile in gocpm.
	profile, err := gocpm.GetCMYKProfile(profileName)
	if err != nil {
		return fmt.Sprintf("CMYK profile error: %v", err)
	}

	// Construct colorful.Color from normalized RGB channels and convert via gocpm.ToCMYK.
	cfColor := colorful.Color{
		R: float64(nrgba.R) / 255.0,
		G: float64(nrgba.G) / 255.0,
		B: float64(nrgba.B) / 255.0,
	}
	cmyk, err := gocpm.ToCMYK(cfColor, profile)
	if err != nil {
		return fmt.Sprintf("CMYK conversion error: %v", err)
	}

	// Format both normalized [0..1] and percentage [0..100%] values.
	return fmt.Sprintf(
		"CMYK (%s): C=%.0f%% M=%.0f%% Y=%.0f%% K=%.0f%%",
		profile.Name,
		cmyk.C*100, cmyk.M*100, cmyk.Y*100, cmyk.K*100,
	)
}
