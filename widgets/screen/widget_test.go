// SPDX-License-Identifier: GPL-3.0-or-later

package screen

import (
	"image"
	"image/color"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/a11y"
	"github.com/emad-elsaid/rasm/coretest"
	"github.com/emad-elsaid/rasm/gpu"
	"github.com/emad-elsaid/rasm/input"
	"github.com/emad-elsaid/rasm/internal/scalar"
	"github.com/emad-elsaid/rasm/widgets/area"
	"github.com/emad-elsaid/rasm/widgets/areaheader"
	"github.com/emad-elsaid/rasm/widgets/column"
	"github.com/emad-elsaid/rasm/widgets/flex"
	"github.com/emad-elsaid/rasm/widgets/menu"
	"github.com/emad-elsaid/rasm/widgets/sidebar"
	"github.com/emad-elsaid/rasm/widgets/text"
	"github.com/stretchr/testify/require"
)

type screenEvent struct {
	node *rasm.Base
	kind int
	a, b float64
}

type screenRig struct {
	scr    *Screen
	ctx    *rasm.Context
	r      *gpu.Raster
	events []screenEvent
}

type areaShape [4]int

func TestScreen_SaveLayout(t *testing.T) {
	t.Run("wrapping body settles without a natural size request", func(t *testing.T) {
		body := rasm.Init(&text.Text{String: "A paragraph across several lines", Wrap: true})
		s := coretest.New(
			rasm.Init(&Screen{Areas: []*area.Area{rasm.Init(&area.Area{EditorName: "Scene", Body: body})}}),
			120,
			100,
		)

		defer s.Close()

		s.Frame()
		require.Positive(t, body.Box().W)
		require.False(t, s.Ctx.LayoutDirty)
	})

	t.Run("BeforeFirstLayout", func(t *testing.T) {
		for _, op := range []string{"save", "resize", "maximize"} {
			t.Run(op, func(t *testing.T) {
				a := rasm.Init(&area.Area{EditorName: "Scene"})
				s := rasm.Init(&Screen{Areas: []*area.Area{a}})

				switch op {
				case "resize":
					s.SetResizeOnly(true)
				case "maximize":
					MaximizeArea(a)
				}

				require.True(t, rasm.Init(&Screen{}).SetLayout(s.SaveLayout()))
			})
		}
	})

	type areaEvent struct {
		area        *area.Area
		index, kind int
	}

	var got []areaEvent

	changes := 0
	layout := ""
	first := rasm.Init(&area.Area{EditorName: "One", Body: areaBody("one")})
	second := rasm.Init(&area.Area{EditorName: "Two", Body: areaBody("two")})
	s := rasm.Init(&Screen{
		OnArea: func(a *area.Area, index, kind int) {
			got = append(got, areaEvent{a, index, kind})
		},
		OnChange: func(text string) {
			changes++

			layout = text
		},
		Areas: []*area.Area{first, second},
	})
	ctx := coretest.Bind(s)
	ctx.Configure(700, 500)

	areas := Areas(s)
	ctx.Deliver(s.BaseWidget(), rasm.NewEvent(s.BaseWidget(), rasm.EvArea, nil, 0, AreaNew))
	require.Len(t, got, 1)
	require.Same(t, areas[0], got[0].area)
	require.Equal(t, 0, got[0].index)
	require.Equal(t, AreaNew, got[0].kind)

	ctx.Deliver(areas[1], rasm.NewEvent(areas[1], rasm.EvArea, nil, 1, AreaWindow))
	require.Len(t, got, 2)
	require.Same(t, areas[1], got[1].area)
	require.Equal(t, 1, got[1].index)
	require.Equal(t, AreaWindow, got[1].kind)

	ctx.Deliver(s.BaseWidget(), rasm.NewEvent(s.BaseWidget(), rasm.EvChange, nil, 0, 0))
	require.Equal(t, 1, changes)
	require.Contains(t, layout, "\"areas\"")

	// a real split emits both EvArea and EvChange through the context
	got, changes = nil, 0

	require.NotNil(t, SplitArea(areas[0], AxisV, 0.5))
	require.NotEmpty(t, got)
	require.Equal(t, AreaNew, got[0].kind)
	require.NotZero(t, changes)
}

func TestJoinArea(t *testing.T) {
	t.Run("AreaJoinCloseSwapDock", func(t *testing.T) {
		r := newScreenRig(t, 600)
		a := r.scr.area(0)
		left := SplitArea(a, AxisV, 0.5)
		require.NotNil(t, left)
		r.layout()

		// swap: the areas trade places
		require.True(t, SwapArea(a, left))
		r.layout()
		require.Less(t, r.scr.area(0).Box().X, r.scr.area(1).Box().X) // a took the left half
		require.True(t, SwapArea(a, left))
		r.layout()
		require.Greater(t, r.scr.area(0).Box().X, r.scr.area(1).Box().X)

		// close: a neighbor takes its place, so one area again
		require.True(t, CloseArea(left))
		require.Equal(t, 1, r.scr.ChildCount())
		r.layout()
		require.Equal(t, image.Rect(0, 0, 600, 400), rasm.NodeRect(r.scr.area(0)))

		// dock into the center: one area in the other's place
		left = SplitArea(r.scr.area(0), AxisV, 0.5)
		require.NotNil(t, left)
		r.layout()
		require.True(t, DockArea(left, r.scr.area(0), DockCenter, 0.5))
		require.Equal(t, 1, r.scr.ChildCount())
		r.layout()
		require.Equal(t, image.Rect(0, 0, 600, 400), rasm.NodeRect(r.scr.area(0)))

		// dock on top: the target splits and the source takes the top part
		left = SplitArea(r.scr.area(0), AxisV, 0.5)
		require.NotNil(t, left)
		r.layout()
		require.True(t, DockArea(left, r.scr.area(0), DockTop, 0.3))
		require.Equal(t, 2, r.scr.ChildCount())
		r.layout()
		require.Equal(t, r.scr.area(0).Box().X, r.scr.area(1).Box().X) // stacked
		require.NotEqual(t, r.scr.area(0).Box().Y, r.scr.area(1).Box().Y)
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
		narrow := r.scr.tiles[top].v3.x - 10

		r.scr.tiles[mid].v3.x, r.scr.tiles[mid].v4.x = narrow, narrow
		require.Less(t, r.scr.tiles[top].v3.x-r.scr.tiles[top].v1.x, int(areaJointolenceX(rasm.RendererOf(r.scr))))
		require.Greater(
			t,
			r.scr.tiles[mid].v1.x-r.scr.tiles[left].v1.x,
			int(areaJointolenceX(rasm.RendererOf(r.scr))),
		) // the bottom area overhangs the middle one

		before, nverts, nedges := screenShapes(r)

		require.False(t, r.scr.joinAreasEx(bottom, mid, false))

		after, v, e := screenShapes(r)
		require.Equal(t, before, after)
		require.Equal(t, nverts, v)
		require.Equal(t, nedges, e)

		require.False(t, JoinArea(bottom, mid))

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
		require.Equal(t, input.CursorEW, r.scr.CursorAt(300, winY))
		r.ctx.Press(300, winY, 0)
		require.Equal(t, opMove, r.scr.op)
		r.ctx.Motion(250, winY, 0)
		r.ctx.Release(250, winY, 0)
		r.layout()

		require.Equal(t, 250, r.scr.tiles[r.scr.area(0)].v1.x)
		require.Equal(t, 250, r.scr.tiles[r.scr.area(1)].v4.x)
		require.Equal(t, 0, r.scr.op)

		// the layout change was announced
		require.True(t, hasEvent(r.take(), r.scr, rasm.EvChange))

		// Escape in the middle of the drag puts the edge back
		r.ctx.Press(250, winY, 0)
		require.Equal(t, opMove, r.scr.op)
		r.ctx.Motion(200, winY, 0)
		r.ctx.Key("", "Escape", 0)
		r.layout()
		require.Equal(t, 250, r.scr.tiles[r.scr.area(0)].v1.x)
	})

	t.Run("ScreenAreaClassesRegistered", func(t *testing.T) {
		scr := testScreen()
		require.NotNil(t, scr)
		require.Equal(t, "screen", scr.Type())

		a := newArea("")
		require.NotNil(t, a)
		require.Equal(t, "area", a.Type())
		a.SetEditor("Node Editor")
		require.Equal(t, "Node Editor", a.Editor())
		// an area alone has no screen
		require.Nil(t, areaScreen(a))
	})

	t.Run("AreaContextMenuWired", func(t *testing.T) {
		_, ok := any(&area.Area{}).(interface{ ContextItems() []rasm.MenuItem })
		require.True(t, ok, "BK_cls_area.context_items")
	})
}

