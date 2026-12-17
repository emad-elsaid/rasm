// Tests for the color picker popup and eyedropper: construction and
// part lookup, HSV/RGB/HSL mapping both ways, hex format/parse, tab
// switching, slider drag/clamp, popup lifetime, dropper sampling, and
// pixels of the wheel, strips, square and sliders.
// SPDX-License-Identifier: GPL-3.0-or-later
package colorpicker

import (
	"math"
	"testing"

	"github.com/emad-elsaid/bui-go/gpu"
	"github.com/emad-elsaid/bui-go/kit"
	"github.com/emad-elsaid/bui-go/kit/widgets/coloreditors"
	"github.com/emad-elsaid/bui-go/kit/widgets/menus"
	"github.com/emad-elsaid/bui-go/kit/widgets/number"
	"github.com/stretchr/testify/require"
)

func colorRig(t *testing.T) (*kit.Context, *kit.Node) {
	t.Helper()
	kit.SetScale(1)
	kit.MeasureReset()
	root := kit.NewColumn().BaseWidget()
	ctx := kit.NewContext(root)
	ctx.WinW, ctx.WinH = 400, 460
	ctx.Host = kit.HostFuncs{RequestFunc: func() {}}
	row := kit.NewRow().BaseWidget()
	sw := NewSwatch().BaseWidget()
	sw.Weight = 0
	sw.Color = [4]float32{1, 0, 0, 1}
	row.Add(sw)
	root.Add(row)
	ctx.Layout()

	return ctx, sw
}

func openPicker(t *testing.T, ctx *kit.Context, sw *kit.Node) *kit.Node {
	t.Helper()
	sw.Widget.(kit.Presser).Press(&kit.InputEvent{})
	require.Equal(t, 1, ctx.PopupCount())
	picker := ctx.Popup(0)
	require.NotNil(t, picker)
	require.Equal(t, sw, ctx.PopupOwner(0))

	return picker
}

func swatchRGB(n *kit.Node) [3]float32 {
	return [3]float32{n.Color[0], n.Color[1], n.Color[2]}
}

// enumSegmentOf reads a segment rect through the class's a11y item hook.
func enumSegmentOf(t *testing.T, n *kit.Node, i int) kit.Rect {
	t.Helper()
	var a kit.A11yNode
	require.True(t, n.Widget.(kit.AccessibleItems).A11yItem(i, &a))

	return kit.R(int(a.X), int(a.Y), int(a.W), int(a.H))
}

func TestPickerConstructionAndParts(t *testing.T) {
	sw := NewSwatch().BaseWidget()
	sw.Color = [4]float32{0.2, 0.4, 0.8, 0.5}
	picker := NewColorPicker(sw).BaseWidget()
	require.Equal(t, "picker", picker.Type())
	require.Len(t, picker.Kids, 9)

	p := colorPickerOf(picker)
	require.Equal(t, sw, p.swatch)
	require.False(t, p.square)
	require.True(t, kit.Is[*HSVCircle](p.area))
	require.True(t, kit.Is[*ValueStrip](p.strip))
	require.True(t, kit.Is[*menus.Enum](p.tabs))
	require.Equal(t, []string{"RGB", "HSV", "HSL"}, p.tabs.Items.V)
	require.InDelta(t, 1, p.tabs.Value, 0) // HSV
	require.Equal(t, "Hex", p.hex.Label)
	require.NotZero(t, p.dropper.Icon)
	require.Equal(t, "Sample a color from the window", p.dropper.Desc)

	for i := range 3 {
		require.True(t, kit.Is[*number.Slider](p.sl[i]))
		require.InDelta(t, 0.01, p.sl[i].Step, 0)
	}
	require.Equal(t, "A", p.alphaSl.Label)

	require.Same(t, p.area, PickerPart(picker, "area"))
	require.Same(t, p.strip, PickerPart(picker, "strip"))
	require.Same(t, p.tabs, PickerPart(picker, "tabs"))
	require.Same(t, p.sl[0], PickerPart(picker, "slider0"))
	require.Same(t, p.sl[2], PickerPart(picker, "slider2"))
	require.Same(t, p.sl[0], PickerPart(picker, "slider")) // atoi("") == 0
	require.Nil(t, PickerPart(picker, "slider3"))
	require.Nil(t, PickerPart(picker, "slider-1"))
	require.Same(t, p.alphaSl, PickerPart(picker, "alpha"))
	require.Same(t, p.hex, PickerPart(picker, "hex"))
	require.Same(t, p.dropper, PickerPart(picker, "dropper"))
	require.Nil(t, PickerPart(picker, "nope"))
	require.Nil(t, PickerPart(sw, "area"))
}

