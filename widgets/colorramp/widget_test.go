// SPDX-License-Identifier: GPL-3.0-or-later

package colorramp

import (
	"testing"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/colors"
	"github.com/emad-elsaid/rasm/coretest"
	"github.com/emad-elsaid/rasm/gpu"
	"github.com/emad-elsaid/rasm/widgets/colorpicker"
	"github.com/emad-elsaid/rasm/widgets/column"
	"github.com/emad-elsaid/rasm/widgets/curvemapping"
	"github.com/emad-elsaid/rasm/widgets/dropdown"
	"github.com/emad-elsaid/rasm/widgets/histogram"
	"github.com/emad-elsaid/rasm/widgets/idselector"
	"github.com/emad-elsaid/rasm/widgets/normal"
	"github.com/emad-elsaid/rasm/widgets/number"
	"github.com/emad-elsaid/rasm/widgets/pathfield"
	"github.com/emad-elsaid/rasm/widgets/ramp"
	"github.com/emad-elsaid/rasm/widgets/swatch"
	"github.com/emad-elsaid/rasm/widgets/text"
	"github.com/emad-elsaid/rasm/widgets/textfield"
	"github.com/stretchr/testify/require"
)

func TestColorRamp_Layout(t *testing.T) {
	w := &ColorRamp{}
	s := coretest.New(w, 256, 150)

	defer s.Close()

	s.Frame()
	require.GreaterOrEqual(t, w.interpolation.W, 100)
	require.GreaterOrEqual(t, w.position.W, 140)
	require.Positive(t, w.swatch.W)
	require.LessOrEqual(t, w.interpolation.X+w.interpolation.W, w.tools.X+w.tools.W)
}

func TestColorRamp_Stops(t *testing.T) {
	t.Run("replace and extend large gradient", func(t *testing.T) {
		stops := make([]ColorStop, 33)
		for i := range stops {
			stops[i] = ColorStop{Pos: float64(i) / 32, Color: colors.Color{float32(i) / 32, 0, 0, 1}}
		}

		var got []ColorStop

		editor := rasm.Init(&ColorRamp{OnChange: func(s []ColorStop) { got = s }})
		editor.SetStops(stops)
		requireStops(t, stops, got)
		require.Equal(t, stops[32].Color, editor.Evaluate(1))
		editor.AddStop(63.0 / 64)
		require.Len(t, got, 34)
		require.InDelta(t, float32(63.0/64), editor.Active().Color[0], 0)
	})

	red := colors.Color{1, 0, 0, 1}
	black := colors.Color{0, 0, 0, 1}
	white := colors.Color{1, 1, 1, 1}
	defaults := rasm.Init(&ColorRamp{})
	requireStops(t, []ColorStop{{0, black}, {1, white}}, defaults.Stops())
	require.InDelta(t, 0.5, defaults.Evaluate(0.5)[0], 1e-6)

	var got []ColorStop

	editor := rasm.Init(&ColorRamp{
		Initial: []ColorStop{
			{Pos: 0.8, Color: red}, {Pos: 0, Color: black}, {Pos: 0.4, Color: white},
		},
		InitialInterpolation: "Ease",
		OnChange:             func(stops []ColorStop) { got = stops },
	})
	band, pos, sw := checkRampControls(t, editor, red, black, white)

	checkRampInterpolation(t, editor)

	// active selection, position and color
	editor.SetActive(1)
	require.InDelta(t, 0, editor.Active().Pos, 1e-6)
	require.InDelta(t, 0, pos.Value, 1e-6)
	require.InDelta(t, 0, sw.Color[0], 1e-6)
	editor.SetActivePos(0.1)
	require.InDelta(t, 0.1, editor.Active().Pos, 1e-6)
	require.InDelta(t, 0.1, pos.Value, 1e-6)
	require.NotEmpty(t, got)
	require.InDelta(t, 0.1, got[0].Pos, 1e-6)

	green := colors.Color{0, 1, 0, 1}
	editor.SetActiveColor(green)
	require.InDelta(t, 1, editor.Active().Color[1], 1e-6)
	require.InDelta(t, 1, sw.Color[1], 1e-6)

	// add halfway to the next stop; remove makes the first stop active
	editor.AddStop()
	require.Equal(t, 4, band.Count())
	require.InDelta(t, 0.25, editor.Stops()[3].Pos, 1e-6)
	require.InDelta(t, 0.25, editor.Active().Pos, 1e-6)
	require.Len(t, got, 4)
	editor.RemoveStop()
	require.Equal(t, 3, band.Count())
	require.InDelta(t, 0.1, editor.Active().Pos, 1e-6)
	require.Len(t, got, 3)

	// Replacing stops notifies the listener.
	editor.SetStops([]ColorStop{{0, black}, {1, white}})
	requireStops(t, []ColorStop{{0, black}, {1, white}}, editor.Stops())
	require.InDelta(t, 0.5, editor.Evaluate(0.5)[0], 1e-6)
	require.Len(t, got, 2)
}

