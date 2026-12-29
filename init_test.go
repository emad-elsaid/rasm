// SPDX-License-Identifier: GPL-3.0-or-later

package rasm_test

import (
	"image/color"
	"runtime"
	"sync"
	"testing"
	"time"
	"weak"

	"github.com/emad-elsaid/rasm/widgets/tooltip"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/colors"
	"github.com/emad-elsaid/rasm/coretest"
	"github.com/emad-elsaid/rasm/icons"
	"github.com/emad-elsaid/rasm/input"
	"github.com/emad-elsaid/rasm/widgets/box"
	"github.com/emad-elsaid/rasm/widgets/button"
	"github.com/emad-elsaid/rasm/widgets/canvas"
	"github.com/emad-elsaid/rasm/widgets/checkbox"
	"github.com/emad-elsaid/rasm/widgets/column"
	"github.com/emad-elsaid/rasm/widgets/decorator"
	"github.com/emad-elsaid/rasm/widgets/dropdown"
	"github.com/emad-elsaid/rasm/widgets/enum"
	"github.com/emad-elsaid/rasm/widgets/grid"
	"github.com/emad-elsaid/rasm/widgets/hotkey"
	"github.com/emad-elsaid/rasm/widgets/menu"
	"github.com/emad-elsaid/rasm/widgets/meter"
	"github.com/emad-elsaid/rasm/widgets/number"
	"github.com/emad-elsaid/rasm/widgets/panel"
	"github.com/emad-elsaid/rasm/widgets/progress"
	"github.com/emad-elsaid/rasm/widgets/row"
	"github.com/emad-elsaid/rasm/widgets/scroll"
	"github.com/emad-elsaid/rasm/widgets/scrollbar"
	"github.com/emad-elsaid/rasm/widgets/search"
	"github.com/emad-elsaid/rasm/widgets/separator"
	"github.com/emad-elsaid/rasm/widgets/sidebar"
	"github.com/emad-elsaid/rasm/widgets/sidetabs"
	"github.com/emad-elsaid/rasm/widgets/slider"
	"github.com/emad-elsaid/rasm/widgets/split"
	"github.com/emad-elsaid/rasm/widgets/swatch"
	"github.com/emad-elsaid/rasm/widgets/tabs"
	"github.com/emad-elsaid/rasm/widgets/text"
	"github.com/emad-elsaid/rasm/widgets/textarea"
	"github.com/emad-elsaid/rasm/widgets/textfield"
	"github.com/emad-elsaid/rasm/widgets/toggle"
	"github.com/stretchr/testify/require"
)

type contextMenuTestWidget struct{ rasm.Base }

func (*contextMenuTestWidget) Metadata() rasm.Metadata {
	return rasm.Metadata{Name: "menu-test", Flags: rasm.ClsInteractive}
}

func (*contextMenuTestWidget) ContextItems() []rasm.MenuItem {
	return []rasm.MenuItem{{Text: "Item", Enabled: 1}}
}