func TestPickerLayoutFlags(t *testing.T) {
	sw := NewSwatch().BaseWidget()
	picker := NewColorPicker(sw).BaseWidget()
	p := colorPickerOf(picker)
	require.NotZero(t, sw.Flags&kit.NFAlpha)
	w, h := kit.Natural(picker, testRD)
	kit.Arrange(picker, 0, 0, w, h, testRD)
	require.NotZero(t, p.alphaSl.Flags&kit.NFVisible)
	require.Greater(t, p.alphaSl.W, 0)
	alphaH := h

	// without NF_ALPHA the picker loses one row and hides the slider
	noAlpha := NewSwatch().BaseWidget()
	noAlpha.Flags &^= kit.NFAlpha
	plain := NewColorPicker(noAlpha).BaseWidget()
	w2, h2 := kit.Natural(plain, testRD)
	kit.Arrange(plain, 0, 0, w2, h2, testRD)
	require.Zero(t, colorPickerOf(plain).alphaSl.Flags&kit.NFVisible)
	require.Equal(t, kit.Unit(), alphaH-h2)

	// NF_SQUARE picks the square and hue strip
	square := NewSwatch().BaseWidget()
	square.Flags |= kit.NFSquare
	sq := NewColorPicker(square).BaseWidget()
	sp := colorPickerOf(sq)
	require.True(t, sp.square)
	require.True(t, kit.Is[*HSVSquare](sp.area))
	require.True(t, kit.Is[*HueStrip](sp.strip))
}

func TestColorConversions(t *testing.T) {
	cases := []struct {
		h, s, v          float32
		r, g, b          float32
		hOut, sOut, vOut float32
	}{
		{0, 1, 1, 1, 0, 0, 0, 1, 1},
		{1.0 / 3, 1, 1, 0, 1, 0, 1.0 / 3, 1, 1},
		{2.0 / 3, 1, 1, 0, 0, 1, 2.0 / 3, 1, 1},
		{0.5, 1, 1, 0, 1, 1, 0.5, 1, 1},
		{0, 0, 1, 1, 1, 1, 0, 0, 1},
		{0, 0, 0, 0, 0, 0, 0, 0, 0},
	}
	for _, c := range cases {
		r, g, b := hsvToRGB(c.h, c.s, c.v)
		require.InDelta(t, c.r, r, 1e-6, "hsv %v rgb", c.h)
		require.InDelta(t, c.g, g, 1e-6)
		require.InDelta(t, c.b, b, 1e-6)
		h, s, v := rgbToHSV(r, g, b)
		require.InDelta(t, c.hOut, h, 1e-5)
		require.InDelta(t, c.sOut, s, 1e-5)
		require.InDelta(t, c.vOut, v, 1e-5)
	}
	// a wrap: hue 1 renders as red
	require.Equal(t, hsvRGBA(0, 1), hsvRGBA(1, 1))
}

func TestPickerSetColorMapping(t *testing.T) {
	sw := NewSwatch().BaseWidget()
	sw.Color = [4]float32{1, 0, 0, 1}
	picker := NewColorPicker(sw).BaseWidget()
	p := colorPickerOf(picker)

	pickerSetHSV(picker, 1.0/3, 1, 1)
	require.InDelta(t, 1.0/3, p.hsv[0], 1e-6)
	require.InDelta(t, 0, sw.Color[0], 1e-5)
	require.InDelta(t, 1, sw.Color[1], 1e-5)
	require.InDelta(t, 0, sw.Color[2], 1e-5)
	require.InDelta(t, 1, sw.Color[3], 1e-5)

	// s and v clamp, the hue wraps only when drawing
	pickerSetHSV(picker, 0.25, 5, -2)
	require.InDelta(t, 0.25, p.hsv[0], 1e-6)
	require.InDelta(t, 1, p.hsv[1], 1e-6)
	require.InDelta(t, 0, p.hsv[2], 1e-6)

	// a gray keeps the hue
	pickerSetHSV(picker, 0.42, 0.8, 1)
	pickerSetRGB(picker, [3]float32{0.5, 0.5, 0.5})
	require.InDelta(t, 0.42, p.hsv[0], 1e-5)
	require.InDelta(t, 0, p.hsv[1], 1e-5)

	// black keeps the saturation
	pickerSetHSV(picker, 0.42, 0.7, 1)
	pickerSetRGB(picker, [3]float32{0, 0, 0})
	require.InDelta(t, 0.42, p.hsv[0], 1e-5)
	require.InDelta(t, 0.7, p.hsv[1], 1e-5)
	require.InDelta(t, 0, p.hsv[2], 1e-5)

	// alpha follows the alpha slider
	pickerSetRGB(picker, [3]float32{0.2, 0.4, 0.8})
	rgb := swatchRGB(sw)
	p.alphaSl.SetValue(0.25)
	require.InDelta(t, 0.25, p.alpha, 1e-6)
	require.InDelta(t, 0.25, sw.Color[3], 1e-6)
	require.Equal(t, rgb, swatchRGB(sw))
}

