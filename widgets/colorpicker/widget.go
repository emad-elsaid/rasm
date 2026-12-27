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
	"github.com/emad-elsaid/rasm/widgets/textfield"
	"github.com/emad-elsaid/rasm/widgets/tooltip"
)

// ColorPicker edits a swatch through linked HSV, numeric and hexadecimal controls.
type ColorPicker struct {
	rasm.Base
	Swatch      Source
	Area, Strip hsvcontrol.HSVControl
	Tabs        *enum.Enum
	Sliders     [3]*slider.Slider
	AlphaSlider *slider.Slider // nil when the swatch hides alpha
	Hex         *textfield.TextField
	Dropper     *button.Button

	optional rasm.ChildList
	place    rasm.PopupPlacement
	sampler  *eyedropper.Eyedropper
	hsv      [3]float32
	alpha    float32
}

// New builds a popup initialized from the swatch color and display flags.
func New(swatch Source) *ColorPicker {
	p := &ColorPicker{Swatch: swatch}
	p.Init()

	if p.Widget() == nil {
		return nil
	}

	return p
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
		return p.Tabs
	case 3, 4, 5:
		return p.Sliders[i-3]
	case p.ChildCount() - 2:
		return p.Hex
	case p.ChildCount() - 1:
		return p.Dropper
	}

	return p.optional.Child(i - 6)
}

