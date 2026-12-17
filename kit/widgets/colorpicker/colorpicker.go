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

// -- the picker's data --------------------------------------------------

type colorPickerData struct {
	place  kit.PopupPlacement
	swatch *kit.Node
	hsv    [3]float32
	alpha  float32
	square bool
	area   *kit.Node
	strip  *kit.Node
	tabs   *kit.Node
	sl     [3]*kit.Node
	alphaSl,
	hex, dropper *kit.Node
}

// colorPickerOf is PICKER(n).
func colorPickerOf(n *kit.Node) *colorPickerData {
	if n == nil {
		return nil
	}
	p, _ := n.Widget.(*ColorPicker)
	if p == nil {
		return nil
	}

	return &p.data
}

func pickerRGBA(p *colorPickerData) [4]float32 {
	r, g, b := hsvToRGB(p.hsv[0], p.hsv[1], p.hsv[2])

	return [4]float32{r, g, b, p.alpha}
}

func pickerSync(picker *kit.Node) {
	p := colorPickerOf(picker)
	rgba := pickerRGBA(p)
	mode := kit.ClampI(int(p.tabs.Value), 0, 2) // 0 RGB, 1 HSV, 2 HSL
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
		p.sl[i].Label = names[mode][i]
		p.sl[i].Value = float64(vals[i])
		kit.Invalidate(p.sl[i])
	}
	p.alphaSl.Value = float64(p.alpha)
	p.hex.Text = "#" + hexByte(rgba[0]) + hexByte(rgba[1]) + hexByte(rgba[2])
	kit.Invalidate(picker)
}

func hexByte(v float32) string {
	const digits = "0123456789ABCDEF"
	n := kit.IRound(v * 255)

	return string([]byte{digits[(n>>4)&0xf], digits[n&0xf]})
}

func pickerApply(picker *kit.Node) {
	p := colorPickerOf(picker)
	kit.SetPropColor(p.swatch, "set_value", pickerRGBA(p))
	pickerSync(picker)
}

func pickerSetHSV(picker *kit.Node, h, s, v float32) {
	p := colorPickerOf(picker)
	p.hsv[0] = h
	p.hsv[1] = kit.ClampF(s, 0, 1)
	p.hsv[2] = kit.ClampF(v, 0, 1)
	pickerApply(picker)
}

func pickerSetRGB(picker *kit.Node, rgb [3]float32) {
	p := colorPickerOf(picker)
	h, s, v := rgbToHSV(rgb[0], rgb[1], rgb[2])
	if s == 0 {
		h = p.hsv[0] // keep hue through grays (color_picker_rgb_to_hsv_compat)
	}
	if v == 0 {
		s = p.hsv[1]
	}
	pickerSetHSV(picker, h, s, v)
}

func pickerSliderChanged(picker *kit.Node) {
	p := colorPickerOf(picker)
	a := float32(p.sl[0].Value)
	b := float32(p.sl[1].Value)

	c := float32(p.sl[2].Value)
	switch int(p.tabs.Value) {
	case 0:
		pickerSetRGB(picker, [3]float32{a, b, c})
	case 1:
		pickerSetHSV(picker, a, b, c)
	default:
		r, g, bl := kit.HSLToRGB(a, b, c)
		pickerSetRGB(picker, [3]float32{r, g, bl})
	}
}

func pickerAlphaChanged(slider *kit.Node, data *kit.Node) {
	picker := data
	colorPickerOf(picker).alpha = float32(slider.Value)
	pickerApply(picker)
}

func pickerHexChanged(hex *kit.Node, data *kit.Node) {
	picker := data
	c, ok := kit.ParseHex(hex.Text, colorPickerOf(picker).alpha)
	if ok {
		pickerSetRGB(picker, [3]float32{c[0], c[1], c[2]})
	} else {
		pickerSync(picker)
	}
}

func pickerEyedropperPick(data *kit.Node, rgb [3]float32) {
	pickerSetRGB(data, rgb)
}

func pickerDropperClicked(button *kit.Node, data *kit.Node) {
	if ctx := button.Ctx(); ctx != nil {
		eyedropperStart(ctx, pickerEyedropperPick, data)
	}
}

func pickerAreaH(rd *kit.Renderer) int {
	return kit.IRound(7.5 * float32(rd.Unit()))
}

