package xfyne

import (
	"fmt"
	"image/color"
	"strconv"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/widget"
	"github.com/lucasb-eyer/go-colorful"
	"github.com/lusingander/colorpicker"
	"github.com/terefang/gocpm/pkg/gocpm"
)

// SwatchTileRenderer manages layout and redraw updates for swatchTile.
type SwatchTileRenderer struct {
	tile     *SwatchTile
	bg       *canvas.Rectangle
	hexText  *canvas.Text
	nameText *canvas.Text
	objects  []fyne.CanvasObject
}

// SwatchTile is a custom interactive Fyne widget rendering a single color card.
type SwatchTile struct {
	widget.BaseWidget
	entry        ColorEntry
	onTapped     func()
	onCtrlTapped func()
	editable     bool
}

func (t *SwatchTile) MouseDown(event *desktop.MouseEvent) {
}

func (t *SwatchTile) MouseUp(event *desktop.MouseEvent) {
	t.editable = false
	if event.Modifier == fyne.KeyModifierControl && t.onCtrlTapped != nil {
		t.onCtrlTapped()
	} else if t.onTapped != nil {
		t.onTapped()
	}
	t.editable = true
}

// NewSwatchTile constructs a swatchTile and registers it with Fyne's renderer system.
func NewSwatchTile(entry ColorEntry, onTapped ...func()) *SwatchTile {
	tile := &SwatchTile{
		entry: entry,
	}
	if len(onTapped) >= 1 {
		tile.onTapped = onTapped[0]
	}
	if len(onTapped) >= 2 {
		tile.onCtrlTapped = onTapped[1]
	}
	tile.ExtendBaseWidget(tile)
	return tile
}

// CreateRenderer builds the visual objects for a swatchTile.
func (t *SwatchTile) CreateRenderer() fyne.WidgetRenderer {
	// Parse color for background fill and text contrast.
	parsed, err := ParseHexColor(t.entry.Hex)
	if err != nil {
		parsed = color.NRGBA{R: 200, G: 200, B: 200, A: 255}
	}
	fg := ContrastTextColor(parsed)

	// Rounded background rectangle.
	bg := canvas.NewRectangle(parsed)
	bg.CornerRadius = 18

	// Hex code text.
	hexText := canvas.NewText(strings.ToUpper(t.entry.Hex), fg)
	hexText.TextSize = 15
	hexText.TextStyle = fyne.TextStyle{Bold: true}
	hexText.Alignment = fyne.TextAlignCenter

	// Optional color name text.
	nameText := canvas.NewText(t.entry.Name, fg)
	nameText.TextSize = 15
	nameText.TextStyle = fyne.TextStyle{Bold: true}
	nameText.Alignment = fyne.TextAlignCenter

	// Stack labels vertically centered over the rounded background.
	var textStack *fyne.Container
	if strings.TrimSpace(t.entry.Name) != "" {
		nameText.Show()
		textStack = container.NewVBox(
			layout.NewSpacer(),
			hexText,
			nameText,
			layout.NewSpacer(),
		)
	} else {
		nameText.Hide()
		textStack = container.NewVBox(
			layout.NewSpacer(),
			hexText,
			layout.NewSpacer(),
		)
	}

	root := container.NewStack(bg, textStack)

	return &SwatchTileRenderer{
		tile:     t,
		bg:       bg,
		hexText:  hexText,
		nameText: nameText,
		objects:  []fyne.CanvasObject{root},
	}
}

// Layout sizes the root container to fill the tile bounds.
func (r *SwatchTileRenderer) Layout(size fyne.Size) {
	r.objects[0].Resize(size)
	r.objects[0].Move(fyne.NewPos(0, 0))
}

// MinSize returns the minimum dimensions for a swatch tile.
func (r *SwatchTileRenderer) MinSize() fyne.Size {
	return fyne.NewSize(100, 100)
}

// Refresh synchronizes visual properties with the underlying ColorEntry.
func (r *SwatchTileRenderer) Refresh() {
	parsed, err := ParseHexColor(r.tile.entry.Hex)
	if err != nil {
		parsed = color.NRGBA{R: 200, G: 200, B: 200, A: 255}
	}
	fg := ContrastTextColor(parsed)

	r.bg.FillColor = parsed
	r.bg.Refresh()

	r.hexText.Text = strings.ToUpper(r.tile.entry.Hex)
	r.hexText.Color = fg
	r.hexText.Refresh()

	r.nameText.Text = r.tile.entry.Name
	r.nameText.Color = fg
	if strings.TrimSpace(r.tile.entry.Name) != "" {
		r.nameText.Show()
	} else {
		r.nameText.Hide()
	}
	r.nameText.Refresh()
}

