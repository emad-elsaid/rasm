// Tests for Screen, Area, regions and the area operations: mapping,
// event payloads, split/join/dock and a headless render.
//
// SPDX-License-Identifier: GPL-3.0-or-later
package screen

import (
	"github.com/emad-elsaid/bui-go/kit/widgets/screen"
	"github.com/emad-elsaid/bui-go/ui/core/coretest"
	"strings"
	"testing"

	. "github.com/emad-elsaid/bui-go/ui/core"
	. "github.com/emad-elsaid/bui-go/ui/widgets"

	"github.com/emad-elsaid/bui-go/gpu"
	"github.com/emad-elsaid/bui-go/kit"
	"github.com/stretchr/testify/require"
)

func areaBody(name string) *kit.Node {
	return Column(StackOpts{}, Label(name, LabelOpts{}))
}

func TestAreaRegionsMapping(t *testing.T) {
	header := Label("header", LabelOpts{})
	body := areaBody("body")
	sideContent := Sidebar([]*kit.Node{Panel("Tools", PanelOpts{})}, SidebarOpts{})
	resized := [2]int{}
	area := Area("3D Viewport", body, AreaOpts{
		Opts:   Opts{Fill: true},
		Header: []*kit.Node{header},
	}, RegionSpec{Node: Label("footer", LabelOpts{}), RegionOpts: RegionOpts{
		Region: RegionFooter,
		Hidden: true,
	}}, RegionSpec{Node: sideContent, RegionOpts: RegionOpts{
		Region:    RegionSidebar,
		Side:      "right",
		Size:      Ptr(220),
		Overlap:   Ptr(false),
		Hotkey:    "n",
		Resizable: Ptr(false),
		MaxSize:   Ptr(320),
		OnResize:  func(size int, hidden bool) { resized = [2]int{size, int(coretest.OnOff(hidden))} },
	}})
	require.Equal(t, "area", area.Type())
	require.Equal(t, "3D Viewport", AreaEditor(area))
	require.Equal(t, 1, area.Fill)
	require.Len(t, area.Kids, 4)

	hdr := AreaRegionOf(area, RegionHeader)
	require.NotNil(t, hdr)
	require.Equal(t, "areaheader", hdr.Type())
	require.Same(t, header, hdr.Kids[0])
	require.Zero(t, header.Weight, "header children keep their natural width")
	require.Same(t, body, AreaRegionOf(area, RegionWindow))
	require.Same(t, sideContent, AreaRegionOf(area, RegionSidebar))

	require.Equal(t, RegionSidebar, RegionName(sideContent))
	require.Equal(t, "top", RegionSide(hdr), "the header's default side")
	require.Equal(t, "right", RegionSide(sideContent))
	require.Equal(t, 220, RegionSize(sideContent))
	require.False(t, RegionOverlap(sideContent))
	require.False(t, RegionResizable(sideContent))
	require.Equal(t, 320, RegionMaxSize(sideContent))
	require.Equal(t, "n", RegionHotkey(sideContent))
	require.False(t, RegionHidden(sideContent))
	footer := AreaRegionOf(area, RegionFooter)
	require.NotNil(t, footer)
	require.True(t, RegionHidden(footer))
	require.Equal(t, "bottom", RegionSide(footer))
	require.Empty(t, RegionName(AreaRegionOf(area, RegionWindow)))

	ctx := coretest.Bind(Column(StackOpts{}, area))
	ctx.Configure(800, 500)
	ctx.Deliver(sideContent, kit.NewEvent(sideContent, kit.EvResize, nil, 240, 1))
	require.Equal(t, [2]int{240, 1}, resized)

	require.Equal(t, "", AreaEditor(nil))
	require.Equal(t, "", AreaFull(nil))
	require.Empty(t, RegionName(nil))
	require.Zero(t, RegionSize(nil))
}

func TestAreaSpacerAndHeader(t *testing.T) {
	sp := Spacer(Opts{})
	hdr := AreaHeader(StackOpts{}, Label("a", LabelOpts{}), sp, Button("b", ButtonOpts{}))
	require.Equal(t, "areaheader", hdr.Type())
	require.Zero(t, hdr.Kids[0].Weight)
	require.InDelta(t, 1, sp.Weight, 1e-6)
	require.Zero(t, hdr.Kids[2].Weight)
}

