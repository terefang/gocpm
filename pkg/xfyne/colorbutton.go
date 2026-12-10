package xfyne

import (
	// Standard library package for color representation.
	"image/color"

	// Fyne v2 packages for canvas drawing, containers, core types, desktop mouse events, layouts, and widgets.
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/widget"
)

// ColoredButton is a Fyne v2 widget with a custom background color and minimum width/height.
type ColoredButton struct {
	widget.BaseWidget
	label    string
	bgColor  color.Color
	width    float32
	height   float32
	onTapped func()
}

// NewColoredButton creates a ColoredButton with the specified label, color, width, height, and tap callback.
func NewColoredButton(
	label string,
	bgColor color.Color,
	width float32,
	height float32,
	onTapped func(),
) *ColoredButton {
	// Default to a neutral color if nil is passed.
	if bgColor == nil {
		bgColor = color.NRGBA{R: 64, G: 128, B: 255, A: 255}
	}

	// Ensure non-negative dimensions.
	if width < 0 {
		width = 0
	}
	if height < 0 {
		height = 0
	}

	btn := &ColoredButton{
		label:    label,
		bgColor:  bgColor,
		width:    width,
		height:   height,
		onTapped: onTapped,
	}
	btn.ExtendBaseWidget(btn)
	return btn
}

// SetColor updates the button background color and refreshes the widget.
func (b *ColoredButton) SetColor(bgColor color.Color) {
	if bgColor == nil {
		return
	}
	b.bgColor = bgColor
	b.Refresh()
}

// SetSize updates the button width and height and refreshes the widget.
func (b *ColoredButton) SetSize(width float32, height float32) {
	if width < 0 {
		width = 0
	}
	if height < 0 {
		height = 0
	}
	b.width = width
	b.height = height
	b.Refresh()
}

// Tapped invokes the tap callback when clicked or tapped.
func (b *ColoredButton) Tapped(_ *fyne.PointEvent) {
	if b.onTapped != nil {
		b.onTapped()
	}
}

// MouseDown sets the pointer cursor when hovering/pressing on desktop.
func (b *ColoredButton) MouseDown(_ *desktop.MouseEvent) {}

// MouseUp is required to satisfy desktop.Mouseable.
func (b *ColoredButton) MouseUp(_ *desktop.MouseEvent) {}

// CreateRenderer builds the visual elements for coloredButton.
func (b *ColoredButton) CreateRenderer() fyne.WidgetRenderer {
	// Background rectangle sized to width and height.
	bg := canvas.NewRectangle(b.bgColor)
	bg.CornerRadius = 8
	bg.SetMinSize(fyne.NewSize(b.width, b.height))

	// Contrast-aware label text centered inside the button.
	var fg color.Color = color.NRGBA{R: 255, G: 255, B: 255, A: 255}
	if nrgba, ok := color.NRGBAModel.Convert(b.bgColor).(color.NRGBA); ok {
		fg = ContrastTextColor(nrgba)
	}

	txt := canvas.NewText(b.label, fg)
	txt.TextStyle = fyne.TextStyle{Bold: true}
	txt.Alignment = fyne.TextAlignCenter

	root := container.NewStack(
		bg,
		container.NewVBox(
			layout.NewSpacer(),
			container.NewHBox(layout.NewSpacer(), txt, layout.NewSpacer()),
			layout.NewSpacer(),
		),
	)

	return &coloredButtonRenderer{
		btn:     b,
		bg:      bg,
		txt:     txt,
		objects: []fyne.CanvasObject{root},
	}
}

// coloredButtonRenderer manages sizing and redraws for ColoredButton.
type coloredButtonRenderer struct {
	btn     *ColoredButton
	bg      *canvas.Rectangle
	txt     *canvas.Text
	objects []fyne.CanvasObject
}

// Layout positions and sizes the root stack to fill the widget.
func (r *coloredButtonRenderer) Layout(size fyne.Size) {
	r.objects[0].Resize(size)
	r.objects[0].Move(fyne.NewPos(0, 0))
}

// MinSize returns the configured width and height (or content min size if larger).
func (r *coloredButtonRenderer) MinSize() fyne.Size {
	configured := fyne.NewSize(r.btn.width, r.btn.height)
	contentMin := r.objects[0].MinSize()

	w := configured.Width
	if contentMin.Width > w {
		w = contentMin.Width
	}
	h := configured.Height
	if contentMin.Height > h {
		h = contentMin.Height
	}
	return fyne.NewSize(w, h)
}

// Refresh updates background color, text contrast, and minimum size.
func (r *coloredButtonRenderer) Refresh() {
	r.bg.FillColor = r.btn.bgColor
	r.bg.SetMinSize(fyne.NewSize(r.btn.width, r.btn.height))
	r.bg.Refresh()

	if nrgba, ok := color.NRGBAModel.Convert(r.btn.bgColor).(color.NRGBA); ok {
		r.txt.Color = ContrastTextColor(nrgba)
	}
	r.txt.Text = r.btn.label
	r.txt.Refresh()

	r.objects[0].Refresh()
}

// Objects returns the canvas objects belonging to this widget.
func (r *coloredButtonRenderer) Objects() []fyne.CanvasObject {
	return r.objects
}

// Destroy cleans up renderer resources.
func (r *coloredButtonRenderer) Destroy() {}
