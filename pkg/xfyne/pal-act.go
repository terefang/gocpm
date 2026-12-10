package xfyne

import (
	"encoding/binary"
	"errors"
	"fmt"
)

const (
	// actMaxColors is the fixed maximum number of entries in an Adobe ACT color table.
	actMaxColors = 256
	// actRGBTableBytes is 256 colors * 3 bytes (R, G, B) per color.
	actRGBTableBytes = actMaxColors * 3
	// actExtendedBytes is 768 RGB bytes + 2-byte color count + 2-byte transparency index.
	actExtendedBytes = actRGBTableBytes + 4
)

// MarshalACT encodes up to 256 ColorEntry items into a 772-byte Adobe ACT color table byte slice.
func MarshalACT(entries []ColorEntry) ([]byte, error) {
	// Reject palettes exceeding Adobe ACT's 256-color limit.
	if len(entries) > actMaxColors {
		return nil, fmt.Errorf("ACT format supports at most %d colors, got %d", actMaxColors, len(entries))
	}

	// Allocate full 772-byte buffer (768 RGB bytes + 2-byte count + 2-byte transparency index).
	buf := make([]byte, actExtendedBytes)

	// Write each entry's RGB bytes starting at offset 0; remaining slots stay zeroed.
	for i, entry := range entries {
		parsed, err := ParseHexColor(entry.Hex)
		if err != nil {
			return nil, fmt.Errorf("entry %d has invalid hex %q: %w", i, entry.Hex, err)
		}
		offset := i * 3
		buf[offset] = parsed.R
		buf[offset+1] = parsed.G
		buf[offset+2] = parsed.B
	}

	// Write big-endian color count at bytes 768..769 and transparency index (-1 / 0xFFFF) at bytes 770..771.
	binary.BigEndian.PutUint16(buf[actRGBTableBytes:actRGBTableBytes+2], uint16(len(entries)))
	binary.BigEndian.PutUint16(buf[actRGBTableBytes+2:actExtendedBytes], 0xFFFF)

	return buf, nil
}

// UnmarshalACT decodes a 768-byte or 772-byte Adobe ACT color table into []ColorEntry.
func UnmarshalACT(data []byte) ([]ColorEntry, error) {
	// Validate standard ACT byte lengths (768 or 772 bytes).
	if len(data) != actRGBTableBytes && len(data) != actExtendedBytes {
		return nil, fmt.Errorf("invalid ACT file size %d: expected %d or %d bytes", len(data), actRGBTableBytes, actExtendedBytes)
	}

	// Default to all 256 colors for legacy 768-byte files.
	count := actMaxColors
	if len(data) == actExtendedBytes {
		// Read big-endian color count from bytes 768..769.
		count = int(binary.BigEndian.Uint16(data[actRGBTableBytes : actRGBTableBytes+2]))
		if count <= 0 || count > actMaxColors {
			count = actMaxColors
		}
	}

	// Extract RGB triplets into []ColorEntry with empty Name since ACT has no name field.
	result := make([]ColorEntry, 0, count)
	for i := 0; i < count; i++ {
		offset := i * 3
		r := data[offset]
		g := data[offset+1]
		b := data[offset+2]
		result = append(result, ColorEntry{
			Hex:  fmt.Sprintf("#%02x%02x%02x", r, g, b),
			Name: fmt.Sprintf("%02X:%02X:%02X", r, g, b),
		})
	}

	if len(result) == 0 {
		return nil, errors.New("ACT palette contains no colors")
	}

	return result, nil
}
