// Tests for the shared foundation: options, containers, dispatch, motion
// metadata, node replacement and the App host.
//
// SPDX-License-Identifier: GPL-3.0-or-later
package core_test

import (
	_ "github.com/emad-elsaid/bui-go/kit/widgets/controls"
	"testing"

	"github.com/emad-elsaid/bui-go/kit"
	"github.com/emad-elsaid/bui-go/ui/core"
	"github.com/stretchr/testify/require"
)

func bind(root *kit.Node) *kit.Context {
	ctx := kit.NewContext(root)
	core.Bind(ctx)
	return ctx
}

func TestStackMapping(t *testing.T) {
	a, b := kit.NewNode("label"), kit.NewNode("label")
	col := core.Column(core.StackOpts{
		Opts:    core.Opts{Desc: "tip", Weight: 2, Fill: true, Disabled: true, Hidden: true},
		Align:   true,
		Spacing: core.Ptr(6),
		Padding: 4,
	}, a, b)
	require.Equal(t, "column", col.Type())
	require.Len(t, col.Kids, 2)
	require.Same(t, a, col.Kids[0])
	require.Equal(t, "tip", col.Desc)
	require.Equal(t, float32(2), col.Weight)
	require.NotZero(t, col.Fill)
	require.False(t, col.Enabled())
	require.False(t, col.Visible())
	require.Equal(t, 6, col.Spacing)
	require.Equal(t, 4, col.Padding)

	fixed := core.Opts{Fixed: true}
	row := core.Row(core.StackOpts{Opts: fixed})
	require.Zero(t, row.Weight)

	split := core.Split(a, b, nil, core.StackOpts{})
	require.Equal(t, float32(0.4), a.Weight)
	require.InDelta(t, 0.6, b.Weight, 1e-6)
	require.Equal(t, "split", split.Type())

	grid := core.Grid(core.GridOpts{Columns: core.Ptr(3)})
	require.Equal(t, "grid", grid.Type())
	require.Equal(t, 3, grid.Columns)

	box := core.Box(core.StackOpts{Opts: core.Opts{Events: true, ViewEvents: true}})
	require.Equal(t, "box", box.Type())
	require.NotZero(t, box.Flags&kit.NFEvents)
	require.NotZero(t, box.Flags&kit.NFViewEvents)
}

func TestPanelMapping(t *testing.T) {
	child := kit.NewNode("label")
	panel := core.Panel("Body", core.PanelOpts{
		Icon: "MESH_DATA", Collapsed: true, Category: "Object", Pinned: true,
	}, child)
	require.Equal(t, "panel", panel.Type())
	require.Equal(t, "Body", core.PanelTitle(panel))
	require.True(t, core.PanelCollapsed(panel))
	require.True(t, core.PanelPinned(panel))
	require.Equal(t, "Object", panel.Category)
	body := core.PanelBody(panel)
	require.NotNil(t, body)
	require.Same(t, child, body.Kids[0])

	core.TogglePanel(panel)
	require.False(t, core.PanelCollapsed(panel))
	core.SetPanelPinned(panel, false)
	require.False(t, core.PanelPinned(panel))

	require.Nil(t, core.PanelBody(nil))
	require.Empty(t, core.PanelTitle(kit.NewNode("label")))
}

func TestTabsMapping(t *testing.T) {
	pageA, pageB := kit.NewNode("column"), kit.NewNode("column")
	var changed int
	tabs := core.Tabs([]core.Tab{{Title: "A", Page: pageA}, {Title: "B", Page: pageB}},
		core.TabsOpts{Current: 1, OnChange: func(i int) { changed = i }})
	require.Equal(t, []string{"A", "B"}, core.TabsTitles(tabs))
	require.Equal(t, 1, core.TabsCurrent(tabs))
	require.Same(t, pageB, core.TabsPage(tabs))

	core.TabsSelect(tabs, 0)
	require.Equal(t, 0, core.TabsCurrent(tabs))
	require.Equal(t, 0, changed, "the change callback runs")
	require.Same(t, pageA, core.TabsPage(tabs))

	core.TabsSelect(tabs, 9)
	require.Equal(t, 0, changed, "out-of-range selects do nothing")
}

