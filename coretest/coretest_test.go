// SPDX-License-Identifier: GPL-3.0-or-later

package coretest_test

import (
	"testing"

	"github.com/emad-elsaid/rasm/widgets/tooltip"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/colors"
	"github.com/emad-elsaid/rasm/coretest"
	"github.com/emad-elsaid/rasm/icons"
	"github.com/emad-elsaid/rasm/input"
	"github.com/emad-elsaid/rasm/widgets/button"
	"github.com/emad-elsaid/rasm/widgets/checkbox"
	"github.com/emad-elsaid/rasm/widgets/colorpicker"
	"github.com/emad-elsaid/rasm/widgets/column"
	"github.com/emad-elsaid/rasm/widgets/decorator"
	"github.com/emad-elsaid/rasm/widgets/list"
	"github.com/emad-elsaid/rasm/widgets/menu"
	"github.com/emad-elsaid/rasm/widgets/number"
	"github.com/emad-elsaid/rasm/widgets/panel"
	"github.com/emad-elsaid/rasm/widgets/sidebar"
	"github.com/emad-elsaid/rasm/widgets/sidetabs"
	"github.com/emad-elsaid/rasm/widgets/slider"
	"github.com/emad-elsaid/rasm/widgets/swatch"
	"github.com/emad-elsaid/rasm/widgets/tabs"
	"github.com/emad-elsaid/rasm/widgets/text"
	"github.com/emad-elsaid/rasm/widgets/textarea"
	"github.com/emad-elsaid/rasm/widgets/textfield"
	"github.com/emad-elsaid/rasm/widgets/toggle"
	"github.com/emad-elsaid/rasm/widgets/vectorfield"
	"github.com/stretchr/testify/require"
)

