// Tests for widget construction: the node shapes and properties each
// constructor maps, and the callback wiring through the kit's events.
//
// SPDX-License-Identifier: GPL-3.0-or-later
package app_test

import (
	"testing"

	"github.com/emad-elsaid/bui-go/kit/widgets/colorpicker"
	"github.com/emad-elsaid/bui-go/kit/widgets/controls"
	"github.com/emad-elsaid/bui-go/kit/widgets/menus"
	"github.com/emad-elsaid/bui-go/kit/widgets/meter"
	"github.com/emad-elsaid/bui-go/kit/widgets/number"
	"github.com/emad-elsaid/bui-go/kit/widgets/panel"
	"github.com/emad-elsaid/bui-go/kit/widgets/screen"
	"github.com/emad-elsaid/bui-go/kit/widgets/text"

	"github.com/emad-elsaid/bui-go/kit/coretest"

	"github.com/emad-elsaid/bui-go/kit"
	"github.com/stretchr/testify/require"
)

func TestSwatchFacadeCallback(t *testing.T) {
	var got kit.Color
	sw := colorpicker.NewColorSwatch(
		"kit.Color",
		kit.Color{},
		colorpicker.SwatchOpts{OnChange: func(c kit.Color) { got = c }},
	)
	ctx := coretest.Bind(kit.NewColumn(sw))
	defer ctx.Free()
	sw.SetValueColor([4]float32{0.1, 0.2, 0.3, 1})
	require.InDelta(t, 0.1, got[0], 1e-6)
	require.InDelta(t, 0.2, got[1], 1e-6)
	require.InDelta(t, 0.3, got[2], 1e-6)
	require.InDelta(t, 1, got[3], 1e-6)
}

func TestStackMapping(t *testing.T) {
	a, b := kit.NewLabel("a", kit.LabelOpts{}), kit.NewLabel("b", kit.LabelOpts{})
	col := kit.NewColumnWith(kit.StackOpts{
		Desc: "tip", Weight: 2, Fill: true, Disabled: true, Hidden: true,
		Align:   true,
		Spacing: new(6),
		Padding: 4,
	}, a, b)
	require.Equal(t, "column", col.Type())
	require.Len(t, col.Kids, 2)
	require.Same(t, a, col.Child(0))
	require.Same(t, b, col.Child(1))
	require.Equal(t, "tip", col.Desc)
	require.InDelta(t, 2, col.Weight, 1e-6)
	require.Equal(t, 1, col.Fill)
	require.True(t, col.Align)
	require.Zero(t, col.Enabled())
	require.Zero(t, col.Visible())
	require.Equal(t, 6, col.Spacing)
	require.Equal(t, 4, col.Padding)

	def := kit.NewColumn()
	require.InDelta(t, 1, def.Weight, 1e-6)
	require.Equal(t, -1, def.Spacing)
	require.Equal(t, 0, def.Padding)
	require.False(t, def.Align)

	row := kit.NewRow(a)
	require.Equal(t, "row", row.Type())
	box := kit.NewBox()
	require.Equal(t, "box", box.Type())
	grid := kit.NewGridWith(kit.GridOpts{Columns: new(3)})
	require.Equal(t, "grid", grid.Type())
	require.Equal(t, 3, grid.Columns)
	require.Equal(t, 2, kit.NewGrid().Columns)
}

func TestRowWeightsAlignAndPadding(t *testing.T) {
	a := kit.NewLabel("fixed", kit.LabelOpts{Fixed: true})
	b := kit.NewLabel("wide", kit.LabelOpts{Weight: 2})
	c := kit.NewLabel("narrow", kit.LabelOpts{Weight: 1})
	row := kit.NewRowWith(kit.StackOpts{Spacing: new(5), Padding: 2}, a, b, c)
	require.Zero(t, a.Weight)
	require.InDelta(t, 2, b.Weight, 1e-6)
	require.InDelta(t, 1, c.Weight, 1e-6)

	ctx := kit.NewContext(row)
	ctx.Configure(400, 120)
	require.Equal(t, 2, a.X)
	require.Equal(t, a.X+a.W+5, b.X)
	require.Equal(t, b.X+b.W+5, c.X)
	require.LessOrEqual(t, kit.AbsInt(b.W-2*c.W), 1)
	require.InDelta(t, 400-2*2-a.W-2*5, b.W+c.W, 1)

	left, right := kit.NewLabel("l", kit.LabelOpts{}), kit.NewLabel("r", kit.LabelOpts{})
	sp := kit.NewSplitWith(left, right, kit.SplitOpts{Factor: new(0.3)})
	require.Equal(t, "split", sp.Type())
	require.InDelta(t, 0.3, sp.Split, 1e-6)
	require.InDelta(t, 0.3, left.Weight, 1e-6)
	require.InDelta(t, 0.7, right.Weight, 1e-6)
	sp.SetSplit(0.8)
	require.InDelta(t, 0.8, left.Weight, 1e-6)
	require.InDelta(t, 0.2, right.Weight, 1e-6)
	left2, right2 := kit.NewLabel("l", kit.LabelOpts{}), kit.NewLabel("r", kit.LabelOpts{})
	kit.NewSplitWith(left2, right2)
	require.InDelta(t, 0.4, left2.Weight, 1e-6)
}