func TestScreen_SerializeLayout(t *testing.T) {
	layout := savedScreenLayout(t)
	require.Equal(t, layout, savedScreenLayout(t), "other screens must not affect serialized IDs")

	require.Contains(t, layout, "\"rasm_screen\": 1")
	require.Contains(t, layout, "\"areas\": [")
	require.Contains(t, layout, "\"region\": \"sidebar\"")

	// restore into a fresh screen with one area that has a header
	fresh := testScreen()
	fa := newArea("other")
	require.True(t, fresh.Add(fa))

	fh := rasm.Init(&areaheader.Areaheader{}).BaseWidget()
	require.True(t, fa.Add(fh))

	ctx := rasm.NewContext(fresh)
	ctx.Configure(600, 400)
	ctx.Layout()
	require.True(t, fresh.SetLayout(layout))

	ctx.Configure(600, 400)
	ctx.Layout()
	ctx.Layout()
	require.Equal(t, 2, fresh.ChildCount())
	// the saved hidden state came back on the matching region
	require.True(t, area.RegionHidden(fresh.area(0).Region(area.RgnHeader)))

	// the area the host has not filled keeps the saved record for its region
	saved := slices.Collect(fresh.area(1).SavedRegions)
	require.Len(t, saved, 1)
	require.Equal(t, area.RgnUI, saved[0].Type)
	require.Equal(t, 210, saved[0].Size)

	// when the host creates that region, the record applies at the next layout
	sb2 := rasm.Init(&sidebar.Sidebar{}).BaseWidget()
	require.True(t, fresh.area(1).Add(sb2))
	ctx.Layout()
	ctx.Layout()
	require.Equal(t, 210, area.RegionSize(sb2))
	require.True(t, area.RegionSetSize(sb2, 220))
	require.Equal(t, 220, slices.Collect(fresh.area(1).SavedRegions)[0].Size)

	// the saved layout round-trips
	const editor = "A < B & \"C\"\nΔ"

	fresh.area(0).SetEditor(editor)

	again := fresh.SaveLayout()
	fresh.area(0).SetEditor("replacement")
	require.True(t, fresh.SetLayout(again))
	require.Equal(t, editor, fresh.area(0).Editor())
	require.Equal(t, 2, fresh.ChildCount())

	t.Run("invalid layouts preserve areas", func(t *testing.T) {
		require.False(t, fresh.SetLayout(""))
		require.False(t, fresh.SetLayout(`{"rasm_screen": 1}`))
		require.False(t, fresh.SetLayout(`{"rasm_screen": 2, "verts": [], "areas": []}`))
		require.Equal(t, 2, fresh.ChildCount())
	})
}

func TestScreen_Changed(t *testing.T) {
	t.Run("AreaEventReachesScreenThenArea", func(t *testing.T) {
		screen := testScreen()
		area := newArea("Viewport").BaseWidget()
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
		require.InDelta(t, 1.0, e.a, 0) // the new area's child index
		require.InDelta(t, float64(AreaNew), e.b, 0)
		require.NotNil(t, findEvent(ev, r.scr, rasm.EvChange))

		// The close event carries the area's index.
		r.take()
		require.True(t, CloseArea(left))

		ev = r.take()
		e = findEvent(ev, left, rasm.EvArea)
		require.NotNil(t, e)
		require.InDelta(t, float64(AreaClosed), e.b, 0)

		// The region resize event carries size in a and hidden state in b.
		sb := rasm.Init(&sidebar.Sidebar{}).BaseWidget()
		require.True(t, a.Add(sb))
		r.layout()
		require.Equal(t, 280, sb.Box().W)
		require.False(t, r.scr.EdgesOnly)
		// the sidebar's left edge is its action zone
		r.take()
		r.ctx.Press(sb.Box().X, 200, 0)
		require.Equal(t, input.CursorEW, a.CursorAt(0, 0))
		r.ctx.Motion(sb.Box().X-20, 200, 0)
		r.ctx.Release(sb.Box().X-20, 200, 0)

		ev = r.take()
		e = findEvent(ev, sb, rasm.EvResize)

		require.NotNil(t, e)
		require.InDelta(t, 300.0, e.a, 0) // the new unscaled width
		require.InDelta(t, 0.0, e.b, 0)   // shown
		r.layout()
		require.Equal(t, 300, sb.Box().W)
		require.NotNil(t, findEvent(ev, r.scr, rasm.EvChange))
	})
}

func TestScreen_SetTransparent(t *testing.T) {
	r := newScreenRig(t, 600)
	a := r.scr.area(0)
	screen := r.scr
	screen.SetTransparent(true)
	require.True(t, screen.Transparent())
	r.scr.Relayout()
	r.layout()
	require.NotNil(t, findEvent(r.take(), r.scr, rasm.EvConfigure))
	require.NotNil(t, SplitArea(a, AxisV, 0.4))

	r.layout()
	require.NotNil(t, findEvent(r.take(), r.scr, rasm.EvConfigure))
}