// Objects returns the canvas objects rendered by this widget.
func (r *SwatchTileRenderer) Objects() []fyne.CanvasObject {
	return r.objects
}

// Destroy cleans up renderer resources.
func (r *SwatchTileRenderer) Destroy() {}

// AddTile is a custom widget rendering the "+" card at the end of the grid.
type AddTile struct {
	widget.BaseWidget
	onTapped func()
}

// NewAddTile constructs an AddTile widget.
func NewAddTile(onTapped func()) *AddTile {
	t := &AddTile{onTapped: onTapped}
	t.ExtendBaseWidget(t)
	return t
}

// Tapped handles clicks on the "+" tile.
func (t *AddTile) Tapped(_ *fyne.PointEvent) {
	if t.onTapped != nil {
		t.onTapped()
	}
}

// CreateRenderer builds visual elements for the "+" button.
func (t *AddTile) CreateRenderer() fyne.WidgetRenderer {
	// Light neutral rounded container with stroke border.
	card := canvas.NewRectangle(color.NRGBA{R: 250, G: 250, B: 250, A: 255})
	card.CornerRadius = 18
	card.StrokeColor = color.NRGBA{R: 224, G: 224, B: 224, A: 255}
	card.StrokeWidth = 3

	// Plus sign label centered inside the card.
	plus := canvas.NewText("+", color.NRGBA{R: 128, G: 128, B: 128, A: 255})
	plus.TextSize = 36
	plus.TextStyle = fyne.TextStyle{Bold: true}
	plus.Alignment = fyne.TextAlignCenter

	stack := container.NewStack(
		card,
		container.NewVBox(
			layout.NewSpacer(),
			plus,
			layout.NewSpacer(),
		),
	)

	return &AddTileRenderer{
		objects: []fyne.CanvasObject{stack},
	}
}

// AddTileRenderer renders addTile.
type AddTileRenderer struct {
	objects []fyne.CanvasObject
}

// Layout sizes the addTile container.
func (r *AddTileRenderer) Layout(size fyne.Size) {
	r.objects[0].Resize(size)
	r.objects[0].Move(fyne.NewPos(0, 0))
}

// MinSize returns the minimum size of the "+" tile.
func (r *AddTileRenderer) MinSize() fyne.Size {
	return fyne.NewSize(118, 104)
}

// Refresh updates visual state.
func (r *AddTileRenderer) Refresh() {
	r.objects[0].Refresh()
}

// Objects returns rendered objects.
func (r *AddTileRenderer) Objects() []fyne.CanvasObject {
	return r.objects
}

// Destroy cleans up renderer resources.
func (r *AddTileRenderer) Destroy() {}

