// SPDX-License-Identifier: GPL-3.0-or-later

package coretest_test

import (
	"testing"

	"github.com/emad-elsaid/bui-go/kit"
	"github.com/emad-elsaid/bui-go/kit/coretest"
	"github.com/emad-elsaid/bui-go/kit/widgets/button"
	"github.com/emad-elsaid/bui-go/kit/widgets/checkbox"
	"github.com/emad-elsaid/bui-go/kit/widgets/colorpicker"
	"github.com/emad-elsaid/bui-go/kit/widgets/column"
	"github.com/emad-elsaid/bui-go/kit/widgets/decorator"
	"github.com/emad-elsaid/bui-go/kit/widgets/label"
	"github.com/emad-elsaid/bui-go/kit/widgets/list"
	"github.com/emad-elsaid/bui-go/kit/widgets/menu"
	"github.com/emad-elsaid/bui-go/kit/widgets/number"
	"github.com/emad-elsaid/bui-go/kit/widgets/panel"
	"github.com/emad-elsaid/bui-go/kit/widgets/sidebar"
	"github.com/emad-elsaid/bui-go/kit/widgets/sidetabs"
	"github.com/emad-elsaid/bui-go/kit/widgets/slider"
	"github.com/emad-elsaid/bui-go/kit/widgets/swatch"
	tabsw "github.com/emad-elsaid/bui-go/kit/widgets/tabs"
	"github.com/emad-elsaid/bui-go/kit/widgets/text"
	"github.com/emad-elsaid/bui-go/kit/widgets/textarea"
	"github.com/emad-elsaid/bui-go/kit/widgets/toggle"
	"github.com/emad-elsaid/bui-go/kit/widgets/vectorfield"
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
		kit.On(n, kit.Handlers{
			Rename: func(_ kit.Widget, index int, text string) {
				renamed = text
				require.Equal(t, 1, index)
			},
			Activate: func(_ kit.Widget, index int) { activated = index },
		})
		ctx.Deliver(n, kit.RenameEvent{N: n.BaseWidget(), Row: 1, Text: "two"})
		ctx.Deliver(n, kit.ActivateEvent{N: n.BaseWidget(), Index: 1})
		require.Equal(t, "two", renamed)
		require.Equal(t, 1, activated)
	})

	t.Run("SwatchFacadeCallback", func(t *testing.T) {
		var got kit.Color
		sw := swatch.New(
			"kit.Color",
			kit.Color{},
			swatch.Opt{OnChange: func(c kit.Color) { got = c }},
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
		tf := text.New("", "", text.Opt{OnChange: func(s string) { gotText = s }})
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
		kit.Unbind(ctx)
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
		btn := button.New("Run", button.Opt{Icon: "PLAY", OnClick: func() { clicks++ }})
		root.Add(btn)
		require.Equal(t, "button", btn.Type())
		require.Equal(t, "Run", btn.Text)
		require.Equal(t, kit.IconsLookup("PLAY"), btn.Icon)

		kit.Click(btn)
		require.Equal(t, 1, clicks)

		kit.NodeKey(btn, &kit.InputEvent{Keysym: "Return"})
		require.Equal(t, 2, clicks)

		off := button.New("Off", button.Opt{Disabled: true, OnClick: func() { clicks++ }})
		root.Add(off)
		kit.Click(off)
		kit.NodeKey(off, &kit.InputEvent{Keysym: "Return"})
		require.Equal(t, 2, clicks)

		ib := button.New("", button.Opt{Icon: "ADD", Flat: true, OnClick: func() { clicks++ }})
		require.False(t, ib.Emboss)
		kit.Click(ib)
		require.Equal(t, 3, clicks)

		_ = ctx
	})

	t.Run("TabsPanelAndSidebar", func(t *testing.T) {
		kit.SetAnimations(false)
		t.Cleanup(func() { kit.SetAnimations(true) })

		pageA, pageB := column.New(column.Opt{}), column.New(column.Opt{})
		pageA.Add(label.New("A", label.Opt{}))
		pageB.Add(label.New("B", label.Opt{}))
		changed := -1
		tabs := tabsw.New([]tabsw.Tab{{Title: "One", Page: pageA}, {Title: "Two", Page: pageB}},
			tabsw.Opt{Current: 0, OnChange: func(i int) { changed = i }})
		require.Equal(t, "tabs", tabs.Type())
		require.Equal(t, []string{"One", "Two"}, tabs.Items)
		require.Len(t, tabs.Kids, 2)
		require.Equal(t, 0, tabs.Current)
		require.Equal(t, 0, tabs.Current)

		root := column.New(column.Opt{}, tabs)
		ctx := coretest.Bind(root)
		ctx.Configure(400, 300)
		x := tabs.X + int(kit.NewRenderer().TextWidth("One", false)) + 2*kit.Unit() + 2 + 3
		ctx.Press(x, tabs.Y+3, 0)
		ctx.Release(x, tabs.Y+3, 0)
		require.Equal(t, 1, changed)
		require.Equal(t, 1, tabs.Current)
		require.Equal(t, 1, tabs.Current)
		tabs.SetCurrent(0)
		require.Equal(t, 0, tabs.Current)

		t.Run("PanelToggle", func(t *testing.T) {
			opened := true
			hdr := button.New("H", button.Opt{})
			p := panel.New(
				"First",
				panel.Opt{Header: []kit.Widget{hdr}, OnToggle: func(open bool) { opened = open }},
				label.New("inside", label.Opt{}),
			)
			require.Equal(t, "panel", p.Type())
			require.Equal(t, "First", p.Text)
			body := p.Body
			require.NotNil(t, body)
			require.Len(t, body.Kids, 1)
			require.Equal(t, "inside", kit.As[*label.Label](body.Child(0)).Text)
			require.Same(t, body, p.Child(0))
			require.Same(t, hdr, p.Child(1))

			root2 := column.New(column.Opt{}, p)
			ctx2 := coretest.Bind(root2)
			ctx2.Configure(400, 300)
			ctx2.Press(p.X+5, p.Y+5, 0)
			ctx2.Release(p.X+5, p.Y+5, 0)
			require.False(t, opened)
			require.True(t, p.Collapsed)
		})

		t.Run("PanelReorder", func(t *testing.T) {
			movedFrom, movedTo := -1, -1
			p1 := panel.New("One", panel.Opt{OnMove: func(f, to int) { movedFrom, movedTo = f, to }},
				label.New("a", label.Opt{}))
			p2 := panel.New("Two", panel.Opt{}, label.New("b", label.Opt{}))
			orderRoot := column.New(column.Opt{}, p1, p2)
			ctxOrder := coretest.Bind(orderRoot)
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
			require.Empty(t, cp.Body.Kids)
		})

		t.Run("PanelPin", func(t *testing.T) {
			pinned := false
			pinPanel := panel.New("Pin", panel.Opt{Category: "One", OnPin: func(v bool) { pinned = v }},
				label.New("pin", label.Opt{}))
			other := panel.New("Other", panel.Opt{Category: "Two"}, label.New("other", label.Opt{}))
			pinSide := sidebar.New(sidebar.Opt{}, pinPanel, other)
			ctxPin := coretest.Bind(pinSide)
			ctxPin.Configure(240, 300)
			ctxPin.Press(pinPanel.X+5, pinPanel.Y+5, kit.Shift)
			ctxPin.Release(pinPanel.X+5, pinPanel.Y+5, kit.Shift)
			require.True(t, pinned)
			require.True(t, pinPanel.Pinned)
		})

		t.Run("SidebarTabs", func(t *testing.T) {
			sideChanged := -1
			sb := sidebar.New(sidebar.Opt{Current: 1, OnChange: func(i int) { sideChanged = i }}, []kit.Widget{
				panel.New("A", panel.Opt{Category: "One"}, label.New("a", label.Opt{})),
				panel.New("B", panel.Opt{Category: "Two"}, label.New("b", label.Opt{})),
				panel.New("C", panel.Opt{Category: "Two", Pinned: true}),
			}...)
			require.Equal(t, "sidebar", sb.Type())
			require.Len(t, sb.Kids, 3)
			require.Equal(t, 1, sb.Current)
			require.Equal(t, "One", kit.As[*panel.Panel](sb.Child(0)).Category)
			require.Equal(t, "Two", kit.As[*panel.Panel](sb.Child(1)).Category)
			require.True(t, kit.As[*panel.Panel](sb.Child(2)).Pinned)
			require.Equal(t, 1, sb.Current)
			sb.SetCurrent(0)
			require.Equal(t, 0, sb.Current)
			sb.SetCurrent(1) // restore for the tab click below

			ctxSide := coretest.Bind(sb)
			ctxSide.Configure(240, 300)
			ctxSide.Press(sb.X+sb.W-10, sb.Y+10, 0)
			ctxSide.Release(sb.X+sb.W-10, sb.Y+10, 0)
			require.Equal(t, 0, sideChanged)
			require.Equal(t, 0, sb.Current)

			st := sidetabs.New([]sidetabs.SideTab{
				{Icon: "OBJECT_DATA", Title: "Object", Page: column.New(column.Opt{})},
				{Icon: "MODIFIER", Title: "Modifiers", Page: column.New(column.Opt{}), Group: true},
			}, sidetabs.Opt{})
			require.Equal(t, []string{"OBJECT_DATA", "MODIFIER"}, st.ItemIconsS)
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
			Desc: "axis", Weight: 2, Fill: true, Disabled: true, Hidden: true,
			Axes:     "XY",
			Default:  new(9.0),
			OnChange: func(v []float64) { gotVec = v },
		})
		require.Equal(t, "column", vf.Type())
		require.Len(t, vf.Kids, 2)
		require.Equal(t, "Location", kit.As[*label.Label](vf.Child(0)).Text)
		block := kit.As[*column.Column](vf.Child(1))
		require.True(t, block.Align)
		require.Len(t, block.Kids, 3)
		x := kit.As[*number.Number](block.Child(0))
		z := kit.As[*number.Number](block.Child(2))
		require.Equal(t, "X", x.Label)
		require.Equal(t, "Y", kit.As[*number.Number](block.Child(1)).Label)
		require.Equal(t, "2", z.Label)
		require.InDelta(t, 2, x.Weight, 1e-6)
		require.Equal(t, 1, x.Fill)
		require.Equal(t, "axis", x.Desc)
		require.Zero(t, x.Enabled())
		require.Zero(t, x.Visible())
		require.InDelta(t, 9, x.Defval, 1e-9)
		require.InDelta(t, 9, z.Defval, 1e-9)
		require.True(t, block.Vector)
		require.Len(t, vf.Values(), 3)
		require.InDelta(t, 1, vf.Weight, 1e-6)
		require.Empty(t, vf.Desc)

		root := column.New(column.Opt{}, vf)
		ctx := coretest.Bind(root)
		_ = ctx
		x.SetValue(4)
		require.Equal(t, []float64{4, 2, 3}, gotVec)

		def := vectorfield.New("", []float64{0, 0, 0, 0, 0}, vectorfield.Opt{Axes: ""})
		require.Equal(t, "X", kit.As[*number.Number](def.Kids[0].Kids[0]).Label)
		require.Equal(t, "W", kit.As[*number.Number](def.Kids[0].Kids[3]).Label)
		require.Equal(t, "4", kit.As[*number.Number](def.Kids[0].Kids[4]).Label)
	})

	t.Run("FeatureImportsOpenColorPicker", func(t *testing.T) {
		root := column.New(column.Opt{})
		ctx := coretest.Bind(root)
		cp := swatch.New("c", kit.Color{0.2, 0.4, 0.6, 1}, swatch.Opt{})
		root.Add(cp)
		ctx.Configure(300, 200)
		ctx.Press(cp.X+cp.W/2, cp.Y+cp.H/2, 0)
		ctx.Release(cp.X+cp.W/2, cp.Y+cp.H/2, 0)
		require.Equal(t, 1, ctx.PopupCount())
		picker := kit.As[*colorpicker.ColorPicker](ctx.Popup(0))
		require.NotNil(t, picker)
		require.NotNil(t, picker.Hex)
	})

	t.Run("EventsEnableRawDelivery", func(t *testing.T) {
		root := column.New(column.Opt{})
		ctx := coretest.Bind(root)
		n := label.New("raw", label.Opt{Events: true, ViewEvents: true})
		plain := label.New("plain", label.Opt{})
		root.Add(n)
		root.Add(plain)
		require.NotZero(t, n.EventsEnabled())
		require.NotZero(t, n.ViewEventsEnabled())
		require.Zero(t, plain.EventsEnabled())

		keys, wheels, releases, presses, released := 0, 0, 0, 0, 0
		enters, leaves := 0, 0
		kit.On(n, kit.Handlers{
			Key:        func(_ kit.Widget, text, keysym string, mods int) { keys++ },
			Wheel:      func(_ kit.Widget, delta float64, mods int) { wheels++ },
			KeyRelease: func(_ kit.Widget, keysym string, mods int) { releases++ },
			Press:      func(_ kit.Widget, mods, button, x, y int) { presses++ },
			Release:    func(_ kit.Widget, mods, button, x, y int) { released++ },
			Enter:      func(_ kit.Widget, mods int) { enters++ },
			Leave:      func(_ kit.Widget, mods int) { leaves++ },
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
		toggle.Opt{Icon: "CHECKMARK", OnChange: func(v bool) { toggled = v }},
	)
	root.Add(tg)
	tg.SetValue(1)
	require.True(t, toggled)
	require.Equal(t, kit.IconsLookup("CHECKMARK"), tg.Icon)

	dec := decorator.New(true, decorator.Opt{})
	root.Add(dec)
	require.Equal(t, "decorator", dec.Type())
	require.InDelta(t, 1, dec.Value, 1e-9)
}
