package gocpm

import (
	// Standard library packages for error checking, formatting, and image geometry.
	"errors"
	"fmt"
	"image"
	"image/color"

	// kbinani/screenshot captures desktop pixels into an *image.RGBA buffer.
	"github.com/kbinani/screenshot"
)

// PickScreenPixel captures a single pixel at desktop coordinates (x, y) and returns its color.
func PickScreenPixel(x int, y int) (color.NRGBA, error) {
	// Ensure at least one active display is available.
	numDisplays := screenshot.NumActiveDisplays()
	if numDisplays <= 0 {
		return color.NRGBA{}, errors.New("no active displays found")
	}

	// Capture a 1x1 rectangle at desktop coordinate (x, y).
	rect := image.Rect(x, y, x+1, y+1)
	img, err := screenshot.CaptureRect(rect)
	if err != nil {
		return color.NRGBA{}, fmt.Errorf("screen capture failed at (%d, %d): %w", x, y, err)
	}
	if img == nil {
		return color.NRGBA{}, fmt.Errorf("screen capture returned nil image at (%d, %d)", x, y)
	}

	// Check that (x, y) lies within the captured image bounds.
	pt := image.Pt(x, y)
	if !pt.In(img.Bounds()) {
		return color.NRGBA{}, fmt.Errorf("coordinate (%d, %d) outside captured bounds %v", x, y, img.Bounds())
	}

	// Read the single pixel and convert to opaque NRGBA.
	raw := img.RGBAAt(x, y)
	return color.NRGBA{
		R: raw.R,
		G: raw.G,
		B: raw.B,
		A: 255,
	}, nil
}

// DescribeDisplays returns formatted display index and bounds strings for user reference.
func DescribeDisplays() string {
	n := screenshot.NumActiveDisplays()
	if n <= 0 {
		return "Displays: none detected"
	}
	out := ""
	for i := 0; i < n; i++ {
		b := screenshot.GetDisplayBounds(i)
		if i > 0 {
			out += " | "
		}
		out += fmt.Sprintf("#%d: (%d,%d)-(%d,%d)", i, b.Min.X, b.Min.Y, b.Max.X, b.Max.Y)
	}
	return out
}