func TestPickerPartMapping(t *testing.T) {
	sw := NewSwatch().BaseWidget()
	sw.Color = [4]float32{1, 0, 0, 1}
	picker := NewColorPicker(sw).BaseWidget()
	p := colorPickerOf(picker)
	w, h := kit.Natural(picker, testRD)
	kit.Arrange(picker, 0, 0, w, h, testRD)

	// circle: the hue is the angle, red at the bottom, saturation the radius
	area := p.area
	cx, cy, r := circleGeom(area)
	partDrag(area, &kit.InputEvent{X: int(cx), Y: int(cy + r)})
	require.InDelta(t, 0, p.hsv[0], 0.02)
	require.InDelta(t, 1, p.hsv[1], 0.02)

	th := -math.Pi / 3 // hue 1/3
	partDrag(area, &kit.InputEvent{
		X: int(float32(cx) + r*float32(math.Sin(th))),
		Y: int(cy - r*float32(math.Cos(th))),
	})
	require.InDelta(t, 1.0/3, p.hsv[0], 0.02)
	require.InDelta(t, 1, p.hsv[1], 0.02)

	// the value strip: top is v=1, bottom v=0
	partDrag(p.strip, &kit.InputEvent{X: p.strip.X + p.strip.W/2, Y: p.strip.Y + 1})
	require.InDelta(t, 1, p.hsv[2], 0.02)
	partDrag(p.strip, &kit.InputEvent{X: p.strip.X + p.strip.W/2, Y: p.strip.Y + p.strip.H - 1})
	require.InDelta(t, 0, p.hsv[2], 0.02)

	// wheel over a part steps the value (Blender's 0.05 per notch)
	partDrag(p.strip, &kit.InputEvent{X: p.strip.X + 2, Y: p.strip.Y + p.strip.H/2})
	p.hsv[2] = 0.5
	partWheel(area, &kit.InputEvent{Delta: 2})
	require.InDelta(t, 0.6, p.hsv[2], 1e-5)
}

func TestPickerSquareMapping(t *testing.T) {
	sqSw := NewSwatch().BaseWidget()
	sqSw.Flags |= kit.NFSquare
	sqSw.Color = [4]float32{1, 0, 0, 1}
	sq := NewColorPicker(sqSw).BaseWidget()
	sp := colorPickerOf(sq)
	w, h := kit.Natural(sq, testRD)
	kit.Arrange(sq, 0, 0, w, h, testRD)
	a := sp.area
	partDrag(a, &kit.InputEvent{X: a.X + 1, Y: a.Y + 1})
	require.InDelta(t, 0, sp.hsv[1], 0.02)
	require.InDelta(t, 1, sp.hsv[2], 0.02)
	partDrag(a, &kit.InputEvent{X: a.X + a.W - 1, Y: a.Y + a.H - 1})
	require.InDelta(t, 1, sp.hsv[1], 0.02)
	require.InDelta(t, 0, sp.hsv[2], 0.02)

	// hue strip: x is the hue, clamped just below 1 at the right edge
	hue := sp.strip
	partDrag(hue, &kit.InputEvent{X: hue.X + hue.W/2, Y: hue.Y + 2})
	require.InDelta(t, 0.5, sp.hsv[0], 0.01)
	partDrag(hue, &kit.InputEvent{X: hue.X + hue.W + 20, Y: hue.Y + 2})
	require.InDelta(t, 0.9999, sp.hsv[0], 1e-6)
}