func TestInit(t *testing.T) {
	t.Run("LeafDefaults", func(t *testing.T) {
		for name, w := range map[string]rasm.Widget{
			"text":      rasm.Init(&text.Text{String: "hi"}),
			"progress":  rasm.Init(&progress.Progress{Factor: 0.4}),
			"button":    rasm.Init(&button.Button{String: "hi"}),
			"checkbox":  rasm.Init(&checkbox.Checkbox{Label: text.Text{String: "x"}, Value: 1}),
			"toggle":    rasm.Init(&toggle.Toggle{Label: text.Text{String: "x"}, Value: 1}),
			"decorator": rasm.Init(&decorator.Decorator{Value: 1}),
			"number":    rasm.Init(&number.Number{Label: text.Text{String: "x"}, Value: 2}),
			"slider":    rasm.Init(&slider.Slider{Label: text.Text{String: "x"}, Value: 0.4}),
			"textfield": rasm.Init(&textfield.TextField{Label: "x", Text: "value"}),
			"search":    rasm.Init(&search.Search{Text: "value"}),
			"hotkey":    rasm.Init(&hotkey.Hotkey{Label: "x", Text: "value"}),
			"textarea":  rasm.Init(&textarea.Textarea{Text: "value"}),
			"dropdown":  rasm.Init(&dropdown.Dropdown{Label: "x", Items: []string{"a", "b"}, Initial: "b"}),
			"enum":      rasm.Init(&enum.Enum{Label: "x", Items: []string{"a", "b"}, Initial: "b"}),
			"swatch":    rasm.Init(&swatch.Swatch{Label: text.Text{String: "x"}, Color: colors.Color{}}),
			"meter":     rasm.Init(&meter.Meter{Value: 0.4}),
			"separator": rasm.Init(&separator.Separator{}),
			"scrollbar": rasm.Init(&scrollbar.Scrollbar{}),
			"canvas":    rasm.Init(&canvas.Canvas{}),
		} {
			t.Run(name, func(t *testing.T) {
				n := rasm.BaseOf(w)
				require.True(t, n.Visible())
				require.True(t, n.Enabled())
			})
		}
	})

	t.Run("BooleanOptions", func(t *testing.T) {
		var changes []bool

		change := func(v bool) { changes = append(changes, v) }

		key := rasm.Init(&decorator.Decorator{
			Disabled:   true,
			Tooltip:    tooltip.Text("Key"),
			Defval:     1,
			DefaultSet: true,
			OnChange:   change,
		})
		btn := rasm.Init(&toggle.Toggle{
			Label:      text.Text{String: "Snap"},
			Value:      1,
			Disabled:   true,
			Tooltip:    tooltip.Text("Snap"),
			Defval:     0,
			DefaultSet: true,
			OnChange:   change,
		})
		check := rasm.Init(&checkbox.Checkbox{Value: 1})

		s := coretest.New(rasm.Init(&column.Column{Content: []rasm.Widget{key, btn, check}}), 120, 100)
		defer s.Close()

		s.Frame()
		require.Empty(t, changes)
		require.False(t, key.Enabled())
		require.False(t, btn.Enabled())
		require.Equal(t, "Key", key.TooltipText())
		require.Equal(t, "Snap", btn.TooltipText())
		require.Zero(t, key.Value)
		require.InDelta(t, 1, btn.Value, 0)

		key.Reset()
		btn.Reset()
		require.Equal(t, []bool{true, false}, changes)

		check.Activate()
		check.Reset()
		require.InDelta(t, 1, check.Value, 0)
	})

	t.Run("LeafOptionsValues", func(t *testing.T) {
		n := rasm.Init(
			&number.Number{Label: text.Text{String: "n"}, Value: 5, Defval: 0.0, DefaultSet: true, Step: number.NoStep},
		)
		require.InDelta(t, 5.0, n.Value, 0)
		require.Zero(t, n.Defval)
		require.Zero(t, n.Step)
		require.Zero(t, rasm.Init(&separator.Separator{Factor: separator.NoSpace}).Factor)
		require.Zero(
			t,
			rasm.Init(&checkbox.Checkbox{Label: text.Text{String: "x"}, Value: 1, Defval: 0, DefaultSet: true}).Defval,
		)
		require.Equal(
			t,
			colors.Color{},
			rasm.Init(&swatch.Swatch{Label: text.Text{String: "x"}, Color: colors.Color{}}).Color,
		)
		require.InDelta(
			t,
			1.0,
			rasm.Init(&number.Number{Label: text.Text{String: "x"}, Value: 2, Integer: true}).Step,
			0,
		)
		require.InDelta(t, 0.1, rasm.Init(&number.Number{Label: text.Text{String: "x"}, Value: 2}).Step, 0)

		var got float64

		n = rasm.Init(&number.Number{Label: text.Text{String: "n"}, Value: 5, OnChange: func(v float64) { got = v }})
		n.Value = 7
		rasm.Callbacks(n).Change(n.BaseWidget())
		require.InDelta(t, 7.0, got, 0)

		clicked := false
		b := rasm.Init(&button.Button{String: "ok", OnClick: func() { clicked = true }})
		rasm.Callbacks(b).Click()
		require.True(t, clicked)
	})

	t.Run("TextAndTextFieldMapping", func(t *testing.T) {
		col := color.NRGBA{255, 128, 64, 255}
		n := rasm.Init(&text.Text{
			String: "Hi",
			Align:  rasm.AlignCenter,
			Color:  &col,
			Bold:   true,
		})
		require.Equal(t, "text", n.Type())
		require.Equal(t, "Hi", n.String)
		require.Equal(t, rasm.AlignCenter, n.Align)

		require.Equal(t, &col, n.Color)
		require.NotZero(t, n.Bold)
		require.Zero(t, rasm.Init(&text.Text{String: "x"}).Align)

		tf := rasm.Init(&textfield.TextField{
			Label:       "Name",
			Text:        "Cube",
			Tooltip:     tooltip.Text("d"),
			Placeholder: "type",
			Icon:        icons.File(),
			Live:        true,
		})
		require.Equal(t, "d", tf.TooltipText())
		require.Equal(t, "textfield", tf.Type())
		require.Equal(t, "Name", tf.Label)
		require.Equal(t, "Cube", tf.Text)
		require.Equal(t, "type", tf.Placeholder)
		require.Equal(t, icons.File(), tf.Icon)
		require.NotZero(t, tf.Live)

		sf := rasm.Init(&search.Search{})
		require.Equal(t, "search", sf.Type())
		require.Empty(t, sf.Placeholder)

		ta := rasm.Init(&textarea.Textarea{Text: "one\ntwo", Rows: 4})
		require.Equal(t, "textarea", ta.Type())
		require.Equal(t, 4, ta.Rows)

		value := ta.TextValue()
		require.Equal(t, "one\ntwo", value)

		hk := rasm.Init(&hotkey.Hotkey{Label: "Key", Text: "Ctrl K"})
		require.Equal(t, "hotkey", hk.Type())
		require.Equal(t, "Ctrl K", hk.Text)
	})

	t.Run("SwatchAndMeter", func(t *testing.T) {
		var got colors.Color

		sw := rasm.Init(&swatch.Swatch{
			Label:    text.Text{String: "Color"},
			Color:    colors.Color{2, -1, 0.5, 2},
			Square:   true,
			NoAlpha:  true,
			OnChange: func(c colors.Color) { got = c },
		})
		require.Equal(t, "swatch", sw.Type())
		require.Equal(t, "Color", sw.LabelValue())
		require.InDelta(t, 1, sw.Color[0], 1e-6)
		require.InDelta(t, 0, sw.Color[1], 1e-6)

		require.InDelta(t, 0.5, sw.Color[2], 1e-6)
		require.InDelta(t, 1, sw.Color[3], 1e-6)
		require.NotZero(t, sw.Square)
		require.False(t, sw.AlphaEnabled())

		root := rasm.Init(&column.Column{})
		root.Add(sw)

		_ = coretest.Bind(root)

		sw.SetValueColor([4]float32{0.1, 0.2, 0.3, 1})
		require.InDelta(t, 0.1, got[0], 1e-6)
		require.InDelta(t, 0.2, got[1], 1e-6)
		require.InDelta(t, 0.3, got[2], 1e-6)
		require.InDelta(t, 1, got[3], 1e-6)

		m := rasm.Init(&meter.Meter{
			Value:      3,
			Vmin:       -10.0,
			Vmax:       10.0,
			HasMax:     true,
			LowLimit:   -2.0,
			HasLow:     true,
			HighLimit:  4.0,
			HasHigh:    true,
			Target:     0.0,
			HasOptimum: true,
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
		a, b := rasm.Init(&text.Text{}).BaseWidget(), rasm.Init(&text.Text{}).BaseWidget()
		col := rasm.Init(&column.Column{
			Disabled: true,
			Hidden:   true,
			Align:    true,
			Spacing:  6,
			Padding:  4,
			Content:  []rasm.Widget{a, b},
		})
		require.Equal(t, "column", col.Type())
		require.Equal(t, 2, col.ChildCount())
		require.Same(t, a, col.ChildBase(0))

		require.False(t, col.Enabled())
		require.False(t, col.Visible())
		require.Equal(t, 6, col.Spacing)
		require.Equal(t, 4, col.Padding)

		split := rasm.Init(&split.Split{Left: a, Right: b})
		require.InDelta(t, float32(0.4), split.Item(a).Grow, 0)
		require.InDelta(t, 0.6, split.Item(b).Grow, 1e-6)
		require.Equal(t, "split", split.Type())

		grid := rasm.Init(&grid.Grid{Columns: 3})
		require.Equal(t, "grid", grid.Type())
		require.Equal(t, 3, grid.Columns)

		box := rasm.Init(&box.Box{Events: true, ViewEvents: true})
		require.Equal(t, "box", box.Type())
		require.NotZero(t, box.EventsEnabled())
		require.NotZero(t, box.ViewEventsEnabled())
	})

	t.Run("PanelMapping", func(t *testing.T) {
		child := rasm.Init(&text.Text{}).BaseWidget()
		panel := rasm.Init(&panel.Panel{
			Title:     text.Text{String: "Body"},
			Icon:      icons.MeshData(),
			Collapsed: true,
			Category:  "Object",
			Pinned:    true,
			Content:   []rasm.Widget{child},
		})
		require.Equal(t, "panel", panel.Type())
		require.Equal(t, "Body", panel.TextValue())
		require.True(t, panel.Collapsed)
		require.True(t, panel.Pinned)
		require.Equal(t, "Object", panel.Category)

		body := &panel.Body

		require.NotNil(t, body)
		require.Same(t, child, body.ChildBase(0))

		panel.Toggle()
		require.False(t, panel.Collapsed)
		panel.SetPinned(false)
		require.False(t, panel.Pinned)
	})

	t.Run("TabsMapping", func(t *testing.T) {
		pageA, pageB := rasm.Init(&column.Column{}), rasm.Init(&column.Column{})

		var changed int

		tabs := rasm.Init(&tabs.Tabs{
			Tabs:     []tabs.Tab{{Title: "A", Page: pageA}, {Title: "B", Page: pageB}},
			Current:  1,
			OnChange: func(i int) { changed = i },
		})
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
		for name, node := range map[string]rasm.Widget{
			"column":     rasm.Init(&column.Column{}),
			"row":        rasm.Init(&row.Row{}),
			"box":        rasm.Init(&box.Box{}),
			"grid":       rasm.Init(&grid.Grid{}),
			"panel":      rasm.Init(&panel.Panel{Title: text.Text{String: "P"}}),
			"sidebar":    rasm.Init(&sidebar.Sidebar{}),
			"scrollview": rasm.Init(&scroll.Scroll{}),
			"split":      rasm.Init(&split.Split{}),
		} {
			require.NotNil(t, node, name)
		}
	})

	t.Run("SideTabsAndSidebar", func(t *testing.T) {
		page := rasm.Init(&column.Column{}).BaseWidget()
		tabs := rasm.Init(
			&sidetabs.Sidetabs{Tabs: []sidetabs.SideTab{{Icon: icons.ObjectData(), Title: "Object", Page: page}}},
		)
		require.Equal(t, "sidetabs", tabs.Type())
		require.Same(t, page, tabs.ChildBase(0))

		panel := rasm.Init(&panel.Panel{Title: text.Text{String: "Tool"}, Category: "Tool"})
		sidebar := rasm.Init(&sidebar.Sidebar{Content: []rasm.Widget{panel}})
		require.Equal(t, "sidebar", sidebar.Type())
		require.Same(t, panel, sidebar.Child(0))
	})

	t.Run("ScrollViewMapping", func(t *testing.T) {
		child := rasm.Init(&column.Column{}).BaseWidget()
		view := rasm.Init(&scroll.Scroll{Content: child, HeightUnits: 3.0})
		require.Equal(t, "scroll", view.Type())
		require.InDelta(t, 3, view.HeightUnits, 0)
		require.Same(t, child, view.ChildBase(0))

		view.SetScroll(4)
		require.Equal(t, 4, view.ScrollPos())
	})
}

func TestBind(t *testing.T) {
	t.Run("BindingCleanup", func(t *testing.T) {
		ref := func() weak.Pointer[rasm.Context] {
			ctx := rasm.NewContext(rasm.Init(&column.Column{}))

			ctx.On = func(rasm.Event) { ctx.Request() }
			menu.Bind(ctx)
			ctx.Free()

			return weak.Make(ctx)
		}()

		require.Eventually(t, func() bool {
			runtime.GC()

			return ref.Value() == nil
		}, 5*time.Second, 10*time.Millisecond)
	})

	t.Run("DispatchAndBind", func(t *testing.T) {
		root := rasm.Init(&column.Column{})
		ctx := coretest.Bind(root)
		n := rasm.Init(&button.Button{}).BaseWidget()
		root.Add(n)

		var clicks, changes int

		rasm.On(n, rasm.Handlers{
			Click:  func() { clicks++ },
			Change: func(rasm.Widget) { changes++ },
		})
		ctx.Deliver(n, rasm.ClickEvent{N: n})
		ctx.Deliver(n, rasm.ChangeEvent{N: n, A: 1})
		require.Equal(t, 1, clicks)
		require.Equal(t, 1, changes)

		require.NotNil(t, rasm.Callbacks(n).Click)
		rasm.Click(n)
		require.Equal(t, 2, clicks)

		hotkey := 0

		ctx.Deliver(nil, rasm.CallEvent{Fn: func() { hotkey++ }})
		require.Equal(t, 1, hotkey, "Bind installs the context dispatcher")

		rasm.Unbind(ctx)
		ctx.Deliver(nil, rasm.CallEvent{Fn: func() { hotkey++ }})
		require.Equal(t, 1, hotkey, "Unbind stops context delivery")
	})

	t.Run("BindConfiguresContextMenu", func(t *testing.T) {
		ctx := rasm.NewContext(rasm.Init(&column.Column{}))
		defer ctx.Free()

		menu.Bind(ctx)

		ctx.WinW, ctx.WinH = 100, 100

		rd := rasm.RendererOf(ctx.Root)
		rasm.Layout(ctx.Root, rd, rasm.Tight(100, 100)).At(rd, 0, 0)

		node := rasm.InitBase(&contextMenuTestWidget{})

		layoutRD := rasm.RendererOf(node)
		rasm.Layout(node, layoutRD, rasm.Tight(100, 100)).At(layoutRD, 0, 0)
		rasm.As[*column.Column](ctx.Root).Add(node)
		ctx.ContextMenu(10, 10, 0)
		require.Equal(t, 1, ctx.Popups.Len())
		require.Same(t, node, ctx.Popups.At(0).Parent())
	})

	t.Run("BindComposesWithExistingContextHandler", func(t *testing.T) {
		ctx := rasm.NewContext(rasm.Init(&column.Column{}))
		defer ctx.Free()

		var order []string

		ctx.On = func(e rasm.Event) { order = append(order, "caller") }
		menu.Bind(ctx)
		ctx.Deliver(nil, rasm.CallEvent{Fn: func() { order = append(order, "call") }})
		require.Equal(t, []string{"call", "caller"}, order, "dispatcher first, caller after")

		menu.Bind(ctx)

		order = nil

		ctx.Deliver(nil, rasm.CallEvent{Fn: func() { order = append(order, "call") }})
		require.Equal(t, []string{"call", "caller"}, order)

		rasm.Unbind(ctx)
		require.False(t, ctx.EventsEnabled())

		order = nil

		ctx.On(rasm.CallEvent{Fn: func() { order = append(order, "call") }})
		require.Equal(t, []string{"caller"}, order, "Unbind leaves the caller's handler intact")

		rasm.Unbind(ctx) // repeat is harmless

		order = nil

		ctx.On(rasm.CallEvent{})
		require.Equal(t, []string{"caller"}, order)
	})
}

func TestClick(t *testing.T) {
	t.Run("disabled ancestor", func(t *testing.T) {
		clicks := 0
		b := &button.Button{String: "Save", OnClick: func() { clicks++ }}
		group := &column.Column{Content: []rasm.Widget{b}}
		root := &column.Column{Content: []rasm.Widget{group}}
		s := coretest.New(root, 200, 80)

		defer s.Close()

		s.Frame()
		root.SetEnabled(false)
		s.Click(b.Box().X+2, b.Box().Y+2, 0)
		rasm.Click(b)
		require.Zero(t, clicks)
		require.False(t, b.Text.Enabled())
		require.False(t, b.Disabled)

		group.SetEnabled(false)
		root.SetEnabled(true)
		require.False(t, b.Enabled())
		group.SetEnabled(true)
		s.Click(b.Box().X+2, b.Box().Y+2, 0)
		require.Equal(t, 1, clicks)
	})

	n := rasm.Init(&button.Button{}).BaseWidget()
	n.SetEnabled(false)

	clicks := 0

	rasm.On(n, rasm.Handlers{Click: func() { clicks++ }})
	rasm.Click(n)
	require.Zero(t, clicks)
	rasm.Click(nil)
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

			rasm.On(n, rasm.Handlers{
				Click:  func() { g.click++ },
				Change: func(rasm.Widget) { g.change++ },
				ChangeArgs: func(_ rasm.Widget, a, b float64) {
					g.changeA = int(a)
					g.changeB = b
				},
				Toggle: func(v bool) { g.toggle = v },
			})

			send(rasm.ClickEvent{N: n})
			send(rasm.ChangeEvent{N: n, A: 1, B: 0.5})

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

			rasm.On(n, rasm.Handlers{
				Pin:  func(v bool) { g.pin = v },
				Move: func(from, to int) { g.moveFrom, g.moveTo = from, to },
				TreeToggle: func(_ rasm.Widget, ref any, col int, value bool) {
					g.treeRef, g.treeCol, g.treeValue = ref, col, value
				},
				Rename:   func(_ rasm.Widget, index int, text string) { g.renameIndex, g.renameText = index, text },
				Activate: func(_ rasm.Widget, index int) { g.activate = index },
				Submit: func(_ rasm.Widget, a, b float64) {
					g.submitA, g.submitB = a, b
				},
			})

			ref := new("row")
			send(rasm.ToggleEvent{N: n, Column: -1, On: true, Item: ref})
			require.True(t, g.pin)
			require.Nil(t, g.treeRef)

			send(rasm.ToggleEvent{N: n, Column: 2, On: false, Item: ref})
			require.True(t, g.pin)
			require.Same(t, ref, g.treeRef)
			require.Equal(t, 2, g.treeCol)
			require.False(t, g.treeValue)

			send(rasm.MoveEvent{N: n, From: 3, To: 4})
			send(rasm.RenameEvent{N: n, Row: 1, Text: "two"})
			send(rasm.ActivateEvent{N: n, Index: 1})
			send(rasm.SubmitEvent{N: n, A: 1, B: 2})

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
				view                int
				scrollOp            int
				scrollB             float64
				configureW, confH   int
				areaIndex, areaWhat int
				resizeSize          int
				resizeHidden        bool
			}

			rasm.On(n, rasm.Handlers{
				View:      func(rasm.Widget) { g.view++ },
				Scroll:    func(_ rasm.Widget, op int, amount float64) { g.scrollOp, g.scrollB = op, amount },
				Configure: func(_ rasm.Widget, w, h int) { g.configureW, g.confH = w, h },
				Area:      func(_ rasm.Widget, index, what int) { g.areaIndex, g.areaWhat = index, what },
				Resize:    func(_ rasm.Widget, size int, hidden bool) { g.resizeSize, g.resizeHidden = size, hidden },
			})

			send(rasm.ViewEvent{N: n})
			send(rasm.ScrollEvent{N: n, Mode: 2, Amount: 0.25})
			send(rasm.ConfigureEvent{N: n, W: 300, H: 200})
			send(rasm.AreaEvent{N: n, A: 1, B: 3})
			send(rasm.ResizeEvent{N: n, Side: 240, Active: true})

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

			rasm.On(n, rasm.Handlers{
				Gesture: func(_ rasm.Widget, kind int, amount float64) { g.gestureKind, g.gestureAmount = kind, amount },
				Key: func(_ rasm.Widget, text, keysym string, mods int) {
					g.keyText, g.keySym, g.keyMods = text, keysym, mods
				},
				Wheel: func(_ rasm.Widget, delta float64, mods int) { g.wheelDelta, g.wheelMods = delta, mods },
				KeyRelease: func(_ rasm.Widget, keysym string, mods int) {
					g.keyReleaseSym, g.keyReleaseMods = keysym, mods
				},
			})

			send(rasm.GestureEvent{N: n, Kind: input.GestureRotate, Amount: 1.5})
			send(rasm.WheelEvent{N: n, Delta: 2, Mods: 5})
			require.Equal(t, input.GestureRotate, g.gestureKind)
			require.InDelta(t, 1.5, g.gestureAmount, 1e-9)
			require.InDelta(t, 2, g.wheelDelta, 1e-9)
			require.Equal(t, 5, g.wheelMods)

			send(rasm.KeyEvent{N: n, Text: "x", Keysym: "x", Mods: input.Ctrl, Down: true})
			require.Equal(t, "x", g.keyText)
			require.Equal(t, "x", g.keySym)
			require.Equal(t, input.Ctrl, g.keyMods)
			require.Empty(t, g.keyReleaseSym)

			send(rasm.KeyEvent{N: n, Keysym: "x", Mods: input.Shift, Down: false})
			require.Equal(t, "x", g.keyReleaseSym)
			require.Equal(t, input.Shift, g.keyReleaseMods)
			require.Equal(t, input.Ctrl, g.keyMods)

			send(rasm.KeyReleaseEvent{N: n, Keysym: "z", Mods: input.Ctrl})
			require.Equal(t, "z", g.keyReleaseSym)
			require.Equal(t, input.Ctrl, g.keyReleaseMods)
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

			rasm.On(n, rasm.Handlers{
				Press: func(_ rasm.Widget, mods, button, x, y int) {
					g.press = [4]int{mods, button, x, y}
				},
				Release: func(_ rasm.Widget, mods, button, x, y int) {
					g.release = [4]int{mods, button, x, y}
				},
				Double: func(_ rasm.Widget, mods, button, x, y int) {
					g.double = [4]int{mods, button, x, y}
				},
				Motion: func(_ rasm.Widget, mods, x, y int) {
					g.motionMods, g.motionX, g.motionY = mods, x, y
				},
				Enter: func(_ rasm.Widget, mods int) { g.enter = mods },
				Leave: func(_ rasm.Widget, mods int) { g.leave = mods },
			})

			send(rasm.PointerEvent{N: n, Kind: rasm.EvPress, Mods: 1, Button: 8, X: 5, Y: 6})
			send(rasm.PointerEvent{N: n, Kind: rasm.EvRelease, Mods: 2, Button: 8, X: 7, Y: 8})
			send(rasm.PointerEvent{N: n, Kind: rasm.EvDouble, Mods: 4, Button: 1, X: 9, Y: 10})
			send(rasm.PointerEvent{N: n, Kind: rasm.EvMotion, Mods: 3, Button: 1, X: 11, Y: 12})
			send(rasm.PointerEvent{N: n, Kind: rasm.EvEnter, Mods: 2, Button: 1})
			send(rasm.PointerEvent{N: n, Kind: rasm.EvLeave, Mods: 1, Button: 1})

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
		root := rasm.Init(&column.Column{})
		ctx := coretest.Bind(root)
		n := rasm.Init(&text.Text{}).BaseWidget()
		root.Add(n)

		got := false

		rasm.On(n, rasm.Handlers{Toggle: func(v bool) { got = v }})
		ctx.Deliver(n, rasm.ChangeEvent{N: n, A: 0})
		require.False(t, got)
		ctx.Deliver(n, rasm.ChangeEvent{N: n, A: 1})

		require.True(t, got)
	})

	t.Run("DispatchShortcut", func(t *testing.T) {
		s := coretest.New(rasm.Init(&button.Button{String: "Save"}), 100, 40)
		defer s.Close()

		var calls []string

		remove := s.Ctx.Bind("ctrol+s", func() { t.Fatal("invalid shortcut") })
		first := s.Ctx.Bind("Ctrl+s", func() { calls = append(calls, "first") })
		second := s.Ctx.Bind("ctrl+S", func() { calls = append(calls, "second") })

		s.Key("s", "s", 0)
		s.Key("", "", 0)
		s.Key("", "s", input.Ctrl|input.Alt)
		require.Empty(t, calls)
		remove()

		s.Key("", "s", input.Ctrl)
		require.Equal(t, []string{"first"}, calls)
		first()
		s.Key("", "s", input.Ctrl)
		second()
		s.Key("", "s", input.Ctrl)
		require.Equal(t, []string{"first", "second"}, calls)
	})

	t.Run("DispatchCallRunsBoundFunction", func(t *testing.T) {
		root := rasm.Init(&column.Column{})
		ctx := coretest.Bind(root)
		n := rasm.Init(&text.Text{}).BaseWidget()
		root.Add(n)
		rasm.On(n, rasm.Handlers{Click: func() {}})

		calls := 0

		ctx.Bind("ctrl+s", func() { calls++ })
		ctx.Deliver(nil, rasm.CallEvent{Fn: func() { calls++ }})
		require.Equal(t, 1, calls)
		// callables stay context-level even when emitted with a node
		ctx.Deliver(n, rasm.CallEvent{N: n, Fn: func() { calls++ }})
		require.Equal(t, 2, calls)
		ctx.Key("", "s", input.Ctrl)
		require.Equal(t, 3, calls)
	})
}

