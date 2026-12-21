// SPDX-License-Identifier: GPL-3.0-or-later

package swatch

import (
	"testing"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/gpu"
	"github.com/emad-elsaid/rasm/widgets/colorpicker"
	"github.com/emad-elsaid/rasm/widgets/column"
	"github.com/stretchr/testify/require"
)

func drawRig(w, h int) *gpu.Raster {
	r := gpu.NewRaster(w, h)
	testRD.BeginFrame(r, w, h)
	testRD.ClipReset(w, h)

	return r
}

func swatchRig(t *testing.T) (*rasm.Context, *column.Column) {
	t.Helper()

	root := column.New(column.Opt{})
	ctx := rasm.NewContext(root)

	ctx.WinW, ctx.WinH = 320, 200
	root.X, root.Y, root.W, root.H = 0, 0, 320, 200

	return ctx, root
}

func TestSwatch_Measure(t *testing.T) {
	sw := New("", rasm.Color{1, 1, 1, 1}, Opt{})
	require.Equal(t, [4]float32{1, 1, 1, 1}, sw.Color)
	require.True(t, sw.Alpha)

	w, h := rasm.Natural(sw, testRD)
	require.Equal(t, 3*rasm.Unit(), w)
	require.Equal(t, rasm.Unit(), h)

	sw.Label = "Color"
	w, _ = sw.Measure(testRD)
	require.Equal(t, int(testRD.TextWidth("Color", false))+2*rasm.Pad()+3*rasm.Unit(), w)

	s, ok := sw.ToText()
	require.True(t, ok)
	require.Equal(t, "#ffffffff", s)

	c, ok := rasm.ParseHex("#ff8000", 0.5)
	require.True(t, ok)
	require.InDelta(t, 1, c[0], 1e-6)
	require.InDelta(t, 128.0/255, c[1], 1e-6)
	require.InDelta(t, 0, c[2], 1e-6)
	require.InDelta(t, 128.0/255, c[3], 1e-6)

	_, ok = rasm.ParseHex("#ff80", 1)
	require.False(t, ok)

	_, ok = rasm.ParseHex("#zzzzzz", 1)

	require.False(t, ok)

	_, ok = rasm.ParseHex("  #00ff00ff", 1)
	require.True(t, ok)

	require.True(t, sw.FromText("#ff8000"))
	require.InDelta(t, 1, sw.Color[0], 1e-6)
	require.InDelta(t, 128.0/255, sw.Color[1], 1e-6)
	require.InDelta(t, 1, sw.Color[3], 1e-6)
}

func TestSwatch_Draw(t *testing.T) {
	sw := New("", rasm.Color{1, 1, 1, 1}, Opt{})
	r := drawRig(96, 20)

	sw.Color = [4]float32{1, 0, 0, 1}
	sw.Label = ""
	sw.X, sw.Y, sw.W, sw.H = 0, 0, 96, 20
	sw.Draw(testRD)

	px := pixel(r, 48, 10)
	require.Greater(t, (px>>16)&0xFF, uint32(240), "red channel")
	require.Less(t, (px>>8)&0xFF, uint32(20), "green channel")

	// half alpha: the right half shows the checker through the color
	r = drawRig(96, 20)
	sw.Color = [4]float32{1, 0, 0, 0.5}
	sw.Draw(testRD)

	dark := pixel(r, 52, 4)
	light := pixel(r, 60, 4)
	require.NotEqual(t, dark, light, "alpha checker cells differ")
	require.Greater(t, (light>>8)&0xFF, (dark>>8)&0xFF)
}

func TestSwatch_Press(t *testing.T) {
	t.Run("SwatchPressOpensTheColorPicker", func(t *testing.T) {
		ctx, root := swatchRig(t)
		sw := New("", rasm.Color{1, 1, 1, 1}, Opt{})
		root.Add(sw)
		ctx.Layout()
		require.Equal(t, 1, sw.Press(&rasm.InputEvent{}))
		require.Equal(t, 1, ctx.PopupCount())
		require.Equal(t, "picker", ctx.Popup(0).Type())
		require.Same(t, sw.BaseWidget(), ctx.PopupOwner(0))

		picker := rasm.As[*colorpicker.ColorPicker](ctx.Popup(0))

		require.NotNil(t, picker)
		require.NotNil(t, picker.Circle)
	})

	t.Run("SwatchPressWithoutContext", func(t *testing.T) {
		sw := New("", rasm.Color{1, 1, 1, 1}, Opt{})
		require.Equal(t, 1, sw.Press(&rasm.InputEvent{}))
	})

	t.Run("SwatchUsesOwnPickerOpener", func(t *testing.T) {
		ctx, root := swatchRig(t)
		sw := New("", rasm.Color{1, 1, 1, 1}, Opt{})
		root.Add(sw)

		called := false

		sw.ColorPickerOpener = func(owner *rasm.Base) *rasm.Base {
			require.Same(t, sw.BaseWidget(), owner)

			called = true

			return nil
		}
		require.Equal(t, 1, sw.Press(&rasm.InputEvent{}))
		require.True(t, called)
		require.Zero(t, ctx.PopupCount())

		var custom *rasm.Base

		sw.ColorPickerOpener = func(*rasm.Base) *rasm.Base {
			custom = colorpicker.New(sw).BaseWidget()

			return custom
		}
		require.Equal(t, 1, sw.Press(&rasm.InputEvent{}))
		require.Equal(t, 1, ctx.PopupCount())
		require.Same(t, custom, ctx.Popup(0))
		require.Same(t, sw.BaseWidget(), ctx.PopupOwner(0))
	})
}

// shared: frame setup and drawing assertions use the same renderer in serial tests.
var testRD = rasm.NewRenderer()

func pixel(r *gpu.Raster, x, y int) uint32 {
	return r.Pixels()[y*r.Width()+x]
}
