// Color picker popup and eyedropper: an HSV wheel (or SV square + hue
// strip) with a value strip, RGB/HSV/HSL sliders, alpha, hex and an
// eyedropper. Faithful port of kit_color.c's "Color picker popup" and
// "Eyedropper" sections, plus Blender's hsv/rgb conversions
// (core/intern/math_color.c).
//
// SPDX-License-Identifier: GPL-3.0-or-later

package colorpicker

import (
	"math"

	"github.com/emad-elsaid/bui-go/kit"
	"github.com/emad-elsaid/bui-go/kit/widgets/controls"
	"github.com/emad-elsaid/bui-go/kit/widgets/menus"
	"github.com/emad-elsaid/bui-go/kit/widgets/number"
	"github.com/emad-elsaid/bui-go/kit/widgets/text"
)

// -- color conversions (math_color.c) ----------------------------------

// hsvToRGB is hsv_to_rgb: hue in turns, no wrapping (the C's callers do it).
func hsvToRGB(h, s, v float32) (r, g, b float32) {
	nr := kit.FAbs(h*6-3) - 1
	ng := 2 - kit.FAbs(h*6-2)
	nb := 2 - kit.FAbs(h*6-4)
	nr = kit.ClampF(nr, 0, 1)
	nb = kit.ClampF(nb, 0, 1)
	ng = kit.ClampF(ng, 0, 1)

	return ((nr-1)*s + 1) * v, ((ng-1)*s + 1) * v, ((nb-1)*s + 1) * v
}

// rgbToHSV is rgb_to_hsv.
func rgbToHSV(r, g, b float32) (h, s, v float32) {
	k := float32(0)
	if g < b {
		g, b = b, g
		k = -1
	}
	minGB := b
	if r < g {
		r, g = g, r
		k = -2.0/6.0 - k
		minGB = min(g, b)
	}
	chroma := r - minGB
	h = kit.FAbs(k + (g-b)/(6*chroma+1e-20))
	s = chroma / (r + 1e-20)
	v = r

	return h, s, v
}

// hsvRGBA is hsv_rgba: the wrapped hue to an opaque color.
func hsvRGBA(h, s float32) [4]float32 {
	r, g, b := hsvToRGB(h-kit.FloorF(h), s, 1)

	return [4]float32{r, g, b, 1}
}

// ColorPicker edits a swatch through linked HSV, numeric and hexadecimal controls.
type ColorPicker struct {
	kit.Base
	place  kit.PopupPlacement
	swatch *Swatch
	hsv    [3]float32
	alpha  float32

	Circle      *HSVCircle // paired with ValueStrip in wheel mode
	ValueStrip  *ValueStrip
	Square      *HSVSquare // paired with HueStrip in square mode
	HueStrip    *HueStrip
	Tabs        *menus.Enum
	Sliders     [3]*number.Slider
	AlphaSlider *number.Slider
	Hex         *text.Text
	Dropper     *controls.Button
}

// NewColorPicker builds a popup initialized from the swatch color and display flags.
func NewColorPicker(swatch *Swatch) *ColorPicker {
	if swatch == nil {
		return nil
	}
	p := &ColorPicker{swatch: swatch, alpha: swatch.Color[3]}
	kit.InitBase(p)
	p.place.Reset()
	p.hsv[0], p.hsv[1], p.hsv[2] = rgbToHSV(swatch.Color[0], swatch.Color[1], swatch.Color[2])
	if swatch.Square {
		p.Square = &HSVSquare{pickerPart{picker: p}}
		p.HueStrip = &HueStrip{pickerPart{picker: p}}
		p.Add(kit.InitBase(p.Square))
		p.Add(kit.InitBase(p.HueStrip))
	} else {
		p.Circle = &HSVCircle{pickerPart{picker: p}}
		p.ValueStrip = &ValueStrip{pickerPart{picker: p}}
		p.Add(kit.InitBase(p.Circle))
		p.Add(kit.InitBase(p.ValueStrip))
	}
	p.addFields()
	p.sync()

	return p
}

// WidgetInfo marks the picker as an interactive popup dialog.
func (*ColorPicker) WidgetInfo() kit.Metadata {
	return kit.Metadata{
		Name:     "picker",
		A11yRole: kit.RoleDialog,
		Flags:    kit.ClsInteractive | kit.ClsPopup | kit.ClsDrags,
	}
}

