// Tests for the screen/area/region subsystem: layout shapes, the area
// operators, action zones and edge resizing, region properties and layout,
// maximize/focus, the saved layout, event payloads and drawn pixels.
//
// SPDX-License-Identifier: GPL-3.0-or-later

package screenmodel

import (
	"slices"
	"strconv"
	"testing"

	"github.com/emad-elsaid/bui-go/gpu"
	"github.com/emad-elsaid/bui-go/kit"
	"github.com/emad-elsaid/bui-go/kit/a11y"
	"github.com/emad-elsaid/bui-go/kit/widgets/areaheader"
	"github.com/emad-elsaid/bui-go/kit/widgets/label"
	"github.com/emad-elsaid/bui-go/kit/widgets/sidebar"
	"github.com/stretchr/testify/require"
)

func testScreen() *Screen {
	s := &Screen{}
	kit.InitBase(s)
	InitScreen(s, testArea)

	return s
}

func testArea(editor string) *Area {
	a := &Area{}
	kit.InitBase(a)
	InitArea(a, editor)

	return a
}

type screenEvent struct {
	node *kit.Base
	kind int
	ref  any
	a, b float64
}

type screenRig struct {
	scr    *Screen
	ctx    *kit.Context
	r      *gpu.Raster
	events []screenEvent
}

func newScreenRig(t *testing.T, w int) *screenRig {
	t.Helper()
	kit.SetScale(1)
	kit.MeasureReset()

	scr := testScreen()
	const h = 400
	require.True(t, scr.Add(testArea("editor")))

	rig := &screenRig{scr: scr, r: gpu.NewRaster(w, h)}
	rig.ctx = kit.NewContext(scr)
	rig.ctx.Tap = func(e kit.Event) {
		n, kind, ref, a, b := rawOf(e)

		rig.events = append(rig.events, screenEvent{n, kind, ref, a, b})
	}
	rig.ctx.Configure(w, h)
	rig.layout()

	return rig
}

func (r *screenRig) layout() {
	r.ctx.Layout()
	r.ctx.Layout()
}

func (r *screenRig) take() []screenEvent {
	e := r.events
	r.events = nil

	return e
}

func (r *screenRig) render(w, h int) {
	testFrame(r.r)
	testRD.ClipReset(w, h)
	r.ctx.Render(r.r, w, h, true)
}

// headerOf adds an area header and a main label to an area.
func headerOf(t *testing.T, area *Area) (*kit.Base, *kit.Base) {
	t.Helper()
	hdr := areaheader.New(areaheader.Opt{}).BaseWidget()
	require.True(t, area.Add(hdr))
	main := label.New("main", label.Opt{}).BaseWidget()
	require.True(t, area.Add(main))

	return hdr, main
}

func hasEvent(events []screenEvent, n kit.Widget, kind int) bool {
	return findEvent(events, n, kind) != nil
}

func findEvent(events []screenEvent, n kit.Widget, kind int) *screenEvent {
	for i := range events {
		if events[i].node == kit.BaseOf(n) && events[i].kind == kind {
			return &events[i]
		}
	}

	return nil
}

func TestScreenAreaLayout(t *testing.T) {
	r := newScreenRig(t, 600)
	a := r.scr.area(0)
	require.Equal(t, kit.NewRect(0, 0, 600, 400), kit.NodeRect(a))

	hdr, main := headerOf(t, a)
	r.layout()
	require.Equal(t, "areaheader", hdr.Type())
	require.Equal(t, kit.NewRect(0, 0, 600, 26), kit.NodeRect(hdr)) // headerY at scale 1
	require.Equal(t, kit.NewRect(0, 26, 600, 400), kit.NodeRect(main))
	require.Equal(t, RgnHeader, rgnOf(hdr).Type)
	require.Equal(t, RgnAlignTop, rgnOf(hdr).Alignment)

	// the main region is the one without a region type
	require.Nil(t, rgnOf(main))
	require.Nil(t, regionOf(main))
	require.NotNil(t, a.region(RgnWindow))
	require.Nil(t, a.region(RgnToolHeader))
}

func TestAreaSplitShapes(t *testing.T) {
	r := newScreenRig(t, 600)
	a := r.scr.area(0)
	left := SplitArea(a, AxisV, 0.5)
	require.NotNil(t, left)
	require.Len(t, r.scr.Kids, 2)
	// the original area keeps the right half; the new one is the left
	require.Same(t, a, r.scr.area(0))
	require.Same(t, left, r.scr.area(1))
	r.layout()

	rightA, leftA := r.scr.area(0), r.scr.area(1)
	require.Equal(t, 300, leftA.v4.x) // the divider vertex
	require.Equal(t, 300, rightA.v1.x)
	require.Equal(t, 0, leftA.v1.x)
	require.Equal(t, 599, rightA.v4.x)
	// inner rects: 2 px border at the window edges and 2 at the divider
	require.Equal(t, kit.NewRect(2, 2, 299, 398), kit.NodeRect(r.scr.area(1)))
	require.Equal(t, kit.NewRect(302, 2, 598, 398), kit.NodeRect(r.scr.area(0)))

	// splitting the right area horizontally puts the new area on top
	top := SplitArea(r.scr.area(0), AxisH, 0.7)
	require.NotNil(t, top)
	require.Len(t, r.scr.Kids, 3)
	r.layout()
	require.Less(t, top.Y, r.scr.area(0).Y)

	// join the top back into the area below it
	require.True(t, AreaJoin(r.scr.area(0), top))
	require.Len(t, r.scr.Kids, 2)
}

