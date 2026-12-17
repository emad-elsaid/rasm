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
	"github.com/stretchr/testify/require"
)

func colorRig(t *testing.T) (*kit.Context, *Swatch) {
	t.Helper()
	kit.SetScale(1)
	kit.MeasureReset()
	root := kit.NewColumn()
	ctx := kit.NewContext(root)
	ctx.WinW, ctx.WinH = 400, 460
	ctx.Host = kit.HostFuncs{RequestFunc: func() {}}
	row := kit.NewRow()
	sw := NewSwatch()
	sw.Weight = 0
	sw.Color = [4]float32{1, 0, 0, 1}
	row.Add(sw)
	root.Add(row)
	ctx.Layout()

	return ctx, sw
}

func openPicker(t *testing.T, ctx *kit.Context, sw *Swatch) *ColorPicker {
	t.Helper()
	sw.Press(&kit.InputEvent{})
	require.Equal(t, 1, ctx.PopupCount())
	picker := kit.As[*ColorPicker](ctx.Popup(0))
	require.NotNil(t, picker)
	require.Equal(t, sw.BaseWidget(), ctx.PopupOwner(0))

	return picker
}

func swatchRGB(n *Swatch) [3]float32 {
	return [3]float32{n.Color[0], n.Color[1], n.Color[2]}
}

// enumSegmentOf reads a segment rect through the class's a11y item hook.
func enumSegmentOf(t *testing.T, n *menus.Enum, i int) kit.Rect {
	t.Helper()
	var a kit.A11yNode
	require.True(t, n.A11yItem(i, &a))

	return kit.R(int(a.X), int(a.Y), int(a.W), int(a.H))
}

func TestPickerConstructionAndParts(t *testing.T) {
	sw := NewSwatch()
	sw.Color = [4]float32{0.2, 0.4, 0.8, 0.5}
	p := NewColorPicker(sw)
	require.Equal(t, "picker", p.Type())
	require.Len(t, p.Kids, 9)

	require.Same(t, sw, p.swatch)
	require.NotNil(t, p.Circle)
	require.NotNil(t, p.ValueStrip)
	require.Nil(t, p.Square)
	require.Nil(t, p.HueStrip)
	require.Equal(t, []string{"RGB", "HSV", "HSL"}, p.Tabs.Items)
	require.InDelta(t, 1, p.Tabs.Value, 0) // HSV
	require.Equal(t, "Hex", p.Hex.Label)
	require.NotZero(t, p.Dropper.Icon)
	require.Equal(t, "Sample a color from the window", p.Dropper.Desc)

	for i := range 3 {
		require.InDelta(t, 0.01, p.Sliders[i].Step, 0)
	}
	require.Equal(t, "A", p.AlphaSlider.Label)

	parts := []kit.Widget{
		p.Circle, p.ValueStrip, p.Tabs, p.Sliders[0], p.Sliders[1], p.Sliders[2], p.AlphaSlider, p.Hex, p.Dropper,
	}
	for i, part := range parts {
		require.Same(t, part.BaseWidget(), p.Kids[i])
	}
}

