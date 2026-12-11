// Color picker popup and eyedropper: an HSV wheel (or SV square + hue
// strip) with a value strip, RGB/HSV/HSL sliders, alpha, hex and an
// eyedropper. Faithful port of kit_color.c's "Color picker popup" and
// "Eyedropper" sections, plus Blender's hsv/rgb conversions
// (core/intern/math_color.c).
//
// SPDX-License-Identifier: GPL-3.0-or-later
package kit

import (
	"math"
	"strconv"
	"strings"

	"github.com/emad-elsaid/bui-go/gpu"
)

// -- color conversions (math_color.c) ----------------------------------

// hsvToRGB is hsv_to_rgb: hue in turns, no wrapping (the C's callers do it).
func hsvToRGB(h, s, v float32) (r, g, b float32) {
	nr := FAbs(h*6-3) - 1
	ng := 2 - FAbs(h*6-2)
	nb := 2 - FAbs(h*6-4)
	nr = ClampF(nr, 0, 1)
	nb = ClampF(nb, 0, 1)
	ng = ClampF(ng, 0, 1)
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
	h = FAbs(k + (g-b)/(6*chroma+1e-20))
	s = chroma / (r + 1e-20)
	v = r
	return h, s, v
}

// hsvRGBA is hsv_rgba: the wrapped hue to an opaque color.
func hsvRGBA(h, s, v float32) [4]float32 {
	r, g, b := hsvToRGB(h-FloorF(h), s, v)
	return [4]float32{r, g, b, 1}
}

// ParseHex is bk_parse_hex: "#rrggbb" or "#rrggbbaa" over an alpha.
func ParseHex(s string, alpha float32) ([4]float32, bool) {
	s = strings.TrimLeft(s, " #")
	if len(s) != 6 && len(s) != 8 {
		return [4]float32{}, false
	}
	var v [4]uint32
	v[3] = uint32(IRound(alpha * 255))
	for i := 0; i < len(s)/2; i++ {
		u, err := strconv.ParseUint(s[2*i:2*i+2], 16, 8)
		if err != nil {
			return [4]float32{}, false
		}
		v[i] = uint32(u)
	}
	var out [4]float32
	for k := 0; k < 4; k++ {
		out[k] = float32(v[k]) / 255
	}
	return out, true
}

// -- the picker's data --------------------------------------------------

type colorPickerData struct {
	place  PopupPlacement
	swatch *Node
	hsv    [3]float32
	alpha  float32
	square bool
	area   *Node
	strip  *Node
	tabs   *Node
	sl     [3]*Node
	alphaSl,
	hex, dropper *Node
}

func (d *colorPickerData) Placement() *PopupPlacement { return &d.place }

// colorPickerOf is PICKER(n).
func colorPickerOf(n *Node) *colorPickerData {
	d, _ := n.Ext.(*colorPickerData)
	return d
}

func pickerRGBA(p *colorPickerData) [4]float32 {
	r, g, b := hsvToRGB(p.hsv[0], p.hsv[1], p.hsv[2])
	return [4]float32{r, g, b, p.alpha}
}

func pickerSync(picker *Node) {
	p := colorPickerOf(picker)
	rgba := pickerRGBA(p)
	mode := ClampI(int(p.tabs.Value), 0, 2) // 0 RGB, 1 HSV, 2 HSL
	var vals [3]float32
	names := [3][3]string{{"R", "G", "B"}, {"H", "S", "V"}, {"H", "S", "L"}}
	switch mode {
	case 0:
		vals = [3]float32{rgba[0], rgba[1], rgba[2]}
	case 1:
		vals = p.hsv
	default:
		h, s, l := rgbToHSL(rgba[0], rgba[1], rgba[2])
		if s == 0 {
			h = p.hsv[0]
		}
		vals = [3]float32{h, s, l}
	}
	for i := 0; i < 3; i++ {
		p.sl[i].Label = names[mode][i]
		p.sl[i].Value = float64(vals[i])
		Invalidate(p.sl[i])
	}
	p.alphaSl.Value = float64(p.alpha)
	p.hex.Text = "#" + hexByte(rgba[0]) + hexByte(rgba[1]) + hexByte(rgba[2])
	Invalidate(picker)
}

func hexByte(v float32) string {
	const digits = "0123456789ABCDEF"
	n := IRound(v * 255)
	return string([]byte{digits[(n>>4)&0xf], digits[n&0xf]})
}

func pickerApply(picker *Node) {
	p := colorPickerOf(picker)
	SetPropColor(p.swatch, "set_value", pickerRGBA(p))
	pickerSync(picker)
}

