// SPDX-License-Identifier: GPL-3.0-or-later

// Package colorpicker edits a swatch through a popup with linked color controls.
package colorpicker

import (
	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/a11y"
	"github.com/emad-elsaid/rasm/colors"
	"github.com/emad-elsaid/rasm/icons"
	"github.com/emad-elsaid/rasm/internal/colorfield"
	"github.com/emad-elsaid/rasm/internal/scalar"
	"github.com/emad-elsaid/rasm/widgets/button"
	"github.com/emad-elsaid/rasm/widgets/enum"
	"github.com/emad-elsaid/rasm/widgets/eyedropper"
	"github.com/emad-elsaid/rasm/widgets/flex"
	"github.com/emad-elsaid/rasm/widgets/hsvcontrol"
	"github.com/emad-elsaid/rasm/widgets/menu"
	"github.com/emad-elsaid/rasm/widgets/slider"
	"github.com/emad-elsaid/rasm/widgets/text"
	"github.com/emad-elsaid/rasm/widgets/textfield"
	"github.com/emad-elsaid/rasm/widgets/tooltip"
)

// ColorPicker edits a swatch through linked HSV, numeric and hexadecimal controls.
type ColorPicker struct {
	rasm.Base

	Swatch      Source
	Area, Strip hsvcontrol.HSVControl
	Tabs        enum.Enum
	Sliders     [3]slider.Slider
	AlphaSlider *slider.Slider // nil when the swatch hides alpha
	Hex         textfield.TextField
	Dropper     button.Button

	optional rasm.ChildList
	place    rasm.PopupPlacement
	sampler  *eyedropper.Eyedropper
	hsv      [3]float32
	alpha    float32
}

// Source supplies the color and display settings edited by a picker.
type Source interface {
	rasm.Widget
	ColorValue() colors.Color
	SetValueColor(color colors.Color)
	AlphaEnabled() bool
	SquarePicker() bool
}

// Init connects the picker to its swatch and initializes its controls once.
func (p *ColorPicker) Init() {
	if p.Widget() != nil || rasm.BaseOf(p.Swatch) == nil {
		return
	}

	p.place.Reset()

	color := p.Swatch.ColorValue()

	p.alpha = color[3]
	p.hsv[0], p.hsv[1], p.hsv[2] = colorfield.RGBToHSV(color[0], color[1], color[2])

	p.Area.Picker, p.Strip.Picker = p, p
	p.selectorModes()
	p.initFields()
	rasm.InitBase(p, &p.optional)
	p.Tabs.SetDefault(0) // Open in HSV, reset to RGB.

	p.updateAlpha()
	p.sync()
}

// ChildCount includes the optional alpha slider only while it is attached.
func (p *ColorPicker) ChildCount() int {
	return 8 + p.optional.ChildCount()
}

// Child places the optional slider between the color channels and the footer.
func (p *ColorPicker) Child(i int) rasm.Widget {
	switch i {
	case 0:
		return &p.Area
	case 1:
		return &p.Strip
	case 2:
		return &p.Tabs
	case 3, 4, 5:
		return &p.Sliders[i-3]
	case p.ChildCount() - 2:
		return &p.Hex
	case p.ChildCount() - 1:
		return &p.Dropper
	}

	return p.optional.Child(i - 6)
}

// Metadata marks the picker as an interactive popup dialog.
func (*ColorPicker) Metadata() rasm.Metadata {
	return rasm.Metadata{
		Name:     "colorpicker",
		A11yRole: a11y.RoleDialog,
		Flags:    rasm.ClsInteractive | rasm.ClsPopup | rasm.ClsDrags,
	}
}

// Placement returns the mutable popup anchor settings.
func (p *ColorPicker) Placement() *rasm.PopupPlacement {
	return &p.place
}

func pickerAreaH(rd *rasm.Renderer) float32 {
	return 7.5 * rd.LayoutUnit()
}

// Layout includes extra height for the optional alpha row and horizontal hue strip.
func (p *ColorPicker) Layout(rd *rasm.Renderer, c rasm.Constraints) (width, height float32) {
	uu := rd.LayoutUnit()
	pad := rd.LayoutPad()
	rows := float32(5)

	if p.Swatch.AlphaEnabled() {
		rows++
	}

	h := pickerAreaH(rd) + (rows+1)*uu
	if p.Swatch.SquarePicker() {
		h += 1.2 * uu
	}

	width, height = 10*uu+2*pad, h+2*pad
	if c.MinWidth == c.MaxWidth {
		cw, ch := c.Clamp(width, height)
		p.layoutControls(rd, rasm.R(pad, pad, cw-2*pad, ch-2*pad))
	}

	return width, height
}