func TestAreaSplitTooSmall(t *testing.T) {
	r := newScreenRig(t, 40)
	require.Nil(t, SplitArea(r.scr.area(0), AxisV, 0.5))
	require.Len(t, r.scr.Kids, 1)
}

func TestAreaJoinCloseSwapDock(t *testing.T) {
	r := newScreenRig(t, 600)
	a := r.scr.area(0)
	left := SplitArea(a, AxisV, 0.5)
	require.NotNil(t, left)
	r.layout()

	// swap: the areas trade places
	require.True(t, AreaSwap(a, left))
	r.layout()
	require.Less(t, r.scr.area(0).X, r.scr.area(1).X) // a took the left half
	require.True(t, AreaSwap(a, left))
	r.layout()
	require.Greater(t, r.scr.area(0).X, r.scr.area(1).X)

	// close: a neighbor takes its place, so one area again
	require.True(t, AreaClose(left))
	require.Len(t, r.scr.Kids, 1)
	r.layout()
	require.Equal(t, kit.NewRect(0, 0, 600, 400), kit.NodeRect(r.scr.area(0)))

	// dock into the center: one area in the other's place
	left = SplitArea(r.scr.area(0), AxisV, 0.5)
	require.NotNil(t, left)
	r.layout()
	require.True(t, AreaDock(left, r.scr.area(0), DockCenter, 0.5))
	require.Len(t, r.scr.Kids, 1)
	r.layout()
	require.Equal(t, kit.NewRect(0, 0, 600, 400), kit.NodeRect(r.scr.area(0)))

	// dock on top: the target splits and the source takes the top part
	left = SplitArea(r.scr.area(0), AxisV, 0.5)
	require.NotNil(t, left)
	r.layout()
	require.True(t, AreaDock(left, r.scr.area(0), DockTop, 0.3))
	require.Len(t, r.scr.Kids, 2)
	r.layout()
	require.Equal(t, r.scr.area(0).X, r.scr.area(1).X) // stacked
	require.NotEqual(t, r.scr.area(0).Y, r.scr.area(1).Y)
}

func TestAreaActionzonesHit(t *testing.T) {
	r := newScreenRig(t, 600)
	a := r.scr.area(0)
	require.Len(t, a.azones, 4)

	for _, az := range a.azones {
		require.Equal(t, azoneArea, az.Type)
	}
	// the bottom-left corner zone (screen space, y up)
	tot := a.totrct
	require.NotNil(t, a.actionZoneAt(tot.Xmin, tot.Ymin))
	// the window point of that corner hits the screen (favoring action zones)
	corner := spaceToWindow(kit.NodeRect(r.scr), &kit.Rect{
		Xmin: tot.Xmin, Xmax: tot.Xmin,
		Ymin: tot.Ymin, Ymax: tot.Ymin,
	})
	require.Same(t, &r.scr.Base, r.ctx.HitAt(corner.Xmin, corner.Ymin))
	require.Equal(t, kit.CursorCrosshair, r.scr.CursorAt(corner.Xmin, corner.Ymin))
}

func TestAreaEdgeDragResize(t *testing.T) {
	r := newScreenRig(t, 600)
	a := r.scr.area(0)
	require.NotNil(t, SplitArea(a, AxisV, 0.5))
	r.layout()
	r.take()

	// the divider is the vertical edge at screen x = 300
	winY := 400 - 1 - 100
	require.Equal(t, kit.CursorEW, r.scr.CursorAt(300, winY))
	r.ctx.Press(300, winY, 0)
	require.Equal(t, opMove, r.scr.op)
	r.ctx.Motion(250, winY, 0)
	r.ctx.Release(250, winY, 0)
	r.layout()
	require.Equal(t, 250, r.scr.area(0).v1.x)
	require.Equal(t, 250, r.scr.area(1).v4.x)
	require.Equal(t, 0, r.scr.op)

	// the layout change was announced
	require.True(t, hasEvent(r.take(), r.scr, kit.EvChange))

	// Escape in the middle of the drag puts the edge back
	r.ctx.Press(250, winY, 0)
	require.Equal(t, opMove, r.scr.op)
	r.ctx.Motion(200, winY, 0)
	r.ctx.Key("", "Escape", 0)
	r.layout()
	require.Equal(t, 250, r.scr.area(0).v1.x)
}