func TestPickerHexField(t *testing.T) {
	sw := NewSwatch().BaseWidget()
	sw.Color = [4]float32{0.1, 0.2, 0.3, 0.6}
	picker := NewColorPicker(sw).BaseWidget()
	p := colorPickerOf(picker)

	require.Equal(t, "#1A334D", p.hex.Text) // bk_iround(v*255)

	// a valid hex sets the color; the alpha stays the picker's
	p.hex.Text = "#00ff00"
	pickerHexChanged(p.hex, picker)
	require.Equal(t, [3]float32{0, 1, 0}, swatchRGB(sw))
	require.InDelta(t, 0.6, sw.Color[3], 1e-6)
	require.InDelta(t, 1.0/3, p.hsv[0], 1e-5)

	// an invalid one snaps the text back to the current color
	p.hex.Text = "#nope"
	pickerHexChanged(p.hex, picker)
	require.Equal(t, "#00FF00", p.hex.Text)
	require.Equal(t, [3]float32{0, 1, 0}, swatchRGB(sw))

	// ParseHex takes "#rrggbbaa" over its alpha argument
	c, ok := kit.ParseHex("#11223344", 0.5)
	require.True(t, ok)
	require.InDelta(t, 0x11/255.0, c[0], 1e-6)
	require.InDelta(t, 0x22/255.0, c[1], 1e-6)
	require.InDelta(t, 0x33/255.0, c[2], 1e-6)
	require.InDelta(t, 0x44/255.0, c[3], 1e-6)
	_, ok = kit.ParseHex("#12345", 0)
	require.False(t, ok)
}

func TestPickerHexEditByKeys(t *testing.T) {
	ctx, sw := colorRig(t)
	picker := openPicker(t, ctx, sw)
	p := colorPickerOf(picker)

	p.hex.Widget.(kit.Activator).Activate() // select all, as a click would afterwards
	require.Equal(t, p.hex, ctx.Focus)

	for _, ch := range "#0000ff" {
		ctx.Key(string(ch), string(ch), 0)
	}
	ctx.Key("", "Return", 0)
	require.Nil(t, ctx.Focus)
	require.InDelta(t, 0, sw.Color[0], 1e-6)
	require.InDelta(t, 0, sw.Color[1], 1e-6)
	require.InDelta(t, 1, sw.Color[2], 1e-6)
	require.Equal(t, "#0000FF", p.hex.Text)
}

func TestPickerTabsAndSliderDrag(t *testing.T) {
	ctx, sw := colorRig(t)
	picker := openPicker(t, ctx, sw)
	p := colorPickerOf(picker)

	// default HSV tabs read H/S/V
	require.Equal(t, []string{"H", "S", "V"},
		[]string{p.sl[0].Label, p.sl[1].Label, p.sl[2].Label})

	// click the RGB tab (the first segment)
	rgbSeg := enumSegmentOf(t, p.tabs, 0)
	ctx.Press(rgbSeg.Xmin+2, rgbSeg.Ymin+2, 0)
	ctx.Release(rgbSeg.Xmin+2, rgbSeg.Ymin+2, 0)
	require.InDelta(t, 0, p.tabs.Value, 0)
	require.Equal(t, []string{"R", "G", "B"},
		[]string{p.sl[0].Label, p.sl[1].Label, p.sl[2].Label})
	require.InDelta(t, 1, p.sl[0].Value, 1e-6) // red
	require.InDelta(t, 0, p.sl[1].Value, 1e-6)

	// drag G past the right edge: clamped to 1, the swatch turns yellow
	g := p.sl[1]
	y := g.Y + g.H/2
	ctx.Press(g.X+5, y, 0)
	ctx.Motion(g.X+g.W+30, y, 0)
	ctx.Release(g.X+g.W+30, y, 0)
	require.InDelta(t, 1, g.Value, 1e-6)
	require.InDelta(t, 1, sw.Color[0], 1e-5)
	require.InDelta(t, 1, sw.Color[1], 1e-5)
	require.InDelta(t, 0, sw.Color[2], 1e-5)

	// the HSV tab brings back the HSV labels and values
	hsvSeg := enumSegmentOf(t, p.tabs, 1)
	ctx.Press(hsvSeg.Xmin+2, hsvSeg.Ymin+2, 0)
	ctx.Release(hsvSeg.Xmin+2, hsvSeg.Ymin+2, 0)
	require.InDelta(t, 1, p.tabs.Value, 0)
	require.Equal(t, []string{"H", "S", "V"},
		[]string{p.sl[0].Label, p.sl[1].Label, p.sl[2].Label})
	require.InDelta(t, 1.0/6, p.sl[0].Value, 1e-6) // yellow hue 1/6
	require.InDelta(t, 1, p.sl[1].Value, 1e-6)

	// HSL tab: the labels switch too, and the values round trip
	hslSeg := enumSegmentOf(t, p.tabs, 2)
	ctx.Press(hslSeg.Xmin+2, hslSeg.Ymin+2, 0)
	ctx.Release(hslSeg.Xmin+2, hslSeg.Ymin+2, 0)
	require.InDelta(t, 2, p.tabs.Value, 0)
	require.Equal(t, []string{"H", "S", "L"},
		[]string{p.sl[0].Label, p.sl[1].Label, p.sl[2].Label})
	require.InDelta(t, 1.0/6, p.sl[0].Value, 1e-5) // yellow hue 1/6 in HSL
	require.InDelta(t, 1, p.sl[1].Value, 1e-6)
	require.InDelta(t, 0.5, p.sl[2].Value, 1e-6)
}