func colorPickerMeasure(rd *kit.Renderer, n *kit.Node) (int, int) {
	p := colorPickerOf(n)
	uu := rd.Unit()
	pad := 2 * kit.IRound(0.2*float32(uu))
	rows := 5
	if p.swatch.Flags&kit.NFAlpha != 0 {
		rows++
	}
	h := pickerAreaH(rd) + int(1.0*float32(uu)) + rows*uu
	if p.square {
		h += int(1.2 * float32(uu))
	}

	return 10*uu + 2*pad, h + 2*pad
}

func colorPickerArrange(rd *kit.Renderer, n *kit.Node) {
	p := colorPickerOf(n)
	uu := rd.Unit()
	pad := 2 * kit.IRound(0.2*float32(uu))
	iw := n.W - 2*pad
	y := n.Y + pad
	ah := pickerAreaH(rd)
	if p.square {
		kit.Arrange(p.area, n.X+pad, y, iw, ah, rd)
		y += ah + int(0.3*float32(uu))
		kit.Arrange(p.strip, n.X+pad, y, iw, int(0.8*float32(uu)), rd)
		y += int(0.8 * float32(uu))
	} else {
		sw := kit.IRound(0.9 * float32(uu))
		gap := kit.IRound(0.5 * float32(uu))
		kit.Arrange(p.area, n.X+pad+(iw-sw-gap-ah)/2, y, ah, ah, rd)
		kit.Arrange(p.strip, n.X+pad+iw-sw, y, sw, ah, rd)
		y += ah
	}
	y += int(0.4 * float32(uu))
	kit.Arrange(p.tabs, n.X+pad, y, iw, uu, rd)
	y += uu + int(0.2*float32(uu))
	col := [4]*kit.Node{p.sl[0], p.sl[1], p.sl[2], p.alphaSl}
	ncol := 3
	if p.swatch.Flags&kit.NFAlpha != 0 {
		ncol = 4
	}
	if ncol == 4 {
		p.alphaSl.Flags |= kit.NFVisible
	} else {
		p.alphaSl.Flags &^= kit.NFVisible
	}

	for i := range ncol {
		col[i].Corners = 0
		if i == 0 {
			col[i].Corners |= kit.CnrTL | kit.CnrTR
		}
		if i == ncol-1 {
			col[i].Corners |= kit.CnrBL | kit.CnrBR
		}
		kit.Arrange(col[i], n.X+pad, y, iw, uu, rd)
		y += uu
	}
	y += int(0.2 * float32(uu))
	kit.Arrange(p.hex, n.X+pad, y, iw-uu-int(0.2*float32(uu)), uu, rd)
	kit.Arrange(p.dropper, n.X+pad+iw-uu, y, uu, uu, rd)
}

func colorPickerDraw(rd *kit.Renderer, n *kit.Node) {
	rd.WidgetMenuBack(kit.R(n.X, n.Y, n.W, n.H), kit.CnrAll)
}

func colorPickerDestroy(n *kit.Node) {
	p := colorPickerOf(n)
	if p != nil {
		p.swatch = nil
	}
}

// -- picker construction and part lookup -------------------------------

func pickerChild(picker *kit.Node, widget kit.Widget) *kit.Node {
	c := kit.InitBase(widget)
	picker.Add(c)

	return c
}

func addPickerFields(n *kit.Node, p *colorPickerData) {
	p.tabs = menus.NewEnum().BaseWidget()
	n.Add(p.tabs)
	p.tabs.SetItems([]string{"RGB", "HSV", "HSL"})
	p.tabs.Value = 1 // HSV

	p.tabs.OnChange = func(*kit.Node) { pickerSync(n) }
	for i := range 3 {
		p.sl[i] = number.NewSlider().BaseWidget()
		n.Add(p.sl[i])
		p.sl[i].Step = 0.01
		p.sl[i].OnChange = func(*kit.Node) { pickerSliderChanged(n) }
	}

	p.alphaSl = number.NewSlider().BaseWidget()
	n.Add(p.alphaSl)
	p.alphaSl.Label = "A"
	p.alphaSl.Step = 0.01
	p.alphaSl.OnChange = func(sl *kit.Node) { pickerAlphaChanged(sl, n) }

	p.hex = text.NewText().BaseWidget()
	n.Add(p.hex)
	p.hex.Label = "Hex"
	p.hex.OnChange = func(hex *kit.Node) { pickerHexChanged(hex, n) }

	p.dropper = controls.NewButton().BaseWidget()
	n.Add(p.dropper)
	p.dropper.Icon = kit.IconsLookup("EYEDROPPER")
	p.dropper.Desc = "Sample a color from the window"
	p.dropper.OnClick = func(button *kit.Node) { pickerDropperClicked(button, n) }
}