func pickerSetHSV(picker *Node, h, s, v float32) {
	p := colorPickerOf(picker)
	p.hsv[0] = h
	p.hsv[1] = ClampF(s, 0, 1)
	p.hsv[2] = ClampF(v, 0, 1)
	pickerApply(picker)
}

func pickerSetRGB(picker *Node, rgb [3]float32) {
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

func pickerSliderChanged(slider *Node, data *Node) {
	picker := data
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
		r, g, bl := hslToRGB(a, b, c)
		pickerSetRGB(picker, [3]float32{r, g, bl})
	}
}

func pickerAlphaChanged(slider *Node, data *Node) {
	picker := data
	colorPickerOf(picker).alpha = float32(slider.Value)
	pickerApply(picker)
}

func pickerTabsChanged(tabs *Node, data *Node) { pickerSync(data) }

func pickerHexChanged(hex *Node, data *Node) {
	picker := data
	c, ok := ParseHex(hex.Text, colorPickerOf(picker).alpha)
	if ok {
		pickerSetRGB(picker, [3]float32{c[0], c[1], c[2]})
	} else {
		pickerSync(picker)
	}
}

func pickerEyedropperPick(data *Node, rgb [3]float32) { pickerSetRGB(data, rgb) }

func pickerDropperClicked(button *Node, data *Node) {
	if ctx := button.Ctx(); ctx != nil {
		eyedropperStart(ctx, pickerEyedropperPick, data)
	}
}

func pickerAreaH() int { return IRound(7.5 * float32(Unit())) }

func (rd *Renderer) pickerMeasure(n *Node) (int, int) {
	p := colorPickerOf(n)
	uu := Unit()
	pad := 2 * IRound(0.2*float32(uu))
	rows := 5
	if p.swatch.Flags&NFAlpha != 0 {
		rows++
	}
	h := pickerAreaH() + int(1.0*float32(uu)) + rows*uu
	if p.square {
		h += int(1.2 * float32(uu))
	}
	return 10*uu + 2*pad, h + 2*pad
}

func (rd *Renderer) pickerArrange(n *Node) {
	p := colorPickerOf(n)
	uu := Unit()
	pad := 2 * IRound(0.2*float32(uu))
	iw := n.W - 2*pad
	y := n.Y + pad
	ah := pickerAreaH()
	if p.square {
		Arrange(p.area, n.X+pad, y, iw, ah, rd)
		y += ah + int(0.3*float32(uu))
		Arrange(p.strip, n.X+pad, y, iw, int(0.8*float32(uu)), rd)
		y += int(0.8 * float32(uu))
	} else {
		sw := IRound(0.9 * float32(uu))
		gap := IRound(0.5 * float32(uu))
		Arrange(p.area, n.X+pad+(iw-sw-gap-ah)/2, y, ah, ah, rd)
		Arrange(p.strip, n.X+pad+iw-sw, y, sw, ah, rd)
		y += ah
	}
	y += int(0.4 * float32(uu))
	Arrange(p.tabs, n.X+pad, y, iw, uu, rd)
	y += uu + int(0.2*float32(uu))
	col := [4]*Node{p.sl[0], p.sl[1], p.sl[2], p.alphaSl}
	ncol := 3
	if p.swatch.Flags&NFAlpha != 0 {
		ncol = 4
	}
	if ncol == 4 {
		p.alphaSl.Flags |= NFVisible
	} else {
		p.alphaSl.Flags &^= NFVisible
	}
	for i := 0; i < ncol; i++ {
		col[i].Corners = 0
		if i == 0 {
			col[i].Corners |= CnrTL | CnrTR
		}
		if i == ncol-1 {
			col[i].Corners |= CnrBL | CnrBR
		}
		Arrange(col[i], n.X+pad, y, iw, uu, rd)
		y += uu
	}
	y += int(0.2 * float32(uu))
	Arrange(p.hex, n.X+pad, y, iw-uu-int(0.2*float32(uu)), uu, rd)
	Arrange(p.dropper, n.X+pad+iw-uu, y, uu, uu, rd)
}

func (rd *Renderer) pickerDraw(n *Node) {
	rd.WidgetMenuBack(R(n.X, n.Y, n.W, n.H), CnrAll)
}

func pickerFree(n *Node) {
	p := colorPickerOf(n)
	if p != nil {
		p.swatch = nil
	}
	n.Ext = nil
}

// -- picker construction and part lookup -------------------------------

func pickerChild(picker *Node, cls *Class) *Node {
	c := NewNodeOfClass(cls)
	picker.Add(c)
	return c
}

