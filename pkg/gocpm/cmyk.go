// Package main implements selectable CMYK profile conversions built on top of go-colorful.
package gocpm

import (
	// Standard library packages for formatting, math curves, and string normalization.
	"errors"
	"fmt"
	"image/color"
	"math"
	"strings"

	// go-colorful provides color parsing, clamping, and color-space conversions.
	"github.com/lucasb-eyer/go-colorful"
)

// CMYK represents Cyan, Magenta, Yellow, and Key (Black) values normalized to [0.0, 1.0].
type CMYK struct {
	C float64
	M float64
	Y float64
	K float64
}

// CMYKProfile defines parametric ink-response and black-generation settings for a CMYK profile.
type CMYKProfile struct {
	// Name identifies the profile (e.g., "naive", "fogra39", "swop", "japan_color").
	Name string
	// Gamma adjusts perceived ink response before computing CMY/K channels.
	Gamma float64
	// MaxInk caps the sum of C+M+Y+K (total area coverage) in [1.0, 4.0], where 4.0 means uncapped.
	MaxInk float64
	// KStart sets the minimum chromatic darkness threshold before black (K) generation begins.
	KStart float64
	// KSlope controls how strongly black (K) ramps up above KStart.
	KSlope float64
}

// BuiltinCMYKProfiles holds selectable CMYK profiles for common workflows.
var BuiltinCMYKProfiles = map[string]CMYKProfile{
	"naive": {
		Name:   "naive",
		Gamma:  1.0,
		MaxInk: 4.0,
		KStart: 0.0,
		KSlope: 1.0,
	},
	"srgb": {
		Name:   "srgb",
		Gamma:  1.0,
		MaxInk: 3.20,
		KStart: 0.15,
		KSlope: 1.0,
	},
	"fogra39": {
		Name:   "fogra39",
		Gamma:  1.05,
		MaxInk: 3.30,
		KStart: 0.15,
		KSlope: 1.0,
	},
	"swop": {
		Name:   "swop",
		Gamma:  1.08,
		MaxInk: 3.00,
		KStart: 0.20,
		KSlope: 0.95,
	},
	"japan_color": {
		Name:   "japan_color",
		Gamma:  1.04,
		MaxInk: 3.20,
		KStart: 0.18,
		KSlope: 1.0,
	},
	"ntsc": {
		Name:   "ntsc",
		Gamma:  1.02,
		MaxInk: 3.00,
		KStart: 0.15,
		KSlope: 1.0,
	},
	"pal": {
		Name:   "pal",
		Gamma:  1.03,
		MaxInk: 3.10,
		KStart: 0.15,
		KSlope: 1.0,
	},
}

// CMYKProfileNames returns built-in CMYK profile keys in a deterministic display order.
func CMYKProfileNames() []string {
	return []string{"naive", "srgb", "fogra39", "swop", "japan_color", "ntsc", "pal"}
}

// GetCMYKProfile looks up a profile by case-insensitive name.
func GetCMYKProfile(name string) (CMYKProfile, error) {
	// Normalize lookup key.
	key := strings.ToLower(strings.TrimSpace(name))
	p, ok := BuiltinCMYKProfiles[key]
	if !ok {
		return CMYKProfile{}, fmt.Errorf("unknown CMYK profile %q", name)
	}
	return p, nil
}

// clamp01 restricts a float64 value to the closed interval [0.0, 1.0].
func clamp01(v float64) float64 {
	if v < 0 {
		return 0
	}
	if v > 1 {
		return 1
	}
	return v
}

// srgbToLinear converts a single sRGB channel in [0.0, 1.0] to linear light intensity.
func srgbToLinear(c float64) float64 {
	c = clamp01(c)
	if c <= 0.04045 {
		return c / 12.92
	}
	return math.Pow((c+0.055)/1.055, 2.4)
}

// linearToSRGB converts a single linear light intensity channel to sRGB in [0.0, 1.0].
func linearToSRGB(c float64) float64 {
	c = clamp01(c)
	if c <= 0.0031308 {
		return 12.92 * c
	}
	return 1.055*math.Pow(c, 1.0/2.4) - 0.055
}