func TestAreaCornerSplitDrag(t *testing.T) {
	r := newScreenRig(t, 600)
	a := r.scr.area(0)
	require.NotNil(t, SplitArea(a, AxisV, 0.5))
	r.layout()
	r.take()

	tot := a.totrct
	corner := spaceToWindow(kit.NodeRect(r.scr), &kit.Rect{
		Xmin: tot.Xmin, Xmax: tot.Xmin,
		Ymin: tot.Ymin, Ymax: tot.Ymin,
	})
	require.Same(t, &r.scr.Base, r.ctx.HitAt(corner.Xmin, corner.Ymin))
	r.ctx.Press(corner.Xmin, corner.Ymin, 0)
	require.Equal(t, opJoin, r.scr.op)
	// drag right into the area: past the threshold, the split follows
	innerX, innerY := 500, 300
	r.ctx.Motion(innerX, innerY, 0)
	require.Greater(t, r.scr.jd.splitFac, float32(0))
	r.ctx.Release(innerX, innerY, 0)
	r.layout()
	require.Len(t, r.scr.Kids, 3)
	ev := r.take()
	require.NotNil(t, findEvent(ev, r.scr, kit.EvArea))
	require.NotNil(t, findEvent(ev, r.scr, kit.EvChange))
}

func TestRegionPropsRoundTrip(t *testing.T) {
	r := newScreenRig(t, 600)
	a := r.scr.area(0)
	hdr, _ := headerOf(t, a)
	r.layout()

	require.Equal(t, "header", RegionName(hdr))
	require.Equal(t, 1, hdr.Geom.Rowspan)
	require.Equal(t, 1, hdr.Geom.Columnspan)
	require.Equal(t, "top", RegionSide(hdr))
	require.Equal(t, 26, RegionSize(hdr))
	require.False(t, RegionHidden(hdr))
	require.False(t, RegionOverlap(hdr))

	// a header is fixed height: "size" is accepted but not applied
	require.True(t, RegionSetSize(hdr, 34))
	require.Equal(t, 26, RegionSize(hdr))
	r.layout()
	require.Equal(t, 26, hdr.H)
	require.False(t, RegionSetSize(hdr, -1))
	require.False(t, RegionSetSize(hdr, 20000))

	// a non-fixed side region takes its size
	sb := sidebar.New(sidebar.Opt{}).BaseWidget()
	require.True(t, a.Add(sb))
	r.layout()
	require.True(t, RegionSetSize(sb, 210))
	require.Equal(t, 210, RegionSize(sb))
	r.layout()
	require.Equal(t, 210, sb.W)

	checkHeaderProps(t, r, hdr)

	// one region of each type: no second header in the same area
	other := label.New("", label.Opt{}).BaseWidget()
	other.SetGeometry(kit.Geom{Rowspan: 3})
	require.True(t, RegionSetName(other, "toolbar"))
	require.Equal(t, 3, other.Geom.Rowspan)
	other.SetGeometry(kit.Geom{Rowspan: 3, Columnspan: 2})
	require.Equal(t, "toolbar", RegionName(other))
	require.True(t, a.Add(other))
	require.False(t, RegionSetName(other, "header"))
	require.False(t, RegionSetName(other, "not_a_region"))
	require.True(t, RegionSetName(other, "toolbar"))
}

func TestRegionLayoutHeaderSidebar(t *testing.T) {
	r := newScreenRig(t, 600)
	a := r.scr.area(0)
	hdr, main := headerOf(t, a)
	sb := sidebar.New(sidebar.Opt{}).BaseWidget()
	require.True(t, a.Add(sb))
	r.layout()

	require.Equal(t, kit.NewRect(0, 0, 600, 26), kit.NodeRect(hdr))
	// the sidebar overlaps the main region, so the main keeps its width
	require.Equal(t, kit.NewRect(320, 26, 600, 400), kit.NodeRect(sb)) // UI_SIDEBAR_PANEL_WIDTH
	require.Equal(t, kit.NewRect(0, 26, 600, 400), kit.NodeRect(main))

	// flip the header to the bottom
	require.True(t, RegionSetSide(hdr, "bottom"))
	r.layout()
	require.Equal(t, kit.NewRect(0, 374, 600, 400), kit.NodeRect(hdr))
	require.Equal(t, kit.NewRect(320, 0, 600, 374), kit.NodeRect(sb))
	require.Equal(t, kit.NewRect(0, 0, 600, 374), kit.NodeRect(main))

	// flip the sidebar to the left
	require.True(t, RegionSetSide(sb, "left"))
	r.layout()
	require.Equal(t, kit.NewRect(0, 0, 280, 374), kit.NodeRect(sb))
	require.Equal(t, kit.NewRect(0, 0, 600, 374), kit.NodeRect(main))

	// hiding the sidebar gives the space back
	require.True(t, RegionSetHidden(sb, true))
	r.layout()
	require.Equal(t, 0, sb.W)

	// a non-overlapping side region takes its share of the width
	ch := label.New("", label.Opt{}).BaseWidget()
	require.True(t, RegionSetName(ch, "channels"))
	require.True(t, a.Add(ch))
	require.True(t, RegionSetSide(ch, "left"))
	r.layout()
	require.Equal(t, 200, ch.W) // RGN_TYPE_CHANNELS prefsizex
	require.Equal(t, kit.NewRect(200, 0, 600, 374), kit.NodeRect(main))
}