// ShowScreenPixelPickerDialog opens a dialog to sample a single pixel from the screen at (X, Y).
func ShowScreenPixelPickerDialog(win fyne.Window, onPicked func(color.NRGBA)) {
	// X and Y desktop pixel coordinate entries.
	xEntry := widget.NewEntry()
	xEntry.SetText("0")
	xEntry.SetPlaceHolder("Desktop X")

	yEntry := widget.NewEntry()
	yEntry.SetText("0")
	yEntry.SetPlaceHolder("Desktop Y")

	displayInfo := widget.NewLabel(gocpm.DescribeDisplays())
	displayInfo.Wrapping = fyne.TextWrapWord

	previewSwatch := canvas.NewRectangle(color.NRGBA{R: 26, G: 188, B: 156, A: 255})
	previewSwatch.SetMinSize(fyne.NewSize(64, 36))

	resultLabel := widget.NewLabel("Sampled: #1abc9c (RGB 26, 188, 156)")
	resultLabel.Wrapping = fyne.TextWrapWord

	var currentSample *color.NRGBA

	sampleBtn := widget.NewButton("Sample Single Pixel", func() {
		xVal, errX := strconv.Atoi(strings.TrimSpace(xEntry.Text))
		if errX != nil {
			dialog.ShowError(fmt.Errorf("invalid X coordinate: %w", errX), win)
			return
		}

		yVal, errY := strconv.Atoi(strings.TrimSpace(yEntry.Text))
		if errY != nil {
			dialog.ShowError(fmt.Errorf("invalid Y coordinate: %w", errY), win)
			return
		}

		picked, err := gocpm.PickScreenPixel(xVal, yVal)
		if err != nil {
			dialog.ShowError(err, win)
			return
		}

		currentSample = &picked
		previewSwatch.FillColor = picked
		previewSwatch.Refresh()
		resultLabel.SetText(fmt.Sprintf(
			"Sampled at (%d, %d): %s (RGB %d, %d, %d)",
			xVal, yVal, FormatHexColor(picked), picked.R, picked.G, picked.B,
		))
	})

	content := container.NewVBox(
		displayInfo,
		container.NewGridWithColumns(2,
			container.NewVBox(widget.NewLabel("X"), xEntry),
			container.NewVBox(widget.NewLabel("Y"), yEntry),
		),
		sampleBtn,
		container.NewHBox(previewSwatch, resultLabel),
	)

	dlg := dialog.NewCustomConfirm(
		"Pick Screen Pixel",
		"Use Color",
		"Cancel",
		content,
		func(confirmed bool) {
			if !confirmed {
				return
			}
			if currentSample != nil {
				onPicked(*currentSample)
				return
			}
			// If user clicked Use Color without clicking Sample Single Pixel first, sample once now.
			xVal, errX := strconv.Atoi(strings.TrimSpace(xEntry.Text))
			yVal, errY := strconv.Atoi(strings.TrimSpace(yEntry.Text))
			if errX != nil || errY != nil {
				dialog.ShowError(fmt.Errorf("invalid coordinates (%q, %q)", xEntry.Text, yEntry.Text), win)
				return
			}
			picked, err := gocpm.PickScreenPixel(xVal, yVal)
			if err != nil {
				dialog.ShowError(err, win)
				return
			}
			onPicked(picked)
		},
		win,
	)
	dlg.Resize(fyne.NewSize(420, 290))
	dlg.Show()
}