// transformLinearRGB applies a 3x3 row-major matrix to a linear (r, g, b) triple.
func transformLinearRGB(r, g, b float64, m [3][3]float64) (float64, float64, float64) {
	outR := m[0][0]*r + m[0][1]*g + m[0][2]*b
	outG := m[1][0]*r + m[1][1]*g + m[1][2]*b
	outB := m[2][0]*r + m[2][1]*g + m[2][2]*b
	return outR, outG, outB
}

// linearSRGBToNTSC converts linear sRGB (D65) to linear NTSC 1953 RGB (Illuminant C).
func linearSRGBToNTSC(r, g, b float64) (float64, float64, float64) {
	// Precomputed linear sRGB (D65) -> linear NTSC 1953 (C) matrix.
	mat := [3][3]float64{
		{0.6068909, 0.1735011, 0.2003480},
		{0.2989164, 0.5866110, 0.1144727},
		{0.0000000, 0.0660957, 1.1162243},
	}
	return transformLinearRGB(r, g, b, mat)
}

// invert3x3 computes the inverse of a 3x3 matrix and reports whether it is invertible.
func invert3x3(m [3][3]float64) ([3][3]float64, error) {
	// Compute cofactor entries for the 3x3 matrix.
	c00 := m[1][1]*m[2][2] - m[1][2]*m[2][1]
	c01 := -(m[1][0]*m[2][2] - m[1][2]*m[2][0])
	c02 := m[1][0]*m[2][1] - m[1][1]*m[2][0]

	c10 := -(m[0][1]*m[2][2] - m[0][2]*m[2][1])
	c11 := m[0][0]*m[2][2] - m[0][2]*m[2][0]
	c12 := -(m[0][0]*m[2][1] - m[0][1]*m[2][0])

	c20 := m[0][1]*m[1][2] - m[0][2]*m[1][1]
	c21 := -(m[0][0]*m[1][2] - m[0][2]*m[1][0])
	c22 := m[0][0]*m[1][1] - m[0][1]*m[1][0]

	// Compute determinant along the first row.
	det := m[0][0]*c00 + m[0][1]*c01 + m[0][2]*c02
	if math.Abs(det) < 1e-12 || math.IsNaN(det) || math.IsInf(det, 0) {
		return [3][3]float64{}, errors.New("3x3 color matrix is singular or non-finite")
	}

	// Return adjugate divided by determinant.
	invDet := 1.0 / det
	return [3][3]float64{
		{c00 * invDet, c10 * invDet, c20 * invDet},
		{c01 * invDet, c11 * invDet, c21 * invDet},
		{c02 * invDet, c12 * invDet, c22 * invDet},
	}, nil
}

// linearNTSCToSRGB converts linear NTSC 1953 RGB (Illuminant C) to linear sRGB (D65).
func linearNTSCToSRGB(r, g, b float64) (float64, float64, float64, error) {
	// Forward linear sRGB (D65) -> linear NTSC 1953 (C) matrix.
	fwd := [3][3]float64{
		{0.6068909, 0.1735011, 0.2003480},
		{0.2989164, 0.5866110, 0.1144727},
		{0.0000000, 0.0660957, 1.1162243},
	}
	inv, err := invert3x3(fwd)
	if err != nil {
		return 0, 0, 0, err
	}
	outR, outG, outB := transformLinearRGB(r, g, b, inv)
	return outR, outG, outB, nil
}

// linearPALToSRGB converts linear PAL/EBU RGB (D65) to linear sRGB (D65).
func linearPALToSRGB(r, g, b float64) (float64, float64, float64, error) {
	// Forward linear sRGB (D65) -> linear EBU/PAL (D65) matrix.
	fwd := [3][3]float64{
		{1.0674325, -0.0567780, -0.0106545},
		{-0.0040548, 1.0052599, -0.0012051},
		{0.0000438, -0.0019363, 1.0018925},
	}
	inv, err := invert3x3(fwd)
	if err != nil {
		return 0, 0, 0, err
	}
	outR, outG, outB := transformLinearRGB(r, g, b, inv)
	return outR, outG, outB, nil
}

