// Tests for the screen/area/region subsystem: layout shapes, the area
// operators, action zones and edge resizing, region properties and layout,
// maximize/focus, the saved layout, event payloads and drawn pixels.
//
// SPDX-License-Identifier: GPL-3.0-or-later
package kit

import (
	"testing"

	"github.com/emad-elsaid/bui-go/core"
	"github.com/emad-elsaid/bui-go/gpu"
	"github.com/stretchr/testify/require"
)

type screenEvent struct {
	node *Node
	kind int
	ref  any
	a, b float64
}

type screenRig struct {
	scr    *Node
	ctx    *Context
	r      *gpu.Raster
	events []screenEvent
}

func newScreenRig(t *testing.T, w, h int, areas int) *screenRig {
	t.Helper()
	SetScale(1)
	MeasureReset()
	scr := NewScreen()
	for i := 0; i < areas; i++ {
		require.True(t, scr.Add(NewArea("editor")))
	}
	rig := &screenRig{scr: scr, r: gpu.NewRaster(w, h)}
	rig.ctx = NewContext(scr)
	rig.ctx.Tap = func(e Event) {
		n, kind, ref, a, b := rawOf(e)
		_ = n
		_ = kind
		_ = ref
		_ = a
		_ = b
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

// area is the area's data in the screen, in child order.
func (r *screenRig) area(i int) *areaData { return areaOf(r.scr.Kids[i]) }

// headerOf adds an area header and a main label to an area.
func headerOf(t *testing.T, area *Node) (*Node, *Node) {
	t.Helper()
	hdr := NewNode("areaheader")
	require.True(t, area.Add(hdr))
	main := NewNode("label")
	main.Text = "main"
	require.True(t, area.Add(main))
	return hdr, main
}

func hasEvent(events []screenEvent, n *Node, kind int) bool {
	return findEvent(events, n, kind) != nil
}

func findEvent(events []screenEvent, n *Node, kind int) *screenEvent {
	for i := range events {
		if events[i].node == n && events[i].kind == kind {
			return &events[i]
		}
	}
	return nil
}

func getStr(t *testing.T, n *Node, key string) string {
	t.Helper()
	v, ok := getPropStr(n, key)
	require.True(t, ok, key)
	return v
}

func TestScreenAreaLayout(t *testing.T) {
	r := newScreenRig(t, 600, 400, 1)
	a := r.scr.Kids[0]
	require.Equal(t, Rect{0, 0, 600, 400}, a.nodeRect())

	hdr, main := headerOf(t, a)
	r.layout()
	require.Equal(t, "areaheader", hdr.Type())
	require.Equal(t, Rect{0, 0, 600, 26}, hdr.nodeRect()) // headerY at scale 1
	require.Equal(t, Rect{0, 26, 600, 400}, main.nodeRect())
	require.Equal(t, RgnHeader, hdr.Rgn.Type)
	require.Equal(t, RgnAlignTop, hdr.Rgn.Alignment)

	// the main region is the one without a region type
	require.Nil(t, main.Rgn)
	require.Nil(t, regionOf(main))
	require.NotNil(t, areaRegionFind(a, RgnWindow))
	require.Nil(t, areaRegionFind(a, RgnToolHeader))
}

func TestAreaSplitShapes(t *testing.T) {
	r := newScreenRig(t, 600, 400, 1)
	a := r.scr.Kids[0]
	left := AreaSplit(a, AxisV, 0.5)
	require.NotNil(t, left)
	require.Len(t, r.scr.Kids, 2)
	// the original area keeps the right half; the new one is the left
	require.Same(t, a, r.scr.Kids[0])
	require.Same(t, left, r.scr.Kids[1])
	r.layout()

	rightA, leftA := r.area(0), r.area(1)
	require.Equal(t, 300, leftA.v4.x) // the divider vertex
	require.Equal(t, 300, rightA.v1.x)
	require.Equal(t, 0, leftA.v1.x)
	require.Equal(t, 599, rightA.v4.x)
	// inner rects: 2 px border at the window edges and 2 at the divider
	require.Equal(t, Rect{2, 2, 299, 398}, r.scr.Kids[1].nodeRect())
	require.Equal(t, Rect{302, 2, 598, 398}, r.scr.Kids[0].nodeRect())

	// splitting the right area horizontally puts the new area on top
	top := AreaSplit(r.scr.Kids[0], AxisH, 0.7)
	require.NotNil(t, top)
	require.Len(t, r.scr.Kids, 3)
	r.layout()
	require.Less(t, top.Y, r.scr.Kids[0].Y)

	// join the top back into the area below it
	require.True(t, AreaJoin(r.scr.Kids[0], top))
	require.Len(t, r.scr.Kids, 2)
}

func TestAreaSplitTooSmall(t *testing.T) {
	r := newScreenRig(t, 40, 400, 1)
	require.Nil(t, AreaSplit(r.scr.Kids[0], AxisV, 0.5))
	require.Len(t, r.scr.Kids, 1)
}

func TestAreaJoinCloseSwapDock(t *testing.T) {
	r := newScreenRig(t, 600, 400, 1)
	a := r.scr.Kids[0]
	left := AreaSplit(a, AxisV, 0.5)
	require.NotNil(t, left)
	r.layout()

	// swap: the areas trade places
	require.True(t, AreaSwap(a, left))
	r.layout()
	require.Less(t, r.scr.Kids[0].X, r.scr.Kids[1].X) // a took the left half
	require.True(t, AreaSwap(a, left))
	r.layout()
	require.Greater(t, r.scr.Kids[0].X, r.scr.Kids[1].X)

	// close: a neighbor takes its place, so one area again
	require.True(t, AreaClose(left))
	require.Len(t, r.scr.Kids, 1)
	r.layout()
	require.Equal(t, Rect{0, 0, 600, 400}, r.scr.Kids[0].nodeRect())

	// dock into the center: one area in the other's place
	left = AreaSplit(r.scr.Kids[0], AxisV, 0.5)
	require.NotNil(t, left)
	r.layout()
	require.True(t, AreaDock(left, r.scr.Kids[0], DockCenter, 0.5))
	require.Len(t, r.scr.Kids, 1)
	r.layout()
	require.Equal(t, Rect{0, 0, 600, 400}, r.scr.Kids[0].nodeRect())

	// dock on top: the target splits and the source takes the top part
	left = AreaSplit(r.scr.Kids[0], AxisV, 0.5)
	require.NotNil(t, left)
	r.layout()
	require.True(t, AreaDock(left, r.scr.Kids[0], DockTop, 0.3))
	require.Len(t, r.scr.Kids, 2)
	r.layout()
	require.Equal(t, r.scr.Kids[0].X, r.scr.Kids[1].X) // stacked
	require.NotEqual(t, r.scr.Kids[0].Y, r.scr.Kids[1].Y)
}

func TestAreaActionzonesHit(t *testing.T) {
	r := newScreenRig(t, 600, 400, 1)
	a := r.scr.Kids[0]
	ad := areaOf(a)
	require.Len(t, ad.azones, 4)
	for _, az := range ad.azones {
		require.Equal(t, azoneArea, az.Type)
	}
	// the bottom-left corner zone (screen space, y up)
	tot := ad.totrct
	require.NotNil(t, areaActionzoneFindXY(ad, tot.Xmin, tot.Ymin))
	// the window point of that corner hits the screen (favoring action zones)
	corner := spaceToWindow(r.scr, &core.Rcti{Xmin: tot.Xmin, Xmax: tot.Xmin,
		Ymin: tot.Ymin, Ymax: tot.Ymin})
	require.Same(t, r.scr, r.ctx.HitAt(corner.Xmin, corner.Ymin))
	require.Equal(t, CursorCrosshair, screenCursorAt(r.scr, corner.Xmin, corner.Ymin))
}

func TestAreaEdgeDragResize(t *testing.T) {
	r := newScreenRig(t, 600, 400, 1)
	a := r.scr.Kids[0]
	require.NotNil(t, AreaSplit(a, AxisV, 0.5))
	r.layout()
	r.take()

	// the divider is the vertical edge at screen x = 300
	winY := 400 - 1 - 100
	require.Equal(t, CursorEW, screenCursorAt(r.scr, 300, winY))
	r.ctx.Press(300, winY, 0)
	require.Equal(t, opMove, screenDataOf(r.scr).op)
	r.ctx.Motion(250, winY, 0)
	r.ctx.Release(250, winY, 0)
	r.layout()
	require.Equal(t, 250, r.area(0).v1.x)
	require.Equal(t, 250, r.area(1).v4.x)
	require.Equal(t, 0, screenDataOf(r.scr).op)

	// the layout change was announced
	require.True(t, hasEvent(r.take(), r.scr, EvChange))

	// Escape in the middle of the drag puts the edge back
	r.ctx.Press(250, winY, 0)
	require.Equal(t, opMove, screenDataOf(r.scr).op)
	r.ctx.Motion(200, winY, 0)
	r.ctx.Key("", "Escape", 0)
	r.layout()
	require.Equal(t, 250, r.area(0).v1.x)
}

func TestAreaCornerSplitDrag(t *testing.T) {
	r := newScreenRig(t, 600, 400, 1)
	a := r.scr.Kids[0]
	require.NotNil(t, AreaSplit(a, AxisV, 0.5))
	r.layout()
	r.take()

	ad := areaOf(r.scr.Kids[0]) // the right area
	tot := ad.totrct
	corner := spaceToWindow(r.scr, &core.Rcti{Xmin: tot.Xmin, Xmax: tot.Xmin,
		Ymin: tot.Ymin, Ymax: tot.Ymin})
	require.Same(t, r.scr, r.ctx.HitAt(corner.Xmin, corner.Ymin))
	r.ctx.Press(corner.Xmin, corner.Ymin, 0)
	require.Equal(t, opJoin, screenDataOf(r.scr).op)
	// drag right into the area: past the threshold, the split follows
	innerX, innerY := 500, 300
	r.ctx.Motion(innerX, innerY, 0)
	require.Greater(t, screenDataOf(r.scr).jd.splitFac, float32(0))
	r.ctx.Release(innerX, innerY, 0)
	r.layout()
	require.Len(t, r.scr.Kids, 3)
	ev := r.take()
	require.NotNil(t, findEvent(ev, r.scr, EvArea))
	require.NotNil(t, findEvent(ev, r.scr, EvChange))
}

func TestRegionPropsRoundTrip(t *testing.T) {
	r := newScreenRig(t, 600, 400, 1)
	a := r.scr.Kids[0]
	hdr, _ := headerOf(t, a)
	r.layout()

	require.Equal(t, "header", getStr(t, hdr, "region"))
	require.Equal(t, "top", getStr(t, hdr, "side"))
	require.Equal(t, 26.0, getPropNum(hdr, "size"))
	require.Equal(t, 0.0, getPropNum(hdr, "hidden"))
	require.Equal(t, 0.0, getPropNum(hdr, "overlap"))

	// a header is fixed height: "size" is accepted but not applied
	require.True(t, setPropNum(hdr, "size", 34))
	require.Equal(t, 26.0, getPropNum(hdr, "size"))
	r.layout()
	require.Equal(t, 26, hdr.H)
	require.False(t, setPropNum(hdr, "size", -1))
	require.False(t, setPropNum(hdr, "size", 20000))

	// a non-fixed side region takes its size
	sb := NewNode("sidebar")
	require.True(t, a.Add(sb))
	r.layout()
	require.True(t, setPropNum(sb, "size", 210))
	require.Equal(t, 210.0, getPropNum(sb, "size"))
	r.layout()
	require.Equal(t, 210, sb.W)

	require.True(t, setPropNum(hdr, "hidden", 1))
	require.Equal(t, 1.0, getPropNum(hdr, "hidden"))
	r.layout()
	require.False(t, hdr.Rgn.Visible)
	require.Equal(t, 0, hdr.H)
	require.True(t, setPropNum(hdr, "hidden", 0))
	r.layout()
	require.Equal(t, 26, hdr.H)

	// a header type never overlaps
	require.False(t, setPropNum(hdr, "overlap", 1))
	require.True(t, setPropNum(hdr, "overlap", 0))

	require.True(t, setPropNum(hdr, "resizable", 0))
	require.Equal(t, 0.0, getPropNum(hdr, "resizable"))
	require.True(t, setPropNum(hdr, "resizable", 1))
	require.Equal(t, 1.0, getPropNum(hdr, "resizable"))

	require.True(t, setPropNum(hdr, "maxsize", 120))
	require.Equal(t, 120.0, getPropNum(hdr, "maxsize"))
	require.False(t, setPropNum(hdr, "maxsize", -1))

	// side must be one the type allows
	require.True(t, setPropStr(hdr, "side", "bottom"))
	require.Equal(t, "bottom", getStr(t, hdr, "side"))
	require.False(t, setPropStr(hdr, "side", "left"))
	require.True(t, setPropStr(hdr, "side", "top"))

	// hotkey: parsed and stored, "" clears
	require.True(t, setPropStr(hdr, "hotkey", "n"))
	require.Equal(t, "n", getStr(t, hdr, "hotkey"))
	require.True(t, setPropStr(hdr, "hotkey", "ctrl+]"))
	require.Equal(t, "ctrl+]", getStr(t, hdr, "hotkey"))
	require.True(t, setPropStr(hdr, "hotkey", ""))
	require.Equal(t, "", getStr(t, hdr, "hotkey"))

	// one region of each type: no second header in the same area
	other := NewNode("label")
	require.True(t, setPropStr(other, "region", "toolbar"))
	require.True(t, a.Add(other))
	require.False(t, setPropStr(other, "region", "header"))
	require.False(t, setPropStr(other, "region", "not_a_region"))
	require.True(t, setPropStr(other, "region", "toolbar"))
}

func TestRegionLayoutHeaderSidebar(t *testing.T) {
	r := newScreenRig(t, 600, 400, 1)
	a := r.scr.Kids[0]
	hdr, main := headerOf(t, a)
	sb := NewNode("sidebar")
	require.True(t, a.Add(sb))
	r.layout()

	require.Equal(t, Rect{0, 0, 600, 26}, hdr.nodeRect())
	// the sidebar overlaps the main region, so the main keeps its width
	require.Equal(t, Rect{320, 26, 600, 400}, sb.nodeRect()) // UI_SIDEBAR_PANEL_WIDTH
	require.Equal(t, Rect{0, 26, 600, 400}, main.nodeRect())

	// flip the header to the bottom
	require.True(t, setPropStr(hdr, "side", "bottom"))
	r.layout()
	require.Equal(t, Rect{0, 374, 600, 400}, hdr.nodeRect())
	require.Equal(t, Rect{320, 0, 600, 374}, sb.nodeRect())
	require.Equal(t, Rect{0, 0, 600, 374}, main.nodeRect())

	// flip the sidebar to the left
	require.True(t, setPropStr(sb, "side", "left"))
	r.layout()
	require.Equal(t, Rect{0, 0, 280, 374}, sb.nodeRect())
	require.Equal(t, Rect{0, 0, 600, 374}, main.nodeRect())

	// hiding the sidebar gives the space back
	require.True(t, setPropNum(sb, "hidden", 1))
	r.layout()
	require.Equal(t, 0, sb.W)

	// a non-overlapping side region takes its share of the width
	ch := NewNode("label")
	require.True(t, setPropStr(ch, "region", "channels"))
	require.True(t, a.Add(ch))
	require.True(t, setPropStr(ch, "side", "left"))
	r.layout()
	require.Equal(t, 200, ch.W) // RGN_TYPE_CHANNELS prefsizex
	require.Equal(t, Rect{200, 0, 600, 374}, main.nodeRect())
}

func TestRegionOverlapToolbar(t *testing.T) {
	r := newScreenRig(t, 600, 400, 1)
	a := r.scr.Kids[0]
	_, main := headerOf(t, a)
	tb := NewNode("label")
	tb.Text = "tools"
	require.True(t, setPropStr(tb, "region", "toolbar"))
	require.True(t, a.Add(tb))
	r.layout()

	require.True(t, regionOf(tb).Overlap)
	require.Equal(t, 1.0, getPropNum(tb, "overlap"))
	require.Equal(t, 56, tb.W) // UI_TOOLBAR_WIDTH
	// the toolbar floats over the main region: the main keeps its width
	require.Equal(t, 600, main.W)
	require.Equal(t, tb.X, main.X)

	// overlap can be turned off; then it takes its share of the area
	require.True(t, setPropNum(tb, "overlap", 0))
	r.layout()
	require.False(t, regionOf(tb).Overlap)
	require.Equal(t, 56, main.X)
}

func TestMaximizeFocus(t *testing.T) {
	r := newScreenRig(t, 600, 400, 1)
	a := r.scr.Kids[0]
	hdr, _ := headerOf(t, a)
	require.NotNil(t, AreaSplit(a, AxisV, 0.5))
	r.layout()

	// Ctrl+Space maximizes the area, hiding the other
	require.Equal(t, 1, areaKey(r.scr.Kids[0], &InputEvent{Keysym: "space", Mods: Ctrl}))
	r.layout()
	require.Equal(t, ScreenMaximized, screenDataOf(r.scr).state)
	require.Equal(t, ScreenMaximized, r.area(0).full)
	require.True(t, r.scr.Kids[0].Visible())
	require.False(t, r.scr.Kids[1].Visible())
	require.Equal(t, Rect{0, 0, 600, 400}, r.scr.Kids[0].nodeRect())
	require.Equal(t, "maximized", getStr(t, r.scr.Kids[0], "full"))

	// again restores
	require.Equal(t, 1, areaKey(r.scr.Kids[0], &InputEvent{Keysym: "space", Mods: Ctrl}))
	r.layout()
	require.Equal(t, ScreenNormal, screenDataOf(r.scr).state)
	require.True(t, r.scr.Kids[1].Visible())

	// Ctrl+Alt+Space: focus mode hides the header
	require.Equal(t, 1, areaKey(r.scr.Kids[0], &InputEvent{Keysym: "space", Mods: Ctrl | Alt}))
	r.layout()
	require.Equal(t, ScreenFull, screenDataOf(r.scr).state)
	require.Equal(t, RgnFlagHidden, hdr.Rgn.Flag&RgnFlagHidden)
	require.Equal(t, 0, hdr.Rgn.FlagFullscreen&RgnFlagHidden) // the state to come back to
	require.False(t, r.scr.Kids[1].Visible())

	require.Equal(t, 1, areaKey(r.scr.Kids[0], &InputEvent{Keysym: "space", Mods: Ctrl}))
	r.layout()
	require.Equal(t, ScreenNormal, screenDataOf(r.scr).state)
	require.Equal(t, 0, hdr.Rgn.Flag&RgnFlagHidden)

	// the "full" property sets and restores it too
	require.True(t, setPropStr(r.scr.Kids[0], "full", "focus"))
	r.layout()
	require.Equal(t, ScreenFull, screenDataOf(r.scr).state)
	require.True(t, setPropStr(r.scr.Kids[0], "full", ""))
	r.layout()
	require.Equal(t, ScreenNormal, screenDataOf(r.scr).state)
	require.Equal(t, 0, hdr.Rgn.Flag&RgnFlagHidden)
}

func TestRegionHotkeyToggle(t *testing.T) {
	r := newScreenRig(t, 600, 400, 1)
	a := r.scr.Kids[0]
	hdr, _ := headerOf(t, a)
	r.layout()
	require.True(t, setPropStr(hdr, "hotkey", "n"))
	r.take()

	require.Equal(t, 1, areaKey(a, &InputEvent{Keysym: "n"}))
	r.layout()
	require.Equal(t, 0, hdr.H)
	ev := r.take()
	e := findEvent(ev, hdr, EvResize)
	require.NotNil(t, e)
	require.Equal(t, 26.0, e.a) // a = the region size
	require.Equal(t, 1.0, e.b)  // b = hidden
	require.NotNil(t, findEvent(ev, r.scr, EvChange))

	require.Equal(t, 1, areaKey(a, &InputEvent{Keysym: "n"}))
	r.layout()
	require.Equal(t, 26, hdr.H)
}

func TestScreenLayoutSaveRestore(t *testing.T) {
	r := newScreenRig(t, 600, 400, 1)
	a := r.scr.Kids[0]
	hdr, _ := headerOf(t, a)
	require.NotNil(t, AreaSplit(a, AxisV, 0.5))
	sb := NewNode("sidebar")
	require.True(t, r.scr.Kids[1].Add(sb))
	r.layout()
	require.True(t, setPropNum(sb, "size", 210))
	require.True(t, setPropNum(hdr, "hidden", 1))
	r.layout()

	layout := getStr(t, r.scr, "layout")
	require.Contains(t, layout, "\"bui_screen\": 1")
	require.Contains(t, layout, "\"areas\": [")
	require.Contains(t, layout, "\"region\": \"sidebar\"")

	// restore into a fresh screen with one area that has a header
	fresh := NewScreen()
	fa := NewArea("other")
	require.True(t, fresh.Add(fa))
	fh := NewNode("areaheader")
	require.True(t, fa.Add(fh))
	ctx := NewContext(fresh)
	ctx.Configure(600, 400)
	ctx.Layout()
	require.True(t, setPropStr(fresh, "layout", layout))
	ctx.Configure(600, 400)
	ctx.Layout()
	ctx.Layout()
	require.Len(t, fresh.Kids, 2)
	// the saved hidden state came back on the matching region
	require.Equal(t, 1.0, getPropNum(areaRegionFind(fresh.Kids[0], RgnHeader), "hidden"))
	// the area the host has not filled keeps the saved record for its region
	require.Len(t, areaOf(fresh.Kids[1]).pendingRegions, 1)
	require.Equal(t, RgnUI, areaOf(fresh.Kids[1]).pendingRegions[0].typ)
	require.Equal(t, 210, areaOf(fresh.Kids[1]).pendingRegions[0].size)
	// when the host creates that region, the record applies at the next layout
	sb2 := NewNode("sidebar")
	require.True(t, fresh.Kids[1].Add(sb2))
	ctx.Layout()
	ctx.Layout()
	require.Equal(t, 210.0, getPropNum(sb2, "size"))
	require.Empty(t, areaOf(fresh.Kids[1]).pendingRegions)

	// the saved layout round-trips
	again := getStr(t, fresh, "layout")
	require.True(t, setPropStr(fresh, "layout", again))
	require.Len(t, fresh.Kids, 2)

	// invalid layouts are refused and change nothing
	require.False(t, setPropStr(fresh, "layout", ""))
	require.False(t, setPropStr(fresh, "layout", `{"bui_screen": 1}`))
	require.False(t, setPropStr(fresh, "layout", `{"bui_screen": 2, "verts": [], "areas": []}`))
	require.Len(t, fresh.Kids, 2)
}

func TestScreenEventsPayloads(t *testing.T) {
	r := newScreenRig(t, 600, 400, 1)
	a := r.scr.Kids[0]
	r.take()
	left := AreaSplit(a, AxisV, 0.5)
	require.NotNil(t, left)
	ev := r.take()
	e := findEvent(ev, r.scr, EvArea)
	require.NotNil(t, e)
	require.Equal(t, 1.0, e.a) // the new area's child index
	require.Equal(t, float64(AreaNew), e.b)
	require.NotNil(t, findEvent(ev, r.scr, EvChange))

	// closing emits BK_AREA_CLOSE on the area with its index
	r.take()
	require.True(t, AreaClose(left))
	ev = r.take()
	e = findEvent(ev, left, EvArea)
	require.NotNil(t, e)
	require.Equal(t, float64(AreaClosed), e.b)

	// a region resize drag emits BK_EV_RESIZE on the region: a = size, b = hidden
	sb := NewNode("sidebar")
	require.True(t, a.Add(sb))
	r.layout()
	require.Equal(t, 280, sb.W)
	require.False(t, screenDataOf(r.scr).resizeOnly)
	// the sidebar's left edge is its action zone
	r.take()
	r.ctx.Press(sb.X, 200, 0)
	require.True(t, areaOf(a).rmd.active)
	r.ctx.Motion(sb.X-20, 200, 0)
	r.ctx.Release(sb.X-20, 200, 0)
	ev = r.take()
	e = findEvent(ev, sb, EvResize)
	require.NotNil(t, e)
	require.Equal(t, 300.0, e.a) // the new unscaled width
	require.Equal(t, 0.0, e.b)   // shown
	r.layout()
	require.Equal(t, 300, sb.W)
	require.NotNil(t, findEvent(ev, r.scr, EvChange))
}

func TestScreenTransparentConfigure(t *testing.T) {
	r := newScreenRig(t, 600, 400, 1)
	a := r.scr.Kids[0]
	require.True(t, setPropNum(r.scr, "transparent", 1))
	require.Equal(t, 1.0, getPropNum(r.scr, "transparent"))
	relayout(r.scr)
	r.layout()
	require.NotNil(t, findEvent(r.take(), r.scr, EvConfigure))
	require.NotNil(t, AreaSplit(a, AxisV, 0.4))
	r.layout()
	require.NotNil(t, findEvent(r.take(), r.scr, EvConfigure))
}

func TestScreenCornerWindowEvent(t *testing.T) {
	r := newScreenRig(t, 600, 400, 1)
	a := r.scr.Kids[0]
	require.NotNil(t, AreaSplit(a, AxisV, 0.5))
	r.layout()
	ad := areaOf(a)
	tot := ad.totrct
	corner := spaceToWindow(r.scr, &core.Rcti{Xmin: tot.Xmin, Xmax: tot.Xmin,
		Ymin: tot.Ymin, Ymax: tot.Ymin})
	r.take()
	// Shift-drag on a corner duplicates the area into a new window
	r.ctx.Press(corner.Xmin, corner.Ymin, Shift)
	require.Equal(t, opWindow, screenDataOf(r.scr).op)
	r.ctx.Motion(corner.Xmin+40, corner.Ymin+5, Shift)
	r.ctx.Release(corner.Xmin+40, corner.Ymin+5, Shift)
	e := findEvent(r.take(), a, EvArea)
	require.NotNil(t, e)
	require.Equal(t, float64(AreaWindow), e.b)
}

func TestLoneArea(t *testing.T) {
	SetScale(1)
	MeasureReset()
	a := NewArea("editor")
	ctx := NewContext(a)
	_ = ctx
	hdr := NewNode("areaheader")
	require.True(t, a.Add(hdr))
	main := NewNode("label")
	require.True(t, a.Add(main))
	Arrange(a, 10, 20, 300, 200, testRD)
	require.Equal(t, Rect{10, 20, 310, 220}, a.nodeRect())
	require.Equal(t, Rect{10, 20, 310, 46}, hdr.nodeRect())
	require.Equal(t, Rect{10, 46, 310, 220}, main.nodeRect())

	// no screen: area-only operations refuse
	require.Nil(t, AreaSplit(a, AxisV, 0.5))
	require.False(t, AreaClose(a))
	require.Equal(t, "", getStr(t, a, "full"))
	require.Nil(t, ScreenOf(a))
}

func TestScreenDrawPixels(t *testing.T) {
	r := newScreenRig(t, 600, 400, 1)
	a := r.scr.Kids[0]
	headerOf(t, a)
	require.NotNil(t, AreaSplit(a, AxisV, 0.5))
	r.layout()
	r.render(600, 400)

	rgba32 := func(c [4]uint8) uint32 {
		return uint32(c[0])<<16 | uint32(c[1])<<8 | uint32(c[2])
	}
	// the area header of the right area
	require.Equal(t, rgba32(activeTheme.AreaHeader), pixel(r.r, 400, 10))
	// the main region's background (a label over the region back)
	require.Equal(t, rgba32(activeTheme.RegionBg), pixel(r.r, 400, 200))
	// the divider between the areas is the editor border
	require.Equal(t, rgba32(activeTheme.EditorBorder), pixel(r.r, 300, 200))
	// the left area has no regions: the window back shows through
	require.Equal(t, rgba32(activeTheme.RegionBg), pixel(r.r, 10, 200))
}

func TestRegionSizeClampsToArea(t *testing.T) {
	r := newScreenRig(t, 600, 400, 1)
	a := r.scr.Kids[0]
	_, _ = headerOf(t, a)
	ch := NewNode("label")
	require.True(t, setPropStr(ch, "region", "channels"))
	require.True(t, a.Add(ch))
	require.True(t, setPropNum(ch, "size", 5000)) // wider than the area
	r.layout()
	require.Equal(t, 600, ch.W)                     // clamped to fit
	require.Equal(t, 600.0, getPropNum(ch, "size")) // the clamped size is stored
	// the maximum drag size is the area's inner width
	require.Equal(t, 599, areaMaxRegionsize(areaOf(a), ch, aeRightToTopLeft))
}

func TestAreaHostRemoveCloses(t *testing.T) {
	r := newScreenRig(t, 600, 400, 1)
	left := AreaSplit(r.scr.Kids[0], AxisV, 0.5)
	require.NotNil(t, left)
	r.layout()
	r.take()
	// the host removes an area: a neighbor takes its place
	r.scr.Remove(left)
	require.Len(t, r.scr.Kids, 1)
	r.layout()
	require.Equal(t, Rect{0, 0, 600, 400}, r.scr.Kids[0].nodeRect())
	require.True(t, hasEvent(r.take(), r.scr, EvChange))

	// the last area leaves the screen: it starts over with the next one
	r.scr.Remove(r.scr.Kids[0])
	require.Empty(t, r.scr.Kids)
	na := NewArea("new")
	require.True(t, r.scr.Add(na))
	r.layout()
	require.Equal(t, Rect{0, 0, 600, 400}, na.nodeRect())
	require.Same(t, r.scr, ScreenOf(na))
}

func TestScreenAreaClassesRegistered(t *testing.T) {
	scr := NewNode("screen")
	require.NotNil(t, scr)
	require.Equal(t, "screen", scr.Type())
	a := NewNode("area")
	require.NotNil(t, a)
	require.Equal(t, "area", a.Type())
	require.NotNil(t, ClassFind("screen"))
	require.NotNil(t, ClassFind("area"))
	// "editor" is the area's text property
	require.True(t, setPropStr(a, "editor", "Node Editor"))
	require.Equal(t, "Node Editor", getStr(t, a, "editor"))
	// an area alone has no screen
	require.Nil(t, ScreenOf(a))
}

func TestAreaResizeOnly(t *testing.T) {
	r := newScreenRig(t, 600, 400, 1)
	a := r.scr.Kids[0]
	require.NotNil(t, AreaSplit(a, AxisV, 0.5))
	r.layout()
	require.True(t, setPropStr(r.scr, "ops", "resize"))
	require.Equal(t, "resize", getStr(t, r.scr, "ops"))
	r.layout()
	// an area only rearranges when its rect moves or it is marked stale;
	// a relayout of it drops the action zones in resize-only mode
	relayout(r.scr.Kids[0])
	r.layout()
	ad := areaOf(r.scr.Kids[0])
	require.Empty(t, ad.azones)
	tot := ad.totrct
	corner := spaceToWindow(r.scr, &core.Rcti{Xmin: tot.Xmax, Xmax: tot.Xmax,
		Ymin: tot.Ymax, Ymax: tot.Ymax})
	r.ctx.Press(corner.Xmin, corner.Ymin, 0)
	require.Equal(t, opNone, screenDataOf(r.scr).op)
	r.ctx.Release(corner.Xmin, corner.Ymin, 0)
	// the edge still moves
	require.Equal(t, CursorEW, screenCursorAt(r.scr, 300, 200))
	require.True(t, setPropStr(r.scr, "ops", "all"))
	require.Equal(t, "all", getStr(t, r.scr, "ops"))
	require.False(t, setPropStr(r.scr, "ops", "bogus"))
}

func TestAreaContextMenuWired(t *testing.T) {
	require.True(t, areaClass.CanContextItems(), "BK_cls_area.context_items")
}

func TestScreenTolerancesStayFractional(t *testing.T) {
	old := Scale()
	defer SetScale(old)
	SetScale(1.25)
	require.InDelta(t, 8.75, edgeAlignTolerance(), 1e-6, "7 * scale, not truncated")
	require.InDelta(t, areaMinX*1.25, areaJointolenceX(), 1e-6)
	require.InDelta(t, headerYUnscaled*1.25, areaJointolenceY(), 1e-6)
}
