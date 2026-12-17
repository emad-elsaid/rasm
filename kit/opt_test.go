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

func dispatchTarget() (*kit.Base, func(kit.Event)) {
	root := column.New(column.Opt{}).BaseWidget()
	ctx := coretest.Bind(root)
	n := label.New("", label.Opt{}).BaseWidget()
	root.Add(n)

	return n, func(e kit.Event) { ctx.Deliver(n, e) }
}

func TestDispatchEveryKind(t *testing.T) {
	t.Run("change", func(t *testing.T) {
		n, send := dispatchTarget()
		var g struct {
			click           int
			change, changeA int
			changeB         float64
			toggle          bool
		}
		kit.On(n, kit.Handlers{
			Click:  func() { g.click++ },
			Change: func(kit.Widget) { g.change++ },
			ChangeArgs: func(_ kit.Widget, a, b float64) {
				g.changeA = int(a)
				g.changeB = b
			},
			Toggle: func(v bool) { g.toggle = v },
		})

		send(kit.ClickEvent{N: n})
		send(kit.ChangeEvent{N: n, A: 1, B: 0.5})

		require.Equal(t, 1, g.click)
		require.Equal(t, 1, g.change)
		require.Equal(t, 1, g.changeA)
		require.InDelta(t, 0.5, g.changeB, 1e-9)
		require.True(t, g.toggle) // EvChange carried A=1
	})

	t.Run("items", func(t *testing.T) {
		n, send := dispatchTarget()
		var g struct {
			pin              bool
			moveFrom, moveTo int
			treeCol          int
			treeRef          any
			treeValue        bool
			renameIndex      int
			renameText       string
			activate         int
			submitA, submitB float64
		}
		kit.On(n, kit.Handlers{
			Pin:  func(v bool) { g.pin = v },
			Move: func(from, to int) { g.moveFrom, g.moveTo = from, to },
			TreeToggle: func(_ kit.Widget, ref any, col int, value bool) {
				g.treeRef, g.treeCol, g.treeValue = ref, col, value
			},
			Rename:   func(_ kit.Widget, index int, text string) { g.renameIndex, g.renameText = index, text },
			Activate: func(_ kit.Widget, index int) { g.activate = index },
			Submit: func(_ kit.Widget, a, b float64) {
				g.submitA, g.submitB = a, b
			},
		})

		ref := &struct{ name string }{"row"}
		send(kit.ToggleEvent{N: n, Column: -1, On: true, Item: ref})
		require.True(t, g.pin)
		require.Nil(t, g.treeRef)

		send(kit.ToggleEvent{N: n, Column: 2, On: false, Item: ref})
		require.True(t, g.pin)
		require.Same(t, ref, g.treeRef)
		require.Equal(t, 2, g.treeCol)
		require.False(t, g.treeValue)

		send(kit.MoveEvent{N: n, From: 3, To: 4})
		send(kit.RenameEvent{N: n, Row: 1, Text: "two"})
		send(kit.ActivateEvent{N: n, Index: 1})
		send(kit.SubmitEvent{N: n, A: 1, B: 2})

		require.Equal(t, 3, g.moveFrom)
		require.Equal(t, 4, g.moveTo)
		require.Equal(t, 1, g.renameIndex)
		require.Equal(t, "two", g.renameText)

		require.Equal(t, 1, g.activate)
		require.InDelta(t, 1, g.submitA, 1e-9)
		require.InDelta(t, 2, g.submitB, 1e-9)
	})

	t.Run("view", func(t *testing.T) {
		n, send := dispatchTarget()
		var g struct {
			browse, view        int
			scrollOp            int
			scrollB             float64
			configureW, confH   int
			areaIndex, areaWhat int
			resizeSize          int
			resizeHidden        bool
		}
		kit.On(n, kit.Handlers{
			Browse:    func(kit.Widget) { g.browse++ },
			View:      func(kit.Widget) { g.view++ },
			Scroll:    func(_ kit.Widget, op int, amount float64) { g.scrollOp, g.scrollB = op, amount },
			Configure: func(_ kit.Widget, w, h int) { g.configureW, g.confH = w, h },
			Area:      func(_ kit.Widget, index, what int) { g.areaIndex, g.areaWhat = index, what },
			Resize:    func(_ kit.Widget, size int, hidden bool) { g.resizeSize, g.resizeHidden = size, hidden },
		})

		send(kit.BrowseEvent{N: n})
		send(kit.ViewEvent{N: n})
		send(kit.ScrollEvent{N: n, Mode: 2, Amount: 0.25})
		send(kit.ConfigureEvent{N: n, W: 300, H: 200})
		send(kit.AreaEvent{N: n, A: 1, B: 3})
		send(kit.ResizeEvent{N: n, Side: 240, Active: true})

		require.Equal(t, 1, g.browse)
		require.Equal(t, 1, g.view)
		require.Equal(t, 2, g.scrollOp)
		require.InDelta(t, 0.25, g.scrollB, 1e-9)

		require.Equal(t, 300, g.configureW)
		require.Equal(t, 200, g.confH)
		require.Equal(t, 1, g.areaIndex)
		require.Equal(t, 3, g.areaWhat)
		require.Equal(t, 240, g.resizeSize)
		require.True(t, g.resizeHidden)
	})

	t.Run("input", func(t *testing.T) {
		n, send := dispatchTarget()
		var g struct {
			gestureKind     int
			gestureAmount   float64
			keyText, keySym string
			keyMods         int
			wheelDelta      float64
			wheelMods       int
			keyReleaseSym   string
			keyReleaseMods  int
		}
		kit.On(n, kit.Handlers{
			Gesture: func(_ kit.Widget, kind int, amount float64) { g.gestureKind, g.gestureAmount = kind, amount },
			Key: func(_ kit.Widget, text, keysym string, mods int) {
				g.keyText, g.keySym, g.keyMods = text, keysym, mods
			},
			Wheel: func(_ kit.Widget, delta float64, mods int) { g.wheelDelta, g.wheelMods = delta, mods },
			KeyRelease: func(_ kit.Widget, keysym string, mods int) {
				g.keyReleaseSym, g.keyReleaseMods = keysym, mods
			},
		})

		send(kit.GestureEvent{N: n, Kind: kit.GestureRotate, Amount: 1.5})
		send(kit.WheelEvent{N: n, Delta: 2, Mods: 5})
		require.Equal(t, kit.GestureRotate, g.gestureKind)
		require.InDelta(t, 1.5, g.gestureAmount, 1e-9)
		require.InDelta(t, 2, g.wheelDelta, 1e-9)
		require.Equal(t, 5, g.wheelMods)

		send(kit.KeyEvent{N: n, Text: "x", Keysym: "x", Mods: kit.Ctrl, Down: true})
		require.Equal(t, "x", g.keyText)
		require.Equal(t, "x", g.keySym)
		require.Equal(t, kit.Ctrl, g.keyMods)
		require.Empty(t, g.keyReleaseSym)

		send(kit.KeyEvent{N: n, Keysym: "x", Mods: kit.Shift, Down: false})
		require.Equal(t, "x", g.keyReleaseSym)
		require.Equal(t, kit.Shift, g.keyReleaseMods)
		require.Equal(t, kit.Ctrl, g.keyMods)

		send(kit.KeyReleaseEvent{N: n, Keysym: "z", Mods: kit.Ctrl})
		require.Equal(t, "z", g.keyReleaseSym)
		require.Equal(t, kit.Ctrl, g.keyReleaseMods)
	})

	t.Run("pointer", func(t *testing.T) {
		n, send := dispatchTarget()
		var g struct {
			press            [4]int
			release          [4]int
			double           [4]int
			motionMods       int
			motionX, motionY int
			enter, leave     int
		}
		kit.On(n, kit.Handlers{
			Press: func(_ kit.Widget, mods, button, x, y int) {
				g.press = [4]int{mods, button, x, y}
			},
			Release: func(_ kit.Widget, mods, button, x, y int) {
				g.release = [4]int{mods, button, x, y}
			},
			Double: func(_ kit.Widget, mods, button, x, y int) {
				g.double = [4]int{mods, button, x, y}
			},
			Motion: func(_ kit.Widget, mods, x, y int) {
				g.motionMods, g.motionX, g.motionY = mods, x, y
			},
			Enter: func(_ kit.Widget, mods int) { g.enter = mods },
			Leave: func(_ kit.Widget, mods int) { g.leave = mods },
		})

		send(kit.PointerEvent{N: n, Kind: kit.EvPress, Mods: 1, Button: 8, X: 5, Y: 6})
		send(kit.PointerEvent{N: n, Kind: kit.EvRelease, Mods: 2, Button: 8, X: 7, Y: 8})
		send(kit.PointerEvent{N: n, Kind: kit.EvDouble, Mods: 4, Button: 1, X: 9, Y: 10})
		send(kit.PointerEvent{N: n, Kind: kit.EvMotion, Mods: 3, Button: 1, X: 11, Y: 12})
		send(kit.PointerEvent{N: n, Kind: kit.EvEnter, Mods: 2, Button: 1})
		send(kit.PointerEvent{N: n, Kind: kit.EvLeave, Mods: 1, Button: 1})

		require.Equal(t, [4]int{1, 8, 5, 6}, g.press)
		require.Equal(t, [4]int{2, 8, 7, 8}, g.release)
		require.Equal(t, [4]int{4, 1, 9, 10}, g.double)
		require.Equal(t, 3, g.motionMods)
		require.Equal(t, 11, g.motionX)
		require.Equal(t, 12, g.motionY)
		require.Equal(t, 2, g.enter)
		require.Equal(t, 1, g.leave)
	})
}