func TestPickerLayoutFlags(t *testing.T) {
	sw := NewSwatch()
	p := NewColorPicker(sw)
	require.True(t, sw.Alpha)
	w, h := kit.Natural(p, testRD)
	kit.Arrange(p, 0, 0, w, h, testRD)
	require.True(t, p.AlphaSlider.Visible())
	require.Greater(t, p.AlphaSlider.W, 0)
	alphaH := h

	// without alpha the picker loses one row and hides the slider
	noAlpha := NewSwatch()
	noAlpha.SetAlpha(false)
	plain := NewColorPicker(noAlpha)
	w2, h2 := kit.Natural(plain, testRD)
	kit.Arrange(plain, 0, 0, w2, h2, testRD)
	require.False(t, plain.AlphaSlider.Visible())
	require.Equal(t, kit.Unit(), alphaH-h2)

	// Square mode replaces the wheel and value strip.
	square := NewSwatch()
	square.SetSquare(true)
	sp := NewColorPicker(square)
	require.NotNil(t, sp.Square)
	require.NotNil(t, sp.HueStrip)
	require.Nil(t, sp.Circle)
	require.Nil(t, sp.ValueStrip)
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
	sw := NewSwatch()
	sw.Color = [4]float32{1, 0, 0, 1}
	p := NewColorPicker(sw)

	p.setHSV(1.0/3, 1, 1)
	require.InDelta(t, 1.0/3, p.hsv[0], 1e-6)
	require.InDelta(t, 0, sw.Color[0], 1e-5)
	require.InDelta(t, 1, sw.Color[1], 1e-5)
	require.InDelta(t, 0, sw.Color[2], 1e-5)
	require.InDelta(t, 1, sw.Color[3], 1e-5)

	// s and v clamp, the hue wraps only when drawing
	p.setHSV(0.25, 5, -2)
	require.InDelta(t, 0.25, p.hsv[0], 1e-6)
	require.InDelta(t, 1, p.hsv[1], 1e-6)
	require.InDelta(t, 0, p.hsv[2], 1e-6)

	// a gray keeps the hue
	p.setHSV(0.42, 0.8, 1)
	p.setRGB([3]float32{0.5, 0.5, 0.5})
	require.InDelta(t, 0.42, p.hsv[0], 1e-5)
	require.InDelta(t, 0, p.hsv[1], 1e-5)

	// black keeps the saturation
	p.setHSV(0.42, 0.7, 1)
	p.setRGB([3]float32{0, 0, 0})
	require.InDelta(t, 0.42, p.hsv[0], 1e-5)
	require.InDelta(t, 0.7, p.hsv[1], 1e-5)
	require.InDelta(t, 0, p.hsv[2], 1e-5)

	// alpha follows the alpha slider
	p.setRGB([3]float32{0.2, 0.4, 0.8})
	rgb := swatchRGB(sw)
	p.AlphaSlider.SetValue(0.25)
	require.InDelta(t, 0.25, p.alpha, 1e-6)
	require.InDelta(t, 0.25, sw.Color[3], 1e-6)
	require.Equal(t, rgb, swatchRGB(sw))
}

func TestPickerWheelMapping(t *testing.T) {
	sw := NewSwatch()
	sw.Color = [4]float32{1, 0, 0, 1}
	p := NewColorPicker(sw)
	w, h := kit.Natural(p, testRD)
	kit.Arrange(p, 0, 0, w, h, testRD)

	// circle: the hue is the angle, red at the bottom, saturation the radius
	area := p.Circle
	cx, cy, r := circleGeom(area)
	area.Drag(&kit.InputEvent{X: int(cx), Y: int(cy + r)})
	require.InDelta(t, 0, p.hsv[0], 0.02)
	require.InDelta(t, 1, p.hsv[1], 0.02)

	th := -math.Pi / 3 // hue 1/3
	area.Drag(&kit.InputEvent{
		X: int(float32(cx) + r*float32(math.Sin(th))),
		Y: int(cy - r*float32(math.Cos(th))),
	})
	require.InDelta(t, 1.0/3, p.hsv[0], 0.02)
	require.InDelta(t, 1, p.hsv[1], 0.02)

	// the value strip: top is v=1, bottom v=0
	strip := p.ValueStrip
	strip.Drag(&kit.InputEvent{X: strip.X + strip.W/2, Y: strip.Y + 1})
	require.InDelta(t, 1, p.hsv[2], 0.02)
	strip.Drag(&kit.InputEvent{X: strip.X + strip.W/2, Y: strip.Y + strip.H - 1})
	require.InDelta(t, 0, p.hsv[2], 0.02)

	// wheel over a part steps the value (Blender's 0.05 per notch)
	strip.Drag(&kit.InputEvent{X: strip.X + 2, Y: strip.Y + strip.H/2})
	p.hsv[2] = 0.5
	area.Wheel(&kit.InputEvent{Delta: 2})
	require.InDelta(t, 0.6, p.hsv[2], 1e-5)
}