func TestRegionOverlapToolbar(t *testing.T) {
	r := newScreenRig(t, 600)
	a := r.scr.area(0)
	_, main := headerOf(t, a)
	tb := label.New("tools", label.Opt{}).BaseWidget()
	require.True(t, RegionSetName(tb, "toolbar"))
	require.True(t, a.Add(tb))
	r.layout()

	require.True(t, regionOf(tb).Overlap)
	require.True(t, RegionOverlap(tb))
	require.Equal(t, 56, tb.W) // UI_TOOLBAR_WIDTH
	// the toolbar floats over the main region: the main keeps its width
	require.Equal(t, 600, main.W)
	require.Equal(t, tb.X, main.X)

	// overlap can be turned off; then it takes its share of the area
	require.True(t, RegionSetOverlap(tb, false))
	r.layout()
	require.False(t, regionOf(tb).Overlap)
	require.Equal(t, 56, main.X)
}

func TestMaximizeFocus(t *testing.T) {
	r := newScreenRig(t, 600)
	a := r.scr.area(0)
	hdr, _ := headerOf(t, a)
	require.NotNil(t, SplitArea(a, AxisV, 0.5))
	r.layout()

	// Ctrl+Space maximizes the area, hiding the other
	require.Equal(t, 1, r.scr.area(0).Key(&kit.InputEvent{Keysym: "space", Mods: kit.Ctrl}))
	r.layout()
	require.Equal(t, ScreenMaximized, r.scr.state)
	require.Equal(t, ScreenMaximized, r.scr.area(0).full)
	require.True(t, r.scr.area(0).Visible())
	require.False(t, r.scr.area(1).Visible())
	require.Equal(t, kit.NewRect(0, 0, 600, 400), kit.NodeRect(r.scr.area(0)))
	require.Equal(t, "maximized", AreaFull(r.scr.area(0)))

	// again restores
	require.Equal(t, 1, r.scr.area(0).Key(&kit.InputEvent{Keysym: "space", Mods: kit.Ctrl}))
	r.layout()
	require.Equal(t, ScreenNormal, r.scr.state)
	require.True(t, r.scr.area(1).Visible())

	// Ctrl+Alt+Space: focus mode hides the header
	require.Equal(t, 1, r.scr.area(0).Key(&kit.InputEvent{Keysym: "space", Mods: kit.Ctrl | kit.Alt}))
	r.layout()
	require.Equal(t, ScreenFull, r.scr.state)
	require.Equal(t, RgnFlagHidden, rgnOf(hdr).Flag&RgnFlagHidden)
	require.Equal(t, 0, rgnOf(hdr).FlagFullscreen&RgnFlagHidden) // the state to come back to
	require.False(t, r.scr.area(1).Visible())

	require.Equal(t, 1, r.scr.area(0).Key(&kit.InputEvent{Keysym: "space", Mods: kit.Ctrl}))
	r.layout()
	require.Equal(t, ScreenNormal, r.scr.state)
	require.Equal(t, 0, rgnOf(hdr).Flag&RgnFlagHidden)

	area := r.scr.area(0)
	require.True(t, area.SetFullMode(ScreenFull))
	r.layout()
	require.Equal(t, ScreenFull, r.scr.state)
	require.True(t, area.SetFullMode(ScreenNormal))
	r.layout()
	require.Equal(t, ScreenNormal, r.scr.state)
	require.Equal(t, 0, rgnOf(hdr).Flag&RgnFlagHidden)
}

func TestRegionHotkeyToggle(t *testing.T) {
	r := newScreenRig(t, 600)
	a := r.scr.area(0)
	hdr, _ := headerOf(t, a)
	r.layout()
	require.True(t, RegionSetHotkey(hdr, "n"))
	r.take()

	require.Equal(t, 1, a.Key(&kit.InputEvent{Keysym: "n"}))
	r.layout()
	require.Equal(t, 0, hdr.H)
	ev := r.take()
	e := findEvent(ev, hdr, kit.EvResize)
	require.NotNil(t, e)
	require.Equal(t, 26.0, e.a) // a = the region size
	require.Equal(t, 1.0, e.b)  // b = hidden
	require.NotNil(t, findEvent(ev, r.scr, kit.EvChange))

	require.Equal(t, 1, a.Key(&kit.InputEvent{Keysym: "n"}))
	r.layout()
	require.Equal(t, 26, hdr.H)
}