// ShowColorEditorDialog opens a dialog to add a new color or edit an existing one,
// including Fyne's ColorPickerDialog, single-pixel screen picking, and a CMYK profile selector.
func ShowColorEditorDialog(
	win fyne.Window,
	dialogTitle string,
	confirmLabel string,
	initial ColorEntry,
	initialProfile string,
	onSave func(ColorEntry, string),
) {
	// Input fields for hex code and optional color name.
	hexEntry := widget.NewEntry()
	hexEntry.SetText(initial.Hex)
	hexEntry.SetPlaceHolder("#1abc9c")

	nameEntry := widget.NewEntry()
	nameEntry.SetText(initial.Name)
	nameEntry.SetPlaceHolder("Optional name")

	// Profile selector and live CMYK conversion label.
	selectedProfile := initialProfile
	if _, err := gocpm.GetCMYKProfile(selectedProfile); err != nil {
		selectedProfile = "srgb"
	}

	cmykLabel := widget.NewLabel("")
	cmykLabel.Wrapping = fyne.TextWrapWord

	refreshCMYK := func() {
		cmykLabel.SetText(FormatCMYKSummary(hexEntry.Text, selectedProfile))
	}

	profileSelect := widget.NewSelect(gocpm.CMYKProfileNames(), func(chosen string) {
		if chosen != "" {
			selectedProfile = chosen
			refreshCMYK()
		}
	})
	profileSelect.SetSelected(selectedProfile)

	hexEntry.OnChanged = func(_ string) {
		refreshCMYK()
	}
	refreshCMYK()

	csc := ColorSliderTabs{}
	csc.RgbTab = createRgbSliderContainer(initial.ToNRGBA(), func(newColor color.NRGBA) {
		hexEntry.SetText(FormatHexColor(newColor))
	})
	csc.HslTab = createHslSliderContainer(initial.ToNRGBA(), func(newColor color.NRGBA) {
		hexEntry.SetText(FormatHexColor(newColor))
	})
	csc.HueTab = createPickerContainer(256, colorpicker.StyleHue, initial.ToNRGBA(), func(newColor color.Color) {
		hexEntry.SetText(FormatHexColor(newColor))
	})
	csc.CirTab = createPickerContainer(256, colorpicker.StyleHueCircle, initial.ToNRGBA(), func(newColor color.Color) {
		hexEntry.SetText(FormatHexColor(newColor))
	})
	csc.ValTab = createPickerContainer(256, colorpicker.StyleValue, initial.ToNRGBA(), func(newColor color.Color) {
		hexEntry.SetText(FormatHexColor(newColor))
	})
	csc.SatTab = createPickerContainer(256, colorpicker.StyleSaturation, initial.ToNRGBA(), func(newColor color.Color) {
		hexEntry.SetText(FormatHexColor(newColor))
	})

	palTab := createPalContainer(palList, func(newColor color.NRGBA) {
		hexEntry.SetText(FormatHexColor(newColor))
	})

	msoTab := createPalContainer(msoList, func(newColor color.NRGBA) {
		hexEntry.SetText(FormatHexColor(newColor))
	})

	pccTab := createPalContainer(pccList, func(newColor color.NRGBA) {
		hexEntry.SetText(FormatHexColor(newColor))
	})

	acc := widget.NewAccordion(
		widget.NewAccordionItem("Default Palette", palTab.GetVbox()),
		widget.NewAccordionItem("Office Palette", msoTab.GetVbox()),
		widget.NewAccordionItem("PC Saturated", pccTab.GetVbox()),
	)
	accScroll := container.NewVScroll(acc)

	colTabs := container.NewAppTabs(
		container.NewTabItem("RGB", csc.RgbTab.GetVbox()),
		container.NewTabItem("HSL", csc.HslTab.GetVbox()),
		container.NewTabItem("HUE", csc.HueTab.GetVbox()),
		container.NewTabItem("CIR.", csc.CirTab.GetVbox()),
		container.NewTabItem("VAL.", csc.ValTab.GetVbox()),
		container.NewTabItem("SAT.", csc.SatTab.GetVbox()),
		container.NewTabItem("PAL", accScroll),
	)

	colTabs.OnSelected = func(item *container.TabItem) {
		tcol, err := ParseHexColor(hexEntry.Text)
		if err != nil {
			return
		}

		if strings.EqualFold(item.Text, "rgb") && csc.RgbTab != nil {
			csc.RgbTab.UpdateColor(tcol)
		} else if strings.EqualFold(item.Text, "hsl") && csc.HslTab != nil {
			csc.HslTab.UpdateColor(tcol)
		} else if strings.EqualFold(item.Text, "hue") && csc.HueTab != nil {
			csc.HueTab.UpdateColor(tcol)
		} else if strings.EqualFold(item.Text, "cir.") && csc.CirTab != nil {
			csc.CirTab.UpdateColor(tcol)
		} else if strings.EqualFold(item.Text, "val.") && csc.ValTab != nil {
			csc.ValTab.UpdateColor(tcol)
		} else if strings.EqualFold(item.Text, "sat.") && csc.SatTab != nil {
			csc.SatTab.UpdateColor(tcol)
		}
	}

	// Form layout combining hex input, picker triggers, name input, and CMYK profile converter.
	content := NewVariableGrid([]float32{.5, .5}, container.NewVBox(
		widget.NewLabel("Hex Color"),
		hexEntry,
		//container.NewGridWithColumns(2, pickBtn, screenPickBtn),
		widget.NewLabel("Name"),
		nameEntry,
		widget.NewLabel("CMYK Profile"),
		profileSelect,
		cmykLabel,
	), colTabs)

	// Confirmation dialog that validates hex before saving.
	dlg := dialog.NewCustomConfirm(
		dialogTitle,
		confirmLabel,
		"Cancel",
		content,
		func(confirmed bool) {
			if !confirmed {
				return
			}
			parsed, err := ParseHexColor(hexEntry.Text)
			if err != nil {
				dialog.ShowError(fmt.Errorf("invalid hex color: %w", err), win)
				return
			}
			onSave(ColorEntry{
				Hex:  FormatHexColor(parsed),
				Name: strings.TrimSpace(nameEntry.Text),
			}, selectedProfile)
		},
		win,
	)
	dlg.Resize(fyne.NewSize(600, 400))
	dlg.Show()
}

type PickerContainer struct {
	vbox      *fyne.Container
	extupdate bool
	picker    colorpicker.ColorPicker
	rgbbox    *canvas.Rectangle
}