func TestDispatchChangeTogglePanelShape(t *testing.T) {
	root := column.New(column.Opt{}).BaseWidget()
	ctx := coretest.Bind(root)
	n := label.New("", label.Opt{}).BaseWidget()
	root.Add(n)
	got := false
	kit.On(n, kit.Handlers{Toggle: func(v bool) { got = v }})
	ctx.Deliver(n, kit.ChangeEvent{N: n, A: 0})
	require.False(t, got)
	ctx.Deliver(n, kit.ChangeEvent{N: n, A: 1})
	require.True(t, got)
}

func TestDispatchCallRunsBoundFunction(t *testing.T) {
	root := column.New(column.Opt{}).BaseWidget()
	ctx := coretest.Bind(root)
	n := label.New("", label.Opt{}).BaseWidget()
	root.Add(n)
	kit.On(n, kit.Handlers{Click: func() {}})
	calls := 0
	ctx.Bind("ctrl+s", func() { calls++ })
	ctx.Deliver(nil, kit.CallEvent{Fn: func() { calls++ }})
	require.Equal(t, 1, calls)
	// callables stay context-level even when emitted with a node
	ctx.Deliver(n, kit.CallEvent{N: n, Fn: func() { calls++ }})
	require.Equal(t, 2, calls)
	ctx.Key("", "s", kit.Ctrl)
	require.Equal(t, 3, calls)
}

