// SPDX-License-Identifier: GPL-3.0-or-later

package colorpicker_test

import (
	"image"
	"testing"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/a11y"
	"github.com/emad-elsaid/rasm/colors"
	"github.com/emad-elsaid/rasm/gpu"
	"github.com/emad-elsaid/rasm/input"
	"github.com/emad-elsaid/rasm/internal/scalar"
	"github.com/emad-elsaid/rasm/widgets/colorpicker"
	"github.com/emad-elsaid/rasm/widgets/column"
	"github.com/emad-elsaid/rasm/widgets/enum"
	"github.com/emad-elsaid/rasm/widgets/flex"
	"github.com/emad-elsaid/rasm/widgets/row"
	"github.com/emad-elsaid/rasm/widgets/swatch"
	"github.com/stretchr/testify/require"
)

func colorRig(t *testing.T) (*rasm.Context, *swatch.Swatch) {
	t.Helper()

	root := rasm.Init(&column.Column{})
	ctx := rasm.NewContext(root)

	ctx.WinW, ctx.WinH = 400, 460
	ctx.Host = rasm.HostFuncs{RequestFunc: func() {}}

	controls := rasm.Init(&row.Row{})

	sw := rasm.Init(&swatch.Swatch{Color: colors.Color{1, 1, 1, 1}})

	sw.Color = [4]float32{1, 0, 0, 1}
	controls.Add(sw)
	controls.SetItem(sw, flex.Item{})
	root.Add(controls)
	ctx.Layout()

	return ctx, sw
}

func openPicker(t *testing.T, ctx *rasm.Context, sw *swatch.Swatch) *colorpicker.ColorPicker {
	t.Helper()
	sw.Press(&input.Event{})
	require.Equal(t, 1, ctx.Popups.Len())

	picker := rasm.As[*colorpicker.ColorPicker](ctx.Popups.At(0))
	require.NotNil(t, picker)
	require.Equal(t, sw.BaseWidget(), ctx.Popups.Owner(0))

	return picker
}

func swatchRGB(n *swatch.Swatch) [3]float32 {
	return [3]float32{n.Color[0], n.Color[1], n.Color[2]}
}

// enumSegmentOf reads a segment rect through the class's a11y item hook.
func enumSegmentOf(t *testing.T, n *enum.Enum, i int) image.Rectangle {
	t.Helper()

	var a a11y.Node

	require.True(t, n.A11yItem(i, &a))

	return rasm.Pixels(int(a.X), int(a.Y), int(a.W), int(a.H))
}

func TestNew(t *testing.T) {
	t.Run("PickerConstructionAndParts", func(t *testing.T) {
		sw := rasm.Init(&swatch.Swatch{Color: colors.Color{1, 1, 1, 1}})

		sw.Color = [4]float32{0.2, 0.4, 0.8, 0.5}

		p := colorpicker.New(sw)
		require.Equal(t, "colorpicker", p.Type())
		require.Equal(t, 9, p.ChildCount())

		require.Equal(t, "#3366CC", p.Hex.Text)
		require.NotNil(t, p.Circle)
		require.NotNil(t, p.ValueStrip)
		require.Nil(t, p.Square)
		require.Nil(t, p.HueStrip)
		require.Equal(t, []string{"RGB", "HSV", "HSL"}, p.Tabs.Items)

		require.InDelta(t, 1, p.Tabs.Value, 0) // HSV
		require.Equal(t, "Hex", p.Hex.Label)
		require.NotZero(t, p.Dropper.Icon)
		require.Equal(t, "Sample a color from the window", p.Dropper.TooltipText())

		for i := range 3 {
			require.InDelta(t, 0.01, p.Sliders[i].Step, 0)
		}

		require.Equal(t, "A", p.AlphaSlider.Label)

		parts := []rasm.Widget{
			p.Circle, p.ValueStrip, p.Tabs, p.Sliders[0], p.Sliders[1], p.Sliders[2], p.AlphaSlider, p.Hex, p.Dropper,
		}
		for i, part := range parts {
			require.Same(t, part.BaseWidget(), p.ChildBase(i))
		}
	})

	t.Run("PickerPopupOpenClose", func(t *testing.T) {
		ctx, sw := colorRig(t)
		picker := openPicker(t, ctx, sw)
		require.Equal(t, "colorpicker", picker.Type())
		require.NotNil(t, picker.Circle)
		require.NotNil(t, picker.AlphaSlider)

		// an outside click closes it
		ctx.Press(2, 2, 0)
		ctx.Release(2, 2, 0)
		require.Zero(t, ctx.Popups.Len())

		// Escape closes it too
		picker = openPicker(t, ctx, sw)
		ctx.Key("", "Escape", 0)
		require.Zero(t, ctx.Popups.Len())

		_ = picker

		// the swatch's own press toggles (the owns-popup branch)
		picker = openPicker(t, ctx, sw)
		require.Equal(t, 1, ctx.Popups.Len())
		sw.Press(&input.Event{})
		require.Zero(t, ctx.Popups.Len())

		_ = picker
	})
}

