package xfyne

import (
	"fmt"
	"strings"
)

// UnmarshalHEX decodes a plain HEX color table into []ColorEntry.
func UnmarshalHEX(data []byte) ([]ColorEntry, error) {
	var entries []ColorEntry

	lines := strings.Split(string(data), "\n")
	for _, line := range lines {
		var rgb_R int
		var rgb_G int
		var rgb_B int

		_, err := fmt.Sscanf(line, "%02x%02x%02x", &rgb_R, &rgb_G, &rgb_B)

		if err == nil {
			entries = append(entries, ColorEntry{Hex: fmt.Sprintf("#%02X%02X%02X", rgb_R, rgb_G, rgb_B)})
		}
	}

	return entries, nil
}