// Placement returns the mutable popup anchor settings.
func (p *ColorPicker) Placement() *kit.PopupPlacement {
	return &p.place
}

func pickerAreaH(rd *kit.Renderer) int {
	return kit.IRound(7.5 * float32(rd.Unit()))
}

// Measure includes extra height for the optional alpha row and horizontal hue strip.
func (p *ColorPicker) Measure(rd *kit.Renderer) (int, int) {
	uu := rd.Unit()
	pad := 2 * kit.IRound(0.2*float32(uu))
	rows := 5
	if p.swatch.Alpha {
		rows++
	}
	h := pickerAreaH(rd) + (rows+1)*uu
	if p.Square != nil {
		h += int(1.2 * float32(uu))
	}

	return 10*uu + 2*pad, h + 2*pad
}

// Arrange places the color area and strip above the numeric and hex controls.
func (p *ColorPicker) Arrange(rd *kit.Renderer) {
	uu := rd.Unit()
	pad := 2 * kit.IRound(0.2*float32(uu))
	iw := p.W - 2*pad
	y := p.Y + pad
	ah := pickerAreaH(rd)
	if p.Square != nil {
		kit.Arrange(p.Square, p.X+pad, y, iw, ah, rd)
		y += ah + int(0.3*float32(uu))
		kit.Arrange(p.HueStrip, p.X+pad, y, iw, int(0.8*float32(uu)), rd)
		y += int(0.8 * float32(uu))
	} else {
		sw := kit.IRound(0.9 * float32(uu))
		gap := kit.IRound(0.5 * float32(uu))
		kit.Arrange(p.Circle, p.X+pad+(iw-sw-gap-ah)/2, y, ah, ah, rd)
		kit.Arrange(p.ValueStrip, p.X+pad+iw-sw, y, sw, ah, rd)
		y += ah
	}
	y += int(0.4 * float32(uu))
	kit.Arrange(p.Tabs, p.X+pad, y, iw, uu, rd)
	y += uu + int(0.2*float32(uu))
	col := [4]*number.Slider{p.Sliders[0], p.Sliders[1], p.Sliders[2], p.AlphaSlider}
	ncol := 3
	if p.swatch.Alpha {
		ncol = 4
	}
	p.AlphaSlider.SetLayoutVisible(p.swatch.Alpha)

	for i := range ncol {
		col[i].Corners = 0
		if i == 0 {
			col[i].Corners |= kit.CnrTL | kit.CnrTR
		}
		if i == ncol-1 {
			col[i].Corners |= kit.CnrBL | kit.CnrBR
		}
		kit.Arrange(col[i], p.X+pad, y, iw, uu, rd)
		y += uu
	}
	y += int(0.2 * float32(uu))
	kit.Arrange(p.Hex, p.X+pad, y, iw-uu-int(0.2*float32(uu)), uu, rd)
	kit.Arrange(p.Dropper, p.X+pad+iw-uu, y, uu, uu, rd)
}

// Draw paints the rounded menu backdrop behind the picker controls.
func (p *ColorPicker) Draw(rd *kit.Renderer) {
	rd.WidgetMenuBack(kit.NodeRect(p), kit.CnrAll)
}

// Destroy clears the reference to the source swatch.
func (p *ColorPicker) Destroy() {
	p.swatch = nil
}

func (p *ColorPicker) rgba() [4]float32 {
	r, g, b := hsvToRGB(p.hsv[0], p.hsv[1], p.hsv[2])

	return [4]float32{r, g, b, p.alpha}
}