func TestScreen_Press(t *testing.T) {
	r := newScreenRig(t, 600)
	a := r.scr.area(0)
	require.NotNil(t, SplitArea(a, AxisV, 0.5))
	r.layout()

	tot := a.Bounds
	corner := area.ToWindow(rasm.NodeRect(r.scr), &image.Rectangle{Min: tot.Min, Max: tot.Min})
	r.take()
	// Shift-drag on a corner duplicates the area into a new window
	r.ctx.Press(corner.Min.X, corner.Min.Y, input.Shift)
	require.Equal(t, opWindow, r.scr.op)
	r.ctx.Motion(corner.Min.X+40, corner.Min.Y+5, input.Shift)
	r.ctx.Release(corner.Min.X+40, corner.Min.Y+5, input.Shift)

	e := findEvent(r.take(), a, rasm.EvArea)
	require.NotNil(t, e)
	require.InDelta(t, float64(AreaWindow), e.b, 0)
}

func TestScreen_DrawTree(t *testing.T) {
	r := newScreenRig(t, 600)
	a := r.scr.area(0)
	headerOf(t, a)
	require.NotNil(t, SplitArea(a, AxisV, 0.5))
	r.layout()
	r.render(600, 400)

	rgba32 := func(c color.NRGBA) uint32 {
		return uint32(c.R)<<16 | uint32(c.G)<<8 | uint32(c.B)
	}
	// the area header of the right area
	require.Equal(t, rgba32(rasm.DefaultTheme().AreaHeader), pixel(r.r, 400, 10))
	// the main region's background (a label over the region back)
	require.Equal(t, rgba32(rasm.DefaultTheme().RegionBg), pixel(r.r, 400, 200))
	// the divider between the areas is the editor border
	require.Equal(t, rgba32(rasm.DefaultTheme().EditorBorder), pixel(r.r, 300, 200))
	// the left area has no regions: the window back shows through
	require.Equal(t, rgba32(rasm.DefaultTheme().RegionBg), pixel(r.r, 10, 200))
}

func TestScreen_Detach(t *testing.T) {
	r := newScreenRig(t, 600)
	left := SplitArea(r.scr.area(0), AxisV, 0.5)
	require.NotNil(t, left)
	r.layout()
	r.take()
	// the host removes an area: a neighbor takes its place
	r.scr.Remove(left)
	require.Equal(t, 1, r.scr.ChildCount())
	r.layout()
	require.Equal(t, image.Rect(0, 0, 600, 400), rasm.NodeRect(r.scr.area(0)))
	require.True(t, hasEvent(r.take(), r.scr, rasm.EvChange))

	// the last area leaves the screen: it starts over with the next one
	r.scr.Remove(r.scr.area(0))
	require.Zero(t, r.scr.ChildCount())

	na := newArea("new")
	require.True(t, r.scr.Add(na))
	r.layout()
	require.Equal(t, image.Rect(0, 0, 600, 400), rasm.NodeRect(na))
	require.Same(t, r.scr, areaScreen(na))
}

func TestAreasByEditor(t *testing.T) {
	region := newArea("Viewport")
	scr := testScreen()
	scr.Add(region)

	ctx := rasm.NewContext(scr)

	defer ctx.Free()

	ctx.Configure(600, 400)
	ctx.Layout()

	checkName := func(name string) {
		t.Helper()

		nodes, _ := a11y.Tree(ctx, "Workspace")
		i := slices.IndexFunc(nodes, func(n a11y.Node) bool { return n.Role == a11y.RolePane })
		require.GreaterOrEqual(t, i, 0)
		require.Equal(t, name, nodes[i].Name)
	}
	checkName("Viewport")
	region.SetEditor("Properties")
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
	r.scr.area(0).Relayout()
	r.layout()
	require.Nil(t, a.ActionZoneAt(a.Bounds.Max.X, a.Bounds.Max.Y))

	tot := a.Bounds
	corner := area.ToWindow(rasm.NodeRect(r.scr), &image.Rectangle{Min: tot.Max, Max: tot.Max})
	r.ctx.Press(corner.Min.X, corner.Min.Y, 0)
	require.Equal(t, opNone, r.scr.op)
	r.ctx.Release(corner.Min.X, corner.Min.Y, 0)
	// the edge still moves
	require.Equal(t, input.CursorEW, r.scr.CursorAt(300, 200))
	screen.SetResizeOnly(false)
	require.False(t, screen.ResizeOnly())
}

func TestEdgeAlignTolerance(t *testing.T) {
	rd := rasm.NewRenderer()

	rd.ViewScale = 1.25
	require.InDelta(t, 8.75, edgeAlignTolerance(rd), 1e-6, "7 * scale, not truncated")
	require.InDelta(t, area.MinWidth*1.25, areaJointolenceX(rd), 1e-6)
	require.InDelta(t, area.HeaderHeight*1.25, areaJointolenceY(rd), 1e-6)
}

func TestScreen_Hit(t *testing.T) {
	r := newScreenRig(t, 600)
	a := r.scr.area(0)

	for _, x := range []int{a.Bounds.Min.X, a.Bounds.Max.X} {
		for _, y := range []int{a.Bounds.Min.Y, a.Bounds.Max.Y} {
			az := a.ActionZoneAt(x, y)
			require.NotNil(t, az)
			require.Equal(t, area.ZoneCorner, az.Type)
		}
	}

	// the bottom-left corner zone (screen space, y up)
	tot := a.Bounds
	require.NotNil(t, a.ActionZoneAt(tot.Min.X, tot.Min.Y))

	// the window point of that corner hits the screen (favoring action zones)
	corner := area.ToWindow(rasm.NodeRect(r.scr), &image.Rectangle{Min: tot.Min, Max: tot.Min})
	require.Same(t, &r.scr.Base, r.ctx.HitAt(corner.Min.X, corner.Min.Y))
	require.Equal(t, input.CursorCrosshair, r.scr.CursorAt(corner.Min.X, corner.Min.Y))
}