func TestColorPicker_SetRGB(t *testing.T) {
	sw := rasm.Init(&swatch.Swatch{Color: colors.Color{1, 0, 0, 1}})
	p := colorpicker.New(sw)
	p.Tabs.Reset()
	require.Equal(t, "R", p.Sliders[0].Label)
	require.InDelta(t, float64(1), p.Sliders[0].Value, 0)
}

func TestColorPicker_Arrange(t *testing.T) {
	rd := rasm.NewRenderer()

	rd.ViewScale = 1.25

	sw := rasm.Init(&swatch.Swatch{Color: colors.Color{1, 1, 1, 1}})
	p := colorpicker.New(sw)
	require.True(t, sw.AlphaEnabled())

	w, h := rasm.Natural(p, rd)
	rasm.Arrange(p, 0.25, 0.75, w, h, rd)
	require.True(t, p.AlphaSlider.Visible())
	require.Positive(t, p.AlphaSlider.W)
	require.InDelta(t, p.Sliders[2].LayoutRect.Ymax, p.AlphaSlider.LayoutRect.Ymin, 0.0001)
	require.InDelta(t, 0.25+rd.LayoutPad(), p.AlphaSlider.LayoutRect.Xmin, 0.0001)
	require.InDelta(t, rd.LayoutUnit(), p.AlphaSlider.LayoutRect.H(), 0.0001)

	alphaH := h

	// without alpha the picker loses one row and hides the slider
	noAlpha := rasm.Init(&swatch.Swatch{Color: colors.Color{1, 1, 1, 1}})
	noAlpha.SetAlpha(false)

	plain := colorpicker.New(noAlpha)
	w2, h2 := rasm.Natural(plain, rd)
	rasm.Arrange(plain, 0, 0, w2, h2, rd)
	require.False(t, plain.AlphaSlider.Visible())
	require.InDelta(t, rd.LayoutUnit(), alphaH-h2, 0.0001)

	// Square mode replaces the wheel and value strip.
	square := rasm.Init(&swatch.Swatch{Color: colors.Color{1, 1, 1, 1}})
	square.SetSquare(true)

	sp := colorpicker.New(square)
	require.NotNil(t, sp.Square)
	require.NotNil(t, sp.HueStrip)
	require.Nil(t, sp.Circle)
	require.Nil(t, sp.ValueStrip)
}

func TestColorPicker_SetHSV(t *testing.T) {
	t.Run("PickerSetColorMapping", func(t *testing.T) {
		sw := rasm.Init(&swatch.Swatch{Color: colors.Color{1, 1, 1, 1}})

		sw.Color = [4]float32{1, 0, 0, 1}

		p := colorpicker.New(sw)

		p.SetHSV(1.0/3, 1, 1)
		require.InDelta(t, 1.0/3, p.HSV()[0], 1e-6)
		require.InDelta(t, 0, sw.Color[0], 1e-5)
		require.InDelta(t, 1, sw.Color[1], 1e-5)
		require.InDelta(t, 0, sw.Color[2], 1e-5)
		require.InDelta(t, 1, sw.Color[3], 1e-5)

		// s and v clamp, the hue wraps only when drawing
		p.SetHSV(0.25, 5, -2)
		require.InDelta(t, 0.25, p.HSV()[0], 1e-6)
		require.InDelta(t, 1, p.HSV()[1], 1e-6)
		require.InDelta(t, 0, p.HSV()[2], 1e-6)

		// a gray keeps the hue
		p.SetHSV(0.42, 0.8, 1)

		p.Hex.Text = "#808080"
		p.Hex.BeforeChange()
		require.InDelta(t, 0.42, p.HSV()[0], 1e-5)
		require.InDelta(t, 0, p.HSV()[1], 1e-5)

		// black keeps the saturation
		p.SetHSV(0.42, 0.7, 1)

		p.Hex.Text = "#000000"
		p.Hex.BeforeChange()
		require.InDelta(t, 0.42, p.HSV()[0], 1e-5)
		require.InDelta(t, 0.7, p.HSV()[1], 1e-5)
		require.InDelta(t, 0, p.HSV()[2], 1e-5)

		// alpha follows the alpha slider
		p.Hex.Text = "#3366CC"
		p.Hex.BeforeChange()

		rgb := swatchRGB(sw)

		p.AlphaSlider.SetValue(0.25)
		require.InDelta(t, 0.25, p.AlphaSlider.Value, 1e-6)
		require.InDelta(t, 0.25, sw.Color[3], 1e-6)
		require.Equal(t, rgb, swatchRGB(sw))
	})

	t.Run("PickerSquareAndHueStripPixels", func(t *testing.T) {
		ctx, sw := colorRig(t)
		sw.SetSquare(true)

		p := openPicker(t, ctx, sw)
		require.NotNil(t, p.Square)
		p.SetHSV(1.0/3, 0.5, 0.5)

		r := gpu.NewRaster(ctx.WinW, ctx.WinH)
		_, drawErr := ctx.Render(r, ctx.WinW, ctx.WinH, true)
		require.NoError(t, drawErr)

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
	})
}

