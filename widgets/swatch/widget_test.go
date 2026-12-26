// SPDX-License-Identifier: GPL-3.0-or-later

package swatch

import (
	"testing"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/colors"
	"github.com/emad-elsaid/rasm/coretest"
	"github.com/emad-elsaid/rasm/gpu"
	"github.com/emad-elsaid/rasm/input"
	"github.com/emad-elsaid/rasm/widgets/button"
	"github.com/emad-elsaid/rasm/widgets/colorpicker"
	"github.com/emad-elsaid/rasm/widgets/column"
	"github.com/emad-elsaid/rasm/widgets/frame"
	"github.com/stretchr/testify/require"
)

func swatchRig(t *testing.T) (*rasm.Context, *column.Column) {
	t.Helper()

	root := column.New(column.Opt{})
	ctx := rasm.NewContext(root)

	ctx.WinW, ctx.WinH = 320, 200
	root.X, root.Y, root.W, root.H = 0, 0, 320, 200

	return ctx, root
}

func TestSwatch_Measure(t *testing.T) {
	rd := rasm.NewRenderer()
	sw := New("", rasm.Color{1, 1, 1, 1}, Opt{})
	require.Equal(t, [4]float32{1, 1, 1, 1}, sw.Color)
	require.True(t, sw.Alpha)

	w, h := rasm.Natural(sw, rd)
	require.InDelta(t, 3*rasm.Unit(), w, 0)
	require.InDelta(t, rasm.Unit(), h, 0)

	sw.SetLabel("Color")

	w, _ = sw.Measure(rd)
	require.InDelta(t, rd.TextWidth("Color", false)+2*rd.LayoutPad()+3*rd.LayoutUnit(), w, 0)

	s, ok := sw.ToText()
	require.True(t, ok)
	require.Equal(t, "#ffffffff", s)

	c, ok := colors.ParseHex("#ff8000", 0.5)
	require.True(t, ok)
	require.InDelta(t, 1, c[0], 1e-6)
	require.InDelta(t, 128.0/255, c[1], 1e-6)
	require.InDelta(t, 0, c[2], 1e-6)
	require.InDelta(t, 128.0/255, c[3], 1e-6)

	_, ok = colors.ParseHex("#ff80", 1)
	require.False(t, ok)

	_, ok = colors.ParseHex("#zzzzzz", 1)

	require.False(t, ok)

	_, ok = colors.ParseHex("  #00ff00ff", 1)
	require.True(t, ok)

	require.True(t, sw.FromText("#ff8000"))
	require.InDelta(t, 1, sw.Color[0], 1e-6)
	require.InDelta(t, 128.0/255, sw.Color[1], 1e-6)
	require.InDelta(t, 1, sw.Color[3], 1e-6)
}

func TestSwatch_Draw(t *testing.T) {
	rd := rasm.NewRenderer()
	sw := New("", rasm.Color{1, 1, 1, 1}, Opt{})
	r := coretest.Frame(rd, 96, 20)

	sw.Color = [4]float32{1, 0, 0, 1}
	sw.SetLabel("")

	sw.X, sw.Y, sw.W, sw.H = 0, 0, 96, 20
	sw.Draw(rd)

	px := pixel(r, 48, 10)
	require.Greater(t, (px>>16)&0xFF, uint32(240), "red channel")
	require.Less(t, (px>>8)&0xFF, uint32(20), "green channel")

	// half alpha: the right half shows the checker through the color
	r = coretest.Frame(rd, 96, 20)
	sw.Color = [4]float32{1, 0, 0, 0.5}
	sw.Draw(rd)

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
		require.Equal(t, 1, sw.Press(&input.Event{}))
		require.Equal(t, 1, ctx.Popups.Len())
		require.Equal(t, "colorpicker", ctx.Popups.At(0).Type())
		require.Same(t, sw.BaseWidget(), ctx.Popups.Owner(0))

		picker := rasm.As[*colorpicker.ColorPicker](ctx.Popups.At(0))

		require.NotNil(t, picker)
		require.NotNil(t, picker.Circle)
	})

	t.Run("SwatchPressWithoutContext", func(t *testing.T) {
		sw := New("", rasm.Color{1, 1, 1, 1}, Opt{})
		require.Equal(t, 1, sw.Press(&input.Event{}))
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
		require.Equal(t, 1, sw.Press(&input.Event{}))
		require.True(t, called)
		require.Zero(t, ctx.Popups.Len())

		var custom *rasm.Base

		sw.ColorPickerOpener = func(*rasm.Base) *rasm.Base {
			custom = colorpicker.New(sw).BaseWidget()

			return custom
		}
		require.Equal(t, 1, sw.Press(&input.Event{}))
		require.Equal(t, 1, ctx.Popups.Len())
		require.Same(t, custom, ctx.Popups.At(0))
		require.Same(t, sw.BaseWidget(), ctx.Popups.Owner(0))
	})
}

func pixel(r *gpu.Raster, x, y int) uint32 {
	return r.Pixels()[y*r.Width()+x]
}

func TestColorField_ColorValue(t *testing.T) {
	w := &struct {
		rasm.Base
		ColorField
		frame.Background
	}{}
	rasm.InitBase(w, &w.ColorField, &w.Background)

	var changes []rasm.Color

	w.OnChange = func() { changes = append(changes, w.ColorValue()) }
	w.SetColor([4]float32{1.5, -0.5, 0.25, 2})

	bg := [4]float32{2, 0, 0, 1}
	w.SetBG(bg)
	require.Equal(t, rasm.Color{1, 0, 0.25, 1}, w.ColorValue())
	require.True(t, w.HasBG)

	w.SetValueColor(rasm.Color{0, 2, 0, 1})
	w.SetValueColor(rasm.Color{0, 1, 0, 1})
	require.Equal(t, []rasm.Color{{0, 1, 0, 1}}, changes)
	require.Equal(t, bg, w.BG)
	w.SetBG([4]float32{})
	require.False(t, w.HasBG)
}

func TestColorField_SetValueColor(t *testing.T) {
	n := New("", rasm.Color{}, Opt{})
	apply := button.New("Apply", button.Opt{OnClick: func() { n.SetValueColor([4]float32{1.5, -1, 0.5, 1}) }})
	session := coretest.New(column.New(column.Opt{}, apply, n), 240, 100)

	defer session.Close()

	session.Click(10, 10, 0)
	require.Equal(t, [4]float32{1, 0, 0.5, 1}, n.Color)

	undo, _ := session.Ctx.History.Depth()
	require.Equal(t, 1, undo)

	session.Click(10, 10, 0)

	undo, _ = session.Ctx.History.Depth()
	require.Equal(t, 1, undo)
}