func TestSideTabsAndSidebar(t *testing.T) {
	page := kit.NewNode("column")
	tabs := core.SideTabs([]core.SideTab{{Icon: "OBJECT", Title: "Object", Page: page}},
		core.TabsOpts{})
	require.Equal(t, "sidetabs", tabs.Type())
	require.Same(t, page, tabs.Kids[0])

	panel := core.Panel("Tool", core.PanelOpts{Category: "Tool"})
	sidebar := core.Sidebar([]*kit.Node{panel}, core.SidebarOpts{})
	require.Equal(t, "sidebar", sidebar.Type())
	require.Same(t, panel, sidebar.Kids[0])
}

func TestScrollViewMapping(t *testing.T) {
	child := kit.NewNode("column")
	view := core.ScrollView(child, core.ScrollOpts{Rows: core.Ptr(3.0)})
	require.Equal(t, "scroll", view.Type())
	require.Equal(t, 3, view.Rows)
	require.Same(t, child, view.Kids[0])

	core.SetScrollViewScroll(view, 4)
	require.Equal(t, 4, core.ScrollViewScroll(view))
}

func TestDispatchAndBind(t *testing.T) {
	root := core.Column(core.StackOpts{})
	ctx := bind(root)
	n := kit.NewNode("button")
	root.Add(n)

	var clicks, changes int
	core.On(n, core.Handlers{
		Click:  func() { clicks++ },
		Change: func(*kit.Node) { changes++ },
	})
	ctx.Deliver(n, kit.ClickEvent{N: n})
	ctx.Deliver(n, kit.ChangeEvent{N: n, A: 1})
	require.Equal(t, 1, clicks)
	require.Equal(t, 1, changes)

	require.NotNil(t, core.Callbacks(n).Click)
	core.Click(n)
	require.Equal(t, 2, clicks)

	hotkey := 0
	ctx.Deliver(nil, kit.CallEvent{Fn: func() { hotkey++ }})
	require.Equal(t, 1, hotkey, "Bind installs the context dispatcher")

	core.Unbind(ctx)
	ctx.Deliver(nil, kit.CallEvent{Fn: func() { hotkey++ }})
	require.Equal(t, 1, hotkey, "Unbind stops context delivery")
}

func TestClickDisabledDoesNothing(t *testing.T) {
	n := kit.NewNode("button")
	n.SetEnabled(false)
	clicks := 0
	core.On(n, core.Handlers{Click: func() { clicks++ }})
	core.Click(n)
	require.Zero(t, clicks)
	core.Click(nil)
}

func TestReplace(t *testing.T) {
	root := core.Column(core.StackOpts{})
	a, b, c := kit.NewNode("label"), kit.NewNode("label"), kit.NewNode("label")
	root.Add(a)
	root.Add(b)
	require.Same(t, c, core.Replace(root, a, c))
	require.Same(t, c, root.Kids[0])
	require.Nil(t, core.Replace(root, kit.NewNode("label"), c), "absent old node")
	require.Nil(t, core.Replace(nil, a, b))
}

func TestMotionOf(t *testing.T) {
	n := kit.NewNode("button")
	core.Opts{
		Initial:    map[string]any{"value": 0.0},
		Animate:    map[string]any{"value": 1.0},
		Transition: map[string]any{"duration": 1.0},
	}.Apply(n)
	m := core.MotionOf(n)
	require.NotNil(t, m)
	require.Equal(t, 1.0, m.Animate["value"])
	require.Nil(t, core.MotionOf(kit.NewNode("label")))
}

func TestExtRoundTrip(t *testing.T) {
	n := kit.NewNode("button")
	require.Nil(t, core.Ext(n))
	core.SetExt(n, "leaf")
	require.Equal(t, "leaf", core.Ext(n))
	core.On(n, core.Handlers{Click: func() {}})
	require.Equal(t, "leaf", core.Ext(n), "a later On keeps the package data")
}

func TestAppHeadless(t *testing.T) {
	app := core.NewApp("Test", [2]int{200, 120}, core.AppOpts{})
	require.NotNil(t, app)
	require.Equal(t, "column", app.Root.Type())
	require.NotNil(t, app.Ctx)

	n := kit.NewNode("label")
	require.Same(t, app.Root, app.Add(), "add() with no children returns self")
	require.Same(t, n, app.Add(n))
	require.NotZero(t, app.Render(200, 120, true))
	require.NotNil(t, app.RenderRaster(200, 120, true))
	app.Close()
	require.Equal(t, core.ErrAppClosed, func() error {
		_, err := app.Open()
		return err
	}())
}