func TestColorPicker_HexChanged(t *testing.T) {
	t.Run("PickerHexField", func(t *testing.T) {
		sw := rasm.Init(&swatch.Swatch{Color: colors.Color{1, 1, 1, 1}})

		sw.Color = [4]float32{0.1, 0.2, 0.3, 0.6}

		p := colorpicker.New(sw)

		require.Equal(t, "#1A334D", p.Hex.Text) // Round the scaled value to the nearest byte.

		// a valid hex sets the color; the alpha stays the picker's
		p.Hex.Text = "#00ff00"
		p.Hex.BeforeChange()
		require.Equal(t, [3]float32{0, 1, 0}, swatchRGB(sw))
		require.InDelta(t, 0.6, sw.Color[3], 1e-6)
		require.InDelta(t, 1.0/3, p.HSV()[0], 1e-5)

		// an invalid one snaps the text back to the current color
		p.Hex.Text = "#nope"
		p.Hex.BeforeChange()
		require.Equal(t, "#00FF00", p.Hex.Text)
		require.Equal(t, [3]float32{0, 1, 0}, swatchRGB(sw))

		// ParseHex takes "#rrggbbaa" over its alpha argument
		c, ok := colors.ParseHex("#11223344", 0.5)
		require.True(t, ok)
		require.InDelta(t, 0x11/255.0, c[0], 1e-6)
		require.InDelta(t, 0x22/255.0, c[1], 1e-6)
		require.InDelta(t, 0x33/255.0, c[2], 1e-6)
		require.InDelta(t, 0x44/255.0, c[3], 1e-6)

		_, ok = colors.ParseHex("#12345", 0)
		require.False(t, ok)
	})

	t.Run("PickerHexEditByKeys", func(t *testing.T) {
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
	})
}