func TestUnbind(t *testing.T) {
	t.Run("UnbindDuringTapStopsCallable", func(t *testing.T) {
		ctx := rasm.NewContext(rasm.Init(&column.Column{}))
		defer ctx.Free()

		rasm.Bind(ctx)

		ctx.Tap = func(rasm.Event) { rasm.Unbind(ctx) }
		ctx.Deliver(nil, rasm.CallEvent{Fn: func() { t.Fatal("callable ran after Unbind") }})
	})

	t.Run("BindingRemoval", func(t *testing.T) {
		t.Run("UnbindDisablesSavedDispatcher", func(t *testing.T) {
			ctx := rasm.NewContext(rasm.Init(&column.Column{}))
			defer ctx.Free()

			rasm.Bind(ctx)

			deliver := ctx.Deliver
			rasm.Unbind(ctx)
			deliver(nil, rasm.CallEvent{Fn: func() { t.Fatal("unbound dispatcher invoked a callable") }})
			require.Nil(t, ctx.On)
		})

		t.Run("UnbindKeepsCallerReplacedOn", func(t *testing.T) {
			ctx := rasm.NewContext(rasm.Init(&column.Column{}))
			rasm.Bind(ctx)

			called := false

			ctx.On = func(rasm.Event) { called = true }
			rasm.Unbind(ctx)
			ctx.On(rasm.CallEvent{})
			require.True(t, called)
		})

		t.Run("DispatchRacesUnbindSafely", func(t *testing.T) {
			for range 50 {
				ctx := rasm.NewContext(rasm.Init(&column.Column{}))
				rasm.Bind(ctx)

				deliver := ctx.Deliver

				var wg sync.WaitGroup

				wg.Add(2)

				go func() {
					defer wg.Done()

					for range 100 {
						deliver(nil, rasm.CallEvent{Fn: func() {}})
					}
				}()
				go func() {
					defer wg.Done()

					rasm.Unbind(ctx)
				}()

				wg.Wait()
			}
		})
	})

	t.Run("UnbindStopsDelivery", func(t *testing.T) {
		root := rasm.Init(&column.Column{}).BaseWidget()
		ctx := coretest.Bind(root)
		calls := 0

		rasm.On(root, rasm.Handlers{Click: func() { calls++ }})
		ctx.Deliver(root, rasm.ClickEvent{N: root})
		require.Equal(t, 1, calls)
		rasm.Unbind(ctx)
		ctx.Deliver(root, rasm.ClickEvent{N: root})
		require.Equal(t, 1, calls)

		menu.Bind(ctx)
		ctx.Deliver(root, rasm.ClickEvent{N: root})
		require.Equal(t, 2, calls)
	})

	t.Run("UnbindKeepsHandlerSetAfterBind", func(t *testing.T) {
		ctx := rasm.NewContext(rasm.Init(&column.Column{}))
		defer ctx.Free()

		menu.Bind(ctx)

		later := 0

		ctx.On = func(rasm.Event) { later++ }
		rasm.Unbind(ctx)
		ctx.On(rasm.CallEvent{})
		require.Equal(t, 1, later)

		menu.Bind(ctx)
		rasm.Unbind(ctx)
		require.NotNil(t, ctx.On, "the handler set after Bind is what Unbind leaves")
	})

	t.Run("UnbindWithoutHandlerRestoresNil", func(t *testing.T) {
		ctx := rasm.NewContext(rasm.Init(&column.Column{}))
		defer ctx.Free()

		was := ctx.On
		menu.Bind(ctx)
		rasm.Unbind(ctx)
		require.Equal(t, was == nil, ctx.On == nil)
	})
}

func TestAttach(t *testing.T) {
	n := rasm.Init(&text.Text{}).BaseWidget()
	raw, clicks, changes := 0, 0, 0

	n.On = func(e rasm.Event) { raw++ }
	rasm.On(n, rasm.Handlers{Click: func() { clicks++ }})

	rasm.On(n, rasm.Handlers{Change: func(rasm.Widget) { changes++ }})

	rasm.On(n, rasm.Handlers{Click: func() { clicks++ }})
	n.On(rasm.ClickEvent{N: n})
	require.Equal(t, 1, raw, "the raw handler is chained once")
	require.Equal(t, 1, clicks)
	n.On(rasm.ChangeEvent{N: n})
	require.Equal(t, 2, raw)
	require.Equal(t, 1, changes)
}

func dispatchTarget() (*rasm.Base, func(rasm.Event)) {
	root := rasm.Init(&column.Column{})
	ctx := coretest.Bind(root)
	n := rasm.Init(&text.Text{}).BaseWidget()
	root.Add(n)

	return n, func(e rasm.Event) { ctx.Deliver(n, e) }
}