func TestPickerSquareMapping(t *testing.T) {
	sqSw := NewSwatch()
	sqSw.SetSquare(true)
	sqSw.Color = [4]float32{1, 0, 0, 1}
	sp := NewColorPicker(sqSw)
	w, h := kit.Natural(sp, testRD)
	kit.Arrange(sp, 0, 0, w, h, testRD)
	a := sp.Square
	a.Drag(&kit.InputEvent{X: a.X + 1, Y: a.Y + 1})
	require.InDelta(t, 0, sp.hsv[1], 0.02)
	require.InDelta(t, 1, sp.hsv[2], 0.02)
	a.Drag(&kit.InputEvent{X: a.X + a.W - 1, Y: a.Y + a.H - 1})
	require.InDelta(t, 1, sp.hsv[1], 0.02)
	require.InDelta(t, 0, sp.hsv[2], 0.02)

	// hue strip: x is the hue, clamped just below 1 at the right edge
	hue := sp.HueStrip
	hue.Drag(&kit.InputEvent{X: hue.X + hue.W/2, Y: hue.Y + 2})
	require.InDelta(t, 0.5, sp.hsv[0], 0.01)
	hue.Drag(&kit.InputEvent{X: hue.X + hue.W + 20, Y: hue.Y + 2})
	require.InDelta(t, 0.9999, sp.hsv[0], 1e-6)
}

func TestPickerHexField(t *testing.T) {
	sw := NewSwatch()
	sw.Color = [4]float32{0.1, 0.2, 0.3, 0.6}
	p := NewColorPicker(sw)

	require.Equal(t, "#1A334D", p.Hex.Text) // bk_iround(v*255)

	// a valid hex sets the color; the alpha stays the picker's
	p.Hex.Text = "#00ff00"
	p.hexChanged()
	require.Equal(t, [3]float32{0, 1, 0}, swatchRGB(sw))
	require.InDelta(t, 0.6, sw.Color[3], 1e-6)
	require.InDelta(t, 1.0/3, p.hsv[0], 1e-5)

	// an invalid one snaps the text back to the current color
	p.Hex.Text = "#nope"
	p.hexChanged()
	require.Equal(t, "#00FF00", p.Hex.Text)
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
	p := openPicker(t, ctx, sw)

	p.Hex.Activate() // select all, as a click would afterwards
	require.Same(t, &p.Hex.Base, ctx.Focus)

	for _, ch := range "#0000ff" {
		ctx.Key(string(ch), string(ch), 0)
	}
	ctx.Key("", "Return", 0)
	require.Nil(t, ctx.Focus)
	require.InDelta(t, 0, sw.Color[0], 1e-6)
	require.InDelta(t, 0, sw.Color[1], 1e-6)
	require.InDelta(t, 1, sw.Color[2], 1e-6)
	require.Equal(t, "#0000FF", p.Hex.Text)
}