// WidgetInfo marks the picker as an interactive popup dialog.
func (*ColorPicker) WidgetInfo() rasm.Metadata {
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

// Measure includes extra height for the optional alpha row and horizontal hue strip.
func (p *ColorPicker) Measure(rd *rasm.Renderer) (width, height float32) {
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

	return 10*uu + 2*pad, h + 2*pad
}

// Arrange places the color area and strip above the numeric and hex controls.
func (p *ColorPicker) Arrange(rd *rasm.Renderer) {
	u, pad := rd.LayoutUnit(), rd.LayoutPad()
	r := p.LayoutRect
	content := rasm.R(r.Xmin+pad, r.Ymin+pad, r.W()-2*pad, r.H()-2*pad)

	p.selectorModes()

	bottom := p.arrangeSelector(rd, content)
	p.updateAlpha()

	sliders := make([]*rasm.Base, 0, len(p.Sliders)+1)
	for _, s := range p.Sliders {
		sliders = append(sliders, &s.Base)
	}

	if p.AlphaSlider != nil {
		sliders = append(sliders, &p.AlphaSlider.Base)
	}

	content.Ymin = bottom + 0.2*u
	bottom = p.arrangeGroup(
		rd,
		content,
		flex.Opt{Direction: flex.Column, Join: true, DefaultItem: flex.Item{Basis: &u}},
		sliders...)

	footer := rasm.R(content.Xmin, bottom+0.2*u, content.W(), u)
	p.arrangeGroup(
		rd,
		footer,
		flex.Opt{GapUnits: 0.2, Items: []flex.Item{flex.Portion(1), {Basis: &u}}},
		&p.Hex.Base,
		&p.Dropper.Base,
	)
}

// Draw paints the rounded menu backdrop behind the picker controls.
func (p *ColorPicker) Draw(rd *rasm.Renderer) {
	menu.DrawBackground(rd, p, rasm.NodeRect(p))
}

// Destroy disconnects the controls before ending active sampling.
func (p *ColorPicker) Destroy() {
	p.Swatch = nil
	p.Area.Picker, p.Strip.Picker = nil, nil
	p.Hex.OnChange, p.Tabs.OnChange, p.Dropper.OnClick = nil, nil, nil

	for _, s := range p.Sliders {
		s.OnChange = nil
	}

	if p.AlphaSlider != nil {
		p.AlphaSlider.OnChange = nil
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

func (p *ColorPicker) rgba() [4]float32 {
	r, g, b := colorfield.RGB(p.hsv[0], p.hsv[1], p.hsv[2])

	return [4]float32{r, g, b, p.alpha}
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
		p.Sliders[i].Label = names[mode][i]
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
		p.sampler = eyedropper.New(p.setRGB)
		ctx.BeginModal(p.sampler)
	}
}

func (p *ColorPicker) initFields() {
	p.Tabs = enum.New("", []string{"RGB", "HSV", "HSL"}, "HSV", enum.Opt{})
	p.Tabs.SetDefault(0) // Open in HSV, reset to RGB.

	p.Tabs.OnChange = p.sync

	opt := slider.Opt{Step: new(0.01)}
	for i := range p.Sliders {
		s := slider.New("", 0, opt)

		s.OnChange = p.sliderChanged
		p.Sliders[i] = s
	}

	p.Hex = textfield.New("Hex", "", textfield.Opt{})
	p.Hex.OnChange = p.hexChanged

	p.Dropper = button.New(
		"",
		button.Opt{Icon: icons.Eyedropper(), Tooltip: tooltip.Text("Sample a color from the window")},
	)
	p.Dropper.OnClick = p.sample
}

func (p *ColorPicker) updateAlpha() {
	if p.Swatch.AlphaEnabled() == (p.AlphaSlider != nil) {
		return
	}

	if p.AlphaSlider != nil {
		p.AlphaSlider.OnChange = nil
		p.optional.Remove(p.AlphaSlider)

		p.AlphaSlider = nil

		return
	}

	p.AlphaSlider = slider.New("A", 0, slider.Opt{})
	p.AlphaSlider.Value = float64(p.alpha)
	p.AlphaSlider.OnChange = func() {
		p.alpha = float32(p.AlphaSlider.Value)
		p.apply()
	}
	p.optional.Add(p.AlphaSlider)
}

// Source supplies the color and display settings edited by a picker.
type Source interface {
	rasm.Widget
	ColorValue() colors.Color
	SetValueColor(color colors.Color)
	AlphaEnabled() bool
	SquarePicker() bool
}

func (p *ColorPicker) selectorModes() {
	if p.Swatch.SquarePicker() {
		p.Area.Mode, p.Strip.Mode = hsvcontrol.Square, hsvcontrol.HueStrip
	} else {
		p.Area.Mode, p.Strip.Mode = hsvcontrol.Circle, hsvcontrol.ValueStrip
	}
}

func (p *ColorPicker) arrangeGroup(rd *rasm.Renderer, r rasm.Rect, opt flex.Opt, controls ...*rasm.Base) float32 {
	var last *rasm.Base

	for i, child := range controls {
		if child.Parent() != &p.Base {
			controls[i] = nil
		} else {
			last = child
		}
	}

	if last == nil {
		return r.Ymin
	}

	flex.Arrange(rd, r, opt, controls...)

	return last.LayoutRect.Ymax
}

func (p *ColorPicker) arrangeSelector(rd *rasm.Renderer, r rasm.Rect) float32 {
	u, h := rd.LayoutUnit(), pickerAreaH(rd)
	tabs := flex.Item{Basis: &u, Margin: flex.Insets{Top: 0.4 * u}}

	if p.Area.Mode == hsvcontrol.Square {
		hue := flex.Item{Basis: new(0.8 * u), Margin: flex.Insets{Top: 0.3 * u}}

		return p.arrangeGroup(
			rd,
			r,
			flex.Opt{Direction: flex.Column, Gap: new(0), Items: []flex.Item{{Basis: &h}, hue, tabs}},
			&p.Area.Base,
			&p.Strip.Base,
			&p.Tabs.Base,
		)
	}

	sw := 0.9 * u
	wheel := flex.Item{
		Basis:     &h,
		MinWidth:  h,
		MaxWidth:  h,
		AlignSelf: flex.Center,
		Margin:    flex.Insets{Right: sw + 0.5*u},
	}
	bottom := p.arrangeGroup(
		rd,
		r,
		flex.Opt{Direction: flex.Column, Gap: new(0), Items: []flex.Item{wheel, tabs}},
		&p.Area.Base,
		&p.Tabs.Base,
	)

	if p.Strip.Parent() == &p.Base {
		rasm.Arrange(&p.Strip, r.Xmax-sw, r.Ymin, sw, h, rd)

		bottom = max(bottom, p.Strip.LayoutRect.Ymax)
	}

	return bottom
}
