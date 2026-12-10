package xfyne

import (
	"bufio"
	"bytes"
	"fmt"
	"image/color"
	"strconv"
	"strings"

	"github.com/terefang/gommons/pkg/xstrings"
	"github.com/xyproto/palgen"
)

// MarshalGPL encodes up to 256 ColorEntry items into a GIMP GPL color table byte slice.
func MarshalGPL(entries []ColorEntry) (string, error) {
	var pal color.Palette

	for _, entry := range entries {
		col, _ := ParseHexColor(entry.Hex)
		pal = append(pal, col)
	}

	return palgen.GPL(pal, "")
}

// UnmarshalGPL decodes a GIMP GPL color table into []ColorEntry.
func UnmarshalGPL(data []byte) ([]ColorEntry, error) {
	var entries []ColorEntry

	scanner := bufio.NewScanner(bytes.NewReader(data))
	for scanner.Scan() {
		line := scanner.Text()
		if strings.HasPrefix(line, "#") {
			// IGNORE
		} else if strings.HasPrefix(line, "GIMP Palette") {
			// OK
		} else if strings.HasPrefix(line, "Name:") {
			// OK
		} else if strings.HasPrefix(line, "Columns:") {
			// OK
		} else {
			parts := xstrings.SplitBySet(line, " \t\n\r")
			rgb_R, err := strconv.Atoi(parts[0])
			if err != nil {
				return nil, err
			}
			rgb_G, err := strconv.Atoi(parts[1])
			if err != nil {
				return nil, err
			}
			rgb_B, err := strconv.Atoi(parts[2])
			if err != nil {
				return nil, err
			}

			entries = append(entries, ColorEntry{Hex: fmt.Sprintf("#%02X%02X%02X", rgb_R, rgb_G, rgb_B), Name: parts[3]})
		}
	}

	if err := scanner.Err(); err != nil {
		return nil, err
	}

	return entries, nil
}