func TestAreaTemplatesKeepTheirHandlers(t *testing.T) {
	// The screen moves a template's contents (and its callbacks) into a
	// fresh area; the typed On handler must move with Ref.
	for _, c := range []struct {
		name   string
		factor float32
	}{{"new-area-first", 0.4}, {"new-area-second", 0.6}} {
		t.Run(c.name, func(t *testing.T) {
			first := Area("Viewport", areaBody("view"), AreaOpts{})
			second := Area("Properties", areaBody("props"), AreaOpts{})
			var firstClicks, secondClicks int
			On(first, Handlers{Click: func() { firstClicks++ }})
			On(second, Handlers{Click: func() { secondClicks++ }})
			s := TwoAreaScreen(ScreenOpts{Axis: AxisV, Factor: c.factor}, first, second)
			ctx := coretest.Bind(s)
			viewport := AreaByEditor(s, "Viewport")
			props := AreaByEditor(s, "Properties")
			require.NotNil(t, viewport)
			require.NotNil(t, props)

			ctx.Deliver(viewport, kit.ClickEvent{N: viewport})
			require.Equal(t, 1, firstClicks)
			require.Zero(t, secondClicks)

			ctx.Deliver(props, kit.ClickEvent{N: props})
			require.Equal(t, 1, secondClicks)
			require.Equal(t, 1, firstClicks)
		})
	}
}

func TestScreenBuildAndAreaOperations(t *testing.T) {
	first := Area("Viewport", areaBody("view"), AreaOpts{})
	second := Area("Properties", areaBody("props"), AreaOpts{})
	s := TwoAreaScreen(ScreenOpts{Axis: AxisV, Factor: 0.6}, first, second)
	require.Equal(t, "screen", s.Type())
	require.Len(t, ScreenAreas(s), 2)
	areas := ScreenAreas(s)
	require.Equal(t, "Viewport", AreaEditor(areas[0]))
	require.Equal(t, "Properties", AreaEditor(areas[1]))
	require.Same(t, areas[0], AreaByEditor(s, "Viewport"))
	require.Equal(t, []*kit.Node{areas[1]}, AreasByEditor(s, "Properties"))
	require.Nil(t, AreaByEditor(s, "Missing"))
	require.True(t, strings.Contains(ScreenLayout(s), "\"areas\""))
	require.Same(t, s, AreaScreen(areas[0]))

	// headless layout and render
	root := Column(StackOpts{}, s)
	ctx := coretest.Bind(root)
	raster := gpu.NewRaster(900, 600)
	ctx.Render(raster, 900, 600, true)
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

	empty := Screen(ScreenOpts{}, nil)
	require.Len(t, ScreenAreas(empty), 0)
	a := CreateArea(empty, "Outliner", AxisV, 0.5)
	require.NotNil(t, a)
	require.Equal(t, "Outliner", AreaEditor(a))
	b := CreateArea(empty, "Properties", AxisV, 0.5)
	require.NotNil(t, b)
	require.Len(t, ScreenAreas(empty), 2)
	require.Equal(t, "Properties", AreaEditor(b))

	require.True(t, SetScreenLayout(s, ScreenLayout(s)))
	require.False(t, SetScreenLayout(nil, "{}"))
	require.Empty(t, ScreenLayout(nil))
	require.Nil(t, SplitArea(nil, AxisV, 0.5))
	require.Nil(t, CreateArea(nil, "x", AxisV, 0.5))
	require.False(t, JoinArea(nil, nil))
	require.False(t, DockArea(nil, nil, DockLeft, 0.5))
	require.False(t, SwapArea(nil, nil))
	require.False(t, CloseArea(nil))
}

func TestAreaEventsAndLayoutChange(t *testing.T) {
	type areaEvent struct {
		area        *kit.Node
		index, kind int
	}
	var got []areaEvent
	changes := 0
	layout := ""
	first := Area("One", areaBody("one"), AreaOpts{})
	second := Area("Two", areaBody("two"), AreaOpts{})
	s := TwoAreaScreen(ScreenOpts{
		OnArea: func(a *kit.Node, index, kind int) {
			got = append(got, areaEvent{a, index, kind})
		},
		OnChange: func(text string) { changes++; layout = text },
	}, first, second)
	ctx := coretest.Bind(s)
	ctx.Configure(700, 500)

	areas := ScreenAreas(s)
	ctx.Deliver(s, kit.NewEvent(s, kit.EvArea, nil, 0, screen.AreaNew))
	require.Len(t, got, 1)
	require.Same(t, areas[0], got[0].area)
	require.Equal(t, 0, got[0].index)
	require.Equal(t, screen.AreaNew, got[0].kind)

	ctx.Deliver(areas[1], kit.NewEvent(areas[1], kit.EvArea, nil, 1, screen.AreaWindow))
	require.Len(t, got, 2)
	require.Same(t, areas[1], got[1].area)
	require.Equal(t, 1, got[1].index)
	require.Equal(t, screen.AreaWindow, got[1].kind)

	ctx.Deliver(s, kit.NewEvent(s, kit.EvChange, nil, 0, 0))
	require.Equal(t, 1, changes)
	require.True(t, strings.Contains(layout, "\"areas\""))

	// a real split emits both EvArea and EvChange through the context
	got, changes = nil, 0
	require.NotNil(t, SplitArea(areas[0], AxisV, 0.5))
	require.NotEmpty(t, got)
	require.Equal(t, screen.AreaNew, got[0].kind)
	require.NotZero(t, changes)
}

