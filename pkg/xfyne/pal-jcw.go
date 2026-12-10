package xfyne

import (
	"errors"
	"fmt"
	"image/color"
	"strconv"
	"strings"

	"github.com/terefang/gommons/pkg/xstrings"
)

const (
	JCW_PMS          = 0
	JCW_CMYK_PANTONE = 1
	JCW_RGB_PANTONE  = 3
	JCW_HSV_PANTONE  = 5
	JCW_CMYK         = 8
	JCW_SPOT_CMYK    = 9
	JCW_RGB          = 10
	JCW_SPOT_RGB     = 11
	JCW_HSV          = 12
	JCW_SPOT_HSV     = 13
)

var JCW_COLOR_NAMES = []string{
	"PMS",
	"CMYK PANTONE", "-",
	"RGB PANTONE", "-",
	"HSV PANTONE", "-",
	"-",
	"CMYK", "SPOT CMYK",
	"RGB", "SPOT RGB",
	"HSV", "SPOT HSV",
}
var JCW_COLOR_TYPE = []int{
	JCW_CMYK,
	JCW_CMYK, -1,
	JCW_RGB, -1,
	JCW_HSV, -1,
	-1,
	JCW_CMYK, JCW_CMYK,
	JCW_RGB, JCW_RGB,
	JCW_HSV, JCW_HSV,
}

// Xara Color Palette Files
// HEADER
// 0..2 - JCW
// 3    - $version
// 4+5  - $num
// 6    - $cspace
// 7    - $lenname = 21?

// ENTRY
// 0..7 - Color in LE16 (0..10000)– CCMMYYKK | RRGGBBxx | HHSSVVxx
// 8+   - $lenname color name iso-8859-1

func UnmarshalJCW(data []byte) ([]ColorEntry, error) {
	entries := make([]ColorEntry, 0)
	if string(data[:3]) != "JCW" {
		return nil, errors.New("JCW format error: MAGIC")
	}
	if data[3] != 1 {
		return nil, errors.New("JCW format error: VERSION")
	}
	ncolor := int(data[4]) | (int(data[5]) << 8)
	colorspace := int(data[6])
	namelen := int(data[7])
	for i := 0; i < ncolor; i++ {
		offset := 8 + (i * (namelen + 8))
		length := (namelen + 8)
		cdata := data[offset : offset+length]
		switch JCW_COLOR_TYPE[colorspace] {
		case JCW_RGB:
			rgb_r := ((int(cdata[0]) | (int(cdata[1]) << 8)) * 255) / 10000
			rgb_g := ((int(cdata[2]) | (int(cdata[3]) << 8)) * 255) / 10000
			rgb_b := ((int(cdata[4]) | (int(cdata[5]) << 8)) * 255) / 10000
			entries = append(entries, ColorEntry{Hex: fmt.Sprintf("#%02X%02X%02X", rgb_r, rgb_g, rgb_b), Name: strings.TrimRight(string(cdata[8:]), "\x00 ")})
		case JCW_HSV:
			hsv_h := float64(int(cdata[0])|(int(cdata[1])<<8)) / 10000.
			hsv_s := float64(int(cdata[2])|(int(cdata[3])<<8)) / 10000.
			hsv_v := float64(int(cdata[4])|(int(cdata[5])<<8)) / 10000.
			rgb_r, rgb_g, rgb_b := HSVToRGB(hsv_h, hsv_s, hsv_v)
			entries = append(entries, ColorEntry{Hex: fmt.Sprintf("#%02X%02X%02X", int(rgb_r*255.), int(rgb_g*255.), int(rgb_b*255.)), Name: strings.TrimRight(string(cdata[8:]), "\x00 ")})
		case JCW_CMYK:
			cmyk_c := float64(int(cdata[0])|(int(cdata[1])<<8)) / 10000.
			cmyk_m := float64(int(cdata[2])|(int(cdata[3])<<8)) / 10000.
			cmyk_y := float64(int(cdata[4])|(int(cdata[5])<<8)) / 10000.
			cmyk_k := float64(int(cdata[6])|(int(cdata[7])<<8)) / 10000.
			rgb_r, rgb_g, rgb_b := color.CMYKToRGB(uint8(cmyk_c*255.), uint8(cmyk_m*255.), uint8(cmyk_y*255.), uint8(cmyk_k*255.))
			entries = append(entries, ColorEntry{Hex: fmt.Sprintf("#%02X%02X%02X", rgb_r, rgb_g, rgb_b), Name: strings.TrimRight(string(cdata[8:]), "\x00 ")})
		}
	}
	return entries, nil
}

func UnmarshalPAL(data []byte) ([]ColorEntry, error) {
	list := xstrings.SplitBySet(string(data), " \n\r\t")
	llen := len(list)
	if list[0] != "JASC-PAL" {
		return nil, errors.New("JASC-PAL format error: MAGIC")
	}
	if list[1] != "0100" {
		return nil, errors.New("JASC-PAL format error: VERSION")
	}

	ncolors, err := strconv.Atoi(list[2])
	if err != nil {
		return nil, err
	}

	if ncolors != (llen/3)-1 {
		return nil, errors.New("JASC-PAL format error: NUM COLORS")
	}

	entries := make([]ColorEntry, ncolors)

	for i := 0; i < ncolors; i++ {
		_r, _ := strconv.Atoi(list[3+(i*3)])
		_g, _ := strconv.Atoi(list[4+(i*3)])
		_b, _ := strconv.Atoi(list[5+(i*3)])
		entries[i].Hex = fmt.Sprintf("#%02x%02x%02x", _r, _g, _b)
	}
	return entries, nil
}
