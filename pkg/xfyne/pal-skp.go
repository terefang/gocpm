package xfyne

import (
	"bufio"
	"bytes"
	"fmt"
	"strconv"
	"strings"

	"github.com/terefang/gocpm/pkg/gocpm"
	"github.com/terefang/gommons/pkg/xstrings"
)

//   color(['RGB', [0.6039215686274509, 0.5450980392156862, 0.4627450980392157], 1.0, '', ''])

// UnmarshalSKP decodes a Sketch sk1 color table into []ColorEntry.
func UnmarshalSKP(data []byte) ([]ColorEntry, error) {
	var entries []ColorEntry

	scanner := bufio.NewScanner(bytes.NewReader(data))
	for scanner.Scan() {
		line := scanner.Text()
		var _r float64
		var _g float64
		var _b float64
		//var _gamma float64
		var _name string
		if strings.HasPrefix(line, "color(['RGB',") {

			line = KeepOnlyRunes(line, ' ', []rune(".'"), '0', '9', 'a', 'z', 'A', 'Z')
			parts := xstrings.SplitWsSq(line)

			_r, _ = strconv.ParseFloat(parts[2], 32)
			_g, _ = strconv.ParseFloat(parts[3], 32)
			_b, _ = strconv.ParseFloat(parts[4], 32)
			//_gamma, _ = strconv.ParseFloat(parts[5], 32)
			if len(parts) >= 7 {
				_name = parts[6]
			}
			//if n >= 3 {
			entries = append(entries, ColorEntry{Hex: fmt.Sprintf("#%02X%02X%02X", int(_r*255.), int(_g*255.), int(_b*255.)), Name: _name})
			//}
		} else if strings.HasPrefix(line, "color(['CMYK',") {
			var _c float64
			var _m float64
			var _y float64
			var _k float64

			line = KeepOnlyRunes(line, ' ', []rune(".'"), '0', '9', 'a', 'z', 'A', 'Z')
			parts := xstrings.SplitWsSq(line)

			_c, _ = strconv.ParseFloat(parts[2], 32)
			_m, _ = strconv.ParseFloat(parts[3], 32)
			_y, _ = strconv.ParseFloat(parts[4], 32)
			_k, _ = strconv.ParseFloat(parts[5], 32)
			_gamma, _ := strconv.ParseFloat(parts[6], 32)
			if len(parts) >= 8 {
				_name = parts[7]
			}
			col, err := gocpm.FromCMYKToNRGBA(_c, _m, _y, _k, _gamma, "srgb", false)
			if err == nil {
				entries = append(entries, ColorEntry{Hex: fmt.Sprintf("#%02X%02X%02X", col.R, col.G, col.B), Name: _name})
			}
		}
	}

	if err := scanner.Err(); err != nil {
		return nil, err
	}

	return entries, nil
}

func KeepOnlyRunes(s string, sub rune, allowedRunes []rune, allowedRanges ...rune) string {
	var b strings.Builder
	b.Grow(len(s))

	allowedBefore := false
	for _, r := range s {
		if isRuneAllowed(r, allowedRunes, allowedRanges...) {
			b.WriteRune(r)
			allowedBefore = true
		} else {
			if allowedBefore {
				b.WriteRune(sub)
			}
			allowedBefore = false
		}
	}
	return b.String()
}

func isRuneAllowed(r rune, allowedRunes []rune, allowedRanges ...rune) bool {
	for _, allowed := range allowedRunes {
		if r == allowed {
			return true
		}
	}

	for i := 0; i < len(allowedRanges); i += 2 {
		if r >= allowedRanges[i] && r <= allowedRanges[i+1] {
			return true
		}
	}

	return false
}