func TestPickerPopupOpenClose(t *testing.T) {
	ctx, sw := colorRig(t)
	picker := openPicker(t, ctx, sw)
	require.Equal(t, "picker", picker.Type())
	require.NotNil(t, PickerPart(picker, "area"))
	require.NotNil(t, PickerPart(picker, "alpha"))

	// an outside click closes it
	ctx.Press(2, 2, 0)
	ctx.Release(2, 2, 0)
	require.Zero(t, ctx.PopupCount())

	// Escape closes it too
	picker = openPicker(t, ctx, sw)
	ctx.Key("", "Escape", 0)
	require.Zero(t, ctx.PopupCount())
	_ = picker

	// the swatch's own press toggles (the owns-popup branch)
	picker = openPicker(t, ctx, sw)
	require.Equal(t, 1, len(ctx.Popups))
	sw.Widget.(kit.Presser).Press(&kit.InputEvent{})
	require.Zero(t, ctx.PopupCount())
	_ = picker
}

func TestEyedropperSamplesRaster(t *testing.T) {
	ctx, sw := colorRig(t)
	sw.Color = [4]float32{1, 0, 0, 1}
	picker := openPicker(t, ctx, sw)
	p := colorPickerOf(picker)

	r := gpu.NewRaster(120, 80)
	r.FillRect(10, 10, 1, 1, [4]float32{0.2, 0.4, 0.8, 1})
	ctx.Raster = r

	p.dropper.OnClick(p.dropper)
	require.NotNil(t, ctx.Modal)
	require.Equal(t, "eyedropper", ctx.Modal.Type())

	ctx.Press(10, 10, 0)
	require.Nil(t, ctx.Modal)
	require.InDelta(t, 0.2, sw.Color[0], 1e-5)
	require.InDelta(t, 0.4, sw.Color[1], 1e-5)
	require.InDelta(t, 0.8, sw.Color[2], 1e-5)
	require.InDelta(t, 1, p.alpha, 1e-6)

	// a point outside the raster ends the modal without changing the color
	p.dropper.OnClick(p.dropper)
	require.NotNil(t, ctx.Modal)
	before := sw.Color
	ctx.Press(200, 200, 0)
	require.Nil(t, ctx.Modal)
	require.Equal(t, before, sw.Color)
}

func pixNear(p uint32, c [4]uint8, d int) bool {
	r := int(p >> 16 & 0xff)
	g := int(p >> 8 & 0xff)
	b := int(p & 0xff)

	return kit.AbsInt(r-int(c[0])) <= d && kit.AbsInt(g-int(c[1])) <= d && kit.AbsInt(b-int(c[2])) <= d
}