func (sc *PickerContainer) GetVbox() *fyne.Container {
	return sc.vbox
}

func (sc *PickerContainer) UpdateColor(c color.NRGBA) {
	sc.extupdate = false
	sc.picker.SetColor(c)
	sc.rgbbox.FillColor = c
	sc.extupdate = true
	fyne.Do(func() {
		sc.rgbbox.Refresh()
		sc.vbox.Refresh()
	})
}

func createPickerContainer(height float32, style colorpicker.PickerStyle, current color.NRGBA, onSet func(c color.Color)) *PickerContainer {
	sc := &PickerContainer{}
	sc.picker = colorpicker.New(height, style)
	sc.picker.SetOnChanged(func(c color.Color) {
		sc.rgbbox.FillColor = c
		if sc.extupdate {
			onSet(c)
		}
	})

	sc.rgbbox = canvas.NewRectangle(current)
	sc.rgbbox.SetMinSize(fyne.NewSize(200, 25))

	sc.vbox = container.NewBorder(nil, sc.rgbbox, nil, nil, sc.picker)

	sc.UpdateColor(current)
	return sc
}

type ColorSliderContainer interface {
	UpdateColor(c color.NRGBA)
	GetVbox() *fyne.Container
}

type ColorSliderTabs struct {
	RgbTab ColorSliderContainer
	HslTab ColorSliderContainer
	HueTab ColorSliderContainer
	CirTab ColorSliderContainer
	ValTab ColorSliderContainer
	SatTab ColorSliderContainer
}

type RgbSliderContainer struct {
	vbox      *fyne.Container
	rhbox     *fyne.Container
	ghbox     *fyne.Container
	bhbox     *fyne.Container
	rgbbox    *canvas.Rectangle
	rgbcolor  *color.NRGBA
	rslider   *widget.Slider
	gslider   *widget.Slider
	bslider   *widget.Slider
	rlbldec   *widget.Label
	rlblhex   *widget.Label
	glbldec   *widget.Label
	glblhex   *widget.Label
	blbldec   *widget.Label
	blblhex   *widget.Label
	extupdate bool
}

func (sc *RgbSliderContainer) GetVbox() *fyne.Container {
	return sc.vbox
}

func (sc *RgbSliderContainer) UpdateColor(c color.NRGBA) {
	sc.rgbcolor.R = c.R
	sc.rgbcolor.G = c.G
	sc.rgbcolor.B = c.B
	sc.extupdate = false
	sc.rslider.SetValue(float64(c.R))
	sc.gslider.SetValue(float64(c.G))
	sc.bslider.SetValue(float64(c.B))
	sc.extupdate = true
	fyne.Do(func() {
		sc.vbox.Refresh()
	})
}

func createRgbSliderContainer(current color.NRGBA, onSet func(c color.NRGBA)) *RgbSliderContainer {
	rgbsc := &RgbSliderContainer{}
	rgbsc.rgbcolor = &color.NRGBA{current.R, current.G, current.B, current.A}
	rgbsc.rgbbox = canvas.NewRectangle(current)
	rgbsc.rgbbox.SetMinSize(fyne.NewSize(200, 25))
	rgbsc.rhbox, rgbsc.rslider, rgbsc.rlbldec, rgbsc.rlblhex = createRgbSlider("Red:", float64(current.R), func(c float64) {
		rgbsc.rgbcolor.R = uint8(c)
		if rgbsc.extupdate {
			onSet(*rgbsc.rgbcolor)
		}
		rgbsc.rgbbox.FillColor = rgbsc.rgbcolor
		fyne.Do(func() {
			rgbsc.rgbbox.Refresh()
		})
	})
	rgbsc.ghbox, rgbsc.gslider, rgbsc.glbldec, rgbsc.glblhex = createRgbSlider("Green:", float64(current.G), func(c float64) {
		rgbsc.rgbcolor.G = uint8(c)
		if rgbsc.extupdate {
			onSet(*rgbsc.rgbcolor)
		}
		rgbsc.rgbbox.FillColor = rgbsc.rgbcolor
		fyne.Do(func() {
			rgbsc.rgbbox.Refresh()
		})
	})
	rgbsc.bhbox, rgbsc.bslider, rgbsc.blbldec, rgbsc.blblhex = createRgbSlider("Blue:", float64(current.B), func(c float64) {
		rgbsc.rgbcolor.B = uint8(c)
		if rgbsc.extupdate {
			onSet(*rgbsc.rgbcolor)
		}
		rgbsc.rgbbox.FillColor = rgbsc.rgbcolor
		fyne.Do(func() {
			rgbsc.rgbbox.Refresh()
		})
	})

	rgbsc.vbox = container.NewVBox(
		rgbsc.rhbox,
		rgbsc.ghbox,
		rgbsc.bhbox,
		rgbsc.rgbbox,
	)
	rgbsc.UpdateColor(current)
	return rgbsc
}

