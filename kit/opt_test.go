// Tests for the shared foundation: options, containers, dispatch, motion
// metadata and node replacement.
//
// SPDX-License-Identifier: GPL-3.0-or-later
package kit_test

import (
	"slices"
	"testing"

	"github.com/emad-elsaid/bui-go/kit/anim"
	"github.com/emad-elsaid/bui-go/kit/widgets/canvas"
	"github.com/emad-elsaid/bui-go/kit/widgets/checkbox"
	"github.com/emad-elsaid/bui-go/kit/widgets/decorator"
	"github.com/emad-elsaid/bui-go/kit/widgets/dropdown"
	"github.com/emad-elsaid/bui-go/kit/widgets/enum"
	"github.com/emad-elsaid/bui-go/kit/widgets/hotkey"
	"github.com/emad-elsaid/bui-go/kit/widgets/meter"
	"github.com/emad-elsaid/bui-go/kit/widgets/number"
	"github.com/emad-elsaid/bui-go/kit/widgets/progress"
	"github.com/emad-elsaid/bui-go/kit/widgets/scrollbar"
	"github.com/emad-elsaid/bui-go/kit/widgets/search"
	"github.com/emad-elsaid/bui-go/kit/widgets/separator"
	"github.com/emad-elsaid/bui-go/kit/widgets/slider"
	"github.com/emad-elsaid/bui-go/kit/widgets/swatch"
	"github.com/emad-elsaid/bui-go/kit/widgets/text"
	"github.com/emad-elsaid/bui-go/kit/widgets/textarea"
	"github.com/emad-elsaid/bui-go/kit/widgets/toggle"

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

func TestOpt_Apply(t *testing.T) {
	t.Run("LeafDefaults", func(t *testing.T) {
		for name, w := range map[string]kit.Widget{
			"label":     label.New("hi", label.Opt{}),
			"progress":  progress.New(0.4, progress.Opt{}),
			"button":    button.New("hi", button.Opt{}),
			"checkbox":  checkbox.New("x", true, checkbox.Opt{}),
			"toggle":    toggle.New("x", true, toggle.Opt{}),
			"decorator": decorator.New(true, decorator.Opt{}),
			"number":    number.New("x", 2, number.Opt{}),
			"slider":    slider.New("x", 0.4, slider.Opt{}),
			"text":      text.New("x", "value", text.Opt{}),
			"search":    search.New("value", search.Opt{}),
			"hotkey":    hotkey.New("x", "value", hotkey.Opt{}),
			"textarea":  textarea.New("value", textarea.Opt{}),
			"dropdown":  dropdown.New("x", []string{"a", "b"}, "b", dropdown.Opt{}),
			"enum":      enum.New("x", []string{"a", "b"}, "b", enum.Opt{}),
			"swatch":    swatch.New("x", kit.Color{}, swatch.Opt{}),
			"meter":     meter.New(0.4, meter.Opt{}),
			"separator": separator.New(separator.Opt{}),
			"scrollbar": scrollbar.New(scrollbar.Opt{}),
			"canvas":    canvas.New(canvas.Opt{}),
		} {
			t.Run(name, func(t *testing.T) {
				n := kit.BaseOf(w)
				require.True(t, n.Visible())
				require.True(t, n.Enabled())
			})
		}
	})

	t.Run("LeafOptionsValues", func(t *testing.T) {
		n := number.New("n", 5, number.Opt{Default: new(0.0), Step: new(0.0)})
		require.Equal(t, 5.0, n.Value)
		require.Zero(t, n.Defval)
		require.Zero(t, n.Step)
		require.Zero(t, separator.New(separator.Opt{Factor: new(0.0)}).Factor)
		require.Zero(t, checkbox.New("x", true, checkbox.Opt{Default: new(false)}).Defval)
		require.Equal(t, kit.Color{}, kit.Color(swatch.New("x", kit.Color{}, swatch.Opt{}).Color))
		require.Equal(t, 1.0, number.New("x", 2, number.Opt{Integer: true}).Step)
		require.Equal(t, 0.1, number.New("x", 2, number.Opt{}).Step)
		var got float64
		n = number.New("n", 5, number.Opt{OnChange: func(v float64) { got = v }})
		n.Value = 7
		kit.Callbacks(n).Change(n.BaseWidget())
		require.Equal(t, 7.0, got)
		clicked := false
		b := button.New("ok", button.Opt{OnClick: func() { clicked = true }})
		kit.Callbacks(b).Click()
		require.True(t, clicked)
	})

	t.Run("LabelAndTextMapping", func(t *testing.T) {
		col := kit.Color{1, 0.5, 0.25, 1}
		n := label.New("Hi", label.Opt{
			Desc:  "d",
			Icon:  "CHECKMARK",
			Align: kit.AlignCenter,
			Color: &col,
			Bold:  true,
		})
		require.Equal(t, "label", n.Type())
		require.Equal(t, "Hi", n.Text)
		require.Equal(t, kit.IconsLookup("CHECKMARK"), n.Icon)
		require.Equal(t, kit.AlignCenter, n.Align)
		require.True(t, n.HasColorText)
		require.Equal(t, [4]uint8{255, 128, 64, 255}, n.ColorText)
		require.NotZero(t, n.Bold)
		require.Equal(t, "d", n.Desc)
		require.Zero(t, label.New("x", label.Opt{}).Align)

		tf := text.New("Name", "Cube", text.Opt{
			Placeholder: "type", Icon: "FILE", Live: true,
		})
		require.Equal(t, "text", tf.Type())
		require.Equal(t, "Name", tf.Label)
		require.Equal(t, "Cube", tf.Text)
		require.Equal(t, "type", tf.Placeholder)
		require.Equal(t, kit.IconsLookup("FILE"), tf.Icon)
		require.NotZero(t, tf.Live)

		sf := search.New("", search.Opt{})
		require.Equal(t, "search", sf.Type())
		require.Empty(t, sf.Placeholder)

		ta := textarea.New("one\ntwo", textarea.Opt{Rows: 4})
		require.Equal(t, "textarea", ta.Type())
		require.Equal(t, 4, ta.Rows)
		value := ta.TextValue()
		require.Equal(t, "one\ntwo", value)

		hk := hotkey.New("Key", "Ctrl K", hotkey.Opt{})
		require.Equal(t, "hotkey", hk.Type())
		require.Equal(t, "Ctrl K", hk.Text)
	})

	t.Run("SwatchAndMeter", func(t *testing.T) {
		var got kit.Color
		sw := swatch.New("Color", kit.Color{2, -1, 0.5, 2}, swatch.Opt{
			Picker: "square", NoAlpha: true,
			OnChange: func(c kit.Color) { got = c },
		})
		require.Equal(t, "swatch", sw.Type())
		require.Equal(t, "Color", sw.Label)
		require.InDelta(t, 1, sw.Color[0], 1e-6)
		require.InDelta(t, 0, sw.Color[1], 1e-6)
		require.InDelta(t, 0.5, sw.Color[2], 1e-6)
		require.InDelta(t, 1, sw.Color[3], 1e-6)
		require.NotZero(t, sw.Square)
		require.Zero(t, sw.Alpha)

		root := column.New(column.Opt{}).BaseWidget()
		root.Add(sw)
		_ = coretest.Bind(root)
		sw.SetValueColor([4]float32{0.1, 0.2, 0.3, 1})
		require.InDelta(t, 0.1, got[0], 1e-6)
		require.InDelta(t, 0.2, got[1], 1e-6)
		require.InDelta(t, 0.3, got[2], 1e-6)
		require.InDelta(t, 1, got[3], 1e-6)

		m := meter.New(3, meter.Opt{
			Min: new(-10.0), Max: new(10.0),
			Low: new(-2.0), High: new(4.0), Optimum: new(0.0),
		})
		require.Equal(t, "meter", m.Type())
		require.InDelta(t, -10, m.Vmin, 1e-9)
		require.InDelta(t, 10, m.Vmax, 1e-9)
		require.InDelta(t, 3, m.Value, 1e-9)

		require.InDelta(t, -2, m.Low(), 1e-9)
		require.InDelta(t, 4, m.High(), 1e-9)
		require.InDelta(t, 0, m.Optimum(), 1e-9)
	})

	t.Run("StackMapping", func(t *testing.T) {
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
	})

	t.Run("PanelMapping", func(t *testing.T) {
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
	})

	t.Run("TabsMapping", func(t *testing.T) {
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
	})

	t.Run("ContainerDefaults", func(t *testing.T) {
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
	})

	t.Run("SideTabsAndSidebar", func(t *testing.T) {
		page := column.New(column.Opt{}).BaseWidget()
		tabs := sidetabs.New([]sidetabs.SideTab{{Icon: "OBJECT", Title: "Object", Page: page}}, sidetabs.Opt{})
		require.Equal(t, "sidetabs", tabs.Type())
		require.Same(t, page, tabs.Kids[0])

		panel := panel.New("Tool", panel.Opt{Category: "Tool"})
		sidebar := sidebar.New(sidebar.Opt{}, panel)
		require.Equal(t, "sidebar", sidebar.Type())
		require.Same(t, panel, sidebar.Child(0))
	})

	t.Run("ScrollViewMapping", func(t *testing.T) {
		child := column.New(column.Opt{}).BaseWidget()
		view := scroll.New(child, scroll.Opt{Rows: new(3.0)})
		require.Equal(t, "scroll", view.Type())
		require.Equal(t, 3, view.Rows)
		require.Same(t, child, view.Kids[0])

		view.SetScroll(4)
		require.Equal(t, 4, view.ScrollPos())
	})
}

func TestBind(t *testing.T) {
	t.Run("BindingCleanup", kit.CheckBindingCleanup)

	t.Run("DispatchAndBind", func(t *testing.T) {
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
	})

	t.Run("BindConfiguresContextMenu", func(t *testing.T) {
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
	})

	t.Run("BindComposesWithExistingContextHandler", func(t *testing.T) {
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
	})
}

func TestClick(t *testing.T) {
	n := button.New("", button.Opt{}).BaseWidget()
	n.SetEnabled(false)
	clicks := 0
	kit.On(n, kit.Handlers{Click: func() { clicks++ }})
	kit.Click(n)
	require.Zero(t, clicks)
	kit.Click(nil)
}

func TestReplace(t *testing.T) {
	t.Run("RejectedReplacement", kit.CheckRejectedReplacement)

	t.Run("Replacement", func(t *testing.T) {
		root := column.New(column.Opt{})
		a, b, c := label.New("a", label.Opt{}), label.New("b", label.Opt{}), label.New("c", label.Opt{})
		root.Add(a)
		root.Add(b)
		require.Same(t, c, kit.Replace(root, a, c))
		require.Same(t, c, root.Child(0))
		require.Nil(t, kit.Replace(root, label.New("", label.Opt{}).BaseWidget(), c), "absent old node")
		require.Nil(t, kit.Replace(nil, a, b))
	})
	t.Run("MovingExistingChildren", func(t *testing.T) {
		parent := column.New(column.Opt{})
		a, b, c := label.New(
			"a",
			label.Opt{},
		), label.New(
			"b",
			label.Opt{},
		), label.New(
			"c",
			label.Opt{},
		)
		d := label.New("d", label.Opt{})
		parent.Add(a)
		parent.Add(b)
		parent.Add(c)

		require.Nil(t, kit.Replace(parent, d, label.New("x", label.Opt{})), "old is not a child")
		require.Nil(t, kit.Replace(nil, a, d))

		require.Same(t, d, kit.Replace(parent, b, d))
		require.Equal(t, []kit.Widget{a, d, c}, slices.Collect(parent.Children()))

		// a node already in the tree moves here; the index is counted without it
		require.Same(t, c, kit.Replace(parent, a, c))
		require.Equal(t, []kit.Widget{c, d}, slices.Collect(parent.Children()))
		require.Same(t, parent, c.ParentWidget())
	})
}

func TestMotionOf(t *testing.T) {
	t.Run("Metadata", func(t *testing.T) {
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
	})
	t.Run("MotionPropsMount", func(t *testing.T) {
		if !anim.Available() {
			t.Skip("the noanim build has no engine")
		}
		n := slider.New("V", 0.8, slider.Opt{
			Initial:    map[int]any{anim.PropValue: 0.0},
			Animate:    map[int]any{anim.PropValue: 1.0},
			Transition: map[string]any{"duration": 1.0},
		})
		require.NotNil(t, kit.MotionOf(n), "the metadata is kept")
		anim.Tick(0)
		anim.Tick(0.25)
		mid := n.Value
		require.Greater(t, mid, 0.1)
		require.Less(t, mid, 0.9)

		for tick := 0.3; tick <= 3.0; tick += 0.1 { // lag smoothing clamps a big jump
			anim.Tick(tick)
		}
		require.InDelta(t, 1.0, n.Value, 1e-3)
	})

	t.Run("MotionHeldInitial", func(t *testing.T) {
		if !anim.Available() {
			t.Skip("the noanim build has no engine")
		}
		n := slider.New("V", 0.8, slider.Opt{
			Initial: map[int]any{anim.PropValue: 0.0},
			Animate: map[int]any{kit.PropWeight: 0.0},
		})
		require.InDelta(t, 0.8, n.Value, 1e-6, "the constructor wins until the first tick")
		anim.Tick(0)
		anim.Tick(0.01)
		require.InDelta(t, 0.0, n.Value, 1e-6, "an initial-only value holds from the first tick")
	})

	t.Run("MotionMetadata", func(t *testing.T) {
		initial := map[int]any{anim.PropValue: 0.0}
		animate := map[int]any{anim.PropValue: 0.8}
		transition := map[string]any{"duration": "0.3s"}
		n := slider.New("Volume", 0.4, slider.Opt{
			Initial: initial, Animate: animate, Transition: transition,
		})
		m := kit.MotionOf(n)
		require.NotNil(t, m)
		require.Equal(t, 0.0, m.Initial[anim.PropValue])
		require.Equal(t, 0.8, m.Animate[anim.PropValue])
		require.Equal(t, "0.3s", m.Transition["duration"])

		// a component with callbacks keeps its motion metadata
		clicks := 0
		btn := button.New("Go", button.Opt{
			Initial: map[int]any{kit.PropWeight: 0},
			OnClick: func() { clicks++ },
		})
		require.NotNil(t, kit.MotionOf(btn))
		kit.Click(btn)
		require.Equal(t, 1, clicks)
		require.NotNil(t, kit.MotionOf(btn))

		require.Nil(t, kit.MotionOf(label.New("plain", label.Opt{})))
	})
}

func dispatchTarget() (*kit.Base, func(kit.Event)) {
	root := column.New(column.Opt{}).BaseWidget()
	ctx := coretest.Bind(root)
	n := label.New("", label.Opt{}).BaseWidget()
	root.Add(n)

	return n, func(e kit.Event) { ctx.Deliver(n, e) }
}

func TestDispatch(t *testing.T) {
	t.Run("DispatchEveryKind", func(t *testing.T) {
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
	})

	t.Run("DispatchChangeTogglePanelShape", func(t *testing.T) {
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
	})

	t.Run("DispatchCallRunsBoundFunction", func(t *testing.T) {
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
	})
}

func TestUnbind(t *testing.T) {
	t.Run("BindingRemoval", kit.CheckBindingRemoval)

	t.Run("UnbindStopsDelivery", func(t *testing.T) {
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
	})

	t.Run("UnbindKeepsHandlerSetAfterBind", func(t *testing.T) {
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
	})

	t.Run("UnbindWithoutHandlerRestoresNil", func(t *testing.T) {
		ctx := kit.NewContext(column.New(column.Opt{}))
		defer ctx.Free()
		was := ctx.On
		menu.Bind(ctx)
		kit.Unbind(ctx)
		require.Equal(t, was == nil, ctx.On == nil)
	})
}

func TestOn(t *testing.T) {
	t.Run("HandlerFields", kit.CheckHandlerFields)

	t.Run("HandlerChaining", func(t *testing.T) {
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
	})
}

func TestAttach(t *testing.T) {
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