func TestBind(t *testing.T) {
	t.Run("ListViewFacadeDispatch", func(t *testing.T) {
		root := column.New(column.Opt{})
		ctx := coretest.Bind(root)

		defer ctx.Free()

		n := list.New([]string{"one", "two"}, 0, list.Opt{})
		root.Add(n)

		renamed, activated := "", -1

		rasm.On(n, rasm.Handlers{
			Rename: func(_ rasm.Widget, index int, text string) {
				renamed = text

				require.Equal(t, 1, index)
			},
			Activate: func(_ rasm.Widget, index int) { activated = index },
		})
		ctx.Deliver(n, rasm.RenameEvent{N: n.BaseWidget(), Row: 1, Text: "two"})
		ctx.Deliver(n, rasm.ActivateEvent{N: n.BaseWidget(), Index: 1})
		require.Equal(t, "two", renamed)
		require.Equal(t, 1, activated)
	})

	t.Run("SwatchFacadeCallback", func(t *testing.T) {
		var got colors.Color

		sw := swatch.New(
			"colors.Color",
			colors.Color{},
			swatch.Opt{OnChange: func(c colors.Color) { got = c }},
		)
		ctx := coretest.Bind(column.New(column.Opt{}, sw))

		defer ctx.Free()

		sw.SetValueColor([4]float32{0.1, 0.2, 0.3, 1})
		require.InDelta(t, 0.1, got[0], 1e-6)
		require.InDelta(t, 0.2, got[1], 1e-6)
		require.InDelta(t, 0.3, got[2], 1e-6)
		require.InDelta(t, 1, got[3], 1e-6)
	})

	t.Run("TextCallbacksThroughBind", func(t *testing.T) {
		root := column.New(column.Opt{})
		ctx := coretest.Bind(root)

		var gotText string

		tf := textfield.New("", "", textfield.Opt{OnChange: func(s string) { gotText = s }})
		root.Add(tf)
		tf.SetValueString("abc")
		require.Equal(t, "abc", gotText)

		var gotArea string

		ta := textarea.New("", textarea.Opt{OnChange: func(s string) { gotArea = s }})
		root.Add(ta)
		ctx.Configure(300, 240)
		ctx.FocusNode(ta)
		ctx.Key("x", "x", 0)
		require.Equal(t, "x", gotArea)
	})

	t.Run("NumberAndBooleanCallbacks", func(t *testing.T) {
		root := column.New(column.Opt{})
		ctx := coretest.Bind(root)

		numberEvents, lastNumber := 0, -1.0
		num := number.New("Count", 5, number.Opt{
			Min: new(0.0), Max: new(100.0), Integer: true,
			OnChange: func(v float64) {
				numberEvents++

				lastNumber = v
			},
		})
		root.Add(num)
		require.Equal(t, "number", num.Type())
		require.Equal(t, "Count", num.Label)
		require.InDelta(t, 5, num.Value, 1e-9)

		require.InDelta(t, 0, num.Vmin, 1e-9)
		require.InDelta(t, 100, num.Vmax, 1e-9)
		require.True(t, num.HasMin)
		require.True(t, num.HasMax)
		require.True(t, num.Integer)
		require.InDelta(t, 1, num.Step, 1e-9)
		require.Equal(t, 0, num.Precision)
		require.InDelta(t, 5, num.Defval, 1e-9)

		num.SetValue(7)
		require.Equal(t, 1, numberEvents)
		require.InDelta(t, 7, lastNumber, 1e-9)
		num.SetValue(7) // unchanged: no event
		require.Equal(t, 1, numberEvents)
		menu.Bind(ctx) // idempotent: no second dispatcher
		num.SetValue(8)
		require.Equal(t, 2, numberEvents)

		rasm.Unbind(ctx)
		num.SetValue(9)
		require.Equal(t, 2, numberEvents)
		menu.Bind(ctx)
		num.SetValue(10)
		require.Equal(t, 3, numberEvents)
		require.InDelta(t, 10, lastNumber, 1e-9)

		checkSliderAndBooleans(t, root)

		_ = ctx
	})

	t.Run("ButtonClick", func(t *testing.T) {
		root := column.New(column.Opt{})
		ctx := coretest.Bind(root)
		clicks := 0
		btn := button.New("Run", button.Opt{Icon: icons.Play(), OnClick: func() { clicks++ }})
		root.Add(btn)
		require.Equal(t, "button", btn.Type())
		require.Equal(t, "Run", btn.DisplayText())
		require.Equal(t, icons.Play(), btn.Icon)

		rasm.Click(btn)
		require.Equal(t, 1, clicks)

		rasm.NodeKey(btn, &input.Event{Keysym: "Return"})
		require.Equal(t, 2, clicks)

		off := button.New("Off", button.Opt{Disabled: true, OnClick: func() { clicks++ }})
		root.Add(off)
		rasm.Click(off)
		rasm.NodeKey(off, &input.Event{Keysym: "Return"})
		require.Equal(t, 2, clicks)

		ib := button.New("", button.Opt{Icon: icons.Add(), Flat: true, OnClick: func() { clicks++ }})
		require.False(t, ib.Emboss)
		rasm.Click(ib)
		require.Equal(t, 3, clicks)

		_ = ctx
	})

	t.Run("TabsPanelAndSidebar", func(t *testing.T) {
		pageA, pageB := column.New(column.Opt{}), column.New(column.Opt{})
		pageA.Add(text.New("A", text.Opt{}))
		pageB.Add(text.New("B", text.Opt{}))

		changed := -1
		tabsWidget := tabs.New([]tabs.Tab{{Title: "One", Page: pageA}, {Title: "Two", Page: pageB}},
			tabs.Opt{Current: 0, OnChange: func(i int) { changed = i }})

		require.Equal(t, "tabs", tabsWidget.Type())
		require.Equal(t, []string{"One", "Two"}, tabsWidget.Items)
		require.Equal(t, []*rasm.Base{&pageA.Base, &pageB.Base}, tabsWidget.Pages())
		require.Equal(t, 0, tabsWidget.Current)
		require.Equal(t, 0, tabsWidget.Current)

		root := column.New(column.Opt{}, tabsWidget)
		ctx := coretest.Bind(root)
		ctx.SetAnimations(false)
		ctx.Configure(400, 300)

		x := tabsWidget.X + int(rasm.NewRenderer().TextWidth("One", false)) + 2*rasm.Unit() + 2 + 3
		ctx.Press(x, tabsWidget.Y+3, 0)
		ctx.Release(x, tabsWidget.Y+3, 0)
		require.Equal(t, 1, changed)
		require.Equal(t, 1, tabsWidget.Current)
		require.Equal(t, 1, tabsWidget.Current)

		tabsWidget.SetCurrent(0)
		require.Equal(t, 0, tabsWidget.Current)

		t.Run("PanelToggle", func(t *testing.T) {
			opened := true
			hdr := button.New("H", button.Opt{})
			p := panel.New(
				"First",
				panel.Opt{Header: []rasm.Widget{hdr}, OnToggle: func(open bool) { opened = open }},
				text.New("inside", text.Opt{}),
			)
			require.Equal(t, "panel", p.Type())
			require.Equal(t, "First", p.DisplayText())

			body := p.Body

			require.NotNil(t, body)
			require.Equal(t, 1, body.ChildCount())
			require.Equal(t, "inside", rasm.As[*text.Text](body.Child(0)).Text)
			require.Same(t, body, p.Child(0))
			require.Same(t, hdr, p.Child(1))

			root2 := column.New(column.Opt{}, p)
			ctx2 := coretest.Bind(root2)
			ctx2.SetAnimations(false)
			ctx2.Configure(400, 300)
			ctx2.Press(p.X+5, p.Y+5, 0)
			ctx2.Release(p.X+5, p.Y+5, 0)
			require.False(t, opened)
			require.True(t, p.Collapsed)
		})

		t.Run("PanelReorder", func(t *testing.T) {
			movedFrom, movedTo := -1, -1
			p1 := panel.New("One", panel.Opt{OnMove: func(f, to int) { movedFrom, movedTo = f, to }},
				text.New("a", text.Opt{}))
			p2 := panel.New("Two", panel.Opt{}, text.New("b", text.Opt{}))
			orderRoot := column.New(column.Opt{}, p1, p2)
			ctxOrder := coretest.Bind(orderRoot)
			ctxOrder.SetAnimations(false)
			ctxOrder.Configure(300, 300)

			gx := p1.X + p1.W - 3

			gy := p1.Y + 5
			ctxOrder.Press(gx, gy, 0)
			ctxOrder.Motion(gx, p2.Y+p2.H/2+2, 0)
			ctxOrder.Release(gx, p2.Y+p2.H/2+2, 0)
			require.Equal(t, 0, movedFrom)
			require.Equal(t, 1, movedTo)
			require.Same(t, p2, orderRoot.Child(0))
			require.Same(t, p1, orderRoot.Child(1))

			cp := panel.New("Closed", panel.Opt{Collapsed: true, Pinned: true, Category: "Cat"})
			require.True(t, cp.Collapsed)
			require.True(t, cp.Pinned)
			require.Equal(t, "Cat", cp.Category)
			require.Zero(t, cp.Body.ChildCount())
		})

		t.Run("PanelPin", func(t *testing.T) {
			pinned := false
			pinPanel := panel.New("Pin", panel.Opt{Category: "One", OnPin: func(v bool) { pinned = v }},
				text.New("pin", text.Opt{}))
			other := panel.New("Other", panel.Opt{Category: "Two"}, text.New("other", text.Opt{}))
			pinSide := sidebar.New(sidebar.Opt{}, pinPanel, other)
			ctxPin := coretest.Bind(pinSide)
			ctxPin.SetAnimations(false)
			ctxPin.Configure(240, 300)
			ctxPin.Press(pinPanel.X+5, pinPanel.Y+5, input.Shift)
			ctxPin.Release(pinPanel.X+5, pinPanel.Y+5, input.Shift)

			require.True(t, pinned)
			require.True(t, pinPanel.Pinned)
		})

		t.Run("SidebarTabs", func(t *testing.T) {
			sideChanged := -1
			sb := sidebar.New(sidebar.Opt{Current: 1, OnChange: func(i int) { sideChanged = i }}, []rasm.Widget{
				panel.New("A", panel.Opt{Category: "One"}, text.New("a", text.Opt{})),
				panel.New("B", panel.Opt{Category: "Two"}, text.New("b", text.Opt{})),
				panel.New("C", panel.Opt{Category: "Two", Pinned: true}),
			}...)
			require.Equal(t, "sidebar", sb.Type())
			require.Equal(t, 3, sb.ChildCount())
			require.Equal(t, 1, sb.Current)
			require.Equal(t, "One", rasm.As[*panel.Panel](sb.Child(0)).Category)
			require.Equal(t, "Two", rasm.As[*panel.Panel](sb.Child(1)).Category)
			require.True(t, rasm.As[*panel.Panel](sb.Child(2)).Pinned)
			require.Equal(t, 1, sb.Current)

			sb.SetCurrent(0)
			require.Equal(t, 0, sb.Current)
			sb.SetCurrent(1) // restore for the tab click below

			ctxSide := coretest.Bind(sb)
			ctxSide.SetAnimations(false)
			ctxSide.Configure(240, 300)
			ctxSide.Press(sb.X+sb.W-10, sb.Y+10, 0)
			ctxSide.Release(sb.X+sb.W-10, sb.Y+10, 0)
			require.Equal(t, 0, sideChanged)
			require.Equal(t, 0, sb.Current)

			st := sidetabs.New([]sidetabs.SideTab{
				{Icon: icons.ObjectData(), Title: "Object", Page: column.New(column.Opt{})},
				{Icon: icons.Modifier(), Title: "Modifiers", Page: column.New(column.Opt{}), Group: true},
			}, sidetabs.Opt{})
			require.Equal(t, []icons.Icon{icons.ObjectData(), icons.Modifier()}, st.ItemIcons)
			require.Equal(t, []string{"Object", "Modifiers"}, st.Items)
			require.Equal(t, []string{"0", "1"}, st.Groups)
			require.Equal(t, 0, st.Current)
			st.SetCurrent(1)
			require.Equal(t, 1, st.Current)
		})
	})

	t.Run("VectorFieldOptions", func(t *testing.T) {
		vec := []float64{1, 2, 3}

		var gotVec []float64

		vf := vectorfield.New("Location", vec, vectorfield.Opt{
			Tooltip: tooltip.Text("axis"), Disabled: true, Hidden: true,
			Axes:     "XY",
			Default:  new(9.0),
			OnChange: func(v []float64) { gotVec = v },
		})
		require.Equal(t, "vectorfield", vf.Type())
		require.Equal(t, 2, vf.ChildCount())
		require.Equal(t, "Location", rasm.As[*text.Text](vf.Child(0)).Text)

		block := rasm.As[*column.Column](vf.Child(1))
		require.True(t, block.Align)
		require.Equal(t, 3, block.ChildCount())

		x := rasm.As[*number.Number](block.Child(0))
		z := rasm.As[*number.Number](block.Child(2))

		require.Equal(t, "X", x.Label)
		require.Equal(t, "Y", rasm.As[*number.Number](block.Child(1)).Label)
		require.Equal(t, "2", z.Label)

		require.Equal(t, "axis", x.TooltipText())
		require.Zero(t, x.Enabled())
		require.Zero(t, x.Visible())
		require.InDelta(t, 9, x.Defval, 1e-9)
		require.InDelta(t, 9, z.Defval, 1e-9)

		require.Len(t, vf.Values(), 3)

		require.Empty(t, tooltip.Of(vf))

		root := column.New(column.Opt{}, vf)
		ctx := coretest.Bind(root)

		_ = ctx

		x.SetValue(4)
		require.Equal(t, []float64{4, 2, 3}, gotVec)

		def := vectorfield.New("", []float64{0, 0, 0, 0, 0}, vectorfield.Opt{Axes: ""})
		require.Equal(t, "X", rasm.As[*number.Number](def.ChildBase(0).Child(0)).Label)
		require.Equal(t, "W", rasm.As[*number.Number](def.ChildBase(0).Child(3)).Label)
		require.Equal(t, "4", rasm.As[*number.Number](def.ChildBase(0).Child(4)).Label)
	})

	t.Run("FeatureImportsOpenColorPicker", func(t *testing.T) {
		root := column.New(column.Opt{})
		ctx := coretest.Bind(root)
		cp := swatch.New("c", colors.Color{0.2, 0.4, 0.6, 1}, swatch.Opt{})
		root.Add(cp)
		ctx.Configure(300, 200)
		ctx.Press(cp.X+cp.W/2, cp.Y+cp.H/2, 0)
		ctx.Release(cp.X+cp.W/2, cp.Y+cp.H/2, 0)
		require.Equal(t, 1, ctx.Popups.Len())

		picker := rasm.As[*colorpicker.ColorPicker](ctx.Popups.At(0))

		require.NotNil(t, picker)
		require.NotNil(t, picker.Hex)
	})

	t.Run("EventsEnableRawDelivery", func(t *testing.T) {
		root := column.New(column.Opt{})
		ctx := coretest.Bind(root)
		n := text.New("raw", text.Opt{Events: true, ViewEvents: true})
		plain := text.New("plain", text.Opt{})

		root.Add(n)
		root.Add(plain)
		require.NotZero(t, n.EventsEnabled())
		require.NotZero(t, n.ViewEventsEnabled())
		require.Zero(t, plain.EventsEnabled())

		keys, wheels, releases, presses, released := 0, 0, 0, 0, 0
		enters, leaves := 0, 0

		rasm.On(n, rasm.Handlers{
			Key:        func(_ rasm.Widget, text, keysym string, mods int) { keys++ },
			Wheel:      func(_ rasm.Widget, delta float64, mods int) { wheels++ },
			KeyRelease: func(_ rasm.Widget, keysym string, mods int) { releases++ },
			Press:      func(_ rasm.Widget, mods, button, x, y int) { presses++ },
			Release:    func(_ rasm.Widget, mods, button, x, y int) { released++ },
			Enter:      func(_ rasm.Widget, mods int) { enters++ },
			Leave:      func(_ rasm.Widget, mods int) { leaves++ },
		})
		ctx.Configure(240, 160)

		x, y := n.X+n.W/2, n.Y+n.H/2
		ctx.Motion(x, y, 0)
		ctx.Key("a", "a", 0)
		ctx.Wheel(x, y, 1, 0)
		ctx.KeyRelease("a", 0)
		ctx.Press(x, y, 0)
		ctx.Release(x, y, 0)

		require.Equal(t, 1, keys)
		require.Equal(t, 1, wheels)
		require.Equal(t, 1, releases)
		require.Equal(t, 1, presses)
		require.Equal(t, 1, released)
		require.Equal(t, 1, enters)

		ctx.Motion(plain.X+plain.W/2, plain.Y+plain.H/2, 0)
		require.Equal(t, 1, leaves)
		ctx.Key("b", "b", 0)
		require.Equal(t, 1, keys, "a node without Events gets no raw key")
	})
}