func TestAreaFullModeAndAccessors(t *testing.T) {
	a := Area("Viewport", areaBody("v"), AreaOpts{})
	s := Screen(ScreenOpts{}, a)
	ctx := coretest.Bind(s)
	ctx.Configure(600, 400)
	MaximizeArea(a)
	require.Equal(t, "maximized", AreaFull(a))
	FocusArea(a)
	require.Equal(t, "focus", AreaFull(a))
	RestoreArea(a)
	require.Equal(t, "", AreaFull(a))
	SetAreaEditor(a, "Properties")
	require.Equal(t, "Properties", AreaEditor(a))
	SetAreaEditor(nil, "x")
	MaximizeArea(nil)
	FocusArea(nil)
	RestoreArea(nil)
	require.Nil(t, AreaScreen(nil))
	require.Nil(t, AreaRegionOf(nil, RegionHeader))
}

func TestTwoAreaScreenVisualOrder(t *testing.T) {
	// AxisV factor 0.5: the first template is the left area
	first := Area("Viewport", areaBody("view"), AreaOpts{})
	second := Area("Properties", areaBody("props"), AreaOpts{})
	s := TwoAreaScreen(ScreenOpts{Axis: AxisV, Factor: 0.5}, first, second)
	ctx := coretest.Bind(s)
	ctx.Configure(800, 400)
	ctx.Render(gpu.NewRaster(800, 400), 800, 400, true)
	a, b := AreaByEditor(s, "Viewport"), AreaByEditor(s, "Properties")
	require.NotNil(t, a)
	require.NotNil(t, b)
	require.Less(t, a.X, b.X, "AxisV: the first area is on the left")

	// AxisH factor 0.5: the first template is the top area
	first2 := Area("Viewport", areaBody("view"), AreaOpts{})
	second2 := Area("Properties", areaBody("props"), AreaOpts{})
	s2 := TwoAreaScreen(ScreenOpts{Axis: AxisH, Factor: 0.5}, first2, second2)
	ctx2 := coretest.Bind(s2)
	ctx2.Configure(800, 400)
	ctx2.Render(gpu.NewRaster(800, 400), 800, 400, true)
	a2, b2 := AreaByEditor(s2, "Viewport"), AreaByEditor(s2, "Properties")
	require.NotNil(t, a2)
	require.NotNil(t, b2)
	require.Less(t, a2.Y, b2.Y, "AxisH: the first area is on top")

	// a non-middle factor gives the first area its share, still first in order
	first3 := Area("Viewport", areaBody("view"), AreaOpts{})
	second3 := Area("Properties", areaBody("props"), AreaOpts{})
	s3 := TwoAreaScreen(ScreenOpts{Axis: AxisV, Factor: 0.25}, first3, second3)
	ctx3 := coretest.Bind(s3)
	ctx3.Configure(800, 400)
	ctx3.Render(gpu.NewRaster(800, 400), 800, 400, true)
	a3, b3 := AreaByEditor(s3, "Viewport"), AreaByEditor(s3, "Properties")
	require.Less(t, a3.X, b3.X)
	require.Less(t, a3.W, b3.W, "factor 0.25: the first area is the smaller one")
}

func TestScreenOnWindow(t *testing.T) {
	first := Area("Viewport", areaBody("view"), AreaOpts{})
	second := Area("Properties", areaBody("props"), AreaOpts{})
	var got *kit.Node
	s := TwoAreaScreen(ScreenOpts{
		Axis: AxisV,
		OnWindow: func(area *kit.Node) {
			got = area
		},
	}, first, second)
	ctx := coretest.Bind(s)
	ctx.Configure(800, 400)
	ctx.Render(gpu.NewRaster(800, 400), 800, 400, true)
	a := AreaByEditor(s, "Viewport")
	index := 0
	for i, k := range ScreenAreas(s) {
		if k == a {
			index = i
		}
	}
	ctx.Deliver(s, kit.NewEvent(s, kit.EvArea, nil, float64(index), float64(screen.AreaWindow)))
	require.Same(t, a, got, "Python's on_window")
}

func TestAreaAndScreenFillByDefault(t *testing.T) {
	a := Area("Viewport", areaBody("view"), AreaOpts{})
	require.InDelta(t, 1, float64(a.Fill), 1e-6)
	s := TwoAreaScreen(ScreenOpts{Axis: AxisV}, a, Area("Properties", areaBody("props"), AreaOpts{}))
	require.InDelta(t, 1, float64(s.Fill), 1e-6)
	// Fixed keeps the natural size, as an explicit opt-out
	f := Area("Viewport", areaBody("view"), AreaOpts{Opts: Opts{Fixed: true}})
	require.Zero(t, float64(f.Fill))
}
