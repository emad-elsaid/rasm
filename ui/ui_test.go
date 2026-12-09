// Tests for the declarative facade: the node shapes and properties each
// constructor maps, and the callback wiring through the kit's events.
//
// SPDX-License-Identifier: GPL-3.0-or-later
package ui

import (
	"testing"

	"github.com/emad-elsaid/bui-go/kit"
	"github.com/stretchr/testify/require"
)

func bind(root *kit.Node) *kit.Context {
	ctx := kit.NewContext(root)
	Bind(ctx)
	return ctx
}

func TestStackMapping(t *testing.T) {
	a, b := Label("a", LabelOpts{}), Label("b", LabelOpts{})
	col := Column(StackOpts{
		Opts:    Opts{Desc: "tip", Weight: 2, Fill: true, Disabled: true, Hidden: true},
		Align:   true,
		Spacing: Ptr(6),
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

	def := Column(StackOpts{})
	require.InDelta(t, 1, def.Weight, 1e-6)
	require.Equal(t, -1, def.Spacing)
	require.Equal(t, 0, def.Padding)
	require.Zero(t, def.Flags&kit.NFAlign)

	row := Row(StackOpts{}, a)
	require.Equal(t, "row", row.Type())
	box := Box(StackOpts{})
	require.Equal(t, "box", box.Type())
	grid := Grid(GridOpts{Columns: Ptr(3)})
	require.Equal(t, "grid", grid.Type())
	require.Equal(t, 3, grid.Columns)
	require.Equal(t, 2, Grid(GridOpts{}).Columns)
}

func TestRowWeightsAlignAndPadding(t *testing.T) {
	a := Label("fixed", LabelOpts{Opts: Opts{Fixed: true}})
	b := Label("wide", LabelOpts{Opts: Opts{Weight: 2}})
	c := Label("narrow", LabelOpts{Opts: Opts{Weight: 1}})
	row := Row(StackOpts{Spacing: Ptr(5), Padding: 2}, a, b, c)
	require.Zero(t, a.Weight)
	require.InDelta(t, 2, b.Weight, 1e-6)
	require.InDelta(t, 1, c.Weight, 1e-6)

	ctx := kit.NewContext(row)
	ctx.Configure(400, 120)
	require.Equal(t, 2, a.X)
	require.Equal(t, a.X+a.W+5, b.X)
	require.Equal(t, b.X+b.W+5, c.X)
	require.LessOrEqual(t, absInt(b.W-2*c.W), 1)
	require.InDelta(t, 400-2*2-a.W-2*5, b.W+c.W, 1)

	left, right := Label("l", LabelOpts{}), Label("r", LabelOpts{})
	sp := Split(left, right, Ptr(0.3), StackOpts{})
	require.Equal(t, "split", sp.Type())
	require.InDelta(t, 0.3, left.Weight, 1e-6)
	require.InDelta(t, 0.7, right.Weight, 1e-6)
	left2, right2 := Label("l", LabelOpts{}), Label("r", LabelOpts{})
	Split(left2, right2, nil, StackOpts{})
	require.InDelta(t, 0.4, left2.Weight, 1e-6)
}

func TestZeroValueConfigs(t *testing.T) {
	require.Equal(t, 0, Column(StackOpts{Spacing: Ptr(0)}).Spacing)
	require.Equal(t, 0, Grid(GridOpts{Columns: Ptr(0)}).Columns)

	left, right := Label("l", LabelOpts{}), Label("r", LabelOpts{})
	Split(left, right, Ptr(0.0), StackOpts{})
	require.Zero(t, left.Weight)
	require.InDelta(t, 1, right.Weight, 1e-6)

	sep := Separator(SeparatorOpts{Factor: Ptr(0.0)})
	require.Zero(t, sep.Factor)
	require.InDelta(t, 0.5, Separator(SeparatorOpts{}).Factor, 1e-9)

	sc := ScrollView(nil, ScrollOpts{Rows: Ptr(0.0)})
	require.Equal(t, 0, sc.Rows)
	require.Equal(t, 8, ScrollView(nil, ScrollOpts{}).Rows)
}

func absInt(v int) int {
	if v < 0 {
		return -v
	}
	return v
}

func TestLabelAndTextMapping(t *testing.T) {
	col := Color{1, 0.5, 0.25, 1}
	n := Label("Hi", LabelOpts{
		Opts:  Opts{Desc: "d"},
		Icon:  "CHECKMARK",
		Align: AlignCenter,
		Color: &col,
		Bold:  true,
	})
	require.Equal(t, "label", n.Type())
	require.Equal(t, "Hi", n.Text)
	require.Equal(t, kit.IconsLookup("CHECKMARK"), n.Icon)
	require.Equal(t, kit.AlignCenter, n.Align)
	require.True(t, n.HasColorText)
	require.Equal(t, [4]uint8{255, 128, 64, 255}, n.ColorText)
	require.NotZero(t, n.Flags&kit.NFBold)
	require.Equal(t, "d", n.Desc)
	require.Zero(t, Label("x", LabelOpts{}).Align)

	require.Equal(t, Color{0.1, 0.2, 0.3, 1}, Color3(0.1, 0.2, 0.3))

	tf := TextField("Name", "Cube", TextOpts{
		Placeholder: "type", Icon: "FILE", Live: true,
	})
	require.Equal(t, "text", tf.Type())
	require.Equal(t, "Name", tf.Label)
	require.Equal(t, "Cube", tf.Text)
	require.Equal(t, "type", tf.Placeholder)
	require.Equal(t, kit.IconsLookup("FILE"), tf.Icon)
	require.NotZero(t, tf.Flags&kit.NFLive)

	sf := SearchField("", TextOpts{})
	require.Equal(t, "search", sf.Type())
	require.Equal(t, "Search", sf.Placeholder)

	ta := TextArea("one\ntwo", TextAreaOpts{Rows: 4})
	require.Equal(t, "textarea", ta.Type())
	require.Equal(t, 4, ta.Rows)
	text, _ := kit.GetStr(ta, "value")
	require.Equal(t, "one\ntwo", text)

	hk := HotkeyField("Key", "Ctrl K", TextOpts{})
	require.Equal(t, "hotkey", hk.Type())
	require.Equal(t, "Ctrl K", hk.Text)
}

func TestTextCallbacksThroughBind(t *testing.T) {
	root := Column(StackOpts{})
	ctx := bind(root)

	var gotText string
	tf := TextField("", "", TextOpts{OnChange: func(s string) { gotText = s }})
	root.Add(tf)
	kit.SetStr(tf, "set_value", "abc")
	require.Equal(t, "abc", gotText)

	var gotArea string
	ta := TextArea("", TextAreaOpts{OnChange: func(s string) { gotArea = s }})
	root.Add(ta)
	ctx.Configure(300, 240)
	ctx.FocusNode(ta)
	ctx.Key("x", "x", 0)
	require.Equal(t, "x", gotArea)
}

func TestNumberAndBooleanCallbacks(t *testing.T) {
	root := Column(StackOpts{})
	ctx := bind(root)

	numberEvents, lastNumber := 0, -1.0
	num := NumberField("Count", 5, NumberOpts{
		Min: Ptr(0.0), Max: Ptr(100.0), Integer: true,
		OnChange: func(v float64) { numberEvents++; lastNumber = v },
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

	kit.SetNum(num, "set_value", 7)
	require.Equal(t, 1, numberEvents)
	require.InDelta(t, 7, lastNumber, 1e-9)
	kit.SetNum(num, "set_value", 7) // unchanged: no event
	require.Equal(t, 1, numberEvents)
	Bind(ctx) // idempotent: no second dispatcher
	kit.SetNum(num, "set_value", 8)
	require.Equal(t, 2, numberEvents)
	Unbind(ctx)
	kit.SetNum(num, "set_value", 9)
	require.Equal(t, 2, numberEvents)
	Bind(ctx)
	kit.SetNum(num, "set_value", 10)
	require.Equal(t, 3, numberEvents)
	require.InDelta(t, 10, lastNumber, 1e-9)

	var sliderValue float64
	sl := NumberSlider("Amount", 2, NumberOpts{
		Min: Ptr(-5.0), Max: Ptr(5.0),
		OnChange: func(v float64) { sliderValue = v },
	})
	root.Add(sl)
	require.Equal(t, "slider", sl.Type())
	require.InDelta(t, -5, sl.Vmin, 1e-9)
	require.InDelta(t, 5, sl.Vmax, 1e-9)
	kit.SetNum(sl, "set_value", 3)
	require.InDelta(t, 3, sliderValue, 1e-9)

	var checked bool
	cb := Checkbox("Check", true, CheckOpts{
		Default:  Ptr(false),
		OnChange: func(v bool) { checked = v },
	})
	root.Add(cb)
	require.Equal(t, "checkbox", cb.Type())
	require.InDelta(t, 1, cb.Value, 1e-9)
	require.InDelta(t, 0, cb.Defval, 1e-9)
	kit.SetNum(cb, "set_value", 0)
	require.False(t, checked)

	var toggled bool
	tg := Toggle("Toggle", false, CheckOpts{Icon: "CHECKMARK", OnChange: func(v bool) { toggled = v }})
	root.Add(tg)
	kit.SetNum(tg, "set_value", 1)
	require.True(t, toggled)
	require.Equal(t, kit.IconsLookup("CHECKMARK"), tg.Icon)

	dec := Decorator(true, CheckOpts{})
	root.Add(dec)
	require.Equal(t, "decorator", dec.Type())
	require.InDelta(t, 1, dec.Value, 1e-9)

	_ = ctx
}

func TestButtonClick(t *testing.T) {
	root := Column(StackOpts{})
	ctx := bind(root)
	clicks := 0
	btn := Button("Run", ButtonOpts{Icon: "PLAY", OnClick: func() { clicks++ }})
	root.Add(btn)
	require.Equal(t, "button", btn.Type())
	require.Equal(t, "Run", btn.Text)
	require.Equal(t, kit.IconsLookup("PLAY"), btn.Icon)

	Click(btn)
	require.Equal(t, 1, clicks)

	kit.NodeKey(btn, &kit.InputEvent{Keysym: "Return"})
	require.Equal(t, 2, clicks)

	off := Button("Off", ButtonOpts{Opts: Opts{Disabled: true}, OnClick: func() { clicks++ }})
	root.Add(off)
	Click(off)
	kit.NodeKey(off, &kit.InputEvent{Keysym: "Return"})
	require.Equal(t, 2, clicks)

	ib := IconButton("ADD", IconButtonOpts{OnClick: func() { clicks++ }})
	require.Zero(t, ib.Flags&kit.NFEmboss)
	Click(ib)
	require.Equal(t, 3, clicks)

	_ = ctx
}

func TestTabsPanelAndSidebar(t *testing.T) {
	kit.SetAnimations(false)
	t.Cleanup(func() { kit.SetAnimations(true) })

	pageA, pageB := Column(StackOpts{}), Column(StackOpts{})
	pageA.Add(Label("A", LabelOpts{}))
	pageB.Add(Label("B", LabelOpts{}))
	changed := -1
	tabs := Tabs([]Tab{{Title: "One", Page: pageA}, {Title: "Two", Page: pageB}},
		TabsOpts{Current: 0, OnChange: func(i int) { changed = i }})
	require.Equal(t, "tabs", tabs.Type())
	require.Equal(t, []string{"One", "Two"}, tabs.Items.V)
	require.Len(t, tabs.Kids, 2)
	require.Equal(t, 0, tabs.Current)
	require.InDelta(t, 0, kit.GetNum(tabs, "value"), 1e-9)

	root := Column(StackOpts{}, tabs)
	ctx := bind(root)
	ctx.Configure(400, 300)
	x := tabs.X + int(kit.NewRenderer().TextWidth("One", false)) + 2*kit.Unit() + 2 + 3
	ctx.Press(x, tabs.Y+3, 0)
	ctx.Release(x, tabs.Y+3, 0)
	require.Equal(t, 1, changed)
	require.Equal(t, 1, tabs.Current)
	require.InDelta(t, 1, kit.GetNum(tabs, "value"), 1e-9)
	kit.SetNum(tabs, "value", 0)
	require.Equal(t, 0, tabs.Current)

	opened := true
	hdr := Button("H", ButtonOpts{})
	p := Panel("First", PanelOpts{Header: []*kit.Node{hdr}, OnToggle: func(open bool) { opened = open }},
		Label("inside", LabelOpts{}))
	require.Equal(t, "panel", p.Type())
	require.Equal(t, "First", p.Text)
	body := PanelBody(p)
	require.NotNil(t, body)
	require.Len(t, body.Kids, 1)
	require.Equal(t, "inside", body.Kids[0].Text)
	require.Same(t, body, p.Kids[0])
	require.Same(t, hdr, p.Kids[1])

	root2 := Column(StackOpts{}, p)
	ctx2 := bind(root2)
	ctx2.Configure(400, 300)
	ctx2.Press(p.X+5, p.Y+5, 0)
	ctx2.Release(p.X+5, p.Y+5, 0)
	require.False(t, opened)
	require.NotZero(t, p.Flags&kit.NFCollapsed)

	movedFrom, movedTo := -1, -1
	p1 := Panel("One", PanelOpts{OnMove: func(f, to int) { movedFrom, movedTo = f, to }},
		Label("a", LabelOpts{}))
	p2 := Panel("Two", PanelOpts{}, Label("b", LabelOpts{}))
	orderRoot := Column(StackOpts{}, p1, p2)
	ctxOrder := bind(orderRoot)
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

	cp := Panel("Closed", PanelOpts{Collapsed: true, Pinned: true, Category: "Cat"})
	require.NotZero(t, cp.Flags&kit.NFCollapsed)
	require.NotZero(t, cp.Flags&kit.NFPinned)
	require.Equal(t, "Cat", cp.Category)
	require.Empty(t, PanelBody(cp).Kids)

	pinned := false
	pinPanel := Panel("Pin", PanelOpts{Category: "One", OnPin: func(v bool) { pinned = v }},
		Label("pin", LabelOpts{}))
	other := Panel("Other", PanelOpts{Category: "Two"}, Label("other", LabelOpts{}))
	pinSide := Sidebar([]*kit.Node{pinPanel, other}, SidebarOpts{})
	ctxPin := bind(pinSide)
	ctxPin.Configure(240, 300)
	ctxPin.Press(pinPanel.X+5, pinPanel.Y+5, kit.Shift)
	ctxPin.Release(pinPanel.X+5, pinPanel.Y+5, kit.Shift)
	require.True(t, pinned)
	require.NotZero(t, pinPanel.Flags&kit.NFPinned)

	sideChanged := -1
	sb := Sidebar([]*kit.Node{
		Panel("A", PanelOpts{Category: "One"}, Label("a", LabelOpts{})),
		Panel("B", PanelOpts{Category: "Two"}, Label("b", LabelOpts{})),
		Panel("C", PanelOpts{Category: "Two", Pinned: true}),
	}, SidebarOpts{Current: 1, OnChange: func(i int) { sideChanged = i }})
	require.Equal(t, "sidebar", sb.Type())
	require.Len(t, sb.Kids, 3)
	require.Equal(t, 1, sb.Current)
	require.Equal(t, "One", sb.Kids[0].Category)
	require.Equal(t, "Two", sb.Kids[1].Category)
	require.NotZero(t, sb.Kids[2].Flags&kit.NFPinned)
	require.InDelta(t, 1, kit.GetNum(sb, "value"), 1e-9)
	kit.SetNum(sb, "value", 0)
	require.Equal(t, 0, sb.Current)
	kit.SetNum(sb, "value", 1) // restore for the tab click below

	ctxSide := bind(sb)
	ctxSide.Configure(240, 300)
	ctxSide.Press(sb.X+sb.W-10, sb.Y+10, 0)
	ctxSide.Release(sb.X+sb.W-10, sb.Y+10, 0)
	require.Equal(t, 0, sideChanged)
	require.Equal(t, 0, sb.Current)

	st := SideTabs([]SideTab{
		{Icon: "OBJECT_DATA", Title: "Object", Page: Column(StackOpts{})},
		{Icon: "MODIFIER", Title: "Modifiers", Page: Column(StackOpts{}), Group: true},
	}, TabsOpts{})
	require.Equal(t, []string{"OBJECT_DATA", "MODIFIER"}, st.ItemIconsS.V)
	require.Equal(t, []string{"Object", "Modifiers"}, st.Items.V)
	require.Equal(t, []string{"0", "1"}, st.Shortcuts.V)
	require.InDelta(t, 0, kit.GetNum(st, "value"), 1e-9)
	kit.SetNum(st, "value", 1)
	require.Equal(t, 1, st.Current)
}

func TestChoiceAndMenuMapping(t *testing.T) {
	var picked string
	dd := Dropdown("Mode", []string{"Object", "Edit", "Sculpt"}, "Edit", DropdownOpts{
		ChoiceOpts: ChoiceOpts{Icons: []string{"X", "Y", "Z"}, OnChange: func(v string) { picked = v }},
	})
	require.Equal(t, "dropdown", dd.Type())
	require.Equal(t, "Mode", dd.Label)
	require.Equal(t, []string{"Object", "Edit", "Sculpt"}, dd.Items.V)
	require.Equal(t, 1, int(dd.Value))
	require.Equal(t, []string{"X", "Y", "Z"}, dd.ItemIconsS.V)
	require.Equal(t, 1, int(dd.Defval))

	root := Column(StackOpts{}, dd)
	ctx := bind(root)
	kit.SetNum(dd, "set_value", 2)
	require.Equal(t, "Sculpt", picked)
	_ = ctx

	en := EnumRow("Axis", []string{"X", "Y"}, "Y", EnumOpts{Vertical: true, IconOnly: true})
	require.Equal(t, "enum", en.Type())
	require.NotZero(t, en.Flags&kit.NFVertical)
	require.NotZero(t, en.Flags&kit.NFIconOnly)
	require.Equal(t, 1, int(en.Value))

	type token struct{ name string }
	ref1, ref2 := &token{"one"}, &token{"two"}
	data1 := map[string]int{"id": 1}
	subClicks, topClicks := 0, 0
	items := []MenuItem{
		{Text: "New", Icon: "FILE", Shortcut: "Ctrl N", Checked: Checked(false),
			Data: data1, Ref: ref1, OnClick: func() { topClicks++ }},
		{Text: "More", Sub: []MenuItem{
			{Text: "Child", Data: "child", Ref: ref2, OnClick: func() { subClicks++ }},
		}},
		MenuSeparator(),
		{Text: "Off", Disabled: true},
	}
	spec := menuSpec(items)
	require.Len(t, spec, 4)
	require.Equal(t, "New", spec[0].Text)
	require.Equal(t, kit.IconsLookup("FILE"), spec[0].Icon)
	require.Equal(t, "Ctrl N", spec[0].Shortcut)
	require.Equal(t, 0, spec[0].Checked)
	require.Equal(t, 1, spec[0].Enabled)
	require.Equal(t, data1, spec[0].Data)
	require.Same(t, ref1, spec[0].Ref)
	require.Len(t, spec[1].Sub, 1)
	require.Equal(t, "Child", spec[1].Sub[0].Text)
	require.Equal(t, "child", spec[1].Sub[0].Data)
	require.Same(t, ref2, spec[1].Sub[0].Ref)
	require.Equal(t, "-", spec[2].Text)
	require.Equal(t, 0, spec[3].Enabled)
	require.Equal(t, -1, spec[3].Checked)
	spec[0].Fn(nil)
	spec[1].Sub[0].Fn(nil)
	require.Equal(t, 1, topClicks)
	require.Equal(t, 1, subClicks)

	mb := MenuButton("File", items, MenuButtonOpts{Icon: "FILE"})
	require.Equal(t, "menubutton", mb.Type())
	require.Equal(t, "File", mb.Text)
	require.Equal(t, kit.IconsLookup("FILE"), mb.Icon)

	right := Label("right", LabelOpts{})
	bar := MenuBar(MenuBarOpts{Right: []*kit.Node{right}}, mb,
		MenuButton("Edit", nil, MenuButtonOpts{}))
	require.Equal(t, "menubar", bar.Type())
	require.Len(t, bar.Kids, 3)
	require.Zero(t, right.Weight)
}

func TestSwatchAndMeter(t *testing.T) {
	var got Color
	sw := ColorSwatch("Color", Color{2, -1, 0.5, 2}, SwatchOpts{
		Picker: "square", NoAlpha: true,
		OnChange: func(c Color) { got = c },
	})
	require.Equal(t, "swatch", sw.Type())
	require.Equal(t, "Color", sw.Label)
	require.InDelta(t, 1, sw.Color[0], 1e-6)
	require.InDelta(t, 0, sw.Color[1], 1e-6)
	require.InDelta(t, 0.5, sw.Color[2], 1e-6)
	require.InDelta(t, 1, sw.Color[3], 1e-6)
	require.NotZero(t, sw.Flags&kit.NFSquare)
	require.Zero(t, sw.Flags&kit.NFAlpha)

	root := Column(StackOpts{}, sw)
	_ = bind(root)
	kit.SetColor(sw, "set_value", [4]float32{0.1, 0.2, 0.3, 1})
	require.InDelta(t, 0.1, got[0], 1e-6)
	require.InDelta(t, 0.2, got[1], 1e-6)
	require.InDelta(t, 0.3, got[2], 1e-6)
	require.InDelta(t, 1, got[3], 1e-6)

	m := Meter(3, MeterOpts{
		Min: Ptr(-10.0), Max: Ptr(10.0),
		Low: Ptr(-2.0), High: Ptr(4.0), Optimum: Ptr(0.0),
	})
	require.Equal(t, "meter", m.Type())
	require.InDelta(t, -10, m.Vmin, 1e-9)
	require.InDelta(t, 10, m.Vmax, 1e-9)
	require.InDelta(t, 3, m.Value, 1e-9)
	for key, want := range map[string]float64{"low": -2, "high": 4, "optimum": 0} {
		gotV, ok := kit.MeterGetNum(m, key)
		require.True(t, ok)
		require.InDelta(t, want, gotV, 1e-9)
	}
}

func TestProgressSeparatorScrollAndVector(t *testing.T) {
	pr := Progress(0.6, ProgressOpts{Text: "60%"})
	require.Equal(t, "progress", pr.Type())
	require.InDelta(t, 0.6, pr.Factor, 1e-9)
	require.Equal(t, "60%", pr.Text)

	sep := Separator(SeparatorOpts{Factor: Ptr(2.0), Line: true})
	require.Equal(t, "separator", sep.Type())
	require.InDelta(t, 2, sep.Factor, 1e-9)
	require.NotZero(t, sep.Flags&kit.NFLine)
	sp := Spacer(Opts{})
	require.InDelta(t, 1, sp.Factor, 1e-9)
	require.InDelta(t, 1, sp.Weight, 1e-6)

	tall := Column(StackOpts{}, Label("row", LabelOpts{}))
	sc := ScrollView(tall, ScrollOpts{Rows: Ptr(4.0)})
	require.Equal(t, "scroll", sc.Type())
	require.Equal(t, 4, sc.Rows)
	require.Same(t, tall, sc.Kids[0])
	sc2 := ScrollView(nil, ScrollOpts{Height: 90})
	require.InDelta(t, 90.0/float64(kit.Unit()), sc2.HeightUnits, 1e-6)

	vec := []float64{1, 2, 3}
	var gotVec []float64
	vf := VectorField("Location", vec, VectorOpts{
		Opts:     Opts{Desc: "axis", Weight: 2, Fill: true, Disabled: true, Hidden: true},
		Axes:     "XY",
		Default:  Ptr(9.0),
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

	root := Column(StackOpts{}, vf)
	ctx := bind(root)
	_ = ctx
	kit.SetNum(block.Kids[0], "set_value", 4)
	require.Equal(t, []float64{4, 2, 3}, gotVec)

	def := VectorField("", []float64{0, 0, 0, 0, 0}, VectorOpts{Axes: ""})
	require.Equal(t, "X", def.Kids[0].Kids[0].Label)
	require.Equal(t, "W", def.Kids[0].Kids[3].Label)
	require.Equal(t, "4", def.Kids[0].Kids[4].Label)

	sbar := Scrollbar(ScrollbarOpts{Opts: Opts{Fixed: true}, First: 0.25, Last: 0.5})
	require.Equal(t, "scrollbar", sbar.Type())
	require.InDelta(t, 0.25, sbar.Value, 1e-9)
	require.InDelta(t, 0.5, sbar.Factor, 1e-9)
	require.Zero(t, sbar.Weight)
	hbar := Scrollbar(ScrollbarOpts{Horizontal: true})
	require.Zero(t, hbar.Flags&kit.NFVertical)

	cv := Canvas(Opts{})
	require.Equal(t, "canvas", cv.Type())
}