func TestPickerTabsAndSliderDrag(t *testing.T) {
	ctx, sw := colorRig(t)
	p := openPicker(t, ctx, sw)

	// default HSV tabs read H/S/V
	require.Equal(t, []string{"H", "S", "V"},
		[]string{p.Sliders[0].Label, p.Sliders[1].Label, p.Sliders[2].Label})

	// click the RGB tab (the first segment)
	rgbSeg := enumSegmentOf(t, p.Tabs, 0)
	ctx.Press(rgbSeg.Xmin+2, rgbSeg.Ymin+2, 0)
	ctx.Release(rgbSeg.Xmin+2, rgbSeg.Ymin+2, 0)
	require.InDelta(t, 0, p.Tabs.Value, 0)
	require.Equal(t, []string{"R", "G", "B"},
		[]string{p.Sliders[0].Label, p.Sliders[1].Label, p.Sliders[2].Label})
	require.InDelta(t, 1, p.Sliders[0].Value, 1e-6) // red
	require.InDelta(t, 0, p.Sliders[1].Value, 1e-6)

	// drag G past the right edge: clamped to 1, the swatch turns yellow
	g := p.Sliders[1]
	y := g.Y + g.H/2
	ctx.Press(g.X+5, y, 0)
	ctx.Motion(g.X+g.W+30, y, 0)
	ctx.Release(g.X+g.W+30, y, 0)
	require.InDelta(t, 1, g.Value, 1e-6)
	require.InDelta(t, 1, sw.Color[0], 1e-5)
	require.InDelta(t, 1, sw.Color[1], 1e-5)
	require.InDelta(t, 0, sw.Color[2], 1e-5)

	// the HSV tab brings back the HSV labels and values
	hsvSeg := enumSegmentOf(t, p.Tabs, 1)
	ctx.Press(hsvSeg.Xmin+2, hsvSeg.Ymin+2, 0)
	ctx.Release(hsvSeg.Xmin+2, hsvSeg.Ymin+2, 0)
	require.InDelta(t, 1, p.Tabs.Value, 0)
	require.Equal(t, []string{"H", "S", "V"},
		[]string{p.Sliders[0].Label, p.Sliders[1].Label, p.Sliders[2].Label})
	require.InDelta(t, 1.0/6, p.Sliders[0].Value, 1e-6) // yellow hue 1/6
	require.InDelta(t, 1, p.Sliders[1].Value, 1e-6)

	// HSL tab: the labels switch too, and the values round trip
	hslSeg := enumSegmentOf(t, p.Tabs, 2)
	ctx.Press(hslSeg.Xmin+2, hslSeg.Ymin+2, 0)
	ctx.Release(hslSeg.Xmin+2, hslSeg.Ymin+2, 0)
	require.InDelta(t, 2, p.Tabs.Value, 0)
	require.Equal(t, []string{"H", "S", "L"},
		[]string{p.Sliders[0].Label, p.Sliders[1].Label, p.Sliders[2].Label})
	require.InDelta(t, 1.0/6, p.Sliders[0].Value, 1e-5) // yellow hue 1/6 in HSL
	require.InDelta(t, 1, p.Sliders[1].Value, 1e-6)
	require.InDelta(t, 0.5, p.Sliders[2].Value, 1e-6)
}

func TestPickerPopupOpenClose(t *testing.T) {
	ctx, sw := colorRig(t)
	picker := openPicker(t, ctx, sw)
	require.Equal(t, "picker", picker.Type())
	require.NotNil(t, picker.Circle)
	require.NotNil(t, picker.AlphaSlider)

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
	sw.Press(&kit.InputEvent{})
	require.Zero(t, ctx.PopupCount())
	_ = picker
}