// Placed reconciles the picker mode and optional alpha control.
func (p *ColorPicker) Placed(*rasm.Renderer) {
	p.selectorModes()

	previous := p.AlphaSlider
	p.updateAlpha()

	if previous != p.AlphaSlider {
		p.Reflow()
	}
}

// Draw paints the rounded menu backdrop behind the picker controls.
func (p *ColorPicker) Draw(rd *rasm.Renderer) {
	menu.DrawBackground(rd, p, rd.Bounds.Pixels())
}

// Destroy disconnects the controls before ending active sampling.
func (p *ColorPicker) Destroy() {
	p.Swatch = nil
	p.Area.Picker, p.Strip.Picker = nil, nil
	p.Hex.BeforeChange, p.Tabs.BeforeChange, p.Dropper.OnClick = nil, nil, nil

	for i := range p.Sliders {
		p.Sliders[i].BeforeChange = nil
	}

	if p.AlphaSlider != nil {
		p.AlphaSlider.BeforeChange = nil
	}

	if tool := p.sampler; tool != nil {
		p.sampler = nil

		if ctx := tool.Ctx(); ctx != nil && ctx.Modal == &tool.Base {
			ctx.EndModal()
		}
	}
}

// HSV returns the hue in turns, saturation and value of the current color.
func (p *ColorPicker) HSV() [3]float32 {
	return p.hsv
}

// SetHSV updates the swatch and clamps saturation and value to the unit interval.
func (p *ColorPicker) SetHSV(h, s, v float32) {
	if p.Swatch == nil {
		return
	}

	p.hsv[0] = h
	p.hsv[1] = scalar.Clamp(s, 0, 1)
	p.hsv[2] = scalar.Clamp(v, 0, 1)
	p.apply()
}

func (p *ColorPicker) rgba() colors.Color {
	r, g, b := colorfield.RGB(p.hsv[0], p.hsv[1], p.hsv[2])

	return colors.Color{r, g, b, p.alpha}
}

func (p *ColorPicker) sync() {
	rgba := p.rgba()
	mode := scalar.Clamp(int(p.Tabs.Value), 0, 2) // 0 RGB, 1 HSV, 2 HSL

	var vals [3]float32

	names := [3][3]string{{"R", "G", "B"}, {"H", "S", "V"}, {"H", "S", "L"}}

	switch mode {
	case 0:
		vals = [3]float32{rgba[0], rgba[1], rgba[2]}
	case 1:
		vals = p.hsv
	default:
		h, s, l := colors.RGBToHSL(rgba[0], rgba[1], rgba[2])
		if s == 0 {
			h = p.hsv[0]
		}

		vals = [3]float32{h, s, l}
	}

	for i := range 3 {
		p.Sliders[i].Label.String = names[mode][i]
		p.Sliders[i].Value = float64(vals[i])
		p.Sliders[i].Invalidate()
	}

	if p.AlphaSlider != nil {
		p.AlphaSlider.Value = float64(p.alpha)
	}

	p.Hex.Text = "#" + hexByte(rgba[0]) + hexByte(rgba[1]) + hexByte(rgba[2])
	p.Invalidate()
}

func hexByte(v float32) string {
	const digits = "0123456789ABCDEF"

	n := scalar.IRound(v * 255)

	return string([]byte{digits[(n>>4)&0xf], digits[n&0xf]})
}

func (p *ColorPicker) apply() {
	p.Swatch.SetValueColor(p.rgba())
	p.sync()
}

func (p *ColorPicker) setRGB(rgb [3]float32) {
	h, s, v := colorfield.RGBToHSV(rgb[0], rgb[1], rgb[2])
	if s == 0 {
		h = p.hsv[0] // Preserve hue through shades of gray.
	}

	if v == 0 {
		s = p.hsv[1]
	}

	p.SetHSV(h, s, v)
}

func (p *ColorPicker) sliderChanged() {
	a := float32(p.Sliders[0].Value)
	b := float32(p.Sliders[1].Value)
	c := float32(p.Sliders[2].Value)

	switch int(p.Tabs.Value) {
	case 0:
		p.setRGB([3]float32{a, b, c})
	case 1:
		p.SetHSV(a, b, c)
	default:
		r, g, bl := colors.HSLToRGB(a, b, c)
		p.setRGB([3]float32{r, g, bl})
	}
}

func (p *ColorPicker) hexChanged() {
	c, ok := colors.ParseHex(p.Hex.Text, p.alpha)
	if ok {
		p.setRGB([3]float32{c[0], c[1], c[2]})
	} else {
		p.sync()
	}
}

