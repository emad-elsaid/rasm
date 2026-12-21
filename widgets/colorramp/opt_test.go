// SPDX-License-Identifier: GPL-3.0-or-later

package colorramp_test

import (
	"testing"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/coretest"
	"github.com/emad-elsaid/rasm/gpu"
	"github.com/emad-elsaid/rasm/widgets/colorpicker"
	"github.com/emad-elsaid/rasm/widgets/colorramp"
	"github.com/emad-elsaid/rasm/widgets/column"
	"github.com/emad-elsaid/rasm/widgets/curvemapping"
	"github.com/emad-elsaid/rasm/widgets/histogram"
	"github.com/emad-elsaid/rasm/widgets/idselector"
	"github.com/emad-elsaid/rasm/widgets/normal"
	"github.com/emad-elsaid/rasm/widgets/pathfield"
	"github.com/emad-elsaid/rasm/widgets/swatch"
	"github.com/stretchr/testify/require"
)

func TestNew(t *testing.T) {
	t.Run("TemplateOwners", func(t *testing.T) {
		for _, widget := range []rasm.Widget{
			idselector.New(nil, "", idselector.Opt{}),
			pathfield.New("", "", pathfield.Opt{}),
			colorramp.New(nil, colorramp.Opt{}),
			curvemapping.New(nil, curvemapping.Opt{}),
		} {
			require.Same(t, widget, widget.BaseWidget().Widget)
		}
	})

	t.Run("TemplatesHeadlessRender", func(t *testing.T) {
		id := idselector.New([]string{"Metal", "Glass"}, "Metal", idselector.Opt{})
		path := pathfield.New("Path", "/tmp/file", pathfield.Opt{})
		root := column.New(column.Opt{Padding: 4}, id, path)
		ctx := coretest.Bind(root)
		ctx.Configure(420, 120)

		raster := gpu.NewRaster(420, 120)
		_, drawErr := ctx.Render(raster, 420, 120, true)
		require.NoError(t, drawErr)

		for name, n := range map[string]rasm.Widget{"id selector": id, "path field": path} {
			require.NotZero(t, n.BaseWidget().W, name)
			require.NotZero(t, n.BaseWidget().H, name)
			require.Greater(t, rectNonZero(raster, n.BaseWidget()), 0, name)
		}
	})

	t.Run("EditorsHeadlessRender", func(t *testing.T) {
		ramp := colorramp.New([]colorramp.ColorStop{
			{Pos: 0, Color: rasm.Color{0, 0, 0, 1}},
			{Pos: 1, Color: rasm.Color{1, 1, 1, 1}},
		}, colorramp.Opt{})
		curve := curvemapping.New([]curvemapping.CurvePoint{{X: 0, Y: 0}, {X: 1, Y: 1}}, curvemapping.Opt{
			Channels: []string{"C", "R", "G"},
		})
		ball := normal.New("Normal", [3]float64{0, 0, 1}, normal.Opt{})
		hist := histogram.New([]float64{0, 0.5, 1, 0.5, 0}, histogram.Opt{})
		root := column.New(column.Opt{Padding: 4}, ramp, curve, ball, hist)
		ctx := coretest.Bind(root)
		ctx.Configure(420, 760)

		raster := gpu.NewRaster(420, 760)
		_, drawErr := ctx.Render(raster, 420, 760, true)

		require.NoError(t, drawErr)

		for name, n := range map[string]*rasm.Base{
			"color ramp":  ramp.BaseWidget(),
			"curve":       curve.BaseWidget(),
			"normal ball": ball.BaseWidget(),
			"histogram":   hist.BaseWidget(),
		} {
			require.NotZero(t, n.W, name)
			require.NotZero(t, n.H, name)
			require.Greater(t, rectNonZero(raster, n.BaseWidget()), 0, name)
		}
	})

	t.Run("ColorPicker", func(t *testing.T) {
		root := column.New(column.Opt{})
		ctx := coretest.Bind(root)
		cp := swatch.New("Color", rasm.Color{0.2, 0.4, 0.6, 1}, swatch.Opt{})
		root.Add(cp)
		require.Equal(t, "swatch", cp.Type())
		ctx.Configure(300, 200)
		ctx.Press(cp.X+cp.W/2, cp.Y+cp.H/2, 0)
		ctx.Release(cp.X+cp.W/2, cp.Y+cp.H/2, 0)
		require.Equal(t, 1, ctx.PopupCount())

		picker := rasm.As[*colorpicker.ColorPicker](ctx.Popup(0))
		require.NotNil(t, picker)
		require.NotNil(t, picker.Circle)
		require.NotNil(t, picker.ValueStrip)
		require.NotNil(t, picker.Tabs)

		for _, slider := range picker.Sliders {
			require.NotNil(t, slider)
		}

		require.NotNil(t, picker.AlphaSlider)
		require.NotNil(t, picker.Hex)
		require.NotNil(t, picker.Dropper)
	})
}

func rectNonZero(r *gpu.Raster, n *rasm.Base) int {
	x0, y0 := max(n.X, 0), max(n.Y, 0)
	x1, y1 := min(n.X+n.W, r.Width()), min(n.Y+n.H, r.Height())
	count := 0

	for y := y0; y < y1; y++ {
		for x := x0; x < x1; x++ {
			if r.Pixels()[y*r.Width()+x] != 0 {
				count++
			}
		}
	}

	return count
}