func TestEyedropperSamplesRaster(t *testing.T) {
	ctx, sw := colorRig(t)
	sw.Color = [4]float32{1, 0, 0, 1}
	p := openPicker(t, ctx, sw)

	r := gpu.NewRaster(120, 80)
	r.FillRect(10, 10, 1, 1, [4]float32{0.2, 0.4, 0.8, 1})
	ctx.Raster = r

	p.Dropper.OnClick()
	require.NotNil(t, ctx.Modal)
	require.Equal(t, "eyedropper", ctx.Modal.Type())

	ctx.Press(10, 10, 0)
	require.Nil(t, ctx.Modal)
	require.InDelta(t, 0.2, sw.Color[0], 1e-5)
	require.InDelta(t, 0.4, sw.Color[1], 1e-5)
	require.InDelta(t, 0.8, sw.Color[2], 1e-5)
	require.InDelta(t, 1, p.alpha, 1e-6)

	// a point outside the raster ends the modal without changing the color
	p.Dropper.OnClick()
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
	p := openPicker(t, ctx, sw)
	// red at value 1/2, saturation 1: the wheel's center must stay white
	p.setHSV(0, 1, 0.5)

	r := gpu.NewRaster(ctx.WinW, ctx.WinH)
	ctx.Render(r, ctx.WinW, ctx.WinH, true)

	area := p.Circle
	cx, cy, rad := circleGeom(area)
	center := pixel(r, int(cx), int(cy))
	require.True(t, pixNear(center, [4]uint8{128, 128, 128}, 5),
		"wheel center is unsaturated at value 1/2, got %08x", center)

	// right of the wheel: hue 3/4 (blue-violet)
	right := pixel(r, int(cx+rad-8), int(cy))
	require.True(t, right>>16&0xff < right&0xff, "right side is blue, got %08x", right)
	require.True(t, right>>8&0xff < 80, "right side has little green, got %08x", right)

	// value strip: top at full value, bottom black
	strip := p.ValueStrip
	top := pixel(r, strip.X+3, strip.Y+3)
	require.True(t, pixNear(top, [4]uint8{255, 0, 0}, 8), "strip top is red, got %08x", top)
	bot := pixel(r, strip.X+3, strip.Y+strip.H-4)
	require.True(t, pixNear(bot, [4]uint8{0, 0, 0}, 8), "strip bottom is black, got %08x", bot)

	// HSV sliders: H=0, S=1, V=1/2, so S's track fills and H's does not
	hpx := pixel(r, p.Sliders[0].X+p.Sliders[0].W-4, p.Sliders[0].Y+p.Sliders[0].H/2)
	spx := pixel(r, p.Sliders[1].X+p.Sliders[1].W-4, p.Sliders[1].Y+p.Sliders[1].H/2)
	require.NotEqual(t, hpx, spx, "S at 1 fills the slider, H at 0 does not")
	require.NotZero(t, hpx)
	require.NotZero(t, spx)

	// the alpha slider is visible and draws a track
	require.True(t, p.AlphaSlider.Visible())
	apx := pixel(r, p.AlphaSlider.X+4, p.AlphaSlider.Y+p.AlphaSlider.H/2)
	require.NotZero(t, apx)
}

func TestPickerSquareAndHueStripPixels(t *testing.T) {
	ctx, sw := colorRig(t)
	sw.SetSquare(true)
	p := openPicker(t, ctx, sw)
	require.NotNil(t, p.Square)
	p.setHSV(1.0/3, 0.5, 0.5)

	r := gpu.NewRaster(ctx.WinW, ctx.WinH)
	ctx.Render(r, ctx.WinW, ctx.WinH, true)

	a := p.Square
	tl := pixel(r, a.X+2, a.Y+2)
	require.True(t, pixNear(tl, [4]uint8{255, 255, 255}, 12), "SV top-left white, got %08x", tl)
	tr := pixel(r, a.X+a.W-4, a.Y+3)
	require.True(t, pixNear(tr, [4]uint8{0, 255, 0}, 10), "SV top-right hue, got %08x", tr)
	br := pixel(r, a.X+a.W-4, a.Y+a.H-4)
	require.True(t, pixNear(br, [4]uint8{0, 0, 0}, 8), "SV bottom-right black, got %08x", br)
	bl := pixel(r, a.X+3, a.Y+a.H-4)
	require.True(t, pixNear(bl, [4]uint8{0, 0, 0}, 8), "SV bottom-left black, got %08x", bl)

	// hue strip at 5/6 is magenta; the cursor sits at 1/3 (green)
	hs := p.HueStrip
	magenta := pixel(r, hs.X+hs.W*5/6, hs.Y+hs.H/2)
	require.True(t, pixNear(magenta, [4]uint8{255, 0, 255}, 12), "hue 5/6 magenta, got %08x", magenta)
}

func TestNormalColorKeepsSigns(t *testing.T) {
	n := coloreditors.NewNormal()
	require.NotNil(t, n)
	n.SetColor([4]float32{-0.5, 1.5, 0.25, 1})
	require.InDelta(t, -0.5, n.Color[0], 1e-6)
	require.InDelta(t, 1.5, n.Color[1], 1e-6)
}

var testRD = kit.NewRenderer()

func pixel(r *gpu.Raster, x, y int) uint32 {
	return r.Pixels()[y*r.Width()+x]
}