func createRgbSlider(label string, current float64, onSet func(c float64)) (*fyne.Container, *widget.Slider, *widget.Label, *widget.Label) {
	slider := widget.NewSlider(0, 255)
	slider.SetValue(current)
	sliderStateDec := widget.NewLabel(fmt.Sprintf("%d", int(current)))
	sliderStateHex := widget.NewLabel(fmt.Sprintf("0x%02X", int(current)))
	slider.OnChanged = func(value float64) {
		sliderStateDec.SetText(fmt.Sprintf("%d", int(value)))
		sliderStateHex.SetText(fmt.Sprintf("0x%02X", int(value)))
		onSet(value)
	}
	plusBtn := widget.NewButton("+", func() {
		slider.SetValue(min(slider.Value+1, slider.Max))
	})
	maxBtn := widget.NewButton("*", func() {
		slider.SetValue(slider.Max)
	})
	minusBtn := widget.NewButton("-", func() {
		slider.SetValue(max(slider.Value-1, slider.Min))
	})
	minBtn := widget.NewButton("X", func() {
		slider.SetValue(slider.Min)
	})
	return NewVariableGrid([]float32{.2, .5, .1, .2}, widget.NewLabel(label),
		container.NewBorder(nil, nil, container.NewHBox(minBtn, minusBtn), container.NewHBox(plusBtn, maxBtn), slider),
		sliderStateDec, sliderStateHex), slider, sliderStateDec, sliderStateHex
}

func NRGBAToColorful(current color.NRGBA) colorful.Color {
	return colorful.Color{R: float64(current.R) / 255.0, G: float64(current.G) / 255.0, B: float64(current.B) / 255.0}
}

func ColorfulToNRGBA(current colorful.Color) color.NRGBA {
	_r, _g, _b := current.RGB255()
	return color.NRGBA{_r, _g, _b, 255}
}

type HslSliderContainer struct {
	vbox     *fyne.Container
	rgbbox   *canvas.Rectangle
	rgbcolor *color.NRGBA

	hhbox   *fyne.Container
	hslider *widget.Slider
	hlbl    *widget.Label

	shbox   *fyne.Container
	sslider *widget.Slider
	slbl    *widget.Label

	lhbox   *fyne.Container
	lslider *widget.Slider
	llbl    *widget.Label

	extupdate bool
}

func (sc *HslSliderContainer) GetVbox() *fyne.Container {
	return sc.vbox
}

func (sc *HslSliderContainer) UpdateColor(c color.NRGBA) {
	sc.rgbcolor.R = c.R
	sc.rgbcolor.G = c.G
	sc.rgbcolor.B = c.B
	col := NRGBAToColorful(c)
	_hc, _sc, _lc := col.Hsl()
	sc.extupdate = false
	sc.hslider.SetValue(float64(_hc))
	sc.sslider.SetValue(float64(_sc * 100.))
	sc.lslider.SetValue(float64(_lc * 100.))
	sc.extupdate = true
	fyne.Do(func() {
		sc.vbox.Refresh()
	})
}

