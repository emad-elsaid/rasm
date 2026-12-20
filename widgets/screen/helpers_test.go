// SPDX-License-Identifier: GPL-3.0-or-later

package screen

import (
	"strings"
	"testing"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/coretest"
	"github.com/emad-elsaid/rasm/gpu"
	"github.com/emad-elsaid/rasm/widgets/area"
	"github.com/emad-elsaid/rasm/widgets/column"
	"github.com/stretchr/testify/require"
)

func TestAreaByEditor(t *testing.T) {
	t.Run("AreaTemplatesKeepTheirHandlers", func(t *testing.T) {
		for _, c := range []struct {
			name   string
			factor float32
		}{{"new-area-first", 0.4}, {"new-area-second", 0.6}} {
			t.Run(c.name, func(t *testing.T) {
				first := area.New("Viewport", areaBody("view"), area.Opt{})
				second := area.New("Properties", areaBody("props"), area.Opt{})
				var firstClicks, secondClicks int
				rasm.On(first, rasm.Handlers{Click: func() { firstClicks++ }})
				rasm.On(second, rasm.Handlers{Click: func() { secondClicks++ }})
				second.Retained = true
				s := New(Opt{Axis: AxisV, Factor: c.factor}, first, second)
				ctx := coretest.Bind(s)
				viewport := AreaByEditor(s, "Viewport")
				props := AreaByEditor(s, "Properties")
				require.NotNil(t, viewport)
				require.NotNil(t, props)
				require.True(t, props.Retained)
				require.False(t, second.Retained)
				require.False(t, viewport.Retained)
				require.NotNil(t, rasm.Callbacks(viewport).Click)

				ctx.Deliver(viewport, rasm.ClickEvent{N: viewport.BaseWidget()})
				require.Equal(t, 1, firstClicks)
				require.Zero(t, secondClicks)

				ctx.Deliver(props, rasm.ClickEvent{N: props.BaseWidget()})
				require.Equal(t, 1, secondClicks)
				require.Equal(t, 1, firstClicks)
			})
		}
	})

	t.Run("AreaAndScreenFillByDefault", func(t *testing.T) {
		a := area.New("Viewport", areaBody("view"), area.Opt{})
		require.InDelta(t, 1, float64(a.Fill), 1e-6)
		s := New(Opt{Axis: AxisV}, a, area.New("Properties", areaBody("props"), area.Opt{}))
		require.InDelta(t, 1, float64(s.Fill), 1e-6)
		// Fixed keeps the natural size, as an explicit opt-out
		f := area.New("Viewport", areaBody("view"), area.Opt{Fixed: true})
		require.Zero(t, float64(f.Fill))
	})
}

func TestAreaScreen(t *testing.T) {
	t.Run("ScreenBuildAndAreaOperations", func(t *testing.T) {
		first := area.New("Viewport", areaBody("view"), area.Opt{})
		second := area.New("Properties", areaBody("props"), area.Opt{})
		s := New(Opt{Axis: AxisV, Factor: 0.6}, first, second)
		require.Equal(t, "screen", s.Type())
		require.Len(t, ScreenAreas(s), 2)
		areas := ScreenAreas(s)
		require.Equal(t, "Viewport", areas[0].Editor())
		require.Equal(t, "Properties", areas[1].Editor())
		require.Same(t, areas[0], AreaByEditor(s, "Viewport"))
		require.Equal(t, []*area.Area{areas[1]}, AreasByEditor(s, "Properties"))
		require.Nil(t, AreaByEditor(s, "Missing"))
		require.True(t, strings.Contains(s.Layout(), "\"areas\""))
		require.Same(t, s, AreaScreen(areas[0]))

		// headless layout and render
		root := column.New(column.Opt{}, s)
		ctx := coretest.Bind(root)
		raster := gpu.NewRaster(900, 600)
		_, drawErr := ctx.Render(raster, 900, 600, true)
		require.NoError(t, drawErr)

		for _, a := range ScreenAreas(s) {
			require.NotZero(t, a.W)
			require.NotZero(t, a.H)
		}
		require.NotZero(t, s.W)
		require.NotZero(t, s.H)

		// split, join
		third := SplitArea(areas[1], AxisH, 0.5)
		require.NotNil(t, third)
		require.Len(t, ScreenAreas(s), 3)
		require.True(t, JoinArea(areas[1], third))
		require.Len(t, ScreenAreas(s), 2)

		// dock
		before := len(ScreenAreas(s))
		require.True(t, DockArea(ScreenAreas(s)[0], ScreenAreas(s)[1], DockTop, 0.5))
		require.Equal(t, before, len(ScreenAreas(s)))

		// swap and close
		require.True(t, SwapArea(ScreenAreas(s)[0], ScreenAreas(s)[1]))
		closed := ScreenAreas(s)[1]
		require.True(t, CloseArea(closed))
		require.Len(t, ScreenAreas(s), 1)

		require.True(t, s.SetLayout(s.Layout()))
	})

	t.Run("TwoAreaScreenVisualOrder", func(t *testing.T) {
		// AxisV factor 0.5: the first template is the left area
		first := area.New("Viewport", areaBody("view"), area.Opt{})
		second := area.New("Properties", areaBody("props"), area.Opt{})
		s := New(Opt{Axis: AxisV, Factor: 0.5}, first, second)
		ctx := coretest.Bind(s)
		ctx.Configure(800, 400)
		_, drawErr := ctx.Render(gpu.NewRaster(800, 400), 800, 400, true)
		require.NoError(t, drawErr)
		a, b := AreaByEditor(s, "Viewport"), AreaByEditor(s, "Properties")
		require.NotNil(t, a)
		require.NotNil(t, b)
		require.Less(t, a.X, b.X, "AxisV: the first area is on the left")

		// AxisH factor 0.5: the first template is the top area
		first2 := area.New("Viewport", areaBody("view"), area.Opt{})
		second2 := area.New("Properties", areaBody("props"), area.Opt{})
		s2 := New(Opt{Axis: AxisH, Factor: 0.5}, first2, second2)
		ctx2 := coretest.Bind(s2)
		ctx2.Configure(800, 400)
		_, drawErr = ctx2.Render(gpu.NewRaster(800, 400), 800, 400, true)
		require.NoError(t, drawErr)
		a2, b2 := AreaByEditor(s2, "Viewport"), AreaByEditor(s2, "Properties")
		require.NotNil(t, a2)
		require.NotNil(t, b2)
		require.Less(t, a2.Y, b2.Y, "AxisH: the first area is on top")

		// a non-middle factor gives the first area its share, still first in order
		first3 := area.New("Viewport", areaBody("view"), area.Opt{})
		second3 := area.New("Properties", areaBody("props"), area.Opt{})
		s3 := New(Opt{Axis: AxisV, Factor: 0.25}, first3, second3)
		ctx3 := coretest.Bind(s3)
		ctx3.Configure(800, 400)
		_, drawErr = ctx3.Render(gpu.NewRaster(800, 400), 800, 400, true)
		require.NoError(t, drawErr)
		a3, b3 := AreaByEditor(s3, "Viewport"), AreaByEditor(s3, "Properties")
		require.Less(t, a3.X, b3.X)
		require.Less(t, a3.W, b3.W, "factor 0.25: the first area is the smaller one")
	})
}