func TestScreenLayoutSaveRestore(t *testing.T) {
	layout := savedScreenLayout(t)

	require.Contains(t, layout, "\"bui_screen\": 1")
	require.Contains(t, layout, "\"areas\": [")
	require.Contains(t, layout, "\"region\": \"sidebar\"")

	// restore into a fresh screen with one area that has a header
	fresh := testScreen()
	fa := testArea("other")
	require.True(t, fresh.Add(fa))
	fh := areaheader.New(areaheader.Opt{}).BaseWidget()
	require.True(t, fa.Add(fh))
	ctx := kit.NewContext(fresh)
	ctx.Configure(600, 400)
	ctx.Layout()
	require.True(t, fresh.SetLayout(layout))
	ctx.Configure(600, 400)
	ctx.Layout()
	ctx.Layout()
	require.Len(t, fresh.Kids, 2)
	// the saved hidden state came back on the matching region
	require.True(t, RegionHidden(fresh.area(0).region(RgnHeader)))
	// the area the host has not filled keeps the saved record for its region
	require.Len(t, fresh.area(1).pendingRegions, 1)
	require.Equal(t, RgnUI, fresh.area(1).pendingRegions[0].typ)
	require.Equal(t, 210, fresh.area(1).pendingRegions[0].size)
	// when the host creates that region, the record applies at the next layout
	sb2 := sidebar.New(sidebar.Opt{}).BaseWidget()
	require.True(t, fresh.area(1).Add(sb2))
	ctx.Layout()
	ctx.Layout()
	require.Equal(t, 210, RegionSize(sb2))
	require.Empty(t, fresh.area(1).pendingRegions)

	// the saved layout round-trips
	again := fresh.Layout()
	require.True(t, fresh.SetLayout(again))
	require.Len(t, fresh.Kids, 2)

	// invalid layouts are refused and change nothing
	require.False(t, fresh.SetLayout(""))
	require.False(t, fresh.SetLayout(`{"bui_screen": 1}`))
	require.False(t, fresh.SetLayout(`{"bui_screen": 2, "verts": [], "areas": []}`))
	require.Len(t, fresh.Kids, 2)
}

func TestScreenEventsPayloads(t *testing.T) {
	r := newScreenRig(t, 600)
	a := r.scr.area(0)
	r.take()
	left := SplitArea(a, AxisV, 0.5)
	require.NotNil(t, left)
	ev := r.take()
	e := findEvent(ev, r.scr, kit.EvArea)
	require.NotNil(t, e)
	require.Equal(t, 1.0, e.a) // the new area's child index
	require.Equal(t, float64(AreaNew), e.b)
	require.NotNil(t, findEvent(ev, r.scr, kit.EvChange))

	// closing emits BK_AREA_CLOSE on the area with its index
	r.take()
	require.True(t, AreaClose(left))
	ev = r.take()
	e = findEvent(ev, left, kit.EvArea)
	require.NotNil(t, e)
	require.Equal(t, float64(AreaClosed), e.b)

	// a region resize drag emits BK_EV_RESIZE on the region: a = size, b = hidden
	sb := sidebar.New(sidebar.Opt{}).BaseWidget()
	require.True(t, a.Add(sb))
	r.layout()
	require.Equal(t, 280, sb.W)
	require.False(t, r.scr.resizeOnly)
	// the sidebar's left edge is its action zone
	r.take()
	r.ctx.Press(sb.X, 200, 0)
	require.True(t, a.rmd.active)
	r.ctx.Motion(sb.X-20, 200, 0)
	r.ctx.Release(sb.X-20, 200, 0)
	ev = r.take()
	e = findEvent(ev, sb, kit.EvResize)
	require.NotNil(t, e)
	require.Equal(t, 300.0, e.a) // the new unscaled width
	require.Equal(t, 0.0, e.b)   // shown
	r.layout()
	require.Equal(t, 300, sb.W)
	require.NotNil(t, findEvent(ev, r.scr, kit.EvChange))
}

func TestScreenTransparentConfigure(t *testing.T) {
	r := newScreenRig(t, 600)
	a := r.scr.area(0)
	screen := r.scr
	screen.SetTransparent(true)
	require.True(t, screen.Transparent())
	kit.Relayout(r.scr)
	r.layout()
	require.NotNil(t, findEvent(r.take(), r.scr, kit.EvConfigure))
	require.NotNil(t, SplitArea(a, AxisV, 0.4))
	r.layout()
	require.NotNil(t, findEvent(r.take(), r.scr, kit.EvConfigure))
}

func TestScreenCornerWindowEvent(t *testing.T) {
	r := newScreenRig(t, 600)
	a := r.scr.area(0)
	require.NotNil(t, SplitArea(a, AxisV, 0.5))
	r.layout()
	tot := a.totrct
	corner := spaceToWindow(kit.NodeRect(r.scr), &kit.Rect{
		Xmin: tot.Xmin, Xmax: tot.Xmin,
		Ymin: tot.Ymin, Ymax: tot.Ymin,
	})
	r.take()
	// Shift-drag on a corner duplicates the area into a new window
	r.ctx.Press(corner.Xmin, corner.Ymin, kit.Shift)
	require.Equal(t, opWindow, r.scr.op)
	r.ctx.Motion(corner.Xmin+40, corner.Ymin+5, kit.Shift)
	r.ctx.Release(corner.Xmin+40, corner.Ymin+5, kit.Shift)
	e := findEvent(r.take(), a, kit.EvArea)
	require.NotNil(t, e)
	require.Equal(t, float64(AreaWindow), e.b)
}