func checkSliderAndBooleans(t *testing.T, root *column.Column) {
	t.Helper()

	var sliderValue float64

	sl := slider.New("Amount", 2, slider.Opt{
		Min: new(-5.0), Max: new(5.0),
		OnChange: func(v float64) { sliderValue = v },
	})
	root.Add(sl)
	require.Equal(t, "slider", sl.Type())
	require.InDelta(t, -5, sl.Vmin, 1e-9)
	require.InDelta(t, 5, sl.Vmax, 1e-9)
	sl.SetValue(3)
	require.InDelta(t, 3, sliderValue, 1e-9)

	var checked bool

	cb := checkbox.New("Check", true, checkbox.Opt{
		Default:  new(false),
		OnChange: func(v bool) { checked = v },
	})
	root.Add(cb)
	require.Equal(t, "checkbox", cb.Type())
	require.InDelta(t, 1, cb.Value, 1e-9)
	require.InDelta(t, 0, cb.Defval, 1e-9)
	cb.SetValue(0)
	require.False(t, checked)

	var toggled bool

	tg := toggle.New(
		"Toggle",
		false,
		toggle.Opt{Icon: icons.Checkmark(), OnChange: func(v bool) { toggled = v }},
	)
	root.Add(tg)
	tg.SetValue(1)
	require.True(t, toggled)
	require.Equal(t, icons.Checkmark(), tg.Icon)

	dec := decorator.New(true, decorator.Opt{})
	root.Add(dec)
	require.Equal(t, "decorator", dec.Type())
	require.InDelta(t, 1, dec.Value, 1e-9)
}