func TestColorRamp_AddStop(t *testing.T) {
	t.Run("handler detaches editor", func(t *testing.T) {
		w := &ColorRamp{}
		root := &column.Column{Content: []rasm.Widget{w}}
		s := coretest.New(root, 320, 140)

		defer s.Close()

		s.Frame()

		var counts []int

		w.OnChange = func(stops []ColorStop) {
			counts = append(counts, len(stops))

			root.Remove(w)
		}
		s.Click(w.add.X+5, w.add.Y+5, 0)
		require.Nil(t, w.Parent())
		require.Equal(t, []int{3}, counts)
	})

	t.Run("toolbar uses the current change handler", func(t *testing.T) {
		w := &ColorRamp{}
		s := coretest.New(w, 320, 140)

		defer s.Close()

		s.Frame()

		var (
			counts    []int
			positions []float64
		)

		w.OnChange = func(stops []ColorStop) { counts = append(counts, len(stops)) }
		rasm.On(&w.band, rasm.Handlers{Change: func(rasm.Widget) {
			positions = append(positions, w.position.Value)
		}})

		s.Click(w.add.X+5, w.add.Y+5, 0)
		require.InDelta(t, 0.5, w.Active().Pos, 1e-6)
		require.Equal(t, w.Active().Color, w.swatch.ColorValue())

		s.Click(w.remove.X+5, w.remove.Y+5, 0)
		require.InDelta(t, 0, w.Active().Pos, 0)
		require.Equal(t, w.Active().Color, w.swatch.ColorValue())
		require.Equal(t, []float64{0.5, 0}, positions)

		w.interpolation.SetValue(1)
		require.Equal(t, "Ease", w.Interpolation())
		require.Equal(t, []int{3, 2, 2}, counts)
	})

	t.Run("ColorRampAddStopAt", func(t *testing.T) {
		n := rasm.Init(&ColorRamp{})
		n.AddStop(0.25)

		stops := n.Stops()
		require.Len(t, stops, 3)

		found := false

		for _, st := range stops {
			if st.Pos == 0.25 {
				found = true
			}
		}

		require.True(t, found, "upstream's add_stop(pos)")
	})

	t.Run("OnKeepsEditorState", func(t *testing.T) {
		var got []ColorStop

		r := rasm.Init(&ColorRamp{OnChange: func(s []ColorStop) { got = s }})
		rasm.On(r, rasm.Handlers{Click: func() {}})
		r.AddStop()
		require.Len(t, got, 3, "the ramp still reports after On")
	})
}

func TestColorRamp_RemoveStop(t *testing.T) {
	w := &ColorRamp{}
	s := coretest.New(w, 320, 140)

	defer s.Close()

	s.Frame()

	var (
		counts    []int
		bandCalls int
	)

	w.OnChange = func(stops []ColorStop) {
		counts = append(counts, len(stops))
		if len(stops) == 1 {
			w.AddStop(0.25)
		}
	}

	rasm.On(&w.band, rasm.Handlers{Change: func(rasm.Widget) { bandCalls++ }})
	s.Click(w.remove.X+5, w.remove.Y+5, 0)
	require.Equal(t, []int{1, 2}, counts)
	require.Equal(t, 2, bandCalls)
	require.InDelta(t, 0.25, w.position.Value, 1e-6)
}

func TestColorRamp_InvalidateContent(t *testing.T) {
	w := &ColorRamp{}
	s := coretest.New(w, 320, 140)

	defer s.Close()

	s.Frame()

	var order []string

	w.OnChange = func([]ColorStop) { order = append(order, "editor") }
	rasm.On(&w.band, rasm.Handlers{Change: func(rasm.Widget) { order = append(order, "band") }})

	s.Ctx.Tap = func(e rasm.Event) {
		if change, ok := e.(rasm.ChangeEvent); ok && change.N == &w.band.Base {
			order = append(order, "tap")
			if len(order) == 1 {
				rasm.Unbind(s.Ctx)
			}
		}
	}

	s.Click(w.add.X+5, w.add.Y+5, 0)
	require.False(t, s.Ctx.EventsEnabled())
	rasm.Bind(s.Ctx)
	w.Redraw()
	s.Frame()
	require.InDelta(t, 0.5, w.Active().Pos, 1e-6)
	require.InDelta(t, w.Active().Pos, w.position.Value, 1e-6)
	require.Equal(t, w.Active().Color, w.swatch.ColorValue())
	require.Equal(t, []string{"tap"}, order)

	s.Click(w.remove.X+5, w.remove.Y+5, 0)
	require.Equal(t, []string{"tap", "tap", "editor", "band"}, order)
}