func createHslSliderContainer(current color.NRGBA, onSet func(c color.NRGBA)) *HslSliderContainer {
	sc := &HslSliderContainer{}
	sc.rgbcolor = &color.NRGBA{current.R, current.G, current.B, current.A}
	sc.rgbbox = canvas.NewRectangle(current)
	sc.rgbbox.SetMinSize(fyne.NewSize(200, 25))
	sc.hhbox, sc.hslider, sc.hlbl = createMinMaxIntSlider("Hue:", 0, 0, 359, func(c float64) {
		sc.rgbcolor.R, sc.rgbcolor.G, sc.rgbcolor.B = colorful.Hsl(c, sc.sslider.Value/100., sc.lslider.Value/100.).RGB255()
		if sc.extupdate {
			onSet(*sc.rgbcolor)
		}
		sc.rgbbox.FillColor = sc.rgbcolor
		fyne.Do(func() {
			sc.rgbbox.Refresh()
		})
	})
	sc.shbox, sc.sslider, sc.slbl = createPctSlider("Sat.:", 0, func(c float64) {
		sc.rgbcolor.R, sc.rgbcolor.G, sc.rgbcolor.B = colorful.Hsl(sc.hslider.Value, c/100., sc.lslider.Value/100.).RGB255()
		if sc.extupdate {
			onSet(*sc.rgbcolor)
		}
		sc.rgbbox.FillColor = sc.rgbcolor
		fyne.Do(func() {
			sc.rgbbox.Refresh()
		})
	})
	sc.lhbox, sc.lslider, sc.llbl = createPctSlider("Lum.:", 0, func(c float64) {
		sc.rgbcolor.R, sc.rgbcolor.G, sc.rgbcolor.B = colorful.Hsl(sc.hslider.Value, sc.sslider.Value/100., c/100.).RGB255()
		if sc.extupdate {
			onSet(*sc.rgbcolor)
		}
		sc.rgbbox.FillColor = sc.rgbcolor
		fyne.Do(func() {
			sc.rgbbox.Refresh()
		})
	})

	sc.vbox = container.NewVBox(
		sc.hhbox,
		sc.shbox,
		sc.lhbox,
		sc.rgbbox,
	)

	sc.UpdateColor(current)
	return sc
}

func createPctSlider(label string, current float64, onSet func(c float64)) (*fyne.Container, *widget.Slider, *widget.Label) {
	slider := widget.NewSlider(0, 100)
	slider.SetValue(current)
	sliderStatePct := widget.NewLabel(fmt.Sprintf("%3d%%", int(current)))
	slider.OnChanged = func(value float64) {
		sliderStatePct.SetText(fmt.Sprintf("%3d%%", int(value)))
		onSet(value)
	}
	plusBtn := widget.NewButton("+", func() {
		slider.SetValue(min(slider.Value+1, slider.Max))
	})
	minusBtn := widget.NewButton("-", func() {
		slider.SetValue(max(slider.Value-1, slider.Min))
	})
	maxBtn := widget.NewButton("*", func() {
		slider.SetValue(slider.Max)
	})
	minBtn := widget.NewButton("X", func() {
		slider.SetValue(slider.Min)
	})
	return NewVariableGrid([]float32{.2, .6, .2}, widget.NewLabel(label),
		container.NewBorder(nil, nil, container.NewHBox(minBtn, minusBtn), container.NewHBox(plusBtn, maxBtn), slider),
		sliderStatePct), slider, sliderStatePct
}

func createMinMaxIntSlider(label string, current, _min, _max float64, onSet func(c float64)) (*fyne.Container, *widget.Slider, *widget.Label) {
	slider := widget.NewSlider(_min, _max)
	slider.SetValue(current)
	sliderState := widget.NewLabel(fmt.Sprintf("%3d", int(current)))
	slider.OnChanged = func(value float64) {
		sliderState.SetText(fmt.Sprintf("%3d", int(value)))
		onSet(value)
	}
	plusBtn := widget.NewButton("+", func() {
		slider.SetValue(min(slider.Value+1, slider.Max))
	})
	minusBtn := widget.NewButton("-", func() {
		slider.SetValue(max(slider.Value-1, slider.Min))
	})
	maxBtn := widget.NewButton("*", func() {
		slider.SetValue(slider.Max)
	})
	minBtn := widget.NewButton("X", func() {
		slider.SetValue(slider.Min)
	})
	return NewVariableGrid([]float32{.2, .6, .2}, widget.NewLabel(label),
		container.NewBorder(nil, nil, container.NewHBox(minBtn, minusBtn), container.NewHBox(plusBtn, maxBtn), slider),
		sliderState), slider, sliderState
}

type PalContainer struct {
	vbox      *fyne.Container
	extupdate bool
	//rgbbox    *canvas.Rectangle
	grid *fyne.Container
}

func (sc *PalContainer) GetVbox() *fyne.Container {
	return sc.vbox
}