func (p *ColorPicker) sample() {
	if ctx := p.Ctx(); ctx != nil {
		p.sampler = rasm.Init(&eyedropper.Eyedropper{Pick: p.setRGB})
		ctx.BeginModal(p.sampler)
	}
}

func (p *ColorPicker) initFields() {
	p.Tabs.Items = []string{"RGB", "HSV", "HSL"}
	p.Tabs.Initial = "HSV"
	p.Tabs.BeforeChange = p.sync

	for i := range p.Sliders {
		p.Sliders[i].BeforeChange = p.sliderChanged
	}

	p.Hex.Label = "Hex"
	p.Hex.BeforeChange = p.hexChanged

	p.Dropper.Icon = icons.Eyedropper()
	p.Dropper.Tooltip = tooltip.Text("Sample a color from the window")
	p.Dropper.OnClick = p.sample
}

func (p *ColorPicker) updateAlpha() {
	if p.Swatch.AlphaEnabled() == (p.AlphaSlider != nil) {
		return
	}

	if p.AlphaSlider != nil {
		p.AlphaSlider.BeforeChange = nil
		p.optional.Remove(p.AlphaSlider)

		p.AlphaSlider = nil

		return
	}

	p.AlphaSlider = rasm.Init(&slider.Slider{Label: text.Text{String: "A"}})
	p.AlphaSlider.Value = float64(p.alpha)
	p.AlphaSlider.BeforeChange = func() {
		p.alpha = float32(p.AlphaSlider.Value)
		p.apply()
	}
	p.optional.Add(p.AlphaSlider)
}

func (p *ColorPicker) selectorModes() {
	if p.Swatch.SquarePicker() {
		p.Area.Mode, p.Strip.Mode = hsvcontrol.Square, hsvcontrol.HueStrip
	} else {
		p.Area.Mode, p.Strip.Mode = hsvcontrol.Circle, hsvcontrol.ValueStrip
	}
}

func (p *ColorPicker) layoutControls(rd *rasm.Renderer, content rasm.Rect) {
	u := rd.LayoutUnit()
	bottom := p.layoutSelector(rd, content)

	sliders := make([]*rasm.Base, 0, len(p.Sliders)+1)
	for i := range p.Sliders {
		sliders = append(sliders, &p.Sliders[i].Base)
	}

	if p.AlphaSlider != nil && p.AlphaSlider.Parent() == &p.Base {
		sliders = append(sliders, &p.AlphaSlider.Base)
	}

	content.Ymin = bottom + 0.2*u
	flex.Group(
		rd,
		content,
		flex.Layouter{Direction: flex.Column, Align: true, DefaultItem: flex.Item{Basis: u}},
		sliders...)

	bottom = content.Ymin + float32(len(sliders))*u

	footer := rasm.R(content.Xmin, bottom+0.2*u, content.W(), u)
	flex.Group(
		rd,
		footer,
		flex.Layouter{GapUnits: 0.2, Items: []flex.Item{flex.Portion(1), {Basis: u}}},
		&p.Hex.Base,
		&p.Dropper.Base,
	)
}

func (p *ColorPicker) layoutSelector(rd *rasm.Renderer, r rasm.Rect) float32 {
	u, h := rd.LayoutUnit(), pickerAreaH(rd)
	tabs := flex.Item{Basis: u, Margin: flex.Insets{Top: 0.4 * u}}

	if p.Swatch.SquarePicker() {
		hue := flex.Item{Basis: 0.8 * u, Margin: flex.Insets{Top: 0.3 * u}}

		flex.Group(
			rd,
			r,
			flex.Layouter{Direction: flex.Column, Spacing: flex.NoGap, Items: []flex.Item{{Basis: h}, hue, tabs}},
			&p.Area.Base,
			&p.Strip.Base,
			&p.Tabs.Base,
		)

		return r.Ymin + h + 2.5*u
	}

	sw := 0.9 * u
	wheel := flex.Item{
		Basis:     h,
		MinWidth:  h,
		MaxWidth:  h,
		AlignSelf: flex.Center,
		Margin:    flex.Insets{Right: sw + 0.5*u},
	}
	flex.Group(
		rd,
		r,
		flex.Layouter{Direction: flex.Column, Spacing: flex.NoGap, Items: []flex.Item{wheel, tabs}},
		&p.Area.Base,
		&p.Tabs.Base,
	)

	rd.Place(rasm.Layout(&p.Strip, rd, rasm.Tight(sw, h)), r.Xmax-sw, r.Ymin)

	return r.Ymin + h + 1.4*u
}
