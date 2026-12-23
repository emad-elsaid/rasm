// SPDX-License-Identifier: GPL-3.0-or-later

// Package colorpicker edits a swatch through a popup with linked color controls.
package colorpicker

import (
	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/colors"
	"github.com/emad-elsaid/rasm/icons"
	"github.com/emad-elsaid/rasm/internal/colorfield"
	"github.com/emad-elsaid/rasm/internal/scalar"
	"github.com/emad-elsaid/rasm/widgets/button"
	"github.com/emad-elsaid/rasm/widgets/enum"
	"github.com/emad-elsaid/rasm/widgets/eyedropper"
	"github.com/emad-elsaid/rasm/widgets/hsvcircle"
	"github.com/emad-elsaid/rasm/widgets/hsvsquare"
	"github.com/emad-elsaid/rasm/widgets/huestrip"
	"github.com/emad-elsaid/rasm/widgets/slider"
	"github.com/emad-elsaid/rasm/widgets/text"
	"github.com/emad-elsaid/rasm/widgets/valuestrip"
)

// ColorPicker edits a swatch through linked HSV, numeric and hexadecimal controls.
type ColorPicker struct {
	rasm.Base
	place  rasm.PopupPlacement
	swatch Source
	hsv    [3]float32
	alpha  float32

	Circle      *hsvcircle.HSVCircle // paired with ValueStrip in wheel mode
	ValueStrip  *valuestrip.ValueStrip
	Square      *hsvsquare.HSVSquare // paired with HueStrip in square mode
	HueStrip    *huestrip.HueStrip
	Tabs        *enum.Enum
	Sliders     [3]*slider.Slider
	AlphaSlider *slider.Slider
	Hex         *text.Text
	Dropper     *button.Button
}

// New builds a popup initialized from the swatch color and display flags.
func New(swatch Source) *ColorPicker {
	if rasm.BaseOf(swatch) == nil {
		return nil
	}

	color := swatch.ColorValue()
	p := &ColorPicker{swatch: swatch, alpha: color[3]}
	rasm.InitBase(p)
	p.place.Reset()

	p.hsv[0], p.hsv[1], p.hsv[2] = colorfield.RGBToHSV(color[0], color[1], color[2])
	if swatch.SquarePicker() {
		p.Square = hsvsquare.New(p)
		p.HueStrip = huestrip.New(p)
		p.Add(p.Square)
		p.Add(p.HueStrip)
	} else {
		p.Circle = hsvcircle.New(p)
		p.ValueStrip = valuestrip.New(p)
		p.Add(p.Circle)
		p.Add(p.ValueStrip)
	}

	p.addFields()
	p.sync()

	return p
}

