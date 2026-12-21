// SPDX-License-Identifier: GPL-3.0-or-later

package screenmodel

import (
	"slices"
	"strconv"
	"testing"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/a11y"
	"github.com/emad-elsaid/rasm/gpu"
	"github.com/emad-elsaid/rasm/widgets/areaheader"
	"github.com/emad-elsaid/rasm/widgets/label"
	"github.com/emad-elsaid/rasm/widgets/sidebar"
	"github.com/stretchr/testify/require"
)

func testScreen() *Screen {
	s := &Screen{}
	rasm.InitBase(s)
	InitScreen(s, testArea)

	return s
}

func testArea(editor string) *Area {
	a := &Area{}
	rasm.InitBase(a)
	InitArea(a, editor)

	return a
}

type screenEvent struct {
	node *rasm.Base
	kind int
	ref  any
	a, b float64
}

type screenRig struct {
	scr    *Screen
	ctx    *rasm.Context
	r      *gpu.Raster
	events []screenEvent
}

func newScreenRig(t *testing.T, w int) *screenRig {
	t.Helper()
	rasm.SetScale(1)
	rasm.MeasureReset()

	scr := testScreen()

	const h = 400

	require.True(t, scr.Add(testArea("editor")))

	rig := &screenRig{scr: scr, r: gpu.NewRaster(w, h)}

	rig.ctx = rasm.NewContext(scr)
	rig.ctx.Tap = func(e rasm.Event) {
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

	_, _ = r.ctx.Render(r.r, w, h, true)
}

// headerOf adds an area header and a main label to an area.
func headerOf(t *testing.T, area *Area) (*rasm.Base, *rasm.Base) {
	t.Helper()

	hdr := areaheader.New(areaheader.Opt{}).BaseWidget()
	require.True(t, area.Add(hdr))

	main := label.New("main", label.Opt{}).BaseWidget()
	require.True(t, area.Add(main))

	return hdr, main
}

func hasEvent(events []screenEvent, n rasm.Widget, kind int) bool {
	return findEvent(events, n, kind) != nil
}

func findEvent(events []screenEvent, n rasm.Widget, kind int) *screenEvent {
	for i := range events {
		if events[i].node == rasm.BaseOf(n) && events[i].kind == kind {
			return &events[i]
		}
	}

	return nil
}

func TestScreen_Arrange(t *testing.T) {
	r := newScreenRig(t, 600)
	a := r.scr.area(0)
	require.Equal(t, rasm.NewRect(0, 0, 600, 400), rasm.NodeRect(a))

	hdr, main := headerOf(t, a)

	r.layout()
	require.Equal(t, "areaheader", hdr.Type())
	require.Equal(t, rasm.NewRect(0, 0, 600, 26), rasm.NodeRect(hdr)) // header height at scale 1
	require.Equal(t, rasm.NewRect(0, 26, 600, 400), rasm.NodeRect(main))
	require.Equal(t, RgnHeader, rgnOf(hdr).Type)
	require.Equal(t, RgnAlignTop, rgnOf(hdr).Alignment)

	// the main region is the one without a region type
	require.Nil(t, rgnOf(main))
	require.Nil(t, regionOf(main))
	require.NotNil(t, a.region(RgnWindow))
	require.Nil(t, a.region(RgnToolHeader))
}

func TestAreaJoin(t *testing.T) {
	t.Run("AreaJoinCloseSwapDock", func(t *testing.T) {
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
		require.Equal(t, rasm.NewRect(0, 0, 600, 400), rasm.NodeRect(r.scr.area(0)))

		// dock into the center: one area in the other's place
		left = SplitArea(r.scr.area(0), AxisV, 0.5)
		require.NotNil(t, left)
		r.layout()
		require.True(t, AreaDock(left, r.scr.area(0), DockCenter, 0.5))
		require.Len(t, r.scr.Kids, 1)
		r.layout()
		require.Equal(t, rasm.NewRect(0, 0, 600, 400), rasm.NodeRect(r.scr.area(0)))

		// dock on top: the target splits and the source takes the top part
		left = SplitArea(r.scr.area(0), AxisV, 0.5)
		require.NotNil(t, left)
		r.layout()
		require.True(t, AreaDock(left, r.scr.area(0), DockTop, 0.3))
		require.Len(t, r.scr.Kids, 2)
		r.layout()
		require.Equal(t, r.scr.area(0).X, r.scr.area(1).X) // stacked
		require.NotEqual(t, r.scr.area(0).Y, r.scr.area(1).Y)
	})

	t.Run("AreaJoinUnalignableLeavesTopology", func(t *testing.T) {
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
		require.Less(t, top.v3.x-top.v1.x, int(areaJointolenceX(rasm.RendererOf(r.scr))))
		require.Greater(
			t,
			mid.v1.x-left.v1.x,
			int(areaJointolenceX(rasm.RendererOf(r.scr))),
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
	})
}

func TestScreen_Area(t *testing.T) {
	t.Run("AreaEdgeDragResize", func(t *testing.T) {
		r := newScreenRig(t, 600)
		a := r.scr.area(0)
		require.NotNil(t, SplitArea(a, AxisV, 0.5))
		r.layout()
		r.take()

		// the divider is the vertical edge at screen x = 300
		winY := 400 - 1 - 100
		require.Equal(t, rasm.CursorEW, r.scr.CursorAt(300, winY))
		r.ctx.Press(300, winY, 0)
		require.Equal(t, opMove, r.scr.op)
		r.ctx.Motion(250, winY, 0)
		r.ctx.Release(250, winY, 0)
		r.layout()

		require.Equal(t, 250, r.scr.area(0).v1.x)
		require.Equal(t, 250, r.scr.area(1).v4.x)
		require.Equal(t, 0, r.scr.op)

		// the layout change was announced
		require.True(t, hasEvent(r.take(), r.scr, rasm.EvChange))

		// Escape in the middle of the drag puts the edge back
		r.ctx.Press(250, winY, 0)
		require.Equal(t, opMove, r.scr.op)
		r.ctx.Motion(200, winY, 0)
		r.ctx.Key("", "Escape", 0)
		r.layout()
		require.Equal(t, 250, r.scr.area(0).v1.x)
	})

	t.Run("ScreenAreaClassesRegistered", func(t *testing.T) {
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
	})

	t.Run("AreaContextMenuWired", func(t *testing.T) {
		_, ok := any(&Area{}).(rasm.ContextMenuProvider)
		require.True(t, ok, "BK_cls_area.context_items")
	})
}

func TestArea_Arrange(t *testing.T) {
	t.Run("RegionLayoutHeaderSidebar", func(t *testing.T) {
		r := newScreenRig(t, 600)
		a := r.scr.area(0)
		hdr, main := headerOf(t, a)
		sb := sidebar.New(sidebar.Opt{}).BaseWidget()
		require.True(t, a.Add(sb))
		r.layout()

		require.Equal(t, rasm.NewRect(0, 0, 600, 26), rasm.NodeRect(hdr))
		// the sidebar overlaps the main region, so the main keeps its width
		require.Equal(t, rasm.NewRect(320, 26, 600, 400), rasm.NodeRect(sb))
		require.Equal(t, rasm.NewRect(0, 26, 600, 400), rasm.NodeRect(main))

		// flip the header to the bottom
		require.True(t, RegionSetSide(hdr, "bottom"))
		r.layout()
		require.Equal(t, rasm.NewRect(0, 374, 600, 400), rasm.NodeRect(hdr))
		require.Equal(t, rasm.NewRect(320, 0, 600, 374), rasm.NodeRect(sb))
		require.Equal(t, rasm.NewRect(0, 0, 600, 374), rasm.NodeRect(main))

		// flip the sidebar to the left
		require.True(t, RegionSetSide(sb, "left"))
		r.layout()
		require.Equal(t, rasm.NewRect(0, 0, 280, 374), rasm.NodeRect(sb))
		require.Equal(t, rasm.NewRect(0, 0, 600, 374), rasm.NodeRect(main))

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
		require.Equal(t, 200, ch.W)
		require.Equal(t, rasm.NewRect(200, 0, 600, 374), rasm.NodeRect(main))
	})

	t.Run("LoneArea", func(t *testing.T) {
		rasm.SetScale(1)
		rasm.MeasureReset()

		a := testArea("editor")
		ctx := rasm.NewContext(a)

		_ = ctx

		hdr := areaheader.New(areaheader.Opt{}).BaseWidget()
		require.True(t, a.Add(hdr))

		main := label.New("", label.Opt{}).BaseWidget()
		require.True(t, a.Add(main))

		rasm.Arrange(a, 10, 20, 300, 200, testRD)
		require.Equal(t, rasm.NewRect(10, 20, 310, 220), rasm.NodeRect(a))
		require.Equal(t, rasm.NewRect(10, 20, 310, 46), rasm.NodeRect(hdr))
		require.Equal(t, rasm.NewRect(10, 46, 310, 220), rasm.NodeRect(main))

		// no screen: area-only operations refuse
		require.Nil(t, SplitArea(a, AxisV, 0.5))
		require.False(t, AreaClose(a))
		require.Equal(t, "", AreaFull(a))
		require.Nil(t, AreaScreen(a))
	})

	t.Run("RegionSizeClampsToArea", func(t *testing.T) {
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
	})
}

func TestScreen_Layout(t *testing.T) {
	layout := savedScreenLayout(t)
	require.Equal(t, layout, savedScreenLayout(t), "other screens must not affect serialized IDs")

	require.Contains(t, layout, "\"rasm_screen\": 1")
	require.Contains(t, layout, "\"areas\": [")
	require.Contains(t, layout, "\"region\": \"sidebar\"")

	// restore into a fresh screen with one area that has a header
	fresh := testScreen()
	fa := testArea("other")
	require.True(t, fresh.Add(fa))

	fh := areaheader.New(areaheader.Opt{}).BaseWidget()
	require.True(t, fa.Add(fh))

	ctx := rasm.NewContext(fresh)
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
	require.False(t, fresh.SetLayout(`{"rasm_screen": 1}`))
	require.False(t, fresh.SetLayout(`{"rasm_screen": 2, "verts": [], "areas": []}`))
	require.Len(t, fresh.Kids, 2)
}

func TestArea_ForwardEvent(t *testing.T) {
	t.Run("AreaEventReachesScreenThenArea", func(t *testing.T) {
		rasm.SetScale(1)

		screen := testScreen().BaseWidget()
		area := testArea("Viewport").BaseWidget()
		screen.Add(area)

		ctx := rasm.NewContext(screen)

		var order []string

		screen.On = func(rasm.Event) { order = append(order, "screen") }
		area.On = func(rasm.Event) { order = append(order, "area") }
		ctx.Deliver(area, rasm.AreaEvent{N: area, A: 0, B: AreaWindow})

		require.Equal(t, []string{"screen", "area"}, order)
	})

	t.Run("ScreenEventsPayloads", func(t *testing.T) {
		r := newScreenRig(t, 600)
		a := r.scr.area(0)
		r.take()

		left := SplitArea(a, AxisV, 0.5)
		require.NotNil(t, left)

		ev := r.take()
		e := findEvent(ev, r.scr, rasm.EvArea)

		require.NotNil(t, e)
		require.Equal(t, 1.0, e.a) // the new area's child index
		require.Equal(t, float64(AreaNew), e.b)
		require.NotNil(t, findEvent(ev, r.scr, rasm.EvChange))

		// The close event carries the area's index.
		r.take()
		require.True(t, AreaClose(left))

		ev = r.take()
		e = findEvent(ev, left, rasm.EvArea)
		require.NotNil(t, e)
		require.Equal(t, float64(AreaClosed), e.b)

		// The region resize event carries size in a and hidden state in b.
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
		e = findEvent(ev, sb, rasm.EvResize)

		require.NotNil(t, e)
		require.Equal(t, 300.0, e.a) // the new unscaled width
		require.Equal(t, 0.0, e.b)   // shown
		r.layout()
		require.Equal(t, 300, sb.W)
		require.NotNil(t, findEvent(ev, r.scr, rasm.EvChange))
	})
}

func TestScreen_SetTransparent(t *testing.T) {
	r := newScreenRig(t, 600)
	a := r.scr.area(0)
	screen := r.scr
	screen.SetTransparent(true)
	require.True(t, screen.Transparent())
	rasm.Relayout(r.scr)
	r.layout()
	require.NotNil(t, findEvent(r.take(), r.scr, rasm.EvConfigure))
	require.NotNil(t, SplitArea(a, AxisV, 0.4))

	r.layout()
	require.NotNil(t, findEvent(r.take(), r.scr, rasm.EvConfigure))
}

func TestArea_Screen(t *testing.T) {
	r := newScreenRig(t, 600)
	a := r.scr.area(0)
	require.NotNil(t, SplitArea(a, AxisV, 0.5))
	r.layout()

	tot := a.totrct
	corner := spaceToWindow(rasm.NodeRect(r.scr), &rasm.Rect{
		Xmin: tot.Xmin, Xmax: tot.Xmin,
		Ymin: tot.Ymin, Ymax: tot.Ymin,
	})
	r.take()
	// Shift-drag on a corner duplicates the area into a new window
	r.ctx.Press(corner.Xmin, corner.Ymin, rasm.Shift)
	require.Equal(t, opWindow, r.scr.op)
	r.ctx.Motion(corner.Xmin+40, corner.Ymin+5, rasm.Shift)
	r.ctx.Release(corner.Xmin+40, corner.Ymin+5, rasm.Shift)

	e := findEvent(r.take(), a, rasm.EvArea)
	require.NotNil(t, e)
	require.Equal(t, float64(AreaWindow), e.b)
}

func TestScreen_DrawTree(t *testing.T) {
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
	require.Equal(t, rgba32(rasm.ActiveTheme().AreaHeader), pixel(r.r, 400, 10))
	// the main region's background (a label over the region back)
	require.Equal(t, rgba32(rasm.ActiveTheme().RegionBg), pixel(r.r, 400, 200))
	// the divider between the areas is the editor border
	require.Equal(t, rgba32(rasm.ActiveTheme().EditorBorder), pixel(r.r, 300, 200))
	// the left area has no regions: the window back shows through
	require.Equal(t, rgba32(rasm.ActiveTheme().RegionBg), pixel(r.r, 10, 200))
}

func TestScreen_Detach(t *testing.T) {
	r := newScreenRig(t, 600)
	left := SplitArea(r.scr.area(0), AxisV, 0.5)
	require.NotNil(t, left)
	r.layout()
	r.take()
	// the host removes an area: a neighbor takes its place
	r.scr.Remove(left)
	require.Len(t, r.scr.Kids, 1)
	r.layout()
	require.Equal(t, rasm.NewRect(0, 0, 600, 400), rasm.NodeRect(r.scr.area(0)))
	require.True(t, hasEvent(r.take(), r.scr, rasm.EvChange))

	// the last area leaves the screen: it starts over with the next one
	r.scr.Remove(r.scr.area(0))
	require.Empty(t, r.scr.Kids)

	na := testArea("new")
	require.True(t, r.scr.Add(na))
	r.layout()
	require.Equal(t, rasm.NewRect(0, 0, 600, 400), rasm.NodeRect(na))
	require.Same(t, r.scr, AreaScreen(na))
}

func TestArea_DisplayText(t *testing.T) {
	area := testArea("Viewport")
	scr := testScreen()
	scr.Add(area)

	ctx := rasm.NewContext(scr)

	defer ctx.Free()

	ctx.Configure(600, 400)
	ctx.Layout()

	checkName := func(name string) {
		t.Helper()

		nodes, _ := a11y.Tree(ctx, "Workspace")
		i := slices.IndexFunc(nodes, func(n rasm.A11yNode) bool { return n.Role == rasm.RolePane })
		require.GreaterOrEqual(t, i, 0)
		require.Equal(t, name, nodes[i].Name)
	}
	checkName("Viewport")
	area.SetEditor("Properties")
	checkName("Properties")
}

func TestScreen_ResizeOnly(t *testing.T) {
	r := newScreenRig(t, 600)
	a := r.scr.area(0)
	require.NotNil(t, SplitArea(a, AxisV, 0.5))
	r.layout()

	screen := r.scr
	screen.SetResizeOnly(true)
	require.True(t, screen.ResizeOnly())
	r.layout()
	// Resize-only mode drops action zones when the area moves or becomes stale and lays out again.
	rasm.Relayout(r.scr.area(0))
	r.layout()
	require.Empty(t, a.azones)

	tot := a.totrct
	corner := spaceToWindow(rasm.NodeRect(r.scr), &rasm.Rect{
		Xmin: tot.Xmax, Xmax: tot.Xmax,
		Ymin: tot.Ymax, Ymax: tot.Ymax,
	})
	r.ctx.Press(corner.Xmin, corner.Ymin, 0)
	require.Equal(t, opNone, r.scr.op)
	r.ctx.Release(corner.Xmin, corner.Ymin, 0)
	// the edge still moves
	require.Equal(t, rasm.CursorEW, r.scr.CursorAt(300, 200))
	screen.SetResizeOnly(false)
	require.False(t, screen.ResizeOnly())
}

func TestEdgeAlignTolerance(t *testing.T) {
	old := rasm.Scale()
	defer rasm.SetScale(old)

	rasm.SetScale(1.25)

	rd := rasm.NewRenderer()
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

func checkHeaderProps(t *testing.T, r *screenRig, hdr *rasm.Base) {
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

// shared: frame setup and drawing assertions use the same renderer in serial tests.
var testRD = rasm.NewRenderer()

func testFrame(r *gpu.Raster) {
	testRD.BeginFrame(r, r.Width(), r.Height())
}

func pixel(r *gpu.Raster, x, y int) uint32 {
	return r.Pixels()[y*r.Width()+x]
}

// rawOf maps a delivered event back to (node, kind, ref, a, b).
func rawOf(e rasm.Event) (*rasm.Base, int, any, float64, float64) {
	switch ev := e.(type) {
	case rasm.ChangeEvent:
		return ev.N, rasm.EvChange, ev.Item, ev.A, ev.B
	case rasm.ToggleEvent:
		return ev.N, rasm.EvToggle, ev.Item, float64(ev.Column), rasm.Btof(ev.On)
	case rasm.MoveEvent:
		return ev.N, rasm.EvMove, nil, float64(ev.From), float64(ev.To)
	case rasm.RenameEvent:
		return ev.N, rasm.EvRename, nil, float64(ev.Row), 0
	case rasm.ActivateEvent:
		return ev.N, rasm.EvActivate, nil, float64(ev.Index), 0
	case rasm.ClickEvent:
		return ev.N, rasm.EvClick, nil, ev.Index, 0
	case rasm.SubmitEvent:
		return ev.N, rasm.EvSubmit, nil, ev.A, ev.B
	case rasm.BrowseEvent:
		return ev.N, rasm.EvBrowse, nil, 0, 0
	case rasm.ViewEvent:
		return ev.N, rasm.EvView, nil, 0, 0
	case rasm.ScrollEvent:
		return ev.N, rasm.EvScroll, nil, float64(ev.Mode), ev.Amount
	case rasm.ConfigureEvent:
		return ev.N, rasm.EvConfigure, nil, float64(ev.W), float64(ev.H)
	case rasm.AreaEvent:
		return ev.N, rasm.EvArea, nil, float64(ev.A), float64(ev.B)
	case rasm.ResizeEvent:
		return ev.N, rasm.EvResize, nil, float64(ev.Side), rasm.Btof(ev.Active)
	case rasm.CallEvent:
		return ev.N, rasm.EvCall, ev.Fn, 0, 0
	case rasm.RawEvent:
		return ev.N, int(ev.Kind), ev.Ref, ev.A, ev.B
	}

	return rawInput(e)
}

func rawInput(e rasm.Event) (*rasm.Base, int, any, float64, float64) {
	switch ev := e.(type) {
	case rasm.GestureEvent:
		ref := strconv.Itoa(ev.Mods) + " " + strconv.Itoa(ev.Kind) + " " + strconv.Itoa(ev.X) + " " + strconv.Itoa(ev.Y)

		return ev.N, rasm.EvGesture, ref, float64(ev.Amount), 0
	case rasm.KeyEvent:
		if ev.Down {
			return ev.N, rasm.EvKey, ev.Text + "\t" + ev.Keysym, float64(ev.Mods), 0
		}

		return ev.N, rasm.EvKeyRelease, "\t" + ev.Keysym, float64(ev.Mods), 0
	case rasm.KeyReleaseEvent:
		return ev.N, rasm.EvKeyRelease, "\t" + ev.Keysym, float64(ev.Mods), 0
	case rasm.WheelEvent:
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

		return ev.N, rasm.EvWheel, ref, ev.Delta, ev.Precise
	case rasm.PointerEvent:
		ref := strconv.Itoa(ev.Mods) + " " + strconv.Itoa(ev.Button)

		return ev.N, int(ev.Kind), ref, float64(ev.X), float64(ev.Y)
	}

	return nil, 0, nil, 0, 0
}
