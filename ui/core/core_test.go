// Tests for the shared foundation: options, containers, dispatch, motion
// metadata and node replacement.
//
// SPDX-License-Identifier: GPL-3.0-or-later
package core_test

import (
	"testing"

	"github.com/emad-elsaid/bui-go/kit"
	"github.com/emad-elsaid/bui-go/kit/widgets/controls"
	"github.com/emad-elsaid/bui-go/ui/core"
	"github.com/emad-elsaid/bui-go/ui/core/coretest"
	"github.com/stretchr/testify/require"
)

type contextMenuTestWidget struct{ kit.Base }

func (*contextMenuTestWidget) WidgetInfo() kit.Metadata {
	return kit.Metadata{Name: "menu-test", Flags: kit.ClsInteractive}
}

func (*contextMenuTestWidget) ContextItems() []kit.MenuItem {
	return []kit.MenuItem{{Text: "Item", Enabled: 1}}
}

func TestStackMapping(t *testing.T) {
	a, b := kit.NewLabel().BaseWidget(), kit.NewLabel().BaseWidget()
	col := core.ColumnWith(core.StackOpts{
		Opts:    core.Opts{Desc: "tip", Weight: 2, Fill: true, Disabled: true, Hidden: true},
		Align:   true,
		Spacing: new(6),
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
	row := core.RowWith(core.StackOpts{Opts: fixed})
	require.Zero(t, row.Weight)

	split := core.Split(a, b)
	require.Equal(t, float32(0.4), a.Weight)
	require.InDelta(t, 0.6, b.Weight, 1e-6)
	require.Equal(t, "split", split.Type())

	grid := core.GridWith(core.GridOpts{Columns: new(3)})
	require.Equal(t, "grid", grid.Type())
	require.Equal(t, 3, grid.Columns)

	box := core.BoxWith(core.StackOpts{Opts: core.Opts{Events: true, ViewEvents: true}})
	require.Equal(t, "box", box.Type())
	require.NotZero(t, box.Flags&kit.NFEvents)
	require.NotZero(t, box.Flags&kit.NFViewEvents)
}

func TestPanelMapping(t *testing.T) {
	child := kit.NewLabel().BaseWidget()
	panel := core.PanelWith("Body", core.PanelOpts{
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
	require.Empty(t, core.PanelTitle(kit.NewLabel().BaseWidget()))
}

func TestTabsMapping(t *testing.T) {
	pageA, pageB := kit.NewColumn().BaseWidget(), kit.NewColumn().BaseWidget()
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

// defaults and the zero-or-one rule
func TestContainerDefaultsAndMultipleOptions(t *testing.T) {
	for name, node := range map[string]*kit.Node{
		"column":     core.Column(),
		"row":        core.Row(),
		"box":        core.Box(),
		"grid":       core.Grid(),
		"panel":      core.Panel("P"),
		"tabs":       core.Tabs(nil),
		"sidetabs":   core.SideTabs(nil),
		"sidebar":    core.Sidebar(nil),
		"scrollview": core.ScrollView(nil),
		"split":      core.Split(nil, nil),
	} {
		require.NotNil(t, node, name)
	}
	require.Panics(t, func() { core.Tabs(nil, core.TabsOpts{}, core.TabsOpts{}) })
	require.Panics(t, func() { core.Split(nil, nil, core.SplitOpts{}, core.SplitOpts{}) })
}

func TestSideTabsAndSidebar(t *testing.T) {
	page := kit.NewColumn().BaseWidget()
	tabs := core.SideTabs([]core.SideTab{{Icon: "OBJECT", Title: "Object", Page: page}})
	require.Equal(t, "sidetabs", tabs.Type())
	require.Same(t, page, tabs.Kids[0])

	panel := core.PanelWith("Tool", core.PanelOpts{Category: "Tool"})
	sidebar := core.Sidebar([]*kit.Node{panel})
	require.Equal(t, "sidebar", sidebar.Type())
	require.Same(t, panel, sidebar.Kids[0])
}

func TestScrollViewMapping(t *testing.T) {
	child := kit.NewColumn().BaseWidget()
	view := core.ScrollView(child, core.ScrollOpts{Rows: new(3.0)})
	require.Equal(t, "scroll", view.Type())
	require.Equal(t, 3, view.Rows)
	require.Same(t, child, view.Kids[0])

	core.SetScrollViewScroll(view, 4)
	require.Equal(t, 4, core.ScrollViewScroll(view))
}

func TestDispatchAndBind(t *testing.T) {
	root := core.Column()
	ctx := coretest.Bind(root)
	n := controls.NewButton().BaseWidget()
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
	n := controls.NewButton().BaseWidget()
	n.SetEnabled(false)
	clicks := 0
	core.On(n, core.Handlers{Click: func() { clicks++ }})
	core.Click(n)
	require.Zero(t, clicks)
	core.Click(nil)
}

func TestReplace(t *testing.T) {
	root := core.Column()
	a, b, c := kit.NewLabel().BaseWidget(), kit.NewLabel().BaseWidget(), kit.NewLabel().BaseWidget()
	root.Add(a)
	root.Add(b)
	require.Same(t, c, core.Replace(root, a, c))
	require.Same(t, c, root.Kids[0])
	require.Nil(t, core.Replace(root, kit.NewLabel().BaseWidget(), c), "absent old node")
	require.Nil(t, core.Replace(nil, a, b))
}

func TestMotionOf(t *testing.T) {
	n := controls.NewButton().BaseWidget()
	core.Opts{
		Initial:    map[string]any{"value": 0.0},
		Animate:    map[string]any{"value": 1.0},
		Transition: map[string]any{"duration": 1.0},
	}.Apply(n)
	m := core.MotionOf(n)
	require.NotNil(t, m)
	require.Equal(t, 1.0, m.Animate["value"])
	require.Nil(t, core.MotionOf(kit.NewLabel().BaseWidget()))
}

func TestExtRoundTrip(t *testing.T) {
	n := controls.NewButton().BaseWidget()
	require.Nil(t, core.Ext(n))
	core.SetExt(n, "leaf")
	require.Equal(t, "leaf", core.Ext(n))
	core.On(n, core.Handlers{Click: func() {}})
	require.Equal(t, "leaf", core.Ext(n), "a later On keeps the package data")
}

func TestBindConfiguresContextMenu(t *testing.T) {
	ctx := kit.NewContext(kit.NewColumn())
	defer ctx.Free()
	core.Bind(ctx)
	require.NotNil(t, ctx.ContextMenuOpener)
	ctx.WinW, ctx.WinH = 100, 100
	ctx.Root.X, ctx.Root.Y, ctx.Root.W, ctx.Root.H = 0, 0, 100, 100
	node := kit.InitBase(&contextMenuTestWidget{})
	node.X, node.Y, node.W, node.H = 0, 0, 100, 100
	ctx.Root.Add(node)
	ctx.ContextMenu(10, 10, 0)
	require.Equal(t, 1, ctx.PopupCount())
	ctx.ClosePopups()
	called := false
	ctx.ContextMenuOpener = func(*kit.Context, *kit.Node, []kit.MenuItem, string, string, int, int) *kit.Node {
		called = true
		return nil
	}
	core.Bind(ctx)
	ctx.ContextMenuOpener(ctx, nil, nil, "", "", 0, 0)
	require.True(t, called)
}