func TestAreaFull(t *testing.T) {
	a := area.New("Viewport", areaBody("v"), area.Opt{})
	s := New(Opt{}, a)
	ctx := coretest.Bind(s)
	ctx.Configure(600, 400)
	MaximizeArea(a)
	require.Equal(t, "maximized", AreaFull(a))
	FocusArea(a)
	require.Equal(t, "focus", AreaFull(a))
	RestoreArea(a)
	require.Equal(t, "", AreaFull(a))
	a.SetEditor("Properties")
	require.Equal(t, "Properties", a.Editor())
	(*area.Area)(nil).SetEditor("x")
	MaximizeArea(nil)
	FocusArea(nil)
	RestoreArea(nil)
	require.Nil(t, AreaScreen(nil))
	require.Nil(t, AreaRegionOf(nil, RegionHeader))
}

func TestScreenAreas(t *testing.T) {
	first := area.New("Viewport", areaBody("view"), area.Opt{})
	second := area.New("Properties", areaBody("props"), area.Opt{})
	var got *area.Area
	s := New(Opt{
		Axis: AxisV,
		OnWindow: func(area *area.Area) {
			got = area
		},
	}, first, second)
	ctx := coretest.Bind(s)
	ctx.Configure(800, 400)
	_, drawErr := ctx.Render(gpu.NewRaster(800, 400), 800, 400, true)
	require.NoError(t, drawErr)
	a := AreaByEditor(s, "Viewport")
	index := 0

	for i, k := range ScreenAreas(s) {
		if k == a {
			index = i
		}
	}
	ctx.Deliver(s.BaseWidget(), rasm.NewEvent(s.BaseWidget(), rasm.EvArea, nil, float64(index), float64(AreaWindow)))
	require.Same(t, a, got, "upstream's on_window")
}

func TestCreateArea(t *testing.T) {
	empty := New(Opt{}, nil)
	require.Len(t, ScreenAreas(empty), 0)
	a := CreateArea(empty, "Outliner", AxisV, 0.5)
	require.NotNil(t, a)
	require.Equal(t, "Outliner", a.Editor())
	b := CreateArea(empty, "Properties", AxisV, 0.5)
	require.NotNil(t, b)
	require.Len(t, ScreenAreas(empty), 2)
	require.Equal(t, "Properties", b.Editor())
}

func TestSplitArea(t *testing.T) {
	require.False(t, (*Screen)(nil).SetLayout("{}"))
	require.Empty(t, (*Screen)(nil).Layout())
	require.Nil(t, SplitArea(nil, AxisV, 0.5))
	require.Nil(t, CreateArea(nil, "x", AxisV, 0.5))
	require.False(t, JoinArea(nil, nil))
	require.False(t, DockArea(nil, nil, DockLeft, 0.5))
	require.False(t, SwapArea(nil, nil))
	require.False(t, CloseArea(nil))
}