func (sc *PalContainer) UpdateColor(c color.NRGBA) {
	sc.extupdate = false
	//sc.rgbbox.FillColor = c
	sc.extupdate = true
	fyne.Do(func() {
		//sc.rgbbox.Refresh()
		sc.vbox.Refresh()
	})
}

var palList = []string{

	"#000000", "#0f0f0f", "#2d2d2d", "#454545", "#5e5e5e", "#8a8a8a", "#aeaeae", "#dadada",
	"#ffffff", "#ffa3b2", "#ff7786", "#ee0000", "#b21900", "#681a00", "#ffa17d", "#ff7843",
	"#f85100", "#b24f00", "#663c00", "#feffb1", "#ffcf13", "#ffa801", "#a68400", "#746a00",
	"#ffff01", "#c0ea00", "#97d000", "#6fa400", "#3a6000", "#cbff83", "#3dee00", "#00c000",
	"#007e11", "#004c2e", "#7dffba", "#00f266", "#00d26c", "#009864", "#00705e", "#00ffff",
	"#00e2ba", "#00b8b1", "#008296", "#00619a", "#81dcff", "#39a4ff", "#3962ff", "#0000f4",
	"#1600a0", "#9fb5ff", "#7f85ff", "#661bff", "#5e00b6", "#4d0064", "#d3bbff", "#d88dff",
	"#cd00e0", "#a80082", "#6c0044", "#f5b5ff", "#ff71df", "#ff1784", "#d01147", "#82001e",
}
var msoList = []string{
	"#0c0c0c", "#522176", "#7030a0", "#ffffff", "#000000", "#f7cbac", "#f4b183", "#ed7d31",
	"#c55a11", "#833c0b", "#8d42c6", "#1e4e79", "#c00000", "#890000", "#580000", "#ff0000",
	"#331648", "#f2f2f2", "#ededed", "#e7e6e6", "#dbdbdb", "#d8d8d8", "#d0cece", "#c9c9c9",
	"#bfbfbf", "#aeabab", "#a5a5a5", "#7f7f7f", "#7b7b7b", "#757070", "#595959", "#525252",
	"#fbe5d5", "#fff2cc", "#fee599", "#ffd965", "#ffc000", "#bf9000", "#7f6000", "#ffff00",
	"#92d050", "#e2efd9", "#c5e0b3", "#a8d08d", "#70ad47", "#538135", "#375623", "#00b050",
	"#00b0f0", "#0070c0", "#deebf6", "#bdd7ee", "#9cc3e5", "#2e75b5", "#5b9bd5", "#323f4f",
	"#222a35", "#8eaadb", "#4472c4", "#2f5496", "#1f3864", "#d9e2f3", "#b4c6e7", "#002060",
}
var pccList = []string{
	"#62507e", "#a096d1", "#c3cbdb", "#fcfcfc", "#0a0b0f", "#14161f", "#252a32", "#424556",
	"#32222e", "#453c3c", "#585651", "#888c78", "#9c0565", "#d50964", "#ff2245", "#ff8f8f",
	"#bf0000", "#e93100", "#ff9000", "#ffd800", "#0a5d45", "#4ab907", "#a7ed00", "#e5ff05",
	"#1664c5", "#008df0", "#00b9ff", "#00fff0", "#e5233e", "#e56335", "#ffa939", "#ffe822",
	"#915816", "#be8420", "#ebb70a", "#fffc00", "#793d4e", "#b15c51", "#d77e4b", "#ffb35b",
	"#45064b", "#611381", "#ff22a9", "#ff70df", "#017687", "#00c19a", "#6df7b1", "#ccfff5",
	"#3d2e93", "#6440d8", "#6c88ff", "#7bd5f3", "#323751", "#683395", "#676cad", "#85a3c7",
	"#331685", "#6e10ab", "#c51aea", "#ff59be", "#93278f", "#b53772", "#e97461", "#fb9585",
}

func createPalContainer(pal []string, onSet func(c color.NRGBA)) *PalContainer {
	sc := &PalContainer{}
	sc.grid = container.NewGridWithColumns(8)
	for _, label := range pal {
		col, _ := ParseHexColor(label)
		btn := NewColoredButton("", col, 15, 15, func() {
			onSet(col)
		})
		sc.grid.Add(btn)
	}
	sc.vbox = container.NewBorder(nil, nil, nil, nil, sc.grid)
	return sc
}