// PickerPart is BK_picker_part.
func PickerPart(picker *kit.Node, name string) *kit.Node {
	if !kit.Is[*ColorPicker](picker) {
		return nil
	}
	p := colorPickerOf(picker)

	switch {
	case name == "area":
		return p.area
	case name == "strip":
		return p.strip
	case name == "tabs":
		return p.tabs
	case len(name) >= 6 && name[:6] == "slider":
		i := kit.CAtoi(name[6:])
		if i >= 0 && i < 3 {
			return p.sl[i]
		}

		return nil
	case name == "alpha":
		return p.alphaSl
	case name == "hex":
		return p.hex
	case name == "dropper":
		return p.dropper
	}

	return nil
}

// -- picker parts: HSV wheel, SV square, hue strip, value strip ---------

// partPicker is part_picker: the picker that owns this part.
func partPicker(n *kit.Node) *kit.Node {
	switch p := n.Widget.(type) {
	case *HSVCircle:
		return p.picker
	case *HSVSquare:
		return p.picker
	case *HueStrip:
		return p.picker
	case *ValueStrip:
		return p.picker
	}

	return nil
}

func hsvCursor(rd *kit.Renderer, x, y float32, part *kit.Node) {
	// interface_widgets.cc hsv_cursor(): a disc of the current color, outlines follow the value
	p := colorPickerOf(partPicker(part))
	rgba := pickerRGBA(p)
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

func partWheel(n *kit.Node, e *kit.InputEvent) int {
	// Blender: wheel over the picker changes the value
	picker := partPicker(n)
	if picker == nil {
		return 0
	}
	p := colorPickerOf(picker)
	pickerSetHSV(picker, p.hsv[0], p.hsv[1], p.hsv[2]+0.05*float32(e.Delta))

	return 1
}

func circleGeom(n *kit.Node) (cx, cy, r float32) {
	r = float32(min(n.W, n.H))*0.5 - 1
	cx = float32(n.X) + float32(n.W)*0.5
	cy = float32(n.Y) + float32(n.H)*0.5

	return cx, cy, r
}

func partDrag(n *kit.Node, e *kit.InputEvent) int {
	picker := partPicker(n)
	if picker == nil {
		return 0
	}
	p := colorPickerOf(picker)

	switch {
	case kit.Is[*HSVCircle](n):
		// hsvcircle_vals_from_pos: hue from the angle (red at the bottom),
		// saturation from the distance; y is flipped for screen space
		cx, cy, r := circleGeom(n)
		dx := float32(e.X) - cx
		dy := cy - float32(e.Y)
		hue := float32(math.Atan2(float64(dx), float64(dy)))/(2*math.Pi) + 0.5
		hue -= kit.FloorF(hue)
		dist := float32(math.Sqrt(float64(dx*dx+dy*dy))) / max(1, r)
		pickerSetHSV(picker, hue, min(1, dist), p.hsv[2])
	case kit.Is[*HSVSquare](n):
		s := float32(e.X-n.X) / float32(max(1, n.W))
		v := 1 - float32(e.Y-n.Y)/float32(max(1, n.H))
		pickerSetHSV(picker, p.hsv[0], s, v)
	case kit.Is[*HueStrip](n):
		h := kit.ClampF(float32(e.X-n.X)/float32(max(1, n.W)), 0, 0.9999)
		pickerSetHSV(picker, h, p.hsv[1], p.hsv[2])
	default:
		v := 1 - float32(e.Y-n.Y)/float32(max(1, n.H))
		pickerSetHSV(picker, p.hsv[0], p.hsv[1], v)
	}

	return 1
}

func hsvCircleDraw(rd *kit.Renderer, n *kit.Node) {
	picker := partPicker(n)
	if picker == nil {
		return
	}
	p := colorPickerOf(picker)
	cx, cy, r := circleGeom(n)
	rd.R.HSVCircle(cx, cy, r, p.hsv[2])
	rd.R.Ellipse(cx, cy, r, r, 1, kit.RGBA(rd.Theme.Regular.Outline))
	// hsvcircle_pos_from_vals: ang = 2 pi h + pi/2, (cos(-ang), sin(-ang))
	ang := 2*float32(math.Pi)*p.hsv[0] + float32(math.Pi/2)
	rad := kit.ClampF(p.hsv[1], 0, 1) * r
	hsvCursor(rd, cx+float32(math.Cos(float64(-ang)))*rad,
		cy-float32(math.Sin(float64(-ang)))*rad, n)
}

func hsvSquareDraw(rd *kit.Renderer, n *kit.Node) {
	picker := partPicker(n)
	if picker == nil {
		return
	}
	p := colorPickerOf(picker)
	hue := hsvRGBA(p.hsv[0], 1)
	white := [4]float32{1, 1, 1, 1}
	black := [4]float32{0, 0, 0, 1}
	rd.R.Gradient(float32(n.X), float32(n.Y), float32(n.W), float32(n.H),
		white, hue, black, black)
	rd.OutlineRect(n)
	hsvCursor(rd, float32(n.X)+p.hsv[1]*float32(n.W),
		float32(n.Y)+(1-p.hsv[2])*float32(n.H), n)
}

func hueStripDraw(rd *kit.Renderer, n *kit.Node) {
	picker := partPicker(n)
	if picker == nil {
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
	rd.OutlineRect(n)
	hsvCursor(rd, float32(n.X)+colorPickerOf(picker).hsv[0]*float32(n.W),
		float32(n.Y)+float32(n.H)*0.5, n)
}

func valueStripDraw(rd *kit.Renderer, n *kit.Node) {
	picker := partPicker(n)
	if picker == nil {
		return
	}
	p := colorPickerOf(picker)
	top := hsvRGBA(p.hsv[0], p.hsv[1])
	black := [4]float32{0, 0, 0, 1}
	rd.R.Gradient(float32(n.X), float32(n.Y), float32(n.W), float32(n.H),
		top, top, black, black)
	rd.OutlineRect(n)
	hsvCursor(rd, float32(n.X)+float32(n.W)*0.5,
		float32(n.Y)+(1-p.hsv[2])*float32(n.H), n)
}

// -- eyedropper (modal: the next click samples the window) --------------

// Press ends modal sampling and reports RGB only for an in-bounds raster pixel.
func (w *Eyedropper) Press(e *kit.InputEvent) int {
	n := w.BaseWidget()
	ctx := n.Ctx()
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
		ctx.EndModal() // frees n
	}
	if ok {
		w.pick(w.data, rgb)
	}

	return 1
}

func eyedropperStart(ctx *kit.Context, pick func(data *kit.Node, rgb [3]float32), data *kit.Node) {
	n := kit.InitBase(&Eyedropper{pick: pick, data: data})
	ctx.BeginModal(n)
}

// ColorPicker edits a swatch through linked HSV, numeric and hexadecimal controls.
type ColorPicker struct {
	kit.Base
	data colorPickerData
}

// NewColorPicker builds a popup initialized from the swatch color and display flags.
func NewColorPicker(swatch *kit.Node) *ColorPicker {
	w := &ColorPicker{}
	n := kit.InitBase(w)
	p := &w.data
	p.place.Reset()
	p.swatch = swatch
	p.square = swatch.Flags&kit.NFSquare != 0
	p.hsv[0], p.hsv[1], p.hsv[2] = rgbToHSV(swatch.Color[0], swatch.Color[1], swatch.Color[2])
	p.alpha = swatch.Color[3]
	if p.square {
		p.area = pickerChild(n, &HSVSquare{picker: n})
		p.strip = pickerChild(n, &HueStrip{picker: n})
	} else {
		p.area = pickerChild(n, &HSVCircle{picker: n})
		p.strip = pickerChild(n, &ValueStrip{picker: n})
	}
	addPickerFields(n, p)
	pickerSync(n)

	return w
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
func (w *ColorPicker) Placement() *kit.PopupPlacement {
	return &w.data.place
}

// Measure includes extra height for the optional alpha row and horizontal hue strip.
func (w *ColorPicker) Measure(rd *kit.Renderer) (int, int) {
	return colorPickerMeasure(rd, w.BaseWidget())
}

// Arrange places the color area and strip above the numeric and hex controls.
func (w *ColorPicker) Arrange(rd *kit.Renderer) {
	colorPickerArrange(rd, w.BaseWidget())
}

// Draw paints the rounded menu backdrop behind the picker controls.
func (w *ColorPicker) Draw(rd *kit.Renderer) {
	colorPickerDraw(rd, w.BaseWidget())
}

// Destroy clears the reference to the source swatch.
func (w *ColorPicker) Destroy() {
	colorPickerDestroy(w.BaseWidget())
}

// Eyedropper captures the next window press to sample a color.
type Eyedropper struct {
	kit.Base
	pick func(data *kit.Node, rgb [3]float32)
	data *kit.Node
}

// WidgetInfo requests a crosshair while sampling.
func (*Eyedropper) WidgetInfo() kit.Metadata {
	return kit.Metadata{Name: "eyedropper", Cursor: kit.CursorCrosshair}
}

// HSVCircle maps angle to hue and radius to saturation.
type HSVCircle struct {
	kit.Base
	picker *kit.Node
}

// HSVSquare maps horizontal position to saturation and height to value.
type HSVSquare struct {
	kit.Base
	picker *kit.Node
}

// HueStrip selects hue along the horizontal axis of the square picker.
type HueStrip struct {
	kit.Base
	picker *kit.Node
}

// ValueStrip adjusts brightness vertically beside the color wheel.
type ValueStrip struct {
	kit.Base
	picker *kit.Node
}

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
	return partDrag(w.BaseWidget(), e)
}

// Press sets saturation and value from the pointer within the square.
func (w *HSVSquare) Press(e *kit.InputEvent) int {
	return partDrag(w.BaseWidget(), e)
}

// Press selects a hue from left to right.
func (w *HueStrip) Press(e *kit.InputEvent) int {
	return partDrag(w.BaseWidget(), e)
}

// Press selects full brightness at the top and black at the bottom.
func (w *ValueStrip) Press(e *kit.InputEvent) int {
	return partDrag(w.BaseWidget(), e)
}

// Drag tracks the pointer around the wheel with red at the bottom.
func (w *HSVCircle) Drag(e *kit.InputEvent) int {
	return partDrag(w.BaseWidget(), e)
}

// Drag updates saturation to the right and value upward.
func (w *HSVSquare) Drag(e *kit.InputEvent) int {
	return partDrag(w.BaseWidget(), e)
}

// Drag limits the hue to 0.9999 at the right edge.
func (w *HueStrip) Drag(e *kit.InputEvent) int {
	return partDrag(w.BaseWidget(), e)
}

// Drag changes brightness without changing hue or saturation.
func (w *ValueStrip) Drag(e *kit.InputEvent) int {
	return partDrag(w.BaseWidget(), e)
}

// Wheel adjusts HSV value by 0.05 per notch.
func (w *HSVCircle) Wheel(e *kit.InputEvent) int {
	return partWheel(w.BaseWidget(), e)
}

// Wheel adjusts HSV value by 0.05 per notch.
func (w *HSVSquare) Wheel(e *kit.InputEvent) int {
	return partWheel(w.BaseWidget(), e)
}

// Wheel adjusts HSV value by 0.05 per notch without changing hue.
func (w *HueStrip) Wheel(e *kit.InputEvent) int {
	return partWheel(w.BaseWidget(), e)
}

// Wheel adjusts HSV value by 0.05 per notch.
func (w *ValueStrip) Wheel(e *kit.InputEvent) int {
	return partWheel(w.BaseWidget(), e)
}

// Draw paints the hue wheel and marks the current saturation and hue.
func (w *HSVCircle) Draw(rd *kit.Renderer) {
	hsvCircleDraw(rd, w.BaseWidget())
}

// Draw paints the saturation and value gradient for the current hue.
func (w *HSVSquare) Draw(rd *kit.Renderer) {
	hsvSquareDraw(rd, w.BaseWidget())
}

// Draw paints six hue intervals and the current hue marker.
func (w *HueStrip) Draw(rd *kit.Renderer) {
	hueStripDraw(rd, w.BaseWidget())
}

// Draw shades the current color down to black and marks its value.
func (w *ValueStrip) Draw(rd *kit.Renderer) {
	valueStripDraw(rd, w.BaseWidget())
}
