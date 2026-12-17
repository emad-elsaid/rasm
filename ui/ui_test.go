// Tests for the declarative facade: the node shapes and properties each
// constructor maps, and the callback wiring through the kit's events.
//
// SPDX-License-Identifier: GPL-3.0-or-later
package ui

import (
	"testing"

	"github.com/emad-elsaid/bui-go/ui/core/coretest"
	"github.com/emad-elsaid/bui-go/ui/widgets"

	"github.com/emad-elsaid/bui-go/kit"
	"github.com/stretchr/testify/require"
)

func iconNames(n *kit.Node) []string {
	names := make([]string, kit.PropStrsCount(n, "icons"))
	for i := range names {
		names[i], _ = kit.PropStrsAt(n, "icons", i)
	}

	return names
}

func TestSwatchFacadeCallback(t *testing.T) {
	var got Color
	sw := widgets.ColorSwatch("Color", Color{}, widgets.SwatchOpts{OnChange: func(c Color) { got = c }})
	ctx := coretest.Bind(Column(sw))
	defer ctx.Free()
	sw.SetValueColor([4]float32{0.1, 0.2, 0.3, 1})
	require.InDelta(t, 0.1, got[0], 1e-6)
	require.InDelta(t, 0.2, got[1], 1e-6)
	require.InDelta(t, 0.3, got[2], 1e-6)
	require.InDelta(t, 1, got[3], 1e-6)
}

func TestStackMapping(t *testing.T) {
	a, b := widgets.Label("a", widgets.LabelOpts{}), widgets.Label("b", widgets.LabelOpts{})
	col := ColumnWith(StackOpts{
		Desc: "tip", Weight: 2, Fill: true, Disabled: true, Hidden: true,
		Align:   true,
		Spacing: new(6),
		Padding: 4,
	}, a, b)
	require.Equal(t, "column", col.Type())
	require.Len(t, col.Kids, 2)
	require.Same(t, a, col.Kids[0])
	require.Same(t, b, col.Kids[1])
	require.Equal(t, "tip", col.Desc)
	require.InDelta(t, 2, col.Weight, 1e-6)
	require.Equal(t, 1, col.Fill)
	require.NotZero(t, col.Flags&kit.NFAlign)
	require.Zero(t, col.Flags&kit.NFEnabled)
	require.Zero(t, col.Flags&kit.NFVisible)
	require.Equal(t, 6, col.Spacing)
	require.Equal(t, 4, col.Padding)

	def := Column()
	require.InDelta(t, 1, def.Weight, 1e-6)
	require.Equal(t, -1, def.Spacing)
	require.Equal(t, 0, def.Padding)
	require.Zero(t, def.Flags&kit.NFAlign)

	row := Row(a)
	require.Equal(t, "row", row.Type())
	box := Box()
	require.Equal(t, "box", box.Type())
	grid := GridWith(GridOpts{Columns: new(3)})
	require.Equal(t, "grid", grid.Type())
	require.Equal(t, 3, grid.Columns)
	require.Equal(t, 2, Grid().Columns)
}

func TestRowWeightsAlignAndPadding(t *testing.T) {
	a := widgets.Label("fixed", widgets.LabelOpts{Fixed: true})
	b := widgets.Label("wide", widgets.LabelOpts{Weight: 2})
	c := widgets.Label("narrow", widgets.LabelOpts{Weight: 1})
	row := RowWith(StackOpts{Spacing: new(5), Padding: 2}, a, b, c)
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

	left, right := widgets.Label("l", widgets.LabelOpts{}), widgets.Label("r", widgets.LabelOpts{})
	sp := Split(left, right, SplitOpts{Factor: new(0.3)})
	require.Equal(t, "split", sp.Type())
	require.InDelta(t, 0.3, left.Weight, 1e-6)
	require.InDelta(t, 0.7, right.Weight, 1e-6)
	left2, right2 := widgets.Label("l", widgets.LabelOpts{}), widgets.Label("r", widgets.LabelOpts{})
	Split(left2, right2)
	require.InDelta(t, 0.4, left2.Weight, 1e-6)
}