func TestColorRamp_Interpolation(t *testing.T) {
	r := rasm.Init(&ColorRamp{InitialInterpolation: "Ease"})
	r.SetInterpolation("Ease2")
	require.Equal(t, "Ease", r.Interpolation())

	r.interpolation.SetItems([]string{"Custom", "Constant"})
	require.Equal(t, "Ease", r.Interpolation())
	r.SetInterpolation("Custom")
	require.Equal(t, "Ease", r.Interpolation())
	r.SetInterpolation("Constant")
	require.Equal(t, "Constant", r.Interpolation())
	require.InDelta(t, 0, r.Evaluate(0.5)[0], 1e-6)
}

func TestColorRamp_Active(t *testing.T) {
	var got []ColorStop

	editor := rasm.Init(&ColorRamp{OnChange: func(stops []ColorStop) { got = stops }})
	band, pos, sw := &editor.band, &editor.position, &editor.swatch

	// the band's own change reports and re-syncs the controls
	root := rasm.Init(&column.Column{Content: []rasm.Widget{editor}})
	coretest.Bind(root)
	band.AddStopAt(0.75)
	require.Equal(t, 3, band.Count())
	require.InDelta(t, 0.75, editor.position.Value, 1e-6)
	require.Len(t, got, 3)
	require.InDelta(t, 0.75, got[1].Pos, 1e-6)

	// the Pos field moves and reports the active stop
	pos.SetValue(0.3)
	require.InDelta(t, 0.3, editor.Active().Pos, 1e-6)
	require.InDelta(t, 0.3, got[1].Pos, 1e-6)

	// the swatch recolors and reports the active stop
	sw.SetValueColor(colors.Color{0, 1, 0, 1})
	require.InDelta(t, 1, editor.Active().Color[1], 1e-6)
	require.InDelta(t, 1, got[1].Color[1], 1e-6)
}