// WidgetInfo marks the picker as an interactive popup dialog.
func (*ColorPicker) WidgetInfo() rasm.Metadata {
	return rasm.Metadata{
		Name:     "colorpicker",
		A11yRole: rasm.RoleDialog,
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
func (p *ColorPicker) Measure(rd *rasm.Renderer) (float32, float32) {
	uu := rd.LayoutUnit()
	pad := rd.LayoutPad()
	rows := float32(5)

	if p.swatch.AlphaEnabled() {
		rows++
	}

	h := pickerAreaH(rd) + (rows+1)*uu
	if p.Square != nil {
		h += 1.2 * uu
	}

	return 10*uu + 2*pad, h + 2*pad
}

// Arrange places the color area and strip above the numeric and hex controls.
func (p *ColorPicker) Arrange(rd *rasm.Renderer) {
	uu := rd.LayoutUnit()
	pad := rd.LayoutPad()
	x := p.LayoutRect.Xmin + pad
	iw := p.LayoutRect.W() - 2*pad
	y := p.LayoutRect.Ymin + pad
	ah := pickerAreaH(rd)

	if p.Square != nil {
		rasm.Arrange(p.Square, x, y, iw, ah, rd)

		y += ah + 0.3*uu
		rasm.Arrange(p.HueStrip, x, y, iw, 0.8*uu, rd)

		y += 0.8 * uu
	} else {
		sw := 0.9 * uu
		gap := 0.5 * uu
		rasm.Arrange(p.Circle, x+(iw-sw-gap-ah)/2, y, ah, ah, rd)
		rasm.Arrange(p.ValueStrip, x+iw-sw, y, sw, ah, rd)

		y += ah
	}

	y += 0.4 * uu
	rasm.Arrange(p.Tabs, x, y, iw, uu, rd)

	y += uu + 0.2*uu

	col := [4]*slider.Slider{p.Sliders[0], p.Sliders[1], p.Sliders[2], p.AlphaSlider}
	ncol := 3

	if p.swatch.AlphaEnabled() {
		ncol = 4
	}

	p.AlphaSlider.SetLayoutVisible(p.swatch.AlphaEnabled())

	for i := range ncol {
		col[i].Corners = 0
		if i == 0 {
			col[i].Corners |= rasm.CnrTL | rasm.CnrTR
		}

		if i == ncol-1 {
			col[i].Corners |= rasm.CnrBL | rasm.CnrBR
		}

		rasm.Arrange(col[i], x, y, iw, uu, rd)

		y += uu
	}

	y += 0.2 * uu
	rasm.Arrange(p.Hex, x, y, iw-uu-0.2*uu, uu, rd)
	rasm.Arrange(p.Dropper, x+iw-uu, y, uu, uu, rd)
}

// Draw paints the rounded menu backdrop behind the picker controls.
func (p *ColorPicker) Draw(rd *rasm.Renderer) {
	rd.WidgetMenuBack(rasm.NodeRect(p), rasm.CnrAll)
}

// Destroy clears the reference to the source swatch.
func (p *ColorPicker) Destroy() {
	p.swatch = nil
}

// HSV returns the hue in turns, saturation and value of the current color.
func (p *ColorPicker) HSV() [3]float32 {
	return p.hsv
}

// SetHSV updates the swatch and clamps saturation and value to the unit interval.
func (p *ColorPicker) SetHSV(h, s, v float32) {
	p.hsv[0] = h
	p.hsv[1] = scalar.ClampF(s, 0, 1)
	p.hsv[2] = scalar.ClampF(v, 0, 1)
	p.apply()
}

func (p *ColorPicker) rgba() [4]float32 {
	r, g, b := colorfield.RGB(p.hsv[0], p.hsv[1], p.hsv[2])

	return [4]float32{r, g, b, p.alpha}
}

func (p *ColorPicker) sync() {
	rgba := p.rgba()
	mode := scalar.ClampI(int(p.Tabs.Value), 0, 2) // 0 RGB, 1 HSV, 2 HSL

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

	p.AlphaSlider.Value = float64(p.alpha)
	p.Hex.Text = "#" + hexByte(rgba[0]) + hexByte(rgba[1]) + hexByte(rgba[2])
	p.Invalidate()
}

func hexByte(v float32) string {
	const digits = "0123456789ABCDEF"

	n := scalar.IRound(v * 255)

	return string([]byte{digits[(n>>4)&0xf], digits[n&0xf]})
}

func (p *ColorPicker) apply() {
	p.swatch.SetValueColor(p.rgba())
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
		ctx.BeginModal(eyedropper.New(p.setRGB))
	}
}

func (p *ColorPicker) addFields() {
	p.Tabs = enum.New("", []string{"RGB", "HSV", "HSL"}, "HSV", enum.Opt{})
	p.Tabs.SetDefault(0) // Open in HSV, reset to RGB.
	p.Add(p.Tabs)

	p.Tabs.OnChange = p.sync

	opt := slider.Opt{Step: new(0.01)}
	for i := range p.Sliders {
		s := slider.New("", 0, opt)
		p.Add(s)

		s.OnChange = p.sliderChanged
		p.Sliders[i] = s
	}

	p.AlphaSlider = slider.New("A", 0, opt)
	p.Add(p.AlphaSlider)

	p.AlphaSlider.OnChange = func() {
		p.alpha = float32(p.AlphaSlider.Value)
		p.apply()
	}

	p.Hex = text.New("Hex", "", text.Opt{})
	p.Add(p.Hex)

	p.Hex.OnChange = p.hexChanged

	p.Dropper = button.New("", button.Opt{Icon: icons.Eyedropper(), Desc: "Sample a color from the window"})
	p.Add(p.Dropper)

	p.Dropper.OnClick = p.sample
}

// Source supplies the color and display settings edited by a picker.
type Source interface {
	rasm.Widget
	ColorValue() rasm.Color
	SetValueColor(rasm.Color)
	AlphaEnabled() bool
	SquarePicker() bool
}