func (p *ColorPicker) sync() {
	rgba := p.rgba()
	mode := kit.ClampI(int(p.Tabs.Value), 0, 2) // 0 RGB, 1 HSV, 2 HSL
	var vals [3]float32
	names := [3][3]string{{"R", "G", "B"}, {"H", "S", "V"}, {"H", "S", "L"}}

	switch mode {
	case 0:
		vals = [3]float32{rgba[0], rgba[1], rgba[2]}
	case 1:
		vals = p.hsv
	default:
		h, s, l := kit.RGBToHSL(rgba[0], rgba[1], rgba[2])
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
	n := kit.IRound(v * 255)

	return string([]byte{digits[(n>>4)&0xf], digits[n&0xf]})
}

func (p *ColorPicker) apply() {
	p.swatch.SetValueColor(p.rgba())
	p.sync()
}

func (p *ColorPicker) setHSV(h, s, v float32) {
	p.hsv[0] = h
	p.hsv[1] = kit.ClampF(s, 0, 1)
	p.hsv[2] = kit.ClampF(v, 0, 1)
	p.apply()
}

func (p *ColorPicker) setRGB(rgb [3]float32) {
	h, s, v := rgbToHSV(rgb[0], rgb[1], rgb[2])
	if s == 0 {
		h = p.hsv[0] // keep hue through grays (color_picker_rgb_to_hsv_compat)
	}
	if v == 0 {
		s = p.hsv[1]
	}
	p.setHSV(h, s, v)
}

func (p *ColorPicker) sliderChanged() {
	a := float32(p.Sliders[0].Value)
	b := float32(p.Sliders[1].Value)
	c := float32(p.Sliders[2].Value)

	switch int(p.Tabs.Value) {
	case 0:
		p.setRGB([3]float32{a, b, c})
	case 1:
		p.setHSV(a, b, c)
	default:
		r, g, bl := kit.HSLToRGB(a, b, c)
		p.setRGB([3]float32{r, g, bl})
	}
}

func (p *ColorPicker) hexChanged() {
	c, ok := kit.ParseHex(p.Hex.Text, p.alpha)
	if ok {
		p.setRGB([3]float32{c[0], c[1], c[2]})
	} else {
		p.sync()
	}
}

func (p *ColorPicker) sample() {
	if ctx := p.Ctx(); ctx != nil {
		ctx.BeginModal(kit.InitBase(&Eyedropper{pick: p.setRGB}))
	}
}

func (p *ColorPicker) addFields() {
	p.Tabs = menus.NewEnum()
	p.Add(p.Tabs)
	p.Tabs.SetItems([]string{"RGB", "HSV", "HSL"})
	p.Tabs.Value = 1 // HSV
	p.Tabs.OnChange = func() { p.sync() }

	for i := range p.Sliders {
		slider := number.NewSlider()
		p.Add(slider)
		slider.Step = 0.01
		slider.OnChange = func() { p.sliderChanged() }
		p.Sliders[i] = slider
	}

	p.AlphaSlider = number.NewSlider()
	p.Add(p.AlphaSlider)
	p.AlphaSlider.Label = "A"
	p.AlphaSlider.Step = 0.01
	p.AlphaSlider.OnChange = func() {
		p.alpha = float32(p.AlphaSlider.Value)
		p.apply()
	}

	p.Hex = text.NewText()
	p.Add(p.Hex)
	p.Hex.Label = "Hex"
	p.Hex.OnChange = func() { p.hexChanged() }

	p.Dropper = controls.NewButton("")
	p.Add(p.Dropper)
	p.Dropper.Icon = kit.IconsLookup("EYEDROPPER")
	p.Dropper.Desc = "Sample a color from the window"
	p.Dropper.OnClick = func() { p.sample() }
}

// -- picker parts: HSV wheel, SV square, hue strip, value strip ---------

type pickerPart struct {
	kit.Base
	picker *ColorPicker
}

// Wheel adjusts HSV value by 0.05 per notch.
func (part *pickerPart) Wheel(e *kit.InputEvent) int {
	p := part.picker
	if p == nil {
		return 0
	}
	p.setHSV(p.hsv[0], p.hsv[1], p.hsv[2]+0.05*float32(e.Delta))

	return 1
}

func (part *pickerPart) cursor(rd *kit.Renderer, x, y float32) {
	// interface_widgets.cc hsv_cursor(): a disc of the current color, outlines follow the value
	p := part.picker
	rgba := p.rgba()
	radius := ((12.0 * rd.Scale()) + rd.Px()) * 0.5
	if part.Pressed() {
		radius = ((20.0 * rd.Scale()) + rd.Px()) * 0.5
	}
	v := p.hsv[2]
	bg := [4]float32{0, 0, 0, v / 2}
	fg := [4]float32{1, 1, 1, min(1-v+0.2, 0.8)}
	col := [4]float32{rgba[0], rgba[1], rgba[2], 1}
	rd.R.Circle(x, y, radius+1, 0, bg)
	rd.R.Circle(x, y, radius, 0, fg)
	rd.R.Circle(x, y, radius-1, 0, col)
}

func circleGeom(n *HSVCircle) (cx, cy, r float32) {
	r = float32(min(n.W, n.H))*0.5 - 1
	cx = float32(n.X) + float32(n.W)*0.5
	cy = float32(n.Y) + float32(n.H)*0.5

	return cx, cy, r
}

// -- eyedropper (modal: the next click samples the window) --------------

// Press ends modal sampling and reports RGB only for an in-bounds raster pixel.
func (w *Eyedropper) Press(e *kit.InputEvent) int {
	ctx := w.Ctx()
	var rgb [3]float32
	ok := false
	if ctx != nil && ctx.Raster != nil {
		width, height := ctx.Raster.Width(), ctx.Raster.Height()
		if e.X >= 0 && e.Y >= 0 && e.X < width && e.Y < height {
			px := ctx.Raster.Pixels()[e.Y*width+e.X]
			rgb[0] = float32((px>>16)&255) / 255
			rgb[1] = float32((px>>8)&255) / 255
			rgb[2] = float32(px&255) / 255
			ok = true
		}
	}
	if ctx != nil {
		ctx.EndModal()
	}
	if ok {
		w.pick(rgb)
	}

	return 1
}

// Eyedropper captures the next window press to sample a color.
type Eyedropper struct {
	kit.Base
	pick func([3]float32)
}

// WidgetInfo requests a crosshair while sampling.
func (*Eyedropper) WidgetInfo() kit.Metadata {
	return kit.Metadata{Name: "eyedropper", Cursor: kit.CursorCrosshair}
}

// HSVCircle maps angle to hue and radius to saturation.
type HSVCircle struct{ pickerPart }

// HSVSquare maps horizontal position to saturation and height to value.
type HSVSquare struct{ pickerPart }

// HueStrip selects hue along the horizontal axis of the square picker.
type HueStrip struct{ pickerPart }

// ValueStrip adjusts brightness vertically beside the color wheel.
type ValueStrip struct{ pickerPart }

// WidgetInfo requests a crosshair for interactive wheel selection.
func (*HSVCircle) WidgetInfo() kit.Metadata {
	return colorPartInfo("hsv_circle")
}

// WidgetInfo requests a crosshair for saturation and value selection.
func (*HSVSquare) WidgetInfo() kit.Metadata {
	return colorPartInfo("hsv_square")
}

// WidgetInfo requests a crosshair over the hue gradient.
func (*HueStrip) WidgetInfo() kit.Metadata {
	return colorPartInfo("hue_strip")
}

// WidgetInfo requests a crosshair over the brightness gradient.
func (*ValueStrip) WidgetInfo() kit.Metadata {
	return colorPartInfo("value_strip")
}

func colorPartInfo(name string) kit.Metadata {
	return kit.Metadata{Name: name, Flags: kit.ClsInteractive, Cursor: kit.CursorCrosshair}
}

// Press sets hue from angle and saturation from distance to the center.
func (w *HSVCircle) Press(e *kit.InputEvent) int {
	return w.Drag(e)
}

// Press sets saturation and value from the pointer within the square.
func (w *HSVSquare) Press(e *kit.InputEvent) int {
	return w.Drag(e)
}

// Press selects a hue from left to right.
func (w *HueStrip) Press(e *kit.InputEvent) int {
	return w.Drag(e)
}

// Press selects full brightness at the top and black at the bottom.
func (w *ValueStrip) Press(e *kit.InputEvent) int {
	return w.Drag(e)
}

// Drag tracks the pointer around the wheel with red at the bottom.
func (n *HSVCircle) Drag(e *kit.InputEvent) int {
	p := n.picker
	if p == nil {
		return 0
	}
	// Hue starts at the bottom; screen Y runs downward.
	cx, cy, r := circleGeom(n)
	dx := float32(e.X) - cx
	dy := cy - float32(e.Y)
	hue := float32(math.Atan2(float64(dx), float64(dy)))/(2*math.Pi) + 0.5
	hue -= kit.FloorF(hue)
	dist := float32(math.Sqrt(float64(dx*dx+dy*dy))) / max(1, r)
	p.setHSV(hue, min(1, dist), p.hsv[2])

	return 1
}

// Drag updates saturation to the right and value upward.
func (n *HSVSquare) Drag(e *kit.InputEvent) int {
	p := n.picker
	if p == nil {
		return 0
	}
	s := float32(e.X-n.X) / float32(max(1, n.W))
	v := 1 - float32(e.Y-n.Y)/float32(max(1, n.H))
	p.setHSV(p.hsv[0], s, v)

	return 1
}

// Drag limits the hue to 0.9999 at the right edge.
func (n *HueStrip) Drag(e *kit.InputEvent) int {
	p := n.picker
	if p == nil {
		return 0
	}
	h := kit.ClampF(float32(e.X-n.X)/float32(max(1, n.W)), 0, 0.9999)
	p.setHSV(h, p.hsv[1], p.hsv[2])

	return 1
}

// Drag changes brightness without changing hue or saturation.
func (n *ValueStrip) Drag(e *kit.InputEvent) int {
	p := n.picker
	if p == nil {
		return 0
	}
	v := 1 - float32(e.Y-n.Y)/float32(max(1, n.H))
	p.setHSV(p.hsv[0], p.hsv[1], v)

	return 1
}

// Draw paints the hue wheel and marks the current saturation and hue.
func (n *HSVCircle) Draw(rd *kit.Renderer) {
	p := n.picker
	if p == nil {
		return
	}
	cx, cy, r := circleGeom(n)
	rd.R.HSVCircle(cx, cy, r, p.hsv[2])
	rd.R.Ellipse(cx, cy, r, r, 1, kit.RGBA(rd.Theme.Regular.Outline))
	// hsvcircle_pos_from_vals: ang = 2 pi h + pi/2, (cos(-ang), sin(-ang))
	ang := 2*float32(math.Pi)*p.hsv[0] + float32(math.Pi/2)
	rad := kit.ClampF(p.hsv[1], 0, 1) * r
	n.cursor(rd, cx+float32(math.Cos(float64(-ang)))*rad,
		cy-float32(math.Sin(float64(-ang)))*rad)
}

// Draw paints the saturation and value gradient for the current hue.
func (n *HSVSquare) Draw(rd *kit.Renderer) {
	p := n.picker
	if p == nil {
		return
	}
	hue := hsvRGBA(p.hsv[0], 1)
	white := [4]float32{1, 1, 1, 1}
	black := [4]float32{0, 0, 0, 1}
	rd.R.Gradient(float32(n.X), float32(n.Y), float32(n.W), float32(n.H),
		white, hue, black, black)
	rd.OutlineRect(&n.Base)
	n.cursor(rd, float32(n.X)+p.hsv[1]*float32(n.W),
		float32(n.Y)+(1-p.hsv[2])*float32(n.H))
}

// Draw paints six hue intervals and the current hue marker.
func (n *HueStrip) Draw(rd *kit.Renderer) {
	p := n.picker
	if p == nil {
		return
	}
	seg := float32(n.W) / 6

	for i := range 6 {
		a := hsvRGBA(float32(i)/6, 1)
		b := hsvRGBA(float32(i+1)/6, 1)
		x0 := kit.IRound(float32(n.X) + float32(i)*seg)
		x1 := kit.IRound(float32(n.X) + float32(i+1)*seg)
		rd.R.Gradient(float32(x0), float32(n.Y), float32(x1-x0), float32(n.H), a, b, b, a)
	}
	rd.OutlineRect(&n.Base)
	n.cursor(rd, float32(n.X)+p.hsv[0]*float32(n.W),
		float32(n.Y)+float32(n.H)*0.5)
}

// Draw shades the current color down to black and marks its value.
func (n *ValueStrip) Draw(rd *kit.Renderer) {
	p := n.picker
	if p == nil {
		return
	}
	top := hsvRGBA(p.hsv[0], p.hsv[1])
	black := [4]float32{0, 0, 0, 1}
	rd.R.Gradient(float32(n.X), float32(n.Y), float32(n.W), float32(n.H),
		top, top, black, black)
	rd.OutlineRect(&n.Base)
	n.cursor(rd, float32(n.X)+float32(n.W)*0.5,
		float32(n.Y)+(1-p.hsv[2])*float32(n.H))
}