func TestUnbindStopsDelivery(t *testing.T) {
	root := column.New(column.Opt{}).BaseWidget()
	ctx := coretest.Bind(root)
	calls := 0
	kit.On(root, kit.Handlers{Click: func() { calls++ }})
	ctx.Deliver(root, kit.ClickEvent{N: root})
	require.Equal(t, 1, calls)
	kit.Unbind(ctx)
	ctx.Deliver(root, kit.ClickEvent{N: root})
	require.Equal(t, 1, calls)
	menu.Bind(ctx)
	ctx.Deliver(root, kit.ClickEvent{N: root})
	require.Equal(t, 2, calls)
}

func TestOnKeepsRetentionAndChainsRawHandler(t *testing.T) {
	root := column.New(column.Opt{}).BaseWidget()
	ctx := coretest.Bind(root)
	n := label.New("", label.Opt{}).BaseWidget()
	root.Add(n)

	n.Retained = true
	var raw, clicks int
	n.On = func(e kit.Event) {
		if e.EventKind() == kit.EvClick {
			raw++
		}
	}
	kit.On(n, kit.Handlers{Click: func() { clicks++ }})

	ctx.Deliver(n, kit.ClickEvent{N: n})
	require.True(t, n.Retained)
	require.Equal(t, 1, clicks)
	require.Equal(t, 1, raw, "a raw-kit handler still runs")

	kit.On(n, kit.Handlers{Toggle: func(bool) {}}) // merge, do not chain twice
	ctx.Deliver(n, kit.ClickEvent{N: n})
	require.Equal(t, 2, clicks)
	require.Equal(t, 2, raw)
}