func TestZeroValueConfigs(t *testing.T) {
	require.Equal(t, 0, kit.NewColumnWith(kit.StackOpts{Spacing: new(0)}).Spacing)
	require.Equal(t, 0, kit.NewGridWith(kit.GridOpts{Columns: new(0)}).Columns)

	left, right := kit.NewLabel("l", kit.LabelOpts{}), kit.NewLabel("r", kit.LabelOpts{})
	kit.NewSplitWith(left, right, kit.SplitOpts{Factor: new(0.0)})
	require.Zero(t, left.Weight)
	require.InDelta(t, 1, right.Weight, 1e-6)

	sep := kit.NewSeparator(kit.SeparatorOpts{Factor: new(0.0)})
	require.Zero(t, sep.Factor)
	require.InDelta(t, 0.5, kit.NewSeparator(kit.SeparatorOpts{}).Factor, 1e-9)

	sc := kit.NewScrollView(nil, kit.ScrollOpts{Rows: new(0.0)})
	require.Equal(t, 0, sc.Rows)
	require.Equal(t, 8, kit.NewScrollView(nil).Rows)
}

func TestColor3(t *testing.T) {
	require.Equal(t, kit.Color{0.1, 0.2, 0.3, 1}, kit.Color3(0.1, 0.2, 0.3))
}

func TestTextCallbacksThroughBind(t *testing.T) {
	root := kit.NewColumn()
	ctx := coretest.Bind(root)

	var gotText string
	tf := text.NewTextField("", "", text.TextOpts{OnChange: func(s string) { gotText = s }})
	root.Add(tf)
	tf.SetValueString("abc")
	require.Equal(t, "abc", gotText)

	var gotArea string
	ta := text.NewTextArea("", text.TextAreaOpts{OnChange: func(s string) { gotArea = s }})
	root.Add(ta)
	ctx.Configure(300, 240)
	ctx.FocusNode(ta)
	ctx.Key("x", "x", 0)
	require.Equal(t, "x", gotArea)
}

