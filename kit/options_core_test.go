// Tests for the shared foundation: options, containers, dispatch, motion
// metadata and node replacement.
//
// SPDX-License-Identifier: GPL-3.0-or-later
package kit_test

import (
	"testing"

	"github.com/emad-elsaid/bui-go/kit"
	"github.com/emad-elsaid/bui-go/kit/coretest"
	"github.com/emad-elsaid/bui-go/kit/widgets/box"
	"github.com/emad-elsaid/bui-go/kit/widgets/button"
	"github.com/emad-elsaid/bui-go/kit/widgets/column"
	"github.com/emad-elsaid/bui-go/kit/widgets/grid"
	"github.com/emad-elsaid/bui-go/kit/widgets/label"
	"github.com/emad-elsaid/bui-go/kit/widgets/menu"
	"github.com/emad-elsaid/bui-go/kit/widgets/panel"
	"github.com/emad-elsaid/bui-go/kit/widgets/row"
	"github.com/emad-elsaid/bui-go/kit/widgets/scroll"
	"github.com/emad-elsaid/bui-go/kit/widgets/sidebar"
	"github.com/emad-elsaid/bui-go/kit/widgets/sidetabs"
	"github.com/emad-elsaid/bui-go/kit/widgets/split"
	"github.com/emad-elsaid/bui-go/kit/widgets/tabs"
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
	a, b := label.New("", label.Opt{}).BaseWidget(), label.New("", label.Opt{}).BaseWidget()
	col := column.New(column.Opt{
		Desc: "tip", Weight: 2, Fill: true, Disabled: true, Hidden: true,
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

	fixed := kit.Opt{Fixed: true}
	row := row.New(row.Opt{Opt: fixed})
	require.Zero(t, row.Weight)

	split := split.New(a, b, split.Opt{})
	require.Equal(t, float32(0.4), a.Weight)
	require.InDelta(t, 0.6, b.Weight, 1e-6)
	require.Equal(t, "split", split.Type())

	grid := grid.New(grid.Opt{Columns: new(3)})
	require.Equal(t, "grid", grid.Type())
	require.Equal(t, 3, grid.Columns)

	box := box.New(box.Opt{Events: true, ViewEvents: true})
	require.Equal(t, "box", box.Type())
	require.NotZero(t, box.EventsEnabled())
	require.NotZero(t, box.ViewEventsEnabled())
}

func TestPanelMapping(t *testing.T) {
	child := label.New("", label.Opt{}).BaseWidget()
	panel := panel.New("Body", panel.Opt{
		Icon: "MESH_DATA", Collapsed: true, Category: "Object", Pinned: true,
	}, child)
	require.Equal(t, "panel", panel.Type())
	require.Equal(t, "Body", panel.Text)
	require.True(t, panel.Collapsed)
	require.True(t, panel.Pinned)
	require.Equal(t, "Object", panel.Category)
	body := panel.Body
	require.NotNil(t, body)
	require.Same(t, child, body.Kids[0])

	panel.Toggle()
	require.False(t, panel.Collapsed)
	panel.SetPinned(false)
	require.False(t, panel.Pinned)
}

func TestTabsMapping(t *testing.T) {
	pageA, pageB := column.New(column.Opt{}), column.New(column.Opt{})
	var changed int
	tabs := tabs.New([]tabs.Tab{{Title: "A", Page: pageA}, {Title: "B", Page: pageB}},
		tabs.Opt{Current: 1, OnChange: func(i int) { changed = i }})
	require.Equal(t, []string{"A", "B"}, tabs.Titles())
	require.Equal(t, 1, tabs.Current)
	require.Same(t, pageB, tabs.Page())

	tabs.Select(0)
	require.Equal(t, 0, tabs.Current)
	require.Equal(t, 0, changed, "the change callback runs")
	require.Same(t, pageA, tabs.Page())

	tabs.Select(9)
	require.Equal(t, 0, changed, "out-of-range selects do nothing")
}

func TestContainerDefaults(t *testing.T) {
	for name, node := range map[string]kit.Widget{
		"column":     column.New(column.Opt{}),
		"row":        row.New(row.Opt{}),
		"box":        box.New(box.Opt{}),
		"grid":       grid.New(grid.Opt{}),
		"panel":      panel.New("P", panel.Opt{}),
		"sidebar":    sidebar.New(sidebar.Opt{}),
		"scrollview": scroll.New(nil, scroll.Opt{}),
		"split":      split.New(nil, nil, split.Opt{}),
	} {
		require.NotNil(t, node, name)
	}
}

func TestSideTabsAndSidebar(t *testing.T) {
	page := column.New(column.Opt{}).BaseWidget()
	tabs := sidetabs.New([]sidetabs.SideTab{{Icon: "OBJECT", Title: "Object", Page: page}}, sidetabs.Opt{})
	require.Equal(t, "sidetabs", tabs.Type())
	require.Same(t, page, tabs.Kids[0])

	panel := panel.New("Tool", panel.Opt{Category: "Tool"})
	sidebar := sidebar.New(sidebar.Opt{}, panel)
	require.Equal(t, "sidebar", sidebar.Type())
	require.Same(t, panel, sidebar.Child(0))
}

func TestScrollViewMapping(t *testing.T) {
	child := column.New(column.Opt{}).BaseWidget()
	view := scroll.New(child, scroll.Opt{Rows: new(3.0)})
	require.Equal(t, "scroll", view.Type())
	require.Equal(t, 3, view.Rows)
	require.Same(t, child, view.Kids[0])

	view.SetScroll(4)
	require.Equal(t, 4, view.ScrollPos())
}

func TestDispatchAndBind(t *testing.T) {
	root := column.New(column.Opt{})
	ctx := coretest.Bind(root)
	n := button.New("", button.Opt{}).BaseWidget()
	root.Add(n)

	var clicks, changes int
	kit.On(n, kit.Handlers{
		Click:  func() { clicks++ },
		Change: func(kit.Widget) { changes++ },
	})
	ctx.Deliver(n, kit.ClickEvent{N: n})
	ctx.Deliver(n, kit.ChangeEvent{N: n, A: 1})
	require.Equal(t, 1, clicks)
	require.Equal(t, 1, changes)

	require.NotNil(t, kit.Callbacks(n).Click)
	kit.Click(n)
	require.Equal(t, 2, clicks)

	hotkey := 0
	ctx.Deliver(nil, kit.CallEvent{Fn: func() { hotkey++ }})
	require.Equal(t, 1, hotkey, "Bind installs the context dispatcher")

	kit.Unbind(ctx)
	ctx.Deliver(nil, kit.CallEvent{Fn: func() { hotkey++ }})
	require.Equal(t, 1, hotkey, "Unbind stops context delivery")
}

func TestClickDisabledDoesNothing(t *testing.T) {
	n := button.New("", button.Opt{}).BaseWidget()
	n.SetEnabled(false)
	clicks := 0
	kit.On(n, kit.Handlers{Click: func() { clicks++ }})
	kit.Click(n)
	require.Zero(t, clicks)
	kit.Click(nil)
}

func TestReplace(t *testing.T) {
	root := column.New(column.Opt{})
	a, b, c := label.New("a", label.Opt{}), label.New("b", label.Opt{}), label.New("c", label.Opt{})
	root.Add(a)
	root.Add(b)
	require.Same(t, c, kit.Replace(root, a, c))
	require.Same(t, c, root.Child(0))
	require.Nil(t, kit.Replace(root, label.New("", label.Opt{}).BaseWidget(), c), "absent old node")
	require.Nil(t, kit.Replace(nil, a, b))
}

func TestMotionOf(t *testing.T) {
	n := button.New("", button.Opt{}).BaseWidget()
	kit.Opt{
		Initial:    map[int]any{kit.PropWeight: 0.0},
		Animate:    map[int]any{kit.PropWeight: 1.0},
		Transition: map[string]any{"duration": 1.0},
	}.Apply(n)
	m := kit.MotionOf(n)
	require.NotNil(t, m)
	require.Equal(t, 1.0, m.Animate[kit.PropWeight])
	require.Nil(t, kit.MotionOf(label.New("", label.Opt{}).BaseWidget()))
}

func TestBindConfiguresContextMenu(t *testing.T) {
	ctx := kit.NewContext(column.New(column.Opt{}))
	defer ctx.Free()
	menu.Bind(ctx)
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
	ctx.ContextMenuOpener = func(*kit.Context, *kit.Base, []kit.MenuItem, string, string, int, int) *kit.Base {
		called = true

		return nil
	}
	menu.Bind(ctx)
	ctx.ContextMenuOpener(ctx, nil, nil, "", "", 0, 0)
	require.True(t, called)
}