func TestRepeatedAttachDoesNotStackDispatchers(t *testing.T) {
	n := label.New("", label.Opt{}).BaseWidget()
	raw, clicks, changes := 0, 0, 0
	n.On = func(e kit.Event) { raw++ }
	kit.On(n, kit.Handlers{Click: func() { clicks++ }})

	kit.On(n, kit.Handlers{Change: func(kit.Widget) { changes++ }})

	kit.On(n, kit.Handlers{Click: func() { clicks++ }})
	n.On(kit.ClickEvent{N: n})
	require.Equal(t, 1, raw, "the raw handler is chained once")
	require.Equal(t, 1, clicks)
	n.On(kit.ChangeEvent{N: n})
	require.Equal(t, 2, raw)
	require.Equal(t, 1, changes)
}

func TestBindComposesWithExistingContextHandler(t *testing.T) {
	ctx := kit.NewContext(column.New(column.Opt{}))
	defer ctx.Free()
	var order []string
	ctx.On = func(e kit.Event) { order = append(order, "caller") }
	menu.Bind(ctx)
	ctx.On(kit.CallEvent{Fn: func() { order = append(order, "call") }})
	require.Equal(t, []string{"call", "caller"}, order, "dispatcher first, caller after")

	menu.Bind(ctx) // a second Bind must not wrap again
	order = nil
	ctx.On(kit.CallEvent{Fn: func() { order = append(order, "call") }})
	require.Equal(t, []string{"call", "caller"}, order)

	kit.Unbind(ctx)
	require.False(t, ctx.Events)
	order = nil
	ctx.On(kit.CallEvent{Fn: func() { order = append(order, "call") }})
	require.Equal(t, []string{"caller"}, order, "Unbind restores the caller's handler")

	kit.Unbind(ctx) // repeat is harmless
	order = nil
	ctx.On(kit.CallEvent{})
	require.Equal(t, []string{"caller"}, order)
}

func TestUnbindKeepsHandlerSetAfterBind(t *testing.T) {
	ctx := kit.NewContext(column.New(column.Opt{}))
	defer ctx.Free()
	menu.Bind(ctx)
	later := 0
	ctx.On = func(kit.Event) { later++ }
	kit.Unbind(ctx)
	ctx.On(kit.CallEvent{})
	require.Equal(t, 1, later)

	menu.Bind(ctx)
	kit.Unbind(ctx)
	require.NotNil(t, ctx.On, "the handler set after Bind is what Unbind leaves")
}

func TestUnbindWithoutHandlerRestoresNil(t *testing.T) {
	ctx := kit.NewContext(column.New(column.Opt{}))
	defer ctx.Free()
	was := ctx.On
	menu.Bind(ctx)
	kit.Unbind(ctx)
	require.Equal(t, was == nil, ctx.On == nil)
}