func TestColorPicker_HSV(t *testing.T) {
	t.Run("PickerTabsAndSliderDrag", func(t *testing.T) {
		ctx, sw := colorRig(t)
		p := openPicker(t, ctx, sw)

		// default HSV tabs read H/S/V
		require.Equal(t, []string{"H", "S", "V"},
			[]string{p.Sliders[0].Label, p.Sliders[1].Label, p.Sliders[2].Label})

		// click the RGB tab (the first segment)
		rgbSeg := enumSegmentOf(t, p.Tabs, 0)
		ctx.Press(rgbSeg.Min.X+2, rgbSeg.Min.Y+2, 0)
		ctx.Release(rgbSeg.Min.X+2, rgbSeg.Min.Y+2, 0)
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
		ctx.Press(hsvSeg.Min.X+2, hsvSeg.Min.Y+2, 0)
		ctx.Release(hsvSeg.Min.X+2, hsvSeg.Min.Y+2, 0)
		require.InDelta(t, 1, p.Tabs.Value, 0)
		require.Equal(t, []string{"H", "S", "V"},
			[]string{p.Sliders[0].Label, p.Sliders[1].Label, p.Sliders[2].Label})
		require.InDelta(t, 1.0/6, p.Sliders[0].Value, 1e-6) // yellow hue 1/6
		require.InDelta(t, 1, p.Sliders[1].Value, 1e-6)

		// HSL tab: the labels switch too, and the values round trip
		hslSeg := enumSegmentOf(t, p.Tabs, 2)
		ctx.Press(hslSeg.Min.X+2, hslSeg.Min.Y+2, 0)
		ctx.Release(hslSeg.Min.X+2, hslSeg.Min.Y+2, 0)
		require.InDelta(t, 2, p.Tabs.Value, 0)
		require.Equal(t, []string{"H", "S", "L"},
			[]string{p.Sliders[0].Label, p.Sliders[1].Label, p.Sliders[2].Label})
		require.InDelta(t, 1.0/6, p.Sliders[0].Value, 1e-5) // yellow hue 1/6 in HSL
		require.InDelta(t, 1, p.Sliders[1].Value, 1e-6)
		require.InDelta(t, 0.5, p.Sliders[2].Value, 1e-6)
	})

	t.Run("PickerCircleStripAndSliderPixels", func(t *testing.T) {
		ctx, sw := colorRig(t)
		p := openPicker(t, ctx, sw)
		// red at value 1/2, saturation 1: the wheel's center must stay white
		p.SetHSV(0, 1, 0.5)

		r := gpu.NewRaster(ctx.WinW, ctx.WinH)
		_, drawErr := ctx.Render(r, ctx.WinW, ctx.WinH, true)
		require.NoError(t, drawErr)

		area := p.Circle
		cx, cy, rad := float32(area.X+area.W/2), float32(area.Y+area.H/2), float32(area.W/2-1)
		center := pixel(r, int(cx), int(cy))
		require.True(t, pixNear(center, [4]uint8{128, 128, 128}, 5),
			"wheel center is unsaturated at value 1/2, got %08x", center)

		// right of the wheel: hue 3/4 (blue-violet)
		right := pixel(r, int(cx+rad-8), int(cy))
		require.Less(t, right>>16&0xff, right&0xff, "right side is blue, got %08x", right)
		require.Less(t, right>>8&0xff, uint32(80), "right side has little green, got %08x", right)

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
	})
}

func TestColorPicker_Sample(t *testing.T) {
	t.Run("Last sink frame", func(t *testing.T) {
		ctx, sw := colorRig(t)
		defer ctx.Free()

		p := openPicker(t, ctx, sw)
		r := gpu.NewRaster(ctx.WinW, ctx.WinH)
		target := gpu.NewRaster(ctx.WinW, ctx.WinH)
		r.AttachSink(gpu.NewSoftwareBackend(target).Sink())

		_, drawErr := ctx.Render(r, ctx.WinW, ctx.WinH, true)
		require.NoError(t, drawErr)

		d := p.Dropper
		x, y := d.X+d.W/2, d.Y+d.H/2
		ctx.Press(x, y, 0)
		ctx.Release(x, y, 0)
		require.NotNil(t, ctx.Modal)

		p.SetHSV(1.0/3, 1, 1)

		strip := p.ValueStrip
		ctx.Press(strip.X+3, strip.Y+strip.H/2, 0)
		require.Nil(t, ctx.Modal)
		require.InDelta(t, 0.5, sw.Color[0], 0.03)
		require.Zero(t, sw.Color[1])
		require.Zero(t, sw.Color[2])
	})

	ctx, sw := colorRig(t)

	sw.Color = [4]float32{1, 0, 0, 1}

	p := openPicker(t, ctx, sw)

	r := gpu.NewRaster(120, 80)
	_, drawErr := ctx.Render(r, 120, 80, true)
	require.NoError(t, drawErr)
	r.FillRect(10, 10, 1, 1, [4]float32{0.2, 0.4, 0.8, 1})

	p.Dropper.OnClick()
	require.NotNil(t, ctx.Modal)
	require.Equal(t, "eyedropper", ctx.Modal.Type())

	ctx.Press(10, 10, 0)
	require.Nil(t, ctx.Modal)
	require.InDelta(t, 0.2, sw.Color[0], 1e-5)
	require.InDelta(t, 0.4, sw.Color[1], 1e-5)
	require.InDelta(t, 0.8, sw.Color[2], 1e-5)
	require.InDelta(t, 1, p.AlphaSlider.Value, 1e-6)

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

	return scalar.AbsInt(r-int(c[0])) <= d && scalar.AbsInt(g-int(c[1])) <= d && scalar.AbsInt(b-int(c[2])) <= d
}

func pixel(r *gpu.Raster, x, y int) uint32 {
	return r.Pixels()[y*r.Width()+x]
}