// newColorPicker is bk_picker_new.
func newColorPicker(swatch *Node) *Node {
	n := NewNodeOfClass(colorPickerClass)
	p := &colorPickerData{}
	p.place.Reset()
	p.swatch = swatch
	p.square = swatch.Flags&NFSquare != 0
	p.hsv[0], p.hsv[1], p.hsv[2] = rgbToHSV(swatch.Color[0], swatch.Color[1], swatch.Color[2])
	p.alpha = swatch.Color[3]
	n.Ext = p
	if p.square {
		p.area = pickerChild(n, hsvSquareClass)
		p.strip = pickerChild(n, hueStripClass)
	} else {
		p.area = pickerChild(n, hsvCircleClass)
		p.strip = pickerChild(n, valueStripClass)
	}
	p.area.Ext = n
	p.strip.Ext = n
	p.tabs = pickerChild(n, ClassFind("enum"))
	p.tabs.SetItems([]string{"RGB", "HSV", "HSL"})
	p.tabs.Value = 1 // HSV
	p.tabs.OnChange = func(tabs *Node) { pickerTabsChanged(tabs, n) }
	for i := 0; i < 3; i++ {
		p.sl[i] = pickerChild(n, ClassFind("slider"))
		p.sl[i].Step = 0.01
		p.sl[i].OnChange = func(sl *Node) { pickerSliderChanged(sl, n) }
	}
	p.alphaSl = pickerChild(n, ClassFind("slider"))
	p.alphaSl.Label = "A"
	p.alphaSl.Step = 0.01
	p.alphaSl.OnChange = func(sl *Node) { pickerAlphaChanged(sl, n) }
	p.hex = pickerChild(n, ClassFind("text"))
	p.hex.Label = "Hex"
	p.hex.OnChange = func(hex *Node) { pickerHexChanged(hex, n) }
	p.dropper = pickerChild(n, ClassFind("button"))
	p.dropper.Icon = IconsLookup("EYEDROPPER")
	p.dropper.Desc = "Sample a color from the window"
	p.dropper.OnClick = func(button *Node) { pickerDropperClicked(button, n) }
	pickerSync(n)
	return n
}

// NewColorPicker is the plugin seam for bk_picker_new: the popup a
// swatch opens.
func NewColorPicker(swatch *Node) *Node { return newColorPicker(swatch) }

// CAtoi is atoi: leading spaces and sign, digits until the first other byte.
func CAtoi(s string) int {
	i := 0
	for i < len(s) && (s[i] == ' ' || s[i] == '\t' || s[i] == '\n' || s[i] == '\r' ||
		s[i] == '\v' || s[i] == '\f') {
		i++
	}
	sign := 1
	if i < len(s) && (s[i] == '+' || s[i] == '-') {
		if s[i] == '-' {
			sign = -1
		}
		i++
	}
	v := 0
	for i < len(s) && s[i] >= '0' && s[i] <= '9' {
		v = v*10 + int(s[i]-'0')
		i++
	}
	return sign * v
}