func TestNumberAndBooleanCallbacks(t *testing.T) {
	root := kit.NewColumn()
	ctx := coretest.Bind(root)

	numberEvents, lastNumber := 0, -1.0
	num := number.NewNumberField("Count", 5, number.NumberOpts{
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
	menus.Bind(ctx) // idempotent: no second dispatcher
	num.SetValue(8)
	require.Equal(t, 2, numberEvents)
	kit.Unbind(ctx)
	num.SetValue(9)
	require.Equal(t, 2, numberEvents)
	menus.Bind(ctx)
	num.SetValue(10)
	require.Equal(t, 3, numberEvents)
	require.InDelta(t, 10, lastNumber, 1e-9)

	checkSliderAndBooleans(t, root)

	_ = ctx
}

func TestButtonClick(t *testing.T) {
	root := kit.NewColumn()
	ctx := coretest.Bind(root)
	clicks := 0
	btn := controls.NewButton("Run", controls.ButtonOpts{Icon: "PLAY", OnClick: func() { clicks++ }})
	root.Add(btn)
	require.Equal(t, "button", btn.Type())
	require.Equal(t, "Run", btn.Text)
	require.Equal(t, kit.IconsLookup("PLAY"), btn.Icon)

	kit.Click(btn)
	require.Equal(t, 1, clicks)

	kit.NodeKey(btn, &kit.InputEvent{Keysym: "Return"})
	require.Equal(t, 2, clicks)

	off := controls.NewButton("Off", controls.ButtonOpts{Disabled: true, OnClick: func() { clicks++ }})
	root.Add(off)
	kit.Click(off)
	kit.NodeKey(off, &kit.InputEvent{Keysym: "Return"})
	require.Equal(t, 2, clicks)

	ib := controls.NewIconButton("ADD", controls.IconButtonOpts{OnClick: func() { clicks++ }})
	require.False(t, ib.Emboss)
	kit.Click(ib)
	require.Equal(t, 3, clicks)

	_ = ctx
}

func TestTabsPanelAndSidebar(t *testing.T) {
	kit.SetAnimations(false)
	t.Cleanup(func() { kit.SetAnimations(true) })

	pageA, pageB := kit.NewColumn(), kit.NewColumn()
	pageA.Add(kit.NewLabel("A", kit.LabelOpts{}))
	pageB.Add(kit.NewLabel("B", kit.LabelOpts{}))
	changed := -1
	tabs := panel.NewTabsWith([]panel.Tab{{Title: "One", Page: pageA}, {Title: "Two", Page: pageB}},
		panel.TabsOpts{Current: 0, OnChange: func(i int) { changed = i }})
	require.Equal(t, "tabs", tabs.Type())
	require.Equal(t, []string{"One", "Two"}, tabs.Items)
	require.Len(t, tabs.Kids, 2)
	require.Equal(t, 0, tabs.Current)
	require.Equal(t, 0, tabs.Current)

	root := kit.NewColumn(tabs)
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

	checkPanelToggle(t)

	checkPanelReorder(t)

	checkPanelPin(t)

	checkSidebarTabs(t)
}

func TestProgressSeparatorAndScroll(t *testing.T) {
	pr := meter.NewProgress(0.6, meter.ProgressOpts{Text: "60%"})
	require.Equal(t, "progress", pr.Type())
	require.InDelta(t, 0.6, pr.Factor, 1e-9)
	require.Equal(t, "60%", pr.Text)

	sep := kit.NewSeparator(kit.SeparatorOpts{Factor: new(2.0), Line: true})
	require.Equal(t, "separator", sep.Type())
	require.InDelta(t, 2, sep.Factor, 1e-9)
	require.True(t, sep.Line)
	sp := kit.NewSpacer(kit.Opts{})
	require.InDelta(t, 1, sp.Factor, 1e-9)
	require.InDelta(t, 1, sp.Weight, 1e-6)

	tall := kit.NewColumn(kit.NewLabel("row", kit.LabelOpts{}))
	sc := kit.NewScrollView(tall, kit.ScrollOpts{Rows: new(4.0)})
	require.Equal(t, "scroll", sc.Type())
	require.Equal(t, 4, sc.Rows)
	require.Same(t, tall, sc.Child(0))
	sc2 := kit.NewScrollView(nil, kit.ScrollOpts{Height: 90})
	require.InDelta(t, 90.0/float64(kit.Unit()), sc2.HeightUnits, 1e-6)

	sbar := kit.NewScrollbar(kit.ScrollbarOpts{Fixed: true, First: 0.25, Last: 0.5})
	require.Equal(t, "scrollbar", sbar.Type())
	require.InDelta(t, 0.25, sbar.Value, 1e-9)
	require.InDelta(t, 0.5, sbar.Factor, 1e-9)
	require.Zero(t, sbar.Weight)
	hbar := kit.NewScrollbar(kit.ScrollbarOpts{Horizontal: true})
	require.False(t, hbar.Vertical)

	cv := kit.NewCanvas(kit.Opts{})
	require.Equal(t, "canvas", cv.Type())
}

func checkSliderAndBooleans(t *testing.T, root *kit.Column) {
	t.Helper()
	var sliderValue float64
	sl := number.NewNumberSlider("Amount", 2, number.NumberOpts{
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
	cb := controls.NewCheckbox("Check", true, controls.CheckOpts{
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
	tg := controls.NewToggle(
		"Toggle",
		false,
		controls.CheckOpts{Icon: "CHECKMARK", OnChange: func(v bool) { toggled = v }},
	)
	root.Add(tg)
	tg.SetValue(1)
	require.True(t, toggled)
	require.Equal(t, kit.IconsLookup("CHECKMARK"), tg.Icon)

	dec := controls.NewDecorator(true, controls.CheckOpts{})
	root.Add(dec)
	require.Equal(t, "decorator", dec.Type())
	require.InDelta(t, 1, dec.Value, 1e-9)
}

func checkPanelToggle(t *testing.T) {
	t.Helper()
	opened := true
	hdr := controls.NewButton("H", controls.ButtonOpts{})
	p := panel.NewPanelWith(
		"First",
		panel.PanelOpts{Header: []kit.Widget{hdr}, OnToggle: func(open bool) { opened = open }},
		kit.NewLabel("inside", kit.LabelOpts{}),
	)
	require.Equal(t, "panel", p.Type())
	require.Equal(t, "First", p.Text)
	body := p.Body
	require.NotNil(t, body)
	require.Len(t, body.Kids, 1)
	require.Equal(t, "inside", kit.As[*kit.Label](body.Child(0)).Text)
	require.Same(t, body, p.Child(0))
	require.Same(t, hdr, p.Child(1))

	root2 := kit.NewColumn(p)
	ctx2 := coretest.Bind(root2)
	ctx2.Configure(400, 300)
	ctx2.Press(p.X+5, p.Y+5, 0)
	ctx2.Release(p.X+5, p.Y+5, 0)
	require.False(t, opened)
	require.True(t, p.Collapsed)
}

func checkPanelReorder(t *testing.T) {
	t.Helper()
	movedFrom, movedTo := -1, -1
	p1 := panel.NewPanelWith("One", panel.PanelOpts{OnMove: func(f, to int) { movedFrom, movedTo = f, to }},
		kit.NewLabel("a", kit.LabelOpts{}))
	p2 := panel.NewPanel("Two", kit.NewLabel("b", kit.LabelOpts{}))
	orderRoot := kit.NewColumn(p1, p2)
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

	cp := panel.NewPanelWith("Closed", panel.PanelOpts{Collapsed: true, Pinned: true, Category: "Cat"})
	require.True(t, cp.Collapsed)
	require.True(t, cp.Pinned)
	require.Equal(t, "Cat", cp.Category)
	require.Empty(t, cp.Body.Kids)
}

func checkPanelPin(t *testing.T) {
	t.Helper()
	pinned := false
	pinPanel := panel.NewPanelWith("Pin", panel.PanelOpts{Category: "One", OnPin: func(v bool) { pinned = v }},
		kit.NewLabel("pin", kit.LabelOpts{}))
	other := panel.NewPanelWith("Other", panel.PanelOpts{Category: "Two"}, kit.NewLabel("other", kit.LabelOpts{}))
	pinSide := screen.NewSidebarWith([]kit.Widget{pinPanel, other})
	ctxPin := coretest.Bind(pinSide)
	ctxPin.Configure(240, 300)
	ctxPin.Press(pinPanel.X+5, pinPanel.Y+5, kit.Shift)
	ctxPin.Release(pinPanel.X+5, pinPanel.Y+5, kit.Shift)
	require.True(t, pinned)
	require.True(t, pinPanel.Pinned)
}

func checkSidebarTabs(t *testing.T) {
	t.Helper()
	sideChanged := -1
	sb := screen.NewSidebarWith([]kit.Widget{
		panel.NewPanelWith("A", panel.PanelOpts{Category: "One"}, kit.NewLabel("a", kit.LabelOpts{})),
		panel.NewPanelWith("B", panel.PanelOpts{Category: "Two"}, kit.NewLabel("b", kit.LabelOpts{})),
		panel.NewPanelWith("C", panel.PanelOpts{Category: "Two", Pinned: true}),
	}, screen.SidebarOpts{Current: 1, OnChange: func(i int) { sideChanged = i }})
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

	st := panel.NewSideTabs([]panel.SideTab{
		{Icon: "OBJECT_DATA", Title: "Object", Page: kit.NewColumn()},
		{Icon: "MODIFIER", Title: "Modifiers", Page: kit.NewColumn(), Group: true},
	})
	require.Equal(t, []string{"OBJECT_DATA", "MODIFIER"}, st.ItemIconsS)
	require.Equal(t, []string{"Object", "Modifiers"}, st.Items)
	require.Equal(t, []string{"0", "1"}, st.Groups)
	require.Equal(t, 0, st.Current)
	st.SetCurrent(1)
	require.Equal(t, 1, st.Current)
}

func TestVectorFieldOptions(t *testing.T) {
	vec := []float64{1, 2, 3}
	var gotVec []float64
	vf := number.NewVectorField("Location", vec, number.VectorOpts{
		Desc: "axis", Weight: 2, Fill: true, Disabled: true, Hidden: true,
		Axes:     "XY",
		Default:  new(9.0),
		OnChange: func(v []float64) { gotVec = v },
	})
	require.Equal(t, "column", vf.Type())
	require.Len(t, vf.Kids, 2)
	require.Equal(t, "Location", kit.As[*kit.Label](vf.Child(0)).Text)
	block := kit.As[*kit.Column](vf.Child(1))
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

	root := kit.NewColumn(vf)
	ctx := coretest.Bind(root)
	_ = ctx
	x.SetValue(4)
	require.Equal(t, []float64{4, 2, 3}, gotVec)

	def := number.NewVectorField("", []float64{0, 0, 0, 0, 0}, number.VectorOpts{Axes: ""})
	require.Equal(t, "X", kit.As[*number.Number](def.Kids[0].Kids[0]).Label)
	require.Equal(t, "W", kit.As[*number.Number](def.Kids[0].Kids[3]).Label)
	require.Equal(t, "4", kit.As[*number.Number](def.Kids[0].Kids[4]).Label)
}