func TestLoneArea(t *testing.T) {
	kit.SetScale(1)
	kit.MeasureReset()
	a := testArea("editor")
	ctx := kit.NewContext(a)
	_ = ctx
	hdr := areaheader.New(areaheader.Opt{}).BaseWidget()
	require.True(t, a.Add(hdr))
	main := label.New("", label.Opt{}).BaseWidget()
	require.True(t, a.Add(main))
	kit.Arrange(a, 10, 20, 300, 200, testRD)
	require.Equal(t, kit.NewRect(10, 20, 310, 220), kit.NodeRect(a))
	require.Equal(t, kit.NewRect(10, 20, 310, 46), kit.NodeRect(hdr))
	require.Equal(t, kit.NewRect(10, 46, 310, 220), kit.NodeRect(main))

	// no screen: area-only operations refuse
	require.Nil(t, SplitArea(a, AxisV, 0.5))
	require.False(t, AreaClose(a))
	require.Equal(t, "", AreaFull(a))
	require.Nil(t, AreaScreen(a))
}

func TestScreenDrawPixels(t *testing.T) {
	r := newScreenRig(t, 600)
	a := r.scr.area(0)
	headerOf(t, a)
	require.NotNil(t, SplitArea(a, AxisV, 0.5))
	r.layout()
	r.render(600, 400)

	rgba32 := func(c [4]uint8) uint32 {
		return uint32(c[0])<<16 | uint32(c[1])<<8 | uint32(c[2])
	}
	// the area header of the right area
	require.Equal(t, rgba32(kit.ActiveTheme().AreaHeader), pixel(r.r, 400, 10))
	// the main region's background (a label over the region back)
	require.Equal(t, rgba32(kit.ActiveTheme().RegionBg), pixel(r.r, 400, 200))
	// the divider between the areas is the editor border
	require.Equal(t, rgba32(kit.ActiveTheme().EditorBorder), pixel(r.r, 300, 200))
	// the left area has no regions: the window back shows through
	require.Equal(t, rgba32(kit.ActiveTheme().RegionBg), pixel(r.r, 10, 200))
}

func TestRegionSizeClampsToArea(t *testing.T) {
	r := newScreenRig(t, 600)
	a := r.scr.area(0)
	_, _ = headerOf(t, a)
	ch := label.New("", label.Opt{}).BaseWidget()
	require.True(t, RegionSetName(ch, "channels"))
	require.True(t, a.Add(ch))
	require.True(t, RegionSetSize(ch, 5000)) // wider than the area
	r.layout()
	require.Equal(t, 600, ch.W)           // clamped to fit
	require.Equal(t, 600, RegionSize(ch)) // the clamped size is stored
	// the maximum drag size is the area's inner width
	require.Equal(t, 599, a.maxRegionSize(ch, aeRightToTopLeft))
}

func TestAreaHostRemoveCloses(t *testing.T) {
	r := newScreenRig(t, 600)
	left := SplitArea(r.scr.area(0), AxisV, 0.5)
	require.NotNil(t, left)
	r.layout()
	r.take()
	// the host removes an area: a neighbor takes its place
	r.scr.Remove(left)
	require.Len(t, r.scr.Kids, 1)
	r.layout()
	require.Equal(t, kit.NewRect(0, 0, 600, 400), kit.NodeRect(r.scr.area(0)))
	require.True(t, hasEvent(r.take(), r.scr, kit.EvChange))

	// the last area leaves the screen: it starts over with the next one
	r.scr.Remove(r.scr.area(0))
	require.Empty(t, r.scr.Kids)
	na := testArea("new")
	require.True(t, r.scr.Add(na))
	r.layout()
	require.Equal(t, kit.NewRect(0, 0, 600, 400), kit.NodeRect(na))
	require.Same(t, r.scr, AreaScreen(na))
}

func TestAreaAccessibleName(t *testing.T) {
	area := testArea("Viewport")
	scr := testScreen()
	scr.Add(area)
	ctx := kit.NewContext(scr)
	defer ctx.Free()
	ctx.Configure(600, 400)
	ctx.Layout()

	checkName := func(name string) {
		t.Helper()
		nodes, _ := a11y.Tree(ctx, "Workspace")
		i := slices.IndexFunc(nodes, func(n kit.A11yNode) bool { return n.Role == kit.RolePane })
		require.GreaterOrEqual(t, i, 0)
		require.Equal(t, name, nodes[i].Name)
	}
	checkName("Viewport")
	area.SetEditor("Properties")
	checkName("Properties")
}

func TestScreenAreaClassesRegistered(t *testing.T) {
	scr := testScreen()
	require.NotNil(t, scr)
	require.Equal(t, "screen", scr.Type())
	a := testArea("")
	require.NotNil(t, a)
	require.Equal(t, "area", a.Type())
	a.SetEditor("Node Editor")
	require.Equal(t, "Node Editor", a.Editor())
	// an area alone has no screen
	require.Nil(t, AreaScreen(a))
}

