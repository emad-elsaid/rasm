// SPDX-License-Identifier: GPL-3.0-or-later

package slider

import (
	"testing"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/a11y"
	"github.com/emad-elsaid/rasm/coretest"
	"github.com/emad-elsaid/rasm/gpu"
	"github.com/emad-elsaid/rasm/input"
	"github.com/emad-elsaid/rasm/widgets/column"
	"github.com/emad-elsaid/rasm/widgets/number"
	"github.com/emad-elsaid/rasm/widgets/text"
	"github.com/stretchr/testify/require"
)

func TestSlider_Init(t *testing.T) {
	t.Run("ValueCallback", func(t *testing.T) {
		var sliderValue float64

		sl := rasm.Init(&Slider{
			Label:    text.Text{String: "Amount"},
			Value:    2,
			Vmin:     -5.0,
			HasMin:   true,
			Vmax:     5.0,
			HasMax:   true,
			OnChange: func(v float64) { sliderValue = v },
		})
		ctx := coretest.Bind(sl)

		defer ctx.Free()

		require.Equal(t, "slider", sl.Type())
		require.InDelta(t, -5, sl.Vmin, 1e-9)
		require.InDelta(t, 5, sl.Vmax, 1e-9)
		sl.SetValue(3)
		require.InDelta(t, 3, sliderValue, 1e-9)
	})

	t.Run("ConfiguredStep", func(t *testing.T) {
		w := rasm.Init(&Slider{Value: 0.25, Step: 0.125})
		w.StepBy(1)
		require.InDelta(t, 0.375, w.Value, 1e-12)
	})

	t.Run("CancelLinkedScrub", func(t *testing.T) {
		rollbacks := 0
		start := func() func() {
			return func() { rollbacks++ }
		}
		a := rasm.Init(&Slider{Value: 0.25, OnScrubStart: start})
		b := rasm.Init(&number.Number{Value: 4, OnScrubStart: start})
		number.LinkFields([]*number.Field{&a.Field, &b.Field})

		s := coretest.New(rasm.Init(&column.Column{Content: []rasm.Widget{a, b}}), 240, 96)

		defer s.Close()

		s.Frame()

		x, y := a.Box().X+a.Box().W/2, a.Box().Y+a.Box().H/2
		s.Press(x, y, input.Alt)
		s.Motion(x+40, y, input.Alt)
		s.Motion(x+60, y, input.Alt|input.Shift)
		require.Greater(t, b.Value, 4.0)
		s.Cancel(0)
		require.Equal(t, 2, rollbacks)
		require.InDelta(t, 0.25, a.Value, 0)
		require.InDelta(t, 4.0, b.Value, 0)
	})

	t.Run("AltDragUpdatesBothFills", func(t *testing.T) {
		a, b := rasm.Init(&Slider{}), rasm.Init(&Slider{})
		number.LinkFields([]*number.Field{&a.Field, &b.Field})

		s := coretest.New(rasm.Init(&column.Column{Content: []rasm.Widget{a, b}}), 240, 96)

		defer s.Close()

		r := s.Frame()
		x, y := b.Box().X+24, b.Box().Y+b.Box().H/2
		before := pixel(r, x, y)

		s.Press(a.Box().X+5, a.Box().Y+a.Box().H/2, input.Alt)
		s.Motion(a.Box().X+50, a.Box().Y+a.Box().H/2, input.Alt)
		s.Motion(a.Box().X+190, a.Box().Y+a.Box().H/2, input.Alt)
		require.Greater(t, b.Value, 0.2)
		require.NotEqual(t, before, pixel(s.Frame(), x, y))
	})

	t.Run("SliderRange", func(t *testing.T) {
		slider := rasm.Init(&Slider{})
		slider.SetRange(2, 8)
		require.InDelta(t, 2.0, slider.Vmin, 0)
		require.InDelta(t, 8.0, slider.Vmax, 0)
	})

	t.Run("SliderText", func(t *testing.T) {
		disp := rasm.Init(&number.Number{Value: 1.25})
		require.Equal(t, "1.250", disp.Display())

		slider := rasm.Init(&Slider{Value: 2.5, Vmax: 3.0, HasMax: true, Suffix: " m"})
		require.Equal(t, "2.5 m", slider.Display())
		require.Equal(t, "1.250", disp.Display(), "number fields display their text")
	})

	t.Run("SliderSnap", func(t *testing.T) {
		slider := rasm.Init(&Slider{})

		slider.Meta.A11yRole = a11y.RoleGeneric
		require.InDelta(t, 0.4, slider.Snap(0.374, input.Ctrl), 1e-12)
		require.InDelta(t, 0.37, slider.Snap(0.374, input.Ctrl|input.Shift), 0)

		slider.Vmax = 10
		require.InDelta(t, 0.2, slider.Snap(0.15, input.Ctrl|input.Shift), 0)

		slider.Vmin, slider.Vmax = 0, 100
		require.InDelta(t, 40.0, slider.Snap(37.44, input.Ctrl), 1e-12)
		require.InDelta(t, 37.0, slider.Snap(37.44, input.Ctrl|input.Shift), 0)
	})

	t.Run("SliderVerticalStartOnlyEditsSlider", func(t *testing.T) {
		ctx, root, angle := numberRig(t)
		defer ctx.Free()

		slider := rasm.Init(&Slider{})
		root.Add(slider)

		ctx.Configure(ctx.WinW, 120)

		angle.Vmin, angle.Vmax, angle.Value = 0, 360, 45
		slider.Vmin, slider.Vmax, slider.Value = -1, 1, 0

		x, y := slider.Box().X+slider.Box().W/2, slider.Box().Y+slider.Box().H/2
		above := angle.Box().Y + angle.Box().H/2

		ctx.Press(x, y, 0)
		ctx.Motion(x, y-8, 0)
		ctx.Motion(x, above, 0)
		ctx.Motion(x+15, above, 0)
		ctx.Motion(x+35, above, 0)
		require.Greater(t, slider.Value, 0.0)
		require.InDelta(t, 45.0, angle.Value, 0)
		require.False(t, angle.Selected)

		ctx.Motion(x-20, above, 0)
		ctx.Release(x-20, above, 0)
		require.Less(t, slider.Value, 0.0)
		require.InDelta(t, 45.0, angle.Value, 0)
	})

	t.Run("NumberScrubsAfterVerticalStart", func(t *testing.T) {
		ctx, root, angle := numberRig(t)
		defer ctx.Free()

		slider := rasm.Init(&Slider{})
		root.Add(slider)

		ctx.Configure(ctx.WinW, 120)

		angle.Vmin, angle.Vmax, angle.Value, angle.Step = 0, 360, 45, 5
		slider.Vmin, slider.Vmax, slider.Value = -1, 1, 0

		x, y := angle.Box().X+angle.Box().W/2, angle.Box().Y+angle.Box().H/2

		ctx.Press(x, y, 0)
		ctx.Motion(x, y+8, 0)
		require.InDelta(t, 45.0, angle.Value, 0)
		ctx.Motion(x+12, y+8, 0)
		require.Greater(t, angle.Value, 45.0)
		require.False(t, angle.Selected)
		ctx.Motion(x-6, slider.Box().Y+slider.Box().H/2, 0)
		ctx.Release(x-6, slider.Box().Y+slider.Box().H/2, 0)

		require.Less(t, angle.Value, 45.0)
		require.Zero(t, slider.Value)
	})

	t.Run("SliderDraw", func(t *testing.T) {
		rd := rasm.NewRenderer()
		r := coretest.Frame(rd, 140, 40)

		sl := rasm.Init(&Slider{})

		sl.Value = 0.5

		rasm.Layout(sl, rd, rasm.Tight(100, 20)).At(rd, 10, 10)

		rd.Bounds = sl.Box()
		sl.DrawTree(rd)
		require.Equal(t, uint32(0x004772B3), pixel(r, sl.Box().X+10, sl.Box().Y+3), "the filled half")
		require.Equal(t, uint32(0x00545454), pixel(r, sl.Box().X+90, sl.Box().Y+3), "the empty half")

		// the widget clamps the factor: past the range draws a full bar
		sl.Value = 2
		rd.Bounds = sl.Box()
		sl.DrawTree(rd)
		require.Equal(t, uint32(0x004772B3), pixel(r, sl.Box().X+90, sl.Box().Y+3))

		sl.Value = -1
		rd.Bounds = sl.Box()
		sl.DrawTree(rd)
		require.Equal(t, uint32(0x00545454), pixel(r, sl.Box().X+10, sl.Box().Y+3))
	})
}

func pixel(r *gpu.Raster, x, y int) uint32 {
	return r.Pixels()[y*r.Width()+x]
}

func numberRig(t *testing.T) (*rasm.Context, *column.Column, *number.Number) {
	t.Helper()

	root := rasm.Init(&column.Column{})
	ctx := rasm.NewContext(root)

	ctx.WinW, ctx.WinH = 160, 40

	rd := rasm.RendererOf(root)
	rasm.Layout(root, rd, rasm.Tight(160, 40)).At(rd, 0, 0)

	n := rasm.Init(&number.Number{})
	root.Add(n)
	ctx.Layout()

	return ctx, root, n
}