// PickerPart is BK_picker_part.
func PickerPart(picker *Node, name string) *Node {
	if picker == nil || !SameClass(picker, colorPickerClass) {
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
		i := CAtoi(name[6:])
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
func partPicker(n *Node) *Node {
	picker, _ := n.Ext.(*Node)
	return picker
}

func (rd *Renderer) hsvCursor(x, y float32, part *Node) {
	// interface_widgets.cc hsv_cursor(): a disc of the current color, outlines follow the value
	p := colorPickerOf(partPicker(part))
	rgba := pickerRGBA(p)
	radius := ((12.0 * settingsNow().scale) + Px()) * 0.5
	if part.Pressed() {
		radius = ((20.0 * settingsNow().scale) + Px()) * 0.5
	}
	v := p.hsv[2]
	bg := [4]float32{0, 0, 0, v / 2}
	fg := [4]float32{1, 1, 1, min(1-v+0.2, 0.8)}
	col := [4]float32{rgba[0], rgba[1], rgba[2], 1}
	rd.R.Circle(x, y, radius+1, 0, bg)
	rd.R.Circle(x, y, radius, 0, fg)
	rd.R.Circle(x, y, radius-1, 0, col)
}

func partWheel(n *Node, e *InputEvent) int {
	// Blender: wheel over the picker changes the value
	picker := partPicker(n)
	if picker == nil {
		return 0
	}
	p := colorPickerOf(picker)
	pickerSetHSV(picker, p.hsv[0], p.hsv[1], p.hsv[2]+0.05*float32(e.Delta))
	return 1
}

func circleGeom(n *Node) (cx, cy, r float32) {
	r = float32(min(n.W, n.H))*0.5 - 1
	cx = float32(n.X) + float32(n.W)*0.5
	cy = float32(n.Y) + float32(n.H)*0.5
	return
}

func partDrag(n *Node, e *InputEvent) int {
	picker := partPicker(n)
	if picker == nil {
		return 0
	}
	p := colorPickerOf(picker)
	switch n.Class {
	case hsvCircleClass:
		// hsvcircle_vals_from_pos: hue from the angle (red at the bottom),
		// saturation from the distance; y is flipped for screen space
		cx, cy, r := circleGeom(n)
		dx := float32(e.X) - cx
		dy := cy - float32(e.Y)
		hue := float32(math.Atan2(float64(dx), float64(dy)))/(2*math.Pi) + 0.5
		hue -= FloorF(hue)
		dist := float32(math.Sqrt(float64(dx*dx+dy*dy))) / max(1, r)
		pickerSetHSV(picker, hue, min(1, dist), p.hsv[2])
	case hsvSquareClass:
		s := float32(e.X-n.X) / float32(max(1, n.W))
		v := 1 - float32(e.Y-n.Y)/float32(max(1, n.H))
		pickerSetHSV(picker, p.hsv[0], s, v)
	case hueStripClass:
		h := ClampF(float32(e.X-n.X)/float32(max(1, n.W)), 0, 0.9999)
		pickerSetHSV(picker, h, p.hsv[1], p.hsv[2])
	default:
		v := 1 - float32(e.Y-n.Y)/float32(max(1, n.H))
		pickerSetHSV(picker, p.hsv[0], p.hsv[1], v)
	}
	return 1
}

func partPress(n *Node, e *InputEvent) int { return partDrag(n, e) }

// OutlineRect is outline_rect: the node rect with its outline.
func (rd *Renderer) OutlineRect(n *Node) {
	wb := gpu.WidgetBase{
		Rect:      [4]float32{float32(n.X), float32(n.Y), float32(n.W), float32(n.H)},
		Corners:   CnrAll,
		Outline:   RGBA(rd.Theme.Regular.Outline),
		Pixelsize: 1,
	}
	rd.R.WidgetBase(&wb)
}

func (rd *Renderer) hsvCircleDraw(n *Node) {
	picker := partPicker(n)
	if picker == nil {
		return
	}
	p := colorPickerOf(picker)
	cx, cy, r := circleGeom(n)
	rd.R.HSVCircle(cx, cy, r, p.hsv[2])
	rd.R.Ellipse(cx, cy, r, r, 1, RGBA(rd.Theme.Regular.Outline))
	// hsvcircle_pos_from_vals: ang = 2 pi h + pi/2, (cos(-ang), sin(-ang))
	ang := 2*float32(math.Pi)*p.hsv[0] + float32(math.Pi/2)
	rad := ClampF(p.hsv[1], 0, 1) * r
	rd.hsvCursor(cx+float32(math.Cos(float64(-ang)))*rad,
		cy-float32(math.Sin(float64(-ang)))*rad, n)
}

func (rd *Renderer) hsvSquareDraw(n *Node) {
	picker := partPicker(n)
	if picker == nil {
		return
	}
	p := colorPickerOf(picker)
	hue := hsvRGBA(p.hsv[0], 1, 1)
	white := [4]float32{1, 1, 1, 1}
	black := [4]float32{0, 0, 0, 1}
	rd.R.Gradient(float32(n.X), float32(n.Y), float32(n.W), float32(n.H),
		white, hue, black, black)
	rd.OutlineRect(n)
	rd.hsvCursor(float32(n.X)+p.hsv[1]*float32(n.W),
		float32(n.Y)+(1-p.hsv[2])*float32(n.H), n)
}

func (rd *Renderer) hueStripDraw(n *Node) {
	picker := partPicker(n)
	if picker == nil {
		return
	}
	seg := float32(n.W) / 6
	for i := 0; i < 6; i++ {
		a := hsvRGBA(float32(i)/6, 1, 1)
		b := hsvRGBA(float32(i+1)/6, 1, 1)
		x0 := IRound(float32(n.X) + float32(i)*seg)
		x1 := IRound(float32(n.X) + float32(i+1)*seg)
		rd.R.Gradient(float32(x0), float32(n.Y), float32(x1-x0), float32(n.H), a, b, b, a)
	}
	rd.OutlineRect(n)
	rd.hsvCursor(float32(n.X)+colorPickerOf(picker).hsv[0]*float32(n.W),
		float32(n.Y)+float32(n.H)*0.5, n)
}

func (rd *Renderer) valueStripDraw(n *Node) {
	picker := partPicker(n)
	if picker == nil {
		return
	}
	p := colorPickerOf(picker)
	top := hsvRGBA(p.hsv[0], p.hsv[1], 1)
	black := [4]float32{0, 0, 0, 1}
	rd.R.Gradient(float32(n.X), float32(n.Y), float32(n.W), float32(n.H),
		top, top, black, black)
	rd.OutlineRect(n)
	rd.hsvCursor(float32(n.X)+float32(n.W)*0.5,
		float32(n.Y)+(1-p.hsv[2])*float32(n.H), n)
}

// -- eyedropper (modal: the next click samples the window) --------------

type eyedropperData struct {
	pick func(data *Node, rgb [3]float32)
	data *Node
}

func eyedropperPress(n *Node, e *InputEvent) int {
	ctx := n.Ctx()
	d := n.Ext.(*eyedropperData)
	var rgb [3]float32
	ok := false
	if ctx != nil && ctx.Raster != nil {
		w, h := ctx.Raster.Width(), ctx.Raster.Height()
		if e.X >= 0 && e.Y >= 0 && e.X < w && e.Y < h {
			px := ctx.Raster.Pixels()[e.Y*w+e.X]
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
		d.pick(d.data, rgb)
	}
	return 1
}

func eyedropperStart(ctx *Context, pick func(data *Node, rgb [3]float32), data *Node) {
	n := NewNodeOfClass(eyedropperClass)
	n.Ext = &eyedropperData{pick: pick, data: data}
	ctx.BeginModal(n)
}

// -- classes ------------------------------------------------------------

var (
	colorPickerClass *Class
	hsvCircleClass   *Class
	hsvSquareClass   *Class
	hueStripClass    *Class
	valueStripClass  *Class
	eyedropperClass  *Class
)

// colorPartBehaviour is the shared behaviour of the picker's interactive
// parts: they differ only in name and draw.
type colorPartBehaviour struct {
	name string
	draw func(*Renderer, *Node)
}

func (b colorPartBehaviour) ClassName() string              { return b.name }
func (b colorPartBehaviour) Draw(rd *Renderer, n *Node)     { b.draw(rd, n) }
func (colorPartBehaviour) Press(n *Node, e *InputEvent) int { return partPress(n, e) }
func (colorPartBehaviour) Drag(n *Node, e *InputEvent) int  { return partDrag(n, e) }
func (colorPartBehaviour) Wheel(n *Node, e *InputEvent) int { return partWheel(n, e) }

func partClass(name string, draw func(*Renderer, *Node)) *Class {
	return NewClass(colorPartBehaviour{name: name, draw: draw},
		ClassMeta{Flags: ClsInteractive, Cursor: CursorCrosshair})
}

// colorPickerBehaviour is the picker popup class.
type colorPickerBehaviour struct{}

func (colorPickerBehaviour) ClassName() string { return "picker" }
func (colorPickerBehaviour) Free(n *Node)      { pickerFree(n) }
func (colorPickerBehaviour) Measure(rd *Renderer, n *Node) (int, int) {
	return rd.pickerMeasure(n)
}
func (colorPickerBehaviour) Arrange(rd *Renderer, n *Node) { rd.pickerArrange(n) }
func (colorPickerBehaviour) Draw(rd *Renderer, n *Node)    { rd.pickerDraw(n) }

// eyedropperBehaviour is the modal eyedropper class.
type eyedropperBehaviour struct{}

func (eyedropperBehaviour) ClassName() string                { return "eyedropper" }
func (eyedropperBehaviour) Press(n *Node, e *InputEvent) int { return eyedropperPress(n, e) }

func init() {
	colorPickerClass = NewClass(colorPickerBehaviour{}, ClassMeta{
		A11yRole: RoleDialog, Flags: ClsInteractive | ClsPopup | ClsDrags,
	})
	RegisterClass(colorPickerClass)
	hsvCircleClass = partClass("hsv_circle", (*Renderer).hsvCircleDraw)
	RegisterClass(hsvCircleClass)
	hsvSquareClass = partClass("hsv_square", (*Renderer).hsvSquareDraw)
	RegisterClass(hsvSquareClass)
	hueStripClass = partClass("hue_strip", (*Renderer).hueStripDraw)
	RegisterClass(hueStripClass)
	valueStripClass = partClass("value_strip", (*Renderer).valueStripDraw)
	RegisterClass(valueStripClass)
	eyedropperClass = NewClass(eyedropperBehaviour{}, ClassMeta{Cursor: CursorCrosshair})
	RegisterClass(eyedropperClass)
}