func TestZeroValueConfigs(t *testing.T) {
	require.Equal(t, 0, ColumnWith(StackOpts{Spacing: new(0)}).Spacing)
	require.Equal(t, 0, GridWith(GridOpts{Columns: new(0)}).Columns)

	left, right := widgets.Label("l", widgets.LabelOpts{}), widgets.Label("r", widgets.LabelOpts{})
	Split(left, right, SplitOpts{Factor: new(0.0)})
	require.Zero(t, left.Weight)
	require.InDelta(t, 1, right.Weight, 1e-6)

	sep := widgets.Separator(widgets.SeparatorOpts{Factor: new(0.0)})
	require.Zero(t, sep.Factor)
	require.InDelta(t, 0.5, widgets.Separator(widgets.SeparatorOpts{}).Factor, 1e-9)

	sc := ScrollView(nil, ScrollOpts{Rows: new(0.0)})
	require.Equal(t, 0, sc.Rows)
	require.Equal(t, 8, ScrollView(nil).Rows)
}

func TestColor3(t *testing.T) {
	require.Equal(t, Color{0.1, 0.2, 0.3, 1}, Color3(0.1, 0.2, 0.3))
}

func TestTextCallbacksThroughBind(t *testing.T) {
	root := Column()
	ctx := coretest.Bind(root)

	var gotText string
	tf := widgets.TextField("", "", widgets.TextOpts{OnChange: func(s string) { gotText = s }})
	root.Add(tf)
	tf.SetValueString("abc")
	require.Equal(t, "abc", gotText)

	var gotArea string
	ta := widgets.TextArea("", widgets.TextAreaOpts{OnChange: func(s string) { gotArea = s }})
	root.Add(ta)
	ctx.Configure(300, 240)
	ctx.FocusNode(ta)
	ctx.Key("x", "x", 0)
	require.Equal(t, "x", gotArea)
}