func TestAreaResizeOnly(t *testing.T) {
	r := newScreenRig(t, 600)
	a := r.scr.area(0)
	require.NotNil(t, SplitArea(a, AxisV, 0.5))
	r.layout()
	screen := r.scr
	screen.SetResizeOnly(true)
	require.True(t, screen.ResizeOnly())
	r.layout()
	// an area only rearranges when its rect moves or it is marked stale;
	// a relayout of it drops the action zones in resize-only mode
	kit.Relayout(r.scr.area(0))
	r.layout()
	require.Empty(t, a.azones)
	tot := a.totrct
	corner := spaceToWindow(kit.NodeRect(r.scr), &kit.Rect{
		Xmin: tot.Xmax, Xmax: tot.Xmax,
		Ymin: tot.Ymax, Ymax: tot.Ymax,
	})
	r.ctx.Press(corner.Xmin, corner.Ymin, 0)
	require.Equal(t, opNone, r.scr.op)
	r.ctx.Release(corner.Xmin, corner.Ymin, 0)
	// the edge still moves
	require.Equal(t, kit.CursorEW, r.scr.CursorAt(300, 200))
	screen.SetResizeOnly(false)
	require.False(t, screen.ResizeOnly())
}

func TestAreaContextMenuWired(t *testing.T) {
	_, ok := any(&Area{}).(kit.ContextMenuProvider)
	require.True(t, ok, "BK_cls_area.context_items")
}

func TestScreenTolerancesStayFractional(t *testing.T) {
	old := kit.Scale()
	defer kit.SetScale(old)
	kit.SetScale(1.25)
	rd := kit.NewRenderer()
	require.InDelta(t, 8.75, edgeAlignTolerance(rd), 1e-6, "7 * scale, not truncated")
	require.InDelta(t, areaMinX*1.25, areaJointolenceX(rd), 1e-6)
	require.InDelta(t, headerYUnscaled*1.25, areaJointolenceY(rd), 1e-6)
}

type areaShape struct{ x1, y1, x3, y3 int }

func screenShapes(r *screenRig) ([]areaShape, int, int) {
	var out []areaShape

	for _, a := range r.scr.areas {
		out = append(out, areaShape{a.v1.x, a.v1.y, a.v3.x, a.v3.y})
	}
	sd := r.scr

	return out, len(sd.verts), len(sd.edges)
}

func TestAreaJoinUnalignableLeavesTopology(t *testing.T) {
	r := newScreenRig(t, 600)
	bottom := r.scr.area(0)
	top := SplitArea(bottom, AxisH, 0.5)
	require.NotNil(t, top)
	left := SplitArea(top, AxisV, 0.5)
	require.NotNil(t, left)
	mid := SplitArea(top, AxisV, 0.5)
	require.NotNil(t, mid)
	// top row: left | mid | top; squeeze the right-hand area under the join tolerance
	narrow := top.v3.x - 10
	mid.v3.x, mid.v4.x = narrow, narrow
	require.Less(t, top.v3.x-top.v1.x, int(areaJointolenceX(kit.RendererOf(r.scr))))
	require.Greater(
		t,
		mid.v1.x-left.v1.x,
		int(areaJointolenceX(kit.RendererOf(r.scr))),
	) // the bottom area overhangs the middle one

	before, nverts, nedges := screenShapes(r)

	require.False(t, r.scr.joinAreasEx(bottom, mid, false))
	after, v, e := screenShapes(r)
	require.Equal(t, before, after)
	require.Equal(t, nverts, v)
	require.Equal(t, nedges, e)

	require.False(t, AreaJoin(bottom, mid))
	after, v, e = screenShapes(r)
	require.Equal(t, before, after)
	require.Equal(t, nverts, v)
	require.Equal(t, nedges, e)
}

func checkHeaderProps(t *testing.T, r *screenRig, hdr *kit.Base) {
	t.Helper()
	require.True(t, RegionSetHidden(hdr, true))
	require.True(t, RegionHidden(hdr))
	r.layout()
	require.False(t, rgnOf(hdr).Visible)
	require.Equal(t, 0, hdr.H)
	require.True(t, RegionSetHidden(hdr, false))
	r.layout()
	require.Equal(t, 26, hdr.H)

	// a header type never overlaps
	require.False(t, RegionSetOverlap(hdr, true))
	require.True(t, RegionSetOverlap(hdr, false))

	require.True(t, RegionSetResizable(hdr, false))
	require.False(t, RegionResizable(hdr))
	require.True(t, RegionSetResizable(hdr, true))
	require.True(t, RegionResizable(hdr))

	require.True(t, RegionSetMaxSize(hdr, 120))
	require.Equal(t, 120, RegionMaxSize(hdr))
	require.False(t, RegionSetMaxSize(hdr, -1))

	// side must be one the type allows
	require.True(t, RegionSetSide(hdr, "bottom"))
	require.Equal(t, "bottom", RegionSide(hdr))
	require.False(t, RegionSetSide(hdr, "left"))
	require.True(t, RegionSetSide(hdr, "top"))

	// hotkey: parsed and stored, "" clears
	require.True(t, RegionSetHotkey(hdr, "n"))
	require.Equal(t, "n", RegionHotkey(hdr))
	require.True(t, RegionSetHotkey(hdr, "ctrl+]"))
	require.Equal(t, "ctrl+]", RegionHotkey(hdr))
	require.True(t, RegionSetHotkey(hdr, ""))
	require.Equal(t, "", RegionHotkey(hdr))
}