func TestAreaByEditor(t *testing.T) {
	t.Run("AreaTemplatesKeepTheirHandlers", func(t *testing.T) {
		for _, c := range []struct {
			name   string
			factor float32
		}{{"new-area-first", 0.4}, {"new-area-second", 0.6}} {
			t.Run(c.name, func(t *testing.T) {
				first := rasm.Init(&area.Area{EditorName: "Viewport", Body: areaBody("view")})
				second := rasm.Init(&area.Area{EditorName: "Properties", Body: areaBody("props")})

				var firstClicks, secondClicks int

				rasm.On(first, rasm.Handlers{Click: func() { firstClicks++ }})
				rasm.On(second, rasm.Handlers{Click: func() { secondClicks++ }})

				second.Retained = true

				s := rasm.Init(&Screen{Axis: AxisV, Factor: c.factor, Areas: []*area.Area{first, second}})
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

	t.Run("Parent allocates spare height to screen", func(t *testing.T) {
		a := rasm.Init(&area.Area{EditorName: "Viewport", Body: areaBody("view")})
		s := rasm.Init(&Screen{
			Axis:  AxisV,
			Areas: []*area.Area{a, rasm.Init(&area.Area{EditorName: "Properties", Body: areaBody("props")})},
		})
		parent := rasm.Init(&column.Column{Items: []flex.Item{{Grow: 1}}, Content: []rasm.Widget{s}})
		rd := rasm.NewRenderer()
		rasm.Layout(parent, rd, rasm.Tight(800, 600)).At(rd, 0, 0)
		require.Equal(t, 600, s.Box().H)
	})
}

func TestAreaScreen(t *testing.T) {
	t.Run("ScreenBuildAndAreaOperations", func(t *testing.T) {
		first := rasm.Init(&area.Area{EditorName: "Viewport", Body: areaBody("view")})
		second := rasm.Init(&area.Area{EditorName: "Properties", Body: areaBody("props")})
		s := rasm.Init(&Screen{Axis: AxisV, Factor: 0.6, Areas: []*area.Area{first, second}})
		require.Equal(t, "screen", s.Type())
		require.Len(t, Areas(s), 2)

		areas := Areas(s)

		require.Equal(t, "Viewport", areas[0].Editor())
		require.Equal(t, "Properties", areas[1].Editor())
		require.Same(t, areas[0], AreaByEditor(s, "Viewport"))
		require.Equal(t, []*area.Area{areas[1]}, AreasByEditor(s, "Properties"))
		require.Nil(t, AreaByEditor(s, "Missing"))
		require.Contains(t, s.SaveLayout(), "\"areas\"")
		require.Same(t, s, areaScreen(areas[0]))

		// headless layout and render
		root := rasm.Init(&column.Column{Content: []rasm.Widget{s}})
		ctx := coretest.Bind(root)
		raster := gpu.NewRaster(900, 600)
		_, drawErr := ctx.Render(raster, 900, 600, true)
		require.NoError(t, drawErr)

		for _, a := range Areas(s) {
			require.NotZero(t, a.Box().W)
			require.NotZero(t, a.Box().H)
		}

		require.NotZero(t, s.Box().W)
		require.NotZero(t, s.Box().H)

		// split, join
		third := SplitArea(areas[1], AxisH, 0.5)
		require.NotNil(t, third)
		require.Len(t, Areas(s), 3)
		require.True(t, JoinArea(areas[1], third))
		require.Len(t, Areas(s), 2)

		// dock
		before := len(Areas(s))
		require.True(t, DockArea(Areas(s)[0], Areas(s)[1], DockTop, 0.5))
		require.Len(t, Areas(s), before)

		// swap and close
		require.True(t, SwapArea(Areas(s)[0], Areas(s)[1]))

		closed := Areas(s)[1]
		require.True(t, CloseArea(closed))
		require.Len(t, Areas(s), 1)

		require.True(t, s.SetLayout(s.SaveLayout()))
	})

	t.Run("TwoAreaScreenVisualOrder", func(t *testing.T) {
		// AxisV factor 0.5: the first template is the left area
		first := rasm.Init(&area.Area{EditorName: "Viewport", Body: areaBody("view")})
		second := rasm.Init(&area.Area{EditorName: "Properties", Body: areaBody("props")})
		s := rasm.Init(&Screen{Axis: AxisV, Factor: 0.5, Areas: []*area.Area{first, second}})
		ctx := coretest.Bind(s)
		ctx.Configure(800, 400)

		_, drawErr := ctx.Render(gpu.NewRaster(800, 400), 800, 400, true)
		require.NoError(t, drawErr)

		a, b := AreaByEditor(s, "Viewport"), AreaByEditor(s, "Properties")

		require.NotNil(t, a)
		require.NotNil(t, b)
		require.Less(t, a.Box().X, b.Box().X, "AxisV: the first area is on the left")

		// AxisH factor 0.5: the first template is the top area
		first2 := rasm.Init(&area.Area{EditorName: "Viewport", Body: areaBody("view")})
		second2 := rasm.Init(&area.Area{EditorName: "Properties", Body: areaBody("props")})
		s2 := rasm.Init(&Screen{Axis: AxisH, Factor: 0.5, Areas: []*area.Area{first2, second2}})
		ctx2 := coretest.Bind(s2)
		ctx2.Configure(800, 400)

		_, drawErr = ctx2.Render(gpu.NewRaster(800, 400), 800, 400, true)
		require.NoError(t, drawErr)

		a2, b2 := AreaByEditor(s2, "Viewport"), AreaByEditor(s2, "Properties")

		require.NotNil(t, a2)
		require.NotNil(t, b2)
		require.Less(t, a2.Box().Y, b2.Box().Y, "AxisH: the first area is on top")

		// a non-middle factor gives the first area its share, still first in order
		first3 := rasm.Init(&area.Area{EditorName: "Viewport", Body: areaBody("view")})
		second3 := rasm.Init(&area.Area{EditorName: "Properties", Body: areaBody("props")})
		s3 := rasm.Init(&Screen{Axis: AxisV, Factor: 0.25, Areas: []*area.Area{first3, second3}})
		ctx3 := coretest.Bind(s3)
		ctx3.Configure(800, 400)

		_, drawErr = ctx3.Render(gpu.NewRaster(800, 400), 800, 400, true)
		require.NoError(t, drawErr)

		a3, b3 := AreaByEditor(s3, "Viewport"), AreaByEditor(s3, "Properties")

		require.Less(t, a3.Box().X, b3.Box().X)
		require.Less(t, a3.Box().W, b3.Box().W, "factor 0.25: the first area is the smaller one")
	})
}

func TestAreaFull(t *testing.T) {
	require.Empty(t, AreaFull(nil))

	t.Run("DetachWhileRestoring", func(t *testing.T) {
		r := newScreenRig(t, 600)
		a := r.scr.area(0)
		MaximizeArea(a)
		rasm.On(r.scr, rasm.Handlers{Change: func(rasm.Widget) {
			if a.Parent() != nil {
				r.scr.Remove(a)
			}
		}})
		require.False(t, a.SetFullMode(ScreenFull))
		require.Nil(t, a.Parent())
	})

	t.Run("Layout", func(t *testing.T) {
		r := newScreenRig(t, 600)
		a := r.scr.area(0)
		hdr, _ := headerOf(t, a)
		require.NotNil(t, SplitArea(a, AxisV, 0.5))
		r.layout()

		// Ctrl+Space maximizes the area, hiding the other
		require.Equal(t, 1, r.scr.area(0).Key(&input.Event{Keysym: "space", Mods: input.Ctrl}))
		r.layout()
		require.Equal(t, ScreenMaximized, r.scr.state)
		require.Equal(t, ScreenMaximized, r.scr.area(0).FullMode())
		require.True(t, r.scr.area(0).Visible())
		require.False(t, r.scr.area(1).Visible())
		require.Equal(t, image.Rect(0, 0, 600, 400), rasm.NodeRect(r.scr.area(0)))
		require.Equal(t, "maximized", AreaFull(r.scr.area(0)))

		// again restores
		require.Equal(t, 1, r.scr.area(0).Key(&input.Event{Keysym: "space", Mods: input.Ctrl}))
		r.layout()
		require.Equal(t, ScreenNormal, r.scr.state)
		require.True(t, r.scr.area(1).Visible())

		// Ctrl+Alt+Space: focus mode hides the header
		require.Equal(t, 1, r.scr.area(0).Key(&input.Event{Keysym: "space", Mods: input.Ctrl | input.Alt}))
		r.layout()
		require.Equal(t, ScreenFull, r.scr.state)

		region := area.RegionOf(hdr)
		require.True(t, region.Hidden)
		require.Zero(t, slices.Collect(r.scr.area(0).SavedRegions)[0].Hidden)
		require.False(t, r.scr.area(1).Visible())

		require.Equal(t, 1, r.scr.area(0).Key(&input.Event{Keysym: "space", Mods: input.Ctrl}))
		r.layout()
		require.Equal(t, ScreenNormal, r.scr.state)
		require.True(t, region.Hidden)
		require.False(t, area.RegionHidden(hdr))

		first := r.scr.area(0)
		require.True(t, first.SetFullMode(ScreenFull))
		r.layout()
		require.Equal(t, ScreenFull, r.scr.state)
		require.True(t, first.SetFullMode(ScreenNormal))
		r.layout()
		require.Equal(t, ScreenNormal, r.scr.state)
		require.False(t, area.RegionHidden(hdr))
	})

	a := rasm.Init(&area.Area{EditorName: "Viewport", Body: areaBody("v")})
	s := rasm.Init(&Screen{Areas: []*area.Area{a}})
	ctx := coretest.Bind(s)
	ctx.Configure(600, 400)
	MaximizeArea(a)
	require.Equal(t, "maximized", AreaFull(a))
	FocusArea(a)
	require.Equal(t, "focus", AreaFull(a))
	RestoreArea(a)

	require.Empty(t, AreaFull(a))
	a.SetEditor("Properties")
	require.Equal(t, "Properties", a.Editor())
	(*area.Area)(nil).SetEditor("x")
	MaximizeArea(nil)
	FocusArea(nil)
	RestoreArea(nil)
	require.Nil(t, areaScreen(nil))
	require.Nil(t, (*area.Area)(nil).RegionByName(area.RegionHeader))
}

func TestAreas(t *testing.T) {
	first := rasm.Init(&area.Area{EditorName: "Viewport", Body: areaBody("view")})
	second := rasm.Init(&area.Area{EditorName: "Properties", Body: areaBody("props")})

	var got *area.Area

	s := rasm.Init(&Screen{
		Axis: AxisV,
		OnWindow: func(region *area.Area) {
			got = region
		},
		Areas: []*area.Area{first, second},
	})
	ctx := coretest.Bind(s)
	ctx.Configure(800, 400)

	_, drawErr := ctx.Render(gpu.NewRaster(800, 400), 800, 400, true)
	require.NoError(t, drawErr)

	a := AreaByEditor(s, "Viewport")

	index := 0

	for i, k := range Areas(s) {
		if k == a {
			index = i
		}
	}

	ctx.Deliver(s.BaseWidget(), rasm.NewEvent(s.BaseWidget(), rasm.EvArea, nil, float64(index), float64(AreaWindow)))
	require.Same(t, a, got, "upstream's on_window")
}

func TestCreateArea(t *testing.T) {
	empty := rasm.Init(&Screen{Areas: []*area.Area{nil}})
	require.Empty(t, Areas(empty))

	a := CreateArea(empty, "Outliner", AxisV, 0.5)
	require.NotNil(t, a)
	require.Equal(t, "Outliner", a.Editor())

	b := CreateArea(empty, "Properties", AxisV, 0.5)
	require.NotNil(t, b)
	require.Len(t, Areas(empty), 2)
	require.Equal(t, "Properties", b.Editor())
}

func TestSplitArea(t *testing.T) {
	t.Run("Layout", func(t *testing.T) {
		t.Run("AreaSplitShapes", func(t *testing.T) {
			r := newScreenRig(t, 600)
			a := r.scr.area(0)
			left := SplitArea(a, AxisV, 0.5)
			require.NotNil(t, left)
			require.Equal(t, 2, r.scr.ChildCount())
			// the original area keeps the right half; the new one is the left
			require.Same(t, a, r.scr.area(0))
			require.Same(t, left, r.scr.area(1))
			r.layout()

			rightA, leftA := r.scr.area(0), r.scr.area(1)
			require.Equal(t, 300, r.scr.tiles[leftA].v4.x) // the divider vertex
			require.Equal(t, 300, r.scr.tiles[rightA].v1.x)
			require.Equal(t, 0, r.scr.tiles[leftA].v1.x)
			require.Equal(t, 599, r.scr.tiles[rightA].v4.x)
			// inner rects: 2 px border at the window edges and 2 at the divider
			require.Equal(t, image.Rect(2, 2, 299, 398), rasm.NodeRect(r.scr.area(1)))
			require.Equal(t, image.Rect(302, 2, 598, 398), rasm.NodeRect(r.scr.area(0)))

			// splitting the right area horizontally puts the new area on top
			top := SplitArea(r.scr.area(0), AxisH, 0.7)
			require.NotNil(t, top)
			require.Equal(t, 3, r.scr.ChildCount())
			r.layout()
			require.Less(t, top.Box().Y, r.scr.area(0).Box().Y)

			// join the top back into the area below it
			require.True(t, JoinArea(r.scr.area(0), top))
			require.Equal(t, 2, r.scr.ChildCount())
		})

		t.Run("AreaSplitTooSmall", func(t *testing.T) {
			r := newScreenRig(t, 40)
			require.Nil(t, SplitArea(r.scr.area(0), AxisV, 0.5))
			require.Equal(t, 1, r.scr.ChildCount())
		})

		t.Run("AreaCornerSplitDrag", func(t *testing.T) {
			r := newScreenRig(t, 600)
			a := r.scr.area(0)
			require.NotNil(t, SplitArea(a, AxisV, 0.5))
			r.layout()
			r.take()

			tot := a.Bounds
			corner := area.ToWindow(rasm.NodeRect(r.scr), &image.Rectangle{Min: tot.Min, Max: tot.Min})
			require.Same(t, &r.scr.Base, r.ctx.HitAt(corner.Min.X, corner.Min.Y))
			r.ctx.Press(corner.Min.X, corner.Min.Y, 0)
			require.Equal(t, opJoin, r.scr.op)

			// drag right into the area: past the threshold, the split follows
			innerX, innerY := 500, 300
			r.ctx.Motion(innerX, innerY, 0)
			require.Greater(t, r.scr.jd.splitFac, float32(0))
			r.ctx.Release(innerX, innerY, 0)
			r.layout()
			require.Equal(t, 3, r.scr.ChildCount())

			ev := r.take()
			require.NotNil(t, findEvent(ev, r.scr, rasm.EvArea))
			require.NotNil(t, findEvent(ev, r.scr, rasm.EvChange))
		})
	})

	require.False(t, (*Screen)(nil).SetLayout("{}"))
	require.Empty(t, (*Screen)(nil).SaveLayout())
	require.Nil(t, SplitArea(nil, AxisV, 0.5))
	require.Nil(t, CreateArea(nil, "x", AxisV, 0.5))
	require.False(t, JoinArea(nil, nil))
	require.False(t, DockArea(nil, nil, DockLeft, 0.5))
	require.False(t, SwapArea(nil, nil))
	require.False(t, CloseArea(nil))
}

func TestScreen_Release(t *testing.T) {
	t.Run("WindowHandlerTakesArea", func(t *testing.T) {
		r := newScreenRig(t, 600)
		defer r.ctx.Free()

		left := SplitArea(r.scr.area(0), AxisV, 0.5)
		require.NotNil(t, left)
		r.layout()
		rasm.On(r.scr, rasm.Handlers{Area: func(source rasm.Widget, _ int, kind int) {
			if kind == AreaWindow {
				r.scr.Remove(source)
			}
		}})

		r.ctx.Press(left.Box().X, left.Box().Y, 0)
		require.Equal(t, opJoin, r.scr.op)
		r.ctx.Motion(-40, 30, 0)
		r.ctx.Release(-40, 30, 0)

		require.Nil(t, left.Parent())
		require.Equal(t, 1, r.scr.ChildCount())
	})

	for _, mode := range []string{"standalone", "bound", "custom"} {
		t.Run(mode, func(t *testing.T) {
			r := newScreenRig(t, 600)
			defer r.ctx.Free()

			headerOf(t, r.scr.area(0))
			r.layout()

			calls := 0

			if mode == "custom" {
				rasm.BindEvent(r.ctx, rasm.BuiltinKind(rasm.EvContextClick), func(rasm.Event) { calls++ })
			}

			if mode != "standalone" {
				menu.Bind(r.ctx)
			}

			e := &input.Event{X: 2, Y: 2, Mods: input.FromTouch}
			r.scr.Press(e)
			require.Equal(t, opJoin, r.scr.op)
			r.scr.Release(e)

			if mode == "custom" {
				require.Equal(t, 1, calls)
				require.Zero(t, r.ctx.Popups.Len())

				return
			}

			require.Equal(t, 1, r.ctx.Popups.Len())
		})
	}
}

func TestScreen_RestoreLayout(t *testing.T) {
	t.Run("Reject invalid topology before live edits", func(t *testing.T) {
		r := newScreenRig(t, 600)
		defer r.ctx.Free()

		before := r.scr.SaveLayout()
		original := r.scr.area(0)

		r.ctx.Focus = original.BaseWidget()

		calls := 0

		rasm.On(r.scr, rasm.Handlers{
			Area:   func(rasm.Widget, int, int) { calls++ },
			Change: func(rasm.Widget) { calls++ },
		})

		const prefix = `{"rasm_screen":1,"verts":[[0,0],[0,100],[200,100],[200,0],[100,0],[100,100],[300,100],[300,0],[100,50],[300,50]],"areas":[`

		const valid = prefix + `{"v":[0,1,5,4]},{"v":[4,8,9,7]},{"v":[8,5,6,9]}]}`

		require.False(t, r.scr.SetLayout(strings.Replace(valid, `"rasm_screen":1`, `"rasm_screen":1.5`, 1)))

		for _, areas := range []string{
			`{"v":[0.9,1,2,3]}`,
			`{"v":[0,1,2,3]},{"v":[0,1,2,3]}`,
			`{"v":[0,1,2,3]},{"v":[4,5,6,7]}`,
		} {
			require.False(t, r.scr.SetLayout(prefix+areas+`]}`))
			require.Same(t, original, r.scr.area(0))
			require.Same(t, original.BaseWidget(), r.ctx.Focus)
			require.Zero(t, calls)
			require.Equal(t, before, r.scr.SaveLayout())
		}

		require.True(t, r.scr.SetLayout(valid))
	})

	r := newScreenRig(t, 600)
	defer r.ctx.Free()

	s := r.scr
	saved := s.SaveLayout()
	left := SplitArea(s.area(0), AxisV, 0.5)
	require.NotNil(t, left)
	require.NotNil(t, SplitArea(s.area(0), AxisH, 0.5))
	rasm.On(s, rasm.Handlers{Area: func(_ rasm.Widget, _ int, kind int) {
		if kind == AreaClosed && left.Parent() != nil {
			s.Remove(left)
		}
	}})
	require.True(t, s.SetLayout(saved))
	require.Equal(t, 1, s.ChildCount())
}

func TestParseLayout(t *testing.T) {
	t.Run("Unordered rows with a shared left edge", func(t *testing.T) {
		const prefix = `{"rasm_screen":1,"verts":[[0,0],[0,10],[0,20],[0,30],[10,30],[10,20],[20,10],[20,0],[10,10]],` +
			`"areas":[{"v":[2,3,4,5]},{"v":[0,1,6,7]},`

		_, ok := parseLayout(prefix + `{"v":[1,2,5,8]}]}`)
		require.True(t, ok)

		_, ok = parseLayout(prefix + `{"v":[1,3,4,8]}]}`)
		require.False(t, ok)
	})
}

func FuzzParseLayout(f *testing.F) {
	for _, s := range []string{
		`{}`, `[]`, `null`, `{"a":1}`, `{"verts":[0,0,1,0,0,1,1,1],"areas":[0,1,2],"rasm_screen":1}`,
		`{"verts":[]}`, `{"verts":"x"}`, `{"areas":[[]]}`, `{"rasm_screen":1,"areas":[0,0,0,0,0]}`,
		`{"a":`, `{"a":1,}`, `{"a":[1,2,3]}`, `"\u00e9"`, `{"k":1e999}`,
	} {
		f.Add(s)
	}

	f.Fuzz(func(t *testing.T, s string) {
		_, _ = parseLayout(s)
	})
}

func TestScreen_Layout(t *testing.T) {
	t.Run("FractionalOuterEdges", func(t *testing.T) {
		r := newScreenRig(t, 600)
		a := r.scr.area(0)
		hdr, main := headerOf(t, a)

		rasm.Layout(r.scr, r.ctx.RD, rasm.Tight(600.5, 400.5)).At(r.ctx.RD, 10.25, 20.25)

		require.Equal(t, rasm.R(10.25, 20.25, 600.5, 400.5), a.Box().LayoutRect)
		require.Equal(t, image.Rect(0, 0, 600, 400), a.Bounds)
		require.Equal(t, rasm.NewRect(10.25, 20.25, 610.75, 46), hdr.Box().LayoutRect)
		require.Equal(t, rasm.NewRect(10.25, 46, 610.75, 420.75), main.Box().LayoutRect)
	})

	t.Run("Arrange", func(t *testing.T) {
		r := newScreenRig(t, 600)
		a := r.scr.area(0)
		require.Equal(t, image.Rect(0, 0, 600, 400), rasm.NodeRect(a))

		hdr, main := headerOf(t, a)

		r.layout()
		require.Equal(t, "areaheader", hdr.Type())
		require.Equal(t, image.Rect(0, 0, 600, 26), rasm.NodeRect(hdr)) // header height at scale 1
		require.Equal(t, image.Rect(0, 26, 600, 400), rasm.NodeRect(main))
		require.Equal(t, area.RgnHeader, area.RegionOf(hdr).Type)
		require.Equal(t, area.RgnAlignTop, area.RegionOf(hdr).Alignment)

		// the main region is the one without a region type
		require.Nil(t, area.RegionOf(main))
		require.Nil(t, area.RegionOf(main))
		require.NotNil(t, a.Region(area.RgnWindow))
		require.Nil(t, a.Region(area.RgnToolHeader))
	})

	t.Run("RegionLayout", func(t *testing.T) {
		t.Run("RegionLayoutHeaderSidebar", func(t *testing.T) {
			r := newScreenRig(t, 600)
			a := r.scr.area(0)
			hdr, main := headerOf(t, a)
			sb := rasm.Init(&sidebar.Sidebar{}).BaseWidget()
			require.True(t, a.Add(sb))
			r.layout()

			require.Equal(t, image.Rect(0, 0, 600, 26), rasm.NodeRect(hdr))
			// the sidebar overlaps the main region, so the main keeps its width
			require.Equal(t, image.Rect(320, 26, 600, 400), rasm.NodeRect(sb))
			require.Equal(t, image.Rect(0, 26, 600, 400), rasm.NodeRect(main))

			// flip the header to the bottom
			require.True(t, area.RegionSetSide(hdr, "bottom"))
			r.layout()
			require.Equal(t, image.Rect(0, 374, 600, 400), rasm.NodeRect(hdr))
			require.Equal(t, image.Rect(320, 0, 600, 374), rasm.NodeRect(sb))
			require.Equal(t, image.Rect(0, 0, 600, 374), rasm.NodeRect(main))

			// flip the sidebar to the left
			require.True(t, area.RegionSetSide(sb, "left"))
			r.layout()
			require.Equal(t, image.Rect(0, 0, 280, 374), rasm.NodeRect(sb))
			require.Equal(t, image.Rect(0, 0, 600, 374), rasm.NodeRect(main))

			// hiding the sidebar gives the space back
			require.True(t, area.RegionSetHidden(sb, true))
			r.layout()
			require.Equal(t, 0, sb.Box().W)

			// a non-overlapping side region takes its share of the width
			ch := rasm.Init(&text.Text{}).BaseWidget()
			require.True(t, a.AddRegion(&area.Region{Content: ch, Type: area.RgnChannels}))
			require.True(t, area.RegionSetSide(ch, "left"))
			r.layout()
			require.Equal(t, 200, ch.Box().W)
			require.Equal(t, image.Rect(200, 0, 600, 374), rasm.NodeRect(main))
		})

		t.Run("LoneArea", func(t *testing.T) {
			a := newArea("editor")
			ctx := rasm.NewContext(a)

			_ = ctx

			hdr := rasm.Init(&areaheader.Areaheader{}).BaseWidget()
			require.True(t, a.Add(hdr))

			main := rasm.Init(&text.Text{}).BaseWidget()
			require.True(t, a.Add(main))

			rasm.Layout(a, ctx.RD, rasm.Tight(300, 200)).At(ctx.RD, 10, 20)
			require.Equal(t, image.Rect(10, 20, 310, 220), rasm.NodeRect(a))
			require.Equal(t, image.Rect(10, 20, 310, 46), rasm.NodeRect(hdr))
			require.Equal(t, image.Rect(10, 46, 310, 220), rasm.NodeRect(main))

			// no screen: area-only operations refuse
			require.Nil(t, SplitArea(a, AxisV, 0.5))
			require.False(t, CloseArea(a))
			require.Empty(t, AreaFull(a))
			require.Nil(t, areaScreen(a))
		})

		t.Run("RegionSizeClampsToArea", func(t *testing.T) {
			r := newScreenRig(t, 600)
			a := r.scr.area(0)

			_, _ = headerOf(t, a)

			ch := rasm.Init(&text.Text{}).BaseWidget()
			require.True(t, a.AddRegion(&area.Region{Content: ch, Type: area.RgnChannels}))
			require.True(t, area.RegionSetSize(ch, 5000)) // wider than the area
			r.layout()

			require.Equal(t, 600, ch.Box().W)          // clamped to fit
			require.Equal(t, 600, area.RegionSize(ch)) // the clamped size is stored
		})
	})

	t.Run("RegionLookup", func(t *testing.T) {
		r := newScreenRig(t, 600)
		a := r.scr.area(0)
		hdr, _ := headerOf(t, a)

		r.layout()

		require.Equal(t, "header", area.RegionName(hdr))
		require.Nil(t, hdr.Geom)
		require.Equal(t, "top", area.RegionSide(hdr))
		require.Equal(t, 26, area.RegionSize(hdr))
		require.False(t, area.RegionHidden(hdr))
		require.False(t, area.RegionOverlap(hdr))

		// a header is fixed height: "size" is accepted but not applied
		require.True(t, area.RegionSetSize(hdr, 34))
		require.Equal(t, 26, area.RegionSize(hdr))
		r.layout()
		require.Equal(t, 26, hdr.Box().H)
		require.False(t, area.RegionSetSize(hdr, -1))
		require.False(t, area.RegionSetSize(hdr, 20000))

		// a non-fixed side region takes its size
		sb := rasm.Init(&sidebar.Sidebar{}).BaseWidget()
		require.True(t, a.Add(sb))
		r.layout()
		require.True(t, area.RegionSetSize(sb, 210))
		require.Equal(t, 210, area.RegionSize(sb))
		r.layout()
		require.Equal(t, 210, sb.Box().W)

		checkHeaderProps(t, r, hdr)

		// one region of each type: no second header in the same area
		other := rasm.Init(&text.Text{}).BaseWidget()
		require.False(t, area.RegionSetName(other, "toolbar"))
		require.True(t, a.AddRegion(&area.Region{Content: other, Type: area.RgnTools}))
		other.SetGeometry(rasm.Geom{Reqw: 3})
		require.Equal(t, "toolbar", area.RegionName(other))
		require.False(t, area.RegionSetName(other, "header"))
		require.False(t, area.RegionSetName(other, "not_a_region"))
		require.True(t, area.RegionSetName(other, "toolbar"))
	})

	t.Run("RegionOverlap", func(t *testing.T) {
		r := newScreenRig(t, 600)
		a := r.scr.area(0)
		_, main := headerOf(t, a)
		tb := rasm.Init(&text.Text{String: "tools"}).BaseWidget()
		require.True(t, a.AddRegion(&area.Region{Content: tb, Type: area.RgnTools}))
		r.layout()

		require.True(t, area.RegionOf(tb).Overlap)
		require.True(t, area.RegionOverlap(tb))
		require.Equal(t, 56, tb.Box().W)
		// the toolbar floats over the main region: the main keeps its width
		require.Equal(t, 600, main.Box().W)
		require.Equal(t, tb.Box().X, main.Box().X)

		// overlap can be turned off; then it takes its share of the area
		require.True(t, area.RegionSetOverlap(tb, false))
		r.layout()
		require.False(t, area.RegionOf(tb).Overlap)
		require.Equal(t, 56, main.Box().X)
	})

	t.Run("RegionHotkey", func(t *testing.T) {
		r := newScreenRig(t, 600)
		a := r.scr.area(0)
		hdr, _ := headerOf(t, a)

		r.layout()
		require.True(t, area.RegionSetHotkey(hdr, "n"))
		r.take()

		require.Equal(t, 1, a.Key(&input.Event{Keysym: "n"}))
		r.layout()
		require.Equal(t, 0, hdr.Box().H)

		ev := r.take()
		e := findEvent(ev, hdr, rasm.EvResize)
		require.NotNil(t, e)
		require.InDelta(t, 26.0, e.a, 0) // a = the region size
		require.InDelta(t, 1.0, e.b, 0)  // b = hidden
		require.NotNil(t, findEvent(ev, r.scr, rasm.EvChange))

		require.Equal(t, 1, a.Key(&input.Event{Keysym: "n"}))
		r.layout()
		require.Equal(t, 26, hdr.Box().H)
	})
}

func areaBody(name string) *rasm.Base {
	return rasm.Init(&column.Column{Content: []rasm.Widget{rasm.Init(&text.Text{String: name})}}).BaseWidget()
}

func testScreen() *Screen {
	return rasm.Init(&Screen{})
}

func newScreenRig(t *testing.T, w int) *screenRig {
	t.Helper()

	scr := testScreen()

	const h = 400

	require.True(t, scr.Add(newArea("editor")))

	rig := &screenRig{scr: scr, r: gpu.NewRaster(w, h)}

	rig.ctx = rasm.NewContext(scr)
	rig.ctx.Tap = func(e rasm.Event) {
		n, kind, _, a, b := rawOf(e)

		rig.events = append(rig.events, screenEvent{n, kind, a, b})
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
	_, _ = r.ctx.Render(r.r, w, h, true)
}

// headerOf adds an area header and a main label to an area.
func headerOf(t *testing.T, region *area.Area) (header, body *rasm.Base) {
	t.Helper()

	hdr := rasm.Init(&areaheader.Areaheader{}).BaseWidget()
	require.True(t, region.Add(hdr))

	main := rasm.Init(&text.Text{String: "main"}).BaseWidget()
	require.True(t, region.Add(main))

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

func screenShapes(r *screenRig) (shapes []areaShape, vertices, edges int) {
	var out []areaShape

	for _, a := range r.scr.areas {
		out = append(out, areaShape{r.scr.tiles[a].v1.x, r.scr.tiles[a].v1.y, r.scr.tiles[a].v3.x, r.scr.tiles[a].v3.y})
	}

	sd := r.scr

	return out, len(sd.verts), len(sd.edges)
}

func checkHeaderProps(t *testing.T, r *screenRig, hdr *rasm.Base) {
	t.Helper()
	require.True(t, area.RegionSetHidden(hdr, true))
	require.True(t, area.RegionHidden(hdr))
	r.layout()
	require.False(t, area.RegionOf(hdr).Visible)
	require.Equal(t, 0, hdr.Box().H)
	require.True(t, area.RegionSetHidden(hdr, false))
	r.layout()
	require.Equal(t, 26, hdr.Box().H)

	// a header type never overlaps
	require.False(t, area.RegionSetOverlap(hdr, true))
	require.True(t, area.RegionSetOverlap(hdr, false))

	require.True(t, area.RegionSetResizable(hdr, false))
	require.False(t, area.RegionResizable(hdr))
	require.True(t, area.RegionSetResizable(hdr, true))
	require.True(t, area.RegionResizable(hdr))

	require.True(t, area.RegionSetMaxSize(hdr, 120))
	require.Equal(t, 120, area.RegionMaxSize(hdr))
	require.False(t, area.RegionSetMaxSize(hdr, -1))

	// side must be one the type allows
	require.True(t, area.RegionSetSide(hdr, "bottom"))
	require.Equal(t, "bottom", area.RegionSide(hdr))
	require.False(t, area.RegionSetSide(hdr, "left"))
	require.True(t, area.RegionSetSide(hdr, "top"))

	// hotkey: parsed and stored, "" clears
	require.True(t, area.RegionSetHotkey(hdr, "n"))
	require.Equal(t, "n", area.RegionHotkey(hdr))
	require.True(t, area.RegionSetHotkey(hdr, "ctrl+]"))
	require.Equal(t, "ctrl+]", area.RegionHotkey(hdr))
	require.True(t, area.RegionSetHotkey(hdr, ""))
	require.Empty(t, area.RegionHotkey(hdr))
}

func savedScreenLayout(t *testing.T) string {
	t.Helper()

	r := newScreenRig(t, 600)
	a := r.scr.area(0)
	hdr, _ := headerOf(t, a)
	require.NotNil(t, SplitArea(a, AxisV, 0.5))

	sb := rasm.Init(&sidebar.Sidebar{}).BaseWidget()
	require.True(t, r.scr.area(1).Add(sb))
	r.layout()

	require.True(t, area.RegionSetSize(sb, 210))
	require.True(t, area.RegionSetHidden(hdr, true))
	r.layout()

	return r.scr.SaveLayout()
}

func pixel(r *gpu.Raster, x, y int) uint32 {
	return r.Pixels()[y*r.Width()+x]
}

// rawOf maps a delivered event back to (node, kind, ref, a, b).
func rawOf(e rasm.Event) (node *rasm.Base, kind int, payload any, a, b float64) {
	switch ev := e.(type) {
	case rasm.ChangeEvent:
		return ev.N, rasm.EvChange, ev.Item, ev.A, ev.B
	case rasm.ToggleEvent:
		return ev.N, rasm.EvToggle, ev.Item, float64(ev.Column), scalar.Btof(ev.On)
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
	case rasm.ViewEvent:
		return ev.N, rasm.EvView, nil, 0, 0
	case rasm.ScrollEvent:
		return ev.N, rasm.EvScroll, nil, float64(ev.Mode), ev.Amount
	case rasm.ConfigureEvent:
		return ev.N, rasm.EvConfigure, nil, float64(ev.W), float64(ev.H)
	case rasm.AreaEvent:
		return ev.N, rasm.EvArea, nil, float64(ev.A), float64(ev.B)
	case rasm.ResizeEvent:
		return ev.N, rasm.EvResize, nil, float64(ev.Side), scalar.Btof(ev.Active)
	case rasm.CallEvent:
		return ev.N, rasm.EvCall, ev.Fn, 0, 0
	case rasm.RawEvent:
		return ev.N, ev.Kind, ev.Ref, ev.A, ev.B
	}

	return rawInput(e)
}

func rawInput(e rasm.Event) (node *rasm.Base, kind int, payload any, a, b float64) {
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

		return ev.N, ev.Kind, ref, float64(ev.X), float64(ev.Y)
	}

	return nil, 0, nil, 0, 0
}