// FromCMYK converts a CMYK value into a clamped sRGB colorful.Color using the specified CMYKProfile.
func FromCMYK(c, m, y, k float64, gamma float64, profile string, compensateMaxInk bool) (colorful.Color, error) {
	// Clamp CMYK channels into [0.0, 1.0].
	c = clamp01(c)
	m = clamp01(m)
	y = clamp01(y)
	k = clamp01(k)

	if compensateMaxInk {
		totalInk := c + m + y + k
		if totalInk > 4. {
			// Blend compensation factor smoothly as total ink approaches profile.MaxInk.
			ratio := clamp01(totalInk / 4.)
			unscale := 4.0
			gain := 1.0 + (unscale-1.0)*ratio
			c = clamp01(c * gain)
			m = clamp01(m * gain)
			y = clamp01(y * gain)
			k = clamp01(k * gain)
		}
	}

	// Recombine CMY and K into profile RGB channels before inverse gamma.
	r := clamp01(1.0 - (c*(1.0-k) + k))
	g := clamp01(1.0 - (m*(1.0-k) + k))
	b := clamp01(1.0 - (y*(1.0-k) + k))

	// Undo profile gamma curve.
	invGamma := 1.0 / gamma
	r = clamp01(math.Pow(r, invGamma))
	g = clamp01(math.Pow(g, invGamma))
	b = clamp01(math.Pow(b, invGamma))

	// Apply inverse primary transform back to sRGB when needed.
	switch profile {
	case "srgb":
		r = linearToSRGB(srgbToLinear(r))
		g = linearToSRGB(srgbToLinear(g))
		b = linearToSRGB(srgbToLinear(b))
	case "ntsc":
		linR, linG, linB := srgbToLinear(r), srgbToLinear(g), srgbToLinear(b)
		srgbLinR, srgbLinG, srgbLinB, err := linearNTSCToSRGB(linR, linG, linB)
		if err != nil {
			return colorful.Color{}, err
		}
		r = linearToSRGB(srgbLinR)
		g = linearToSRGB(srgbLinG)
		b = linearToSRGB(srgbLinB)
	case "pal":
		linR, linG, linB := srgbToLinear(r), srgbToLinear(g), srgbToLinear(b)
		srgbLinR, srgbLinG, srgbLinB, err := linearPALToSRGB(linR, linG, linB)
		if err != nil {
			return colorful.Color{}, err
		}
		r = linearToSRGB(srgbLinR)
		g = linearToSRGB(srgbLinG)
		b = linearToSRGB(srgbLinB)
	case "":
		// Channels are already in sRGB.
	default:
		// naive
	}

	// Return clamped colorful.Color in sRGB space.
	return colorful.Color{
		R: clamp01(r),
		G: clamp01(g),
		B: clamp01(b),
	}.Clamped(), nil
}

// FromCMYKToNRGBA converts a CMYK value into an opaque 8-bit color.NRGBA value using the specified CMYKProfile.
func FromCMYKToNRGBA(c, m, y, k float64, gamma float64, profile string, compensateMaxInk bool) (color.NRGBA, error) {
	// Convert CMYK to sRGB colorful.Color first.
	col, err := FromCMYK(c, m, y, k, gamma, profile, false)
	if err != nil {
		return color.NRGBA{}, err
	}

	// Quantize [0.0, 1.0] RGB floats to 8-bit uint8 channels.
	r := uint8(math.Round(clamp01(col.R) * 255.0))
	g := uint8(math.Round(clamp01(col.G) * 255.0))
	b := uint8(math.Round(clamp01(col.B) * 255.0))

	return color.NRGBA{
		R: r,
		G: g,
		B: b,
		A: 255,
	}, nil
}