func savedScreenLayout(t *testing.T) string {
	t.Helper()
	r := newScreenRig(t, 600)
	a := r.scr.area(0)
	hdr, _ := headerOf(t, a)
	require.NotNil(t, SplitArea(a, AxisV, 0.5))
	sb := sidebar.New(sidebar.Opt{}).BaseWidget()
	require.True(t, r.scr.area(1).Add(sb))
	r.layout()
	require.True(t, RegionSetSize(sb, 210))
	require.True(t, RegionSetHidden(hdr, true))
	r.layout()

	return r.scr.Layout()
}

var testRD = kit.NewRenderer()

func testFrame(r *gpu.Raster) {
	testRD.BeginFrame(r, r.Width(), r.Height())
}

func pixel(r *gpu.Raster, x, y int) uint32 {
	return r.Pixels()[y*r.Width()+x]
}

// rawOf maps a delivered event back to (node, kind, ref, a, b).
func rawOf(e kit.Event) (*kit.Base, int, any, float64, float64) {
	switch ev := e.(type) {
	case kit.ChangeEvent:
		return ev.N, kit.EvChange, ev.Item, ev.A, ev.B
	case kit.ToggleEvent:
		return ev.N, kit.EvToggle, ev.Item, float64(ev.Column), kit.Btof(ev.On)
	case kit.MoveEvent:
		return ev.N, kit.EvMove, nil, float64(ev.From), float64(ev.To)
	case kit.RenameEvent:
		return ev.N, kit.EvRename, nil, float64(ev.Row), 0
	case kit.ActivateEvent:
		return ev.N, kit.EvActivate, nil, float64(ev.Index), 0
	case kit.ClickEvent:
		return ev.N, kit.EvClick, nil, ev.Index, 0
	case kit.SubmitEvent:
		return ev.N, kit.EvSubmit, nil, ev.A, ev.B
	case kit.BrowseEvent:
		return ev.N, kit.EvBrowse, nil, 0, 0
	case kit.ViewEvent:
		return ev.N, kit.EvView, nil, 0, 0
	case kit.ScrollEvent:
		return ev.N, kit.EvScroll, nil, float64(ev.Mode), ev.Amount
	case kit.ConfigureEvent:
		return ev.N, kit.EvConfigure, nil, float64(ev.W), float64(ev.H)
	case kit.AreaEvent:
		return ev.N, kit.EvArea, nil, float64(ev.A), float64(ev.B)
	case kit.ResizeEvent:
		return ev.N, kit.EvResize, nil, float64(ev.Side), kit.Btof(ev.Active)
	case kit.CallEvent:
		return ev.N, kit.EvCall, ev.Fn, 0, 0
	case kit.RawEvent:
		return ev.N, int(ev.Kind), ev.Ref, ev.A, ev.B
	}

	return rawInput(e)
}

func rawInput(e kit.Event) (*kit.Base, int, any, float64, float64) {
	switch ev := e.(type) {
	case kit.GestureEvent:
		ref := strconv.Itoa(ev.Mods) + " " + strconv.Itoa(ev.Kind) + " " + strconv.Itoa(ev.X) + " " + strconv.Itoa(ev.Y)

		return ev.N, kit.EvGesture, ref, float64(ev.Amount), 0
	case kit.KeyEvent:
		if ev.Down {
			return ev.N, kit.EvKey, ev.Text + "\t" + ev.Keysym, float64(ev.Mods), 0
		}

		return ev.N, kit.EvKeyRelease, "\t" + ev.Keysym, float64(ev.Mods), 0
	case kit.KeyReleaseEvent:
		return ev.N, kit.EvKeyRelease, "\t" + ev.Keysym, float64(ev.Mods), 0
	case kit.WheelEvent:
		ref := strconv.Itoa(
			ev.Mods,
		) + " " + strconv.Itoa(
			ev.Button,
		) + " " + strconv.Itoa(
			ev.Phase,
		) + " " + strconv.Itoa(
			ev.Lx,
		) + " " + strconv.Itoa(
			ev.Ly,
		)

		return ev.N, kit.EvWheel, ref, ev.Delta, ev.Precise
	case kit.PointerEvent:
		ref := strconv.Itoa(ev.Mods) + " " + strconv.Itoa(ev.Button)

		return ev.N, int(ev.Kind), ref, float64(ev.X), float64(ev.Y)
	}

	return nil, 0, nil, 0, 0
}