func TestPickerCircleStripAndSliderPixels(t *testing.T) {
	ctx, sw := colorRig(t)
	picker := openPicker(t, ctx, sw)
	p := colorPickerOf(picker)
	// red at value 1/2, saturation 1: the wheel's center must stay white
	pickerSetHSV(picker, 0, 1, 0.5)

	r := gpu.NewRaster(ctx.WinW, ctx.WinH)
	ctx.Render(r, ctx.WinW, ctx.WinH, true)

	area := p.area
	cx, cy, rad := circleGeom(area)
	center := pixel(r, int(cx), int(cy))
	require.True(t, pixNear(center, [4]uint8{128, 128, 128}, 5),
		"wheel center is unsaturated at value 1/2, got %08x", center)

	// right of the wheel: hue 3/4 (blue-violet)
	right := pixel(r, int(cx+rad-8), int(cy))
	require.True(t, right>>16&0xff < right&0xff, "right side is blue, got %08x", right)
	require.True(t, right>>8&0xff < 80, "right side has little green, got %08x", right)

	// value strip: top at full value, bottom black
	strip := p.strip
	top := pixel(r, strip.X+3, strip.Y+3)
	require.True(t, pixNear(top, [4]uint8{255, 0, 0}, 8), "strip top is red, got %08x", top)
	bot := pixel(r, strip.X+3, strip.Y+strip.H-4)
	require.True(t, pixNear(bot, [4]uint8{0, 0, 0}, 8), "strip bottom is black, got %08x", bot)

	// HSV sliders: H=0, S=1, V=1/2, so S's track fills and H's does not
	hpx := pixel(r, p.sl[0].X+p.sl[0].W-4, p.sl[0].Y+p.sl[0].H/2)
	spx := pixel(r, p.sl[1].X+p.sl[1].W-4, p.sl[1].Y+p.sl[1].H/2)
	require.NotEqual(t, hpx, spx, "S at 1 fills the slider, H at 0 does not")
	require.NotZero(t, hpx)
	require.NotZero(t, spx)

	// the alpha slider is visible and draws a track
	require.NotZero(t, p.alphaSl.Flags&kit.NFVisible)
	apx := pixel(r, p.alphaSl.X+4, p.alphaSl.Y+p.alphaSl.H/2)
	require.NotZero(t, apx)
}

func TestPickerSquareAndHueStripPixels(t *testing.T) {
	ctx, sw := colorRig(t)
	sw.Flags |= kit.NFSquare
	picker := openPicker(t, ctx, sw)
	p := colorPickerOf(picker)
	require.True(t, kit.Is[*HSVSquare](p.area))
	pickerSetHSV(picker, 1.0/3, 0.5, 0.5)

	r := gpu.NewRaster(ctx.WinW, ctx.WinH)
	ctx.Render(r, ctx.WinW, ctx.WinH, true)

	a := p.area
	tl := pixel(r, a.X+2, a.Y+2)
	require.True(t, pixNear(tl, [4]uint8{255, 255, 255}, 12), "SV top-left white, got %08x", tl)
	tr := pixel(r, a.X+a.W-4, a.Y+3)
	require.True(t, pixNear(tr, [4]uint8{0, 255, 0}, 10), "SV top-right hue, got %08x", tr)
	br := pixel(r, a.X+a.W-4, a.Y+a.H-4)
	require.True(t, pixNear(br, [4]uint8{0, 0, 0}, 8), "SV bottom-right black, got %08x", br)
	bl := pixel(r, a.X+3, a.Y+a.H-4)
	require.True(t, pixNear(bl, [4]uint8{0, 0, 0}, 8), "SV bottom-left black, got %08x", bl)

	// hue strip at 5/6 is magenta; the cursor sits at 1/3 (green)
	hs := p.strip
	magenta := pixel(r, hs.X+hs.W*5/6, hs.Y+hs.H/2)
	require.True(t, pixNear(magenta, [4]uint8{255, 0, 255}, 12), "hue 5/6 magenta, got %08x", magenta)
}

func TestNormalColorKeepsSigns(t *testing.T) {
	n := coloreditors.NewNormal().BaseWidget()
	require.NotNil(t, n)
	kit.SetPropColor(n, "color", [4]float32{-0.5, 1.5, 0.25, 1})
	require.InDelta(t, -0.5, n.Color[0], 1e-6)
	require.InDelta(t, 1.5, n.Color[1], 1e-6)
}

var testRD = kit.NewRenderer()

func pixel(r *gpu.Raster, x, y int) uint32 {
	return r.Pixels()[y*r.Width()+x]
}