func TestColorRamp_Init(t *testing.T) {
	t.Run("fixed toolbar and details", func(t *testing.T) {
		w := rasm.Init(&ColorRamp{})
		dest := rasm.Init(&column.Column{})

		require.False(t, w.tools.Move(&w.add, 1))
		require.False(t, w.details.Move(&w.swatch, 0))

		for _, group := range []rasm.Widget{&w.tools, &w.details} {
			for i := range group.ChildCount() {
				require.False(t, dest.Add(group.Child(i)))
			}
		}
	})

	t.Run("TemplateOwners", func(t *testing.T) {
		for _, widget := range []rasm.Widget{
			rasm.Init(&idselector.IDSelector{}),
			rasm.Init(&pathfield.PathField{}),
			rasm.Init(&ColorRamp{}),
			rasm.Init(&curvemapping.CurveMapping{}),
		} {
			require.Same(t, widget, widget.BaseWidget().Widget())
		}
	})

	t.Run("TemplatesHeadlessRender", func(t *testing.T) {
		id := rasm.Init(&idselector.IDSelector{
			Browse: dropdown.Dropdown{Items: []string{"Metal", "Glass"}},
			Name:   textfield.TextField{Text: "Metal"},
		})
		path := rasm.Init(&pathfield.PathField{Editor: textfield.TextField{Label: "Path", Text: "/tmp/file"}})
		root := rasm.Init(&column.Column{Padding: 4, Content: []rasm.Widget{id, path}})
		ctx := coretest.Bind(root)
		ctx.Configure(420, 120)

		raster := gpu.NewRaster(420, 120)
		_, drawErr := ctx.Render(raster, 420, 120, true)
		require.NoError(t, drawErr)

		for name, n := range map[string]rasm.Widget{"id selector": id, "path field": path} {
			require.NotZero(t, n.BaseWidget().W, name)
			require.NotZero(t, n.BaseWidget().H, name)
			require.Positive(t, rectNonZero(raster, n.BaseWidget()), name)
		}
	})

	t.Run("EditorsHeadlessRender", func(t *testing.T) {
		ramp := rasm.Init(&ColorRamp{
			Initial: []ColorStop{
				{Pos: 0, Color: colors.Color{0, 0, 0, 1}},
				{Pos: 1, Color: colors.Color{1, 1, 1, 1}},
			},
		})
		curve := rasm.Init(&curvemapping.CurveMapping{
			Initial:  []curvemapping.CurvePoint{{X: 0, Y: 0}, {X: 1, Y: 1}},
			Channels: []string{"C", "R", "G"},
		})
		ball := rasm.Init(&normal.Normal{Label: "Normal", Direction: [3]float64{0, 0, 1}})
		hist := rasm.Init(&histogram.Histogram{Bins: []float64{0, 0.5, 1, 0.5, 0}})
		root := rasm.Init(&column.Column{Padding: 4, Content: []rasm.Widget{ramp, curve, ball, hist}})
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
			require.Positive(t, rectNonZero(raster, n.BaseWidget()), name)
		}
	})

	t.Run("ColorPicker", func(t *testing.T) {
		root := rasm.Init(&column.Column{})
		ctx := coretest.Bind(root)
		cp := rasm.Init(&swatch.Swatch{Label: text.Text{String: "Color"}, Color: colors.Color{0.2, 0.4, 0.6, 1}})
		root.Add(cp)
		require.Equal(t, "swatch", cp.Type())
		ctx.Configure(300, 200)
		ctx.Press(cp.X+cp.W/2, cp.Y+cp.H/2, 0)
		ctx.Release(cp.X+cp.W/2, cp.Y+cp.H/2, 0)
		require.Equal(t, 1, ctx.Popups.Len())

		picker := rasm.As[*colorpicker.ColorPicker](ctx.Popups.At(0))
		require.NotNil(t, picker)
		require.Same(t, &picker.Area, picker.Child(0))
		require.Same(t, &picker.Strip, picker.Child(1))
		require.Same(t, &picker.Tabs, picker.Child(2))

		for i := range picker.Sliders {
			require.Same(t, &picker.Sliders[i], picker.Child(i+3))
		}

		require.NotNil(t, picker.AlphaSlider)
		require.Same(t, &picker.Hex, picker.Child(7))
		require.Same(t, &picker.Dropper, picker.Child(8))
	})
}

func requireStops(t *testing.T, want, got []ColorStop) {
	t.Helper()
	require.Len(t, got, len(want))

	for i := range want {
		require.InDelta(t, want[i].Pos, got[i].Pos, 1e-6)

		for c := range want[i].Color {
			require.InDelta(t, want[i].Color[c], got[i].Color[c], 1e-6)
		}
	}
}

func checkRampInterpolation(t *testing.T, editor *ColorRamp) {
	t.Helper()

	// alternative interpolation evaluates as Rasm's ease curve
	out := editor.Evaluate(0.2)
	require.InDelta(t, 0.5, out[0], 1e-6)
	editor.SetInterpolation("Constant")
	require.Equal(t, "Constant", editor.Interpolation())
	require.InDelta(t, 0, editor.Evaluate(0.2)[0], 1e-6)
	require.InDelta(t, 1, editor.Evaluate(0.5)[0], 1e-6)
	editor.SetInterpolation("Linear")
}

func checkRampControls(t *testing.T, editor *ColorRamp, red, black, white colors.Color) (
	*ramp.Ramp, *number.Number, *swatch.Swatch,
) {
	t.Helper()
	require.Equal(t, "colorramp", editor.Type())
	require.Equal(t, 3, editor.ChildCount())

	band := &editor.band
	require.Same(t, &editor.tools, editor.Child(0))
	require.Same(t, band, editor.Child(1))
	require.Same(t, &editor.details, editor.Child(2))
	require.Equal(t, "ramp", band.Type())
	require.Equal(t, 3, band.Count())
	require.Equal(t, 0, band.Active())
	require.Equal(t, "Ease", editor.Interpolation())

	requireStops(t, []ColorStop{{0.8, red}, {0, black}, {0.4, white}}, editor.Stops())
	requireStops(t, []ColorStop{{0, black}, {0.4, white}, {0.8, red}}, editor.SortedStops())

	// the active stop is mirrored into the Pos field and the swatch
	pos := &editor.position
	sw := &editor.swatch

	require.Same(t, pos, editor.Child(2).Child(0))
	require.Same(t, sw, editor.Child(2).Child(1))
	require.InDelta(t, 0.8, pos.Value, 1e-6)
	require.InDelta(t, 1, sw.Color[0], 1e-6)
	require.InDelta(t, 0, sw.Color[1], 1e-6)

	return band, pos, sw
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
