// Tests for the swatch widget.
// SPDX-License-Identifier: GPL-3.0-or-later
package colorpicker

import (
	"testing"

	"github.com/emad-elsaid/bui-go/gpu"
	"github.com/emad-elsaid/bui-go/kit"
	"github.com/stretchr/testify/require"
)

func drawRig(w, h int) *gpu.Raster {
	r := gpu.NewRaster(w, h)
	testRD.BeginFrame(r, w, h)
	testRD.ClipReset(w, h)

	return r
}

func swatchRig(t *testing.T) (*kit.Context, *kit.Node) {
	t.Helper()
	root := kit.NewColumn().BaseWidget()
	ctx := kit.NewContext(root)
	ctx.WinW, ctx.WinH = 320, 200
	root.X, root.Y, root.W, root.H = 0, 0, 320, 200

	return ctx, root
}

func TestSwatchMeasureAndHex(t *testing.T) {
	sw := NewSwatch().BaseWidget()
	require.Equal(t, [4]float32{1, 1, 1, 1}, sw.Color)
	require.NotZero(t, sw.Flags&kit.NFAlpha)

	w, h := kit.Natural(sw, testRD)
	require.Equal(t, 3*kit.Unit(), w)
	require.Equal(t, kit.Unit(), h)
	sw.Label = "Color"
	w, _ = sw.Widget.(*Swatch).Measure(testRD)
	require.Equal(t, int(testRD.TextWidth("Color", false))+2*kit.Pad()+3*kit.Unit(), w)

	s, ok := sw.Widget.(*Swatch).ToText()
	require.True(t, ok)
	require.Equal(t, "#ffffffff", s)

	c, ok := kit.ParseHex("#ff8000", 0.5)
	require.True(t, ok)
	require.InDelta(t, 1, c[0], 1e-6)
	require.InDelta(t, 128.0/255, c[1], 1e-6)
	require.InDelta(t, 0, c[2], 1e-6)
	require.InDelta(t, 128.0/255, c[3], 1e-6)
	_, ok = kit.ParseHex("#ff80", 1)
	require.False(t, ok)
	_, ok = kit.ParseHex("#zzzzzz", 1)
	require.False(t, ok)
	_, ok = kit.ParseHex("  #00ff00ff", 1)
	require.True(t, ok)

	require.True(t, sw.Widget.(*Swatch).FromText("#ff8000"))
	require.InDelta(t, 1, sw.Color[0], 1e-6)
	require.InDelta(t, 128.0/255, sw.Color[1], 1e-6)
	require.InDelta(t, 1, sw.Color[3], 1e-6)
}

func TestSwatchAlphaPreview(t *testing.T) {
	sw := NewSwatch().BaseWidget()
	r := drawRig(96, 20)
	sw.Color = [4]float32{1, 0, 0, 1}
	sw.Label = ""
	sw.X, sw.Y, sw.W, sw.H = 0, 0, 96, 20
	sw.Widget.(*Swatch).Draw(testRD)
	px := pixel(r, 48, 10)
	require.Greater(t, (px>>16)&0xFF, uint32(240), "red channel")
	require.Less(t, (px>>8)&0xFF, uint32(20), "green channel")

	// half alpha: the right half shows the checker through the color
	r = drawRig(96, 20)
	sw.Color = [4]float32{1, 0, 0, 0.5}
	sw.Widget.(*Swatch).Draw(testRD)
	dark := pixel(r, 52, 4)
	light := pixel(r, 60, 4)
	require.NotEqual(t, dark, light, "alpha checker cells differ")
	require.Greater(t, (light>>8)&0xFF, (dark>>8)&0xFF)
}

func TestSwatchPressOpensTheColorPicker(t *testing.T) {
	ctx, root := swatchRig(t)
	sw := NewSwatch().BaseWidget()
	root.Add(sw)
	ctx.Layout()
	require.Equal(t, 1, sw.Widget.(*Swatch).Press(&kit.InputEvent{}))
	require.Equal(t, 1, ctx.PopupCount())
	require.Equal(t, "picker", ctx.Popup(0).Type())
	require.Same(t, sw, ctx.PopupOwner(0))
	require.NotNil(t, PickerPart(ctx.Popup(0), "area"))
}

func TestSwatchPressWithoutContext(t *testing.T) {
	sw := NewSwatch().BaseWidget()
	require.Equal(t, 1, sw.Widget.(*Swatch).Press(&kit.InputEvent{}))
}

func TestSwatchUsesOwnPickerOpener(t *testing.T) {
	ctx, root := swatchRig(t)
	widget := NewSwatch()
	sw := widget.BaseWidget()
	root.Add(sw)
	called := false
	widget.ColorPickerOpener = func(owner *kit.Node) *kit.Node {
		require.Same(t, sw, owner)
		called = true

		return nil
	}
	require.Equal(t, 1, sw.Widget.(*Swatch).Press(&kit.InputEvent{}))
	require.True(t, called)
	require.Zero(t, ctx.PopupCount())
	var custom *kit.Node
	widget.ColorPickerOpener = func(owner *kit.Node) *kit.Node {
		custom = NewColorPicker(owner).BaseWidget()

		return custom
	}
	require.Equal(t, 1, sw.Widget.(*Swatch).Press(&kit.InputEvent{}))
	require.Equal(t, 1, ctx.PopupCount())
	require.Same(t, custom, ctx.Popup(0))
	require.Same(t, sw, ctx.PopupOwner(0))
}