// linearSRGBToPAL converts linear sRGB (D65) to linear PAL/EBU RGB (D65).
func linearSRGBToPAL(r, g, b float64) (float64, float64, float64) {
	// Precomputed linear sRGB (D65) -> linear EBU/PAL (D65) matrix.
	mat := [3][3]float64{
		{1.0674325, -0.0567780, -0.0106545},
		{-0.0040548, 1.0052599, -0.0012051},
		{0.0000438, -0.0019363, 1.0018925},
	}
	return transformLinearRGB(r, g, b, mat)
}

// ToCMYK converts a go-colorful Color into CMYK using the specified CMYKProfile.
func ToCMYK(col colorful.Color, profile CMYKProfile) (CMYK, error) {
	// Validate profile parameters.
	if profile.Gamma <= 0 || math.IsNaN(profile.Gamma) || math.IsInf(profile.Gamma, 0) {
		return CMYK{}, errors.New("profile Gamma must be positive and finite")
	}
	if profile.MaxInk <= 0 || math.IsNaN(profile.MaxInk) || math.IsInf(profile.MaxInk, 0) {
		return CMYK{}, errors.New("profile MaxInk must be positive and finite")
	}
	if profile.KSlope < 0 || math.IsNaN(profile.KSlope) || math.IsInf(profile.KSlope, 0) {
		return CMYK{}, errors.New("profile KSlope must be non-negative and finite")
	}

	// Clamp source RGB channels into valid sRGB [0..1] range.
	clamped := col.Clamped()
	r := clamped.R
	g := clamped.G
	b := clamped.B

	// Normalize primary system selection and apply sRGB, NTSC, or PAL conversion when requested.
	switch profile.Name {
	case "srgb", "fogra39", "swop", "japan_color":
		r = linearToSRGB(srgbToLinear(r))
		g = linearToSRGB(srgbToLinear(g))
		b = linearToSRGB(srgbToLinear(b))
	case "ntsc":
		linR, linG, linB := srgbToLinear(r), srgbToLinear(g), srgbToLinear(b)
		r, g, b = linearSRGBToNTSC(linR, linG, linB)
	case "pal":
		linR, linG, linB := srgbToLinear(r), srgbToLinear(g), srgbToLinear(b)
		r, g, b = linearSRGBToPAL(linR, linG, linB)
	case "naive":
		fallthrough
	default:
		// Keep raw clamped sRGB channel values directly.
	}

	// Clamp transformed channels to [0..1] and apply profile gamma curve.
	r = math.Pow(clamp01(r), profile.Gamma)
	g = math.Pow(clamp01(g), profile.Gamma)
	b = math.Pow(clamp01(b), profile.Gamma)

	// Compute initial CMY values from RGB.
	c := 1.0 - r
	m := 1.0 - g
	y := 1.0 - b

	// Compute base black (K) and apply profile black-generation curve.
	baseK := math.Min(c, math.Min(m, y))
	var k float64
	if baseK <= profile.KStart {
		k = 0
	} else {
		denom := 1.0 - profile.KStart
		if denom <= 0 {
			k = baseK
		} else {
			adjusted := ((baseK - profile.KStart) / denom) * profile.KSlope
			k = clamp01(adjusted)
		}
	}

	// Subtract black contribution from CMY when k < 1.
	if k >= 0.999999 {
		c, m, y, k = 0, 0, 0, 1
	} else {
		c = clamp01((c - k) / (1.0 - k))
		m = clamp01((m - k) / (1.0 - k))
		y = clamp01((y - k) / (1.0 - k))
	}

	// Enforce total ink coverage limit (TAC) if total exceeds profile.MaxInk.
	totalInk := c + m + y + k
	if totalInk > profile.MaxInk && totalInk > 0 {
		scale := profile.MaxInk / totalInk
		c = clamp01(c * scale)
		m = clamp01(m * scale)
		y = clamp01(y * scale)
		k = clamp01(k * scale)
	}

	return CMYK{
		C: c,
		M: m,
		Y: y,
		K: k,
	}, nil
}