func TestNumberAndBooleanCallbacks(t *testing.T) {
	root := Column()
	ctx := coretest.Bind(root)

	numberEvents, lastNumber := 0, -1.0
	num := widgets.NumberField("Count", 5, widgets.NumberOpts{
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
	require.NotZero(t, num.Flags&kit.NFHasMin)
	require.NotZero(t, num.Flags&kit.NFHasMax)
	require.NotZero(t, num.Flags&kit.NFInteger)
	require.InDelta(t, 1, num.Step, 1e-9)
	require.Equal(t, 0, num.Precision)
	require.InDelta(t, 5, num.Defval, 1e-9)

	num.SetValue(7)
	require.Equal(t, 1, numberEvents)
	require.InDelta(t, 7, lastNumber, 1e-9)
	num.SetValue(7) // unchanged: no event
	require.Equal(t, 1, numberEvents)
	Bind(ctx) // idempotent: no second dispatcher
	num.SetValue(8)
	require.Equal(t, 2, numberEvents)
	Unbind(ctx)
	num.SetValue(9)
	require.Equal(t, 2, numberEvents)
	Bind(ctx)
	num.SetValue(10)
	require.Equal(t, 3, numberEvents)
	require.InDelta(t, 10, lastNumber, 1e-9)

	checkSliderAndBooleans(t, root)

	_ = ctx
}

func TestButtonClick(t *testing.T) {
	root := Column()
	ctx := coretest.Bind(root)
	clicks := 0
	btn := widgets.Button("Run", widgets.ButtonOpts{Icon: "PLAY", OnClick: func() { clicks++ }})
	root.Add(btn)
	require.Equal(t, "button", btn.Type())
	require.Equal(t, "Run", btn.Text)
	require.Equal(t, kit.IconsLookup("PLAY"), btn.Icon)

	Click(btn)
	require.Equal(t, 1, clicks)

	kit.NodeKey(btn, &kit.InputEvent{Keysym: "Return"})
	require.Equal(t, 2, clicks)

	off := widgets.Button("Off", widgets.ButtonOpts{Disabled: true, OnClick: func() { clicks++ }})
	root.Add(off)
	Click(off)
	kit.NodeKey(off, &kit.InputEvent{Keysym: "Return"})
	require.Equal(t, 2, clicks)

	ib := widgets.IconButton("ADD", widgets.IconButtonOpts{OnClick: func() { clicks++ }})
	require.Zero(t, ib.Flags&kit.NFEmboss)
	Click(ib)
	require.Equal(t, 3, clicks)

	_ = ctx
}

func TestTabsPanelAndSidebar(t *testing.T) {
	kit.SetAnimations(false)
	t.Cleanup(func() { kit.SetAnimations(true) })

	pageA, pageB := Column(), Column()
	pageA.Add(widgets.Label("A", widgets.LabelOpts{}))
	pageB.Add(widgets.Label("B", widgets.LabelOpts{}))
	changed := -1
	tabs := Tabs([]Tab{{Title: "One", Page: pageA}, {Title: "Two", Page: pageB}},
		TabsOpts{Current: 0, OnChange: func(i int) { changed = i }})
	require.Equal(t, "tabs", tabs.Type())
	require.Equal(t, []string{"One", "Two"}, tabs.Items.V)
	require.Len(t, tabs.Kids, 2)
	require.Equal(t, 0, tabs.Current)
	require.Equal(t, 0, tabs.Current)

	root := Column(tabs)
	ctx := coretest.Bind(root)
	ctx.Configure(400, 300)
	x := tabs.X + int(kit.NewRenderer().TextWidth("One", false)) + 2*kit.Unit() + 2 + 3
	ctx.Press(x, tabs.Y+3, 0)
	ctx.Release(x, tabs.Y+3, 0)
	require.Equal(t, 1, changed)
	require.Equal(t, 1, tabs.Current)
	require.Equal(t, 1, tabs.Current)
	tabs.SetValueInitial(0)
	require.Equal(t, 0, tabs.Current)

	checkPanelToggle(t)

	checkPanelReorder(t)

	checkPanelPin(t)

	checkSidebarTabs(t)
}

func TestProgressSeparatorAndScroll(t *testing.T) {
	pr := widgets.Progress(0.6, widgets.ProgressOpts{Text: "60%"})
	require.Equal(t, "progress", pr.Type())
	require.InDelta(t, 0.6, pr.Factor, 1e-9)
	require.Equal(t, "60%", pr.Text)

	sep := widgets.Separator(widgets.SeparatorOpts{Factor: new(2.0), Line: true})
	require.Equal(t, "separator", sep.Type())
	require.InDelta(t, 2, sep.Factor, 1e-9)
	require.NotZero(t, sep.Flags&kit.NFLine)
	sp := widgets.Spacer(Opts{})
	require.InDelta(t, 1, sp.Factor, 1e-9)
	require.InDelta(t, 1, sp.Weight, 1e-6)

	tall := Column(widgets.Label("row", widgets.LabelOpts{}))
	sc := ScrollView(tall, ScrollOpts{Rows: new(4.0)})
	require.Equal(t, "scroll", sc.Type())
	require.Equal(t, 4, sc.Rows)
	require.Same(t, tall, sc.Kids[0])
	sc2 := ScrollView(nil, ScrollOpts{Height: 90})
	require.InDelta(t, 90.0/float64(kit.Unit()), sc2.HeightUnits, 1e-6)

	sbar := widgets.Scrollbar(widgets.ScrollbarOpts{Fixed: true, First: 0.25, Last: 0.5})
	require.Equal(t, "scrollbar", sbar.Type())
	require.InDelta(t, 0.25, sbar.Value, 1e-9)
	require.InDelta(t, 0.5, sbar.Factor, 1e-9)
	require.Zero(t, sbar.Weight)
	hbar := widgets.Scrollbar(widgets.ScrollbarOpts{Horizontal: true})
	require.Zero(t, hbar.Flags&kit.NFVertical)

	cv := widgets.Canvas(Opts{})
	require.Equal(t, "canvas", cv.Type())
}

func checkSliderAndBooleans(t *testing.T, root *kit.Node) {
	t.Helper()
	var sliderValue float64
	sl := widgets.NumberSlider("Amount", 2, widgets.NumberOpts{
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
	cb := widgets.Checkbox("Check", true, widgets.CheckOpts{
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
	tg := widgets.Toggle("Toggle", false, widgets.CheckOpts{Icon: "CHECKMARK", OnChange: func(v bool) { toggled = v }})
	root.Add(tg)
	tg.SetValue(1)
	require.True(t, toggled)
	require.Equal(t, kit.IconsLookup("CHECKMARK"), tg.Icon)

	dec := widgets.Decorator(true, widgets.CheckOpts{})
	root.Add(dec)
	require.Equal(t, "decorator", dec.Type())
	require.InDelta(t, 1, dec.Value, 1e-9)
}

func checkPanelToggle(t *testing.T) {
	t.Helper()
	opened := true
	hdr := widgets.Button("H", widgets.ButtonOpts{})
	p := PanelWith("First", PanelOpts{Header: []*kit.Node{hdr}, OnToggle: func(open bool) { opened = open }},
		widgets.Label("inside", widgets.LabelOpts{}))
	require.Equal(t, "panel", p.Type())
	require.Equal(t, "First", p.Text)
	body := PanelBody(p)
	require.NotNil(t, body)
	require.Len(t, body.Kids, 1)
	require.Equal(t, "inside", body.Kids[0].Text)
	require.Same(t, body, p.Kids[0])
	require.Same(t, hdr, p.Kids[1])

	root2 := Column(p)
	ctx2 := coretest.Bind(root2)
	ctx2.Configure(400, 300)
	ctx2.Press(p.X+5, p.Y+5, 0)
	ctx2.Release(p.X+5, p.Y+5, 0)
	require.False(t, opened)
	require.NotZero(t, p.Flags&kit.NFCollapsed)
}

func checkPanelReorder(t *testing.T) {
	t.Helper()
	movedFrom, movedTo := -1, -1
	p1 := PanelWith("One", PanelOpts{OnMove: func(f, to int) { movedFrom, movedTo = f, to }},
		widgets.Label("a", widgets.LabelOpts{}))
	p2 := Panel("Two", widgets.Label("b", widgets.LabelOpts{}))
	orderRoot := Column(p1, p2)
	ctxOrder := coretest.Bind(orderRoot)
	ctxOrder.Configure(300, 300)
	gx := p1.X + p1.W - 3
	gy := p1.Y + 5
	ctxOrder.Press(gx, gy, 0)
	ctxOrder.Motion(gx, p2.Y+p2.H/2+2, 0)
	ctxOrder.Release(gx, p2.Y+p2.H/2+2, 0)
	require.Equal(t, 0, movedFrom)
	require.Equal(t, 1, movedTo)
	require.Same(t, p2, orderRoot.Kids[0])
	require.Same(t, p1, orderRoot.Kids[1])

	cp := PanelWith("Closed", PanelOpts{Collapsed: true, Pinned: true, Category: "Cat"})
	require.NotZero(t, cp.Flags&kit.NFCollapsed)
	require.NotZero(t, cp.Flags&kit.NFPinned)
	require.Equal(t, "Cat", cp.Category)
	require.Empty(t, PanelBody(cp).Kids)
}

func checkPanelPin(t *testing.T) {
	t.Helper()
	pinned := false
	pinPanel := PanelWith("Pin", PanelOpts{Category: "One", OnPin: func(v bool) { pinned = v }},
		widgets.Label("pin", widgets.LabelOpts{}))
	other := PanelWith("Other", PanelOpts{Category: "Two"}, widgets.Label("other", widgets.LabelOpts{}))
	pinSide := Sidebar([]*kit.Node{pinPanel, other})
	ctxPin := coretest.Bind(pinSide)
	ctxPin.Configure(240, 300)
	ctxPin.Press(pinPanel.X+5, pinPanel.Y+5, kit.Shift)
	ctxPin.Release(pinPanel.X+5, pinPanel.Y+5, kit.Shift)
	require.True(t, pinned)
	require.NotZero(t, pinPanel.Flags&kit.NFPinned)
}

func checkSidebarTabs(t *testing.T) {
	t.Helper()
	sideChanged := -1
	sb := Sidebar([]*kit.Node{
		PanelWith("A", PanelOpts{Category: "One"}, widgets.Label("a", widgets.LabelOpts{})),
		PanelWith("B", PanelOpts{Category: "Two"}, widgets.Label("b", widgets.LabelOpts{})),
		PanelWith("C", PanelOpts{Category: "Two", Pinned: true}),
	}, SidebarOpts{Current: 1, OnChange: func(i int) { sideChanged = i }})
	require.Equal(t, "sidebar", sb.Type())
	require.Len(t, sb.Kids, 3)
	require.Equal(t, 1, sb.Current)
	require.Equal(t, "One", sb.Kids[0].Category)
	require.Equal(t, "Two", sb.Kids[1].Category)
	require.NotZero(t, sb.Kids[2].Flags&kit.NFPinned)
	require.Equal(t, 1, sb.Current)
	sb.SetValueInitial(0)
	require.Equal(t, 0, sb.Current)
	sb.SetValueInitial(1) // restore for the tab click below

	ctxSide := coretest.Bind(sb)
	ctxSide.Configure(240, 300)
	ctxSide.Press(sb.X+sb.W-10, sb.Y+10, 0)
	ctxSide.Release(sb.X+sb.W-10, sb.Y+10, 0)
	require.Equal(t, 0, sideChanged)
	require.Equal(t, 0, sb.Current)

	st := SideTabs([]SideTab{
		{Icon: "OBJECT_DATA", Title: "Object", Page: Column()},
		{Icon: "MODIFIER", Title: "Modifiers", Page: Column(), Group: true},
	})
	require.Equal(t, []string{"OBJECT_DATA", "MODIFIER"}, iconNames(st))
	require.Equal(t, []string{"Object", "Modifiers"}, st.Items.V)
	require.Equal(t, []string{"0", "1"}, st.Shortcuts.V)
	require.Equal(t, 0, st.Current)
	st.SetValueInitial(1)
	require.Equal(t, 1, st.Current)
}

func TestVectorFieldOptions(t *testing.T) {
	vec := []float64{1, 2, 3}
	var gotVec []float64
	vf := widgets.VectorField("Location", vec, widgets.VectorOpts{
		Desc: "axis", Weight: 2, Fill: true, Disabled: true, Hidden: true,
		Axes:     "XY",
		Default:  new(9.0),
		OnChange: func(v []float64) { gotVec = v },
	})
	require.Equal(t, "column", vf.Type())
	require.Len(t, vf.Kids, 2)
	require.Equal(t, "Location", vf.Kids[0].Text)
	block := vf.Kids[1]
	require.NotZero(t, block.Flags&kit.NFAlign)
	require.Len(t, block.Kids, 3)
	require.Equal(t, "X", block.Kids[0].Label)
	require.Equal(t, "Y", block.Kids[1].Label)
	require.Equal(t, "2", block.Kids[2].Label)
	require.InDelta(t, 2, block.Kids[0].Weight, 1e-6)
	require.Equal(t, 1, block.Kids[0].Fill)
	require.Equal(t, "axis", block.Kids[0].Desc)
	require.Zero(t, block.Kids[0].Flags&kit.NFEnabled)
	require.Zero(t, block.Kids[0].Flags&kit.NFVisible)
	require.InDelta(t, 9, block.Kids[0].Defval, 1e-9)
	require.InDelta(t, 9, block.Kids[2].Defval, 1e-9)
	require.NotZero(t, block.Flags&kit.NFVector)
	require.Len(t, block.Kids[0].Linked, 2)
	require.Same(t, block.Kids[1], block.Kids[0].Linked[0])
	require.InDelta(t, 1, vf.Weight, 1e-6)
	require.Empty(t, vf.Desc)

	root := Column(vf)
	ctx := coretest.Bind(root)
	_ = ctx
	block.Kids[0].SetValue(4)
	require.Equal(t, []float64{4, 2, 3}, gotVec)

	def := widgets.VectorField("", []float64{0, 0, 0, 0, 0}, widgets.VectorOpts{Axes: ""})
	require.Equal(t, "X", def.Kids[0].Kids[0].Label)
	require.Equal(t, "W", def.Kids[0].Kids[3].Label)
	require.Equal(t, "4", def.Kids[0].Kids[4].Label)
}
