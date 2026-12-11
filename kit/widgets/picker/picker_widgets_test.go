// Tests for the picker widgets: dropdown, enum, swatch, popover, menu
// button and menu bar.
// SPDX-License-Identifier: GPL-3.0-or-later
package picker

import (
	"testing"

	"github.com/emad-elsaid/bui-go/gpu"
	"github.com/emad-elsaid/bui-go/kit"
	"github.com/emad-elsaid/bui-go/kit/widgets/colorpicker"
	_ "github.com/emad-elsaid/bui-go/kit/widgets/leaf"
	"github.com/emad-elsaid/bui-go/kit/widgets/menus"
	_ "github.com/emad-elsaid/bui-go/kit/widgets/number"
	_ "github.com/emad-elsaid/bui-go/kit/widgets/text"
	"github.com/stretchr/testify/require"
)

var testRD = kit.NewRenderer()

func drawRig(w, h int) *gpu.Raster {
	r := gpu.NewRaster(w, h)
	testRD.BeginFrame(r, w, h)
	testRD.ClipReset(w, h)
	return r
}

func pixel(r *gpu.Raster, x, y int) uint32 {
	return r.Pixels()[y*r.Width()+x]
}

func pickerRig(t *testing.T) (*kit.Context, *kit.Node) {
	t.Helper()
	root := kit.NewNode("column")
	ctx := kit.NewContext(root)
	ctx.WinW, ctx.WinH = 320, 200
	root.X, root.Y, root.W, root.H = 0, 0, 320, 200
	return ctx, root
}

func popoverPad() int { return 2 * kit.IRound(0.2*float32(kit.Unit())) }

func TestDropdownMeasureAndDraw(t *testing.T) {
	dd := kit.NewNode("dropdown")
	dd.Items.V = []string{"Alpha", "Beta"}
	dd.ItemIcons = []int{0, kit.IconsLookup("CHECKMARK")}
	dd.Label = "Mode"
	w, h := kit.Natural(dd, testRD)
	widest := testRD.ContentWidth("Beta", dd.ItemIcons[1], false)
	expected := int(widest + testRD.TextWidth("Mode", false) + testRD.TextWidth(": ", false) + 2.5*float32(kit.Unit()))
	require.InDelta(t, expected, w, 1)
	require.Equal(t, kit.Unit(), h)

	iconOnly := kit.NewNode("dropdown")
	iconOnly.Flags |= kit.NFIconOnly
	iconOnly.Items.V = []string{"A"}
	w, h = kit.Natural(iconOnly, testRD)
	require.Equal(t, int(1.6*float32(kit.Unit())), w)
	require.Equal(t, kit.Unit(), h)

	r := drawRig(160, 40)
	dd.X, dd.Y, dd.W, dd.H = 10, 5, 120, kit.Unit()
	dd.Value = 1
	dd.Class.Draw(testRD, dd)
	ink := 0
	for y := dd.Y; y < dd.Y+dd.H; y++ {
		for x := dd.X; x < dd.X+dd.W/2; x++ {
			if pixel(r, x, y) != 0 {
				ink++
			}
		}
	}
	require.Greater(t, ink, 0, "the selected text draws")
	chevron := 0
	for y := dd.Y; y < dd.Y+dd.H; y++ {
		for x := dd.X + dd.W - 6*dd.H/10; x < dd.X+dd.W; x++ {
			if pixel(r, x, y) != 0 {
				chevron++
			}
		}
	}
	require.Greater(t, chevron, 0, "menubut draws its chevron")
}

func TestDropdownPressOpensMenu(t *testing.T) {
	ctx, root := pickerRig(t)
	dd := kit.NewNode("dropdown")
	dd.Items.V = []string{"One", "Two"}
	dd.ItemIcons = []int{0, 7}
	dd.Label = "Mode"
	dd.Value = 1
	root.Add(dd)
	ctx.Layout()

	require.Equal(t, 1, dd.Class.Press(dd, &kit.InputEvent{}))
	require.Equal(t, 1, ctx.PopupCount())
	menu := ctx.Popup(0)
	require.Same(t, dd, ctx.PopupOwner(0))
	require.Equal(t, 2, menus.MenuRowCount(menu))
	require.Equal(t, "One", menus.MenuRowText(menu, 0))
	require.Equal(t, "Two", menus.MenuRowText(menu, 1))
	require.Equal(t, 1, menu.Hot) // the selected row is highlighted by the menu

	// value behavior: wheel step, text round trip, reset
	dd.Class.Step(dd, 1)
	require.InDelta(t, 0, dd.Value, 0)
	dd.Class.Step(dd, -1)
	require.InDelta(t, 1, dd.Value, 0)
	require.True(t, dd.Class.FromText(dd, "Two"))
	require.InDelta(t, 1, dd.Value, 0)
	s, ok := dd.Class.ToText(dd)
	require.True(t, ok)
	require.Equal(t, "Two", s)
	dd.Defval = 1
	dd.Value = 0
	dd.Class.Reset(dd)
	require.InDelta(t, 1, dd.Value, 0)
}

func TestEnumSegmentsSelectAndHover(t *testing.T) {
	ctx, root := pickerRig(t)
	e := kit.NewNode("enum")
	e.Items.V = []string{"Low", "Mid", "High"}
	root.Add(e)
	ctx.Layout()
	e.X, e.Y, e.W, e.H = 10, 10, 90, kit.Unit()

	w, h := e.Class.Measure(testRD, e)
	expected := 0
	for i := range e.Items.V {
		expected += pickerEnumSegW(testRD, e, i)
	}
	require.Equal(t, expected, w)
	require.Equal(t, kit.Unit(), h)

	// horizontal segments split the width evenly
	s0, s1, s2 := pickerEnumSegment(testRD, e, 0), pickerEnumSegment(testRD, e, 1), pickerEnumSegment(testRD, e, 2)
	require.Equal(t, 10, s0.Xmin)
	require.Equal(t, s0.Xmax, s1.Xmin)
	require.Equal(t, s1.Xmax, s2.Xmin)
	require.Equal(t, 100, s2.Xmax)

	// press the third segment
	require.Equal(t, 1, e.Class.Press(e, &kit.InputEvent{X: s2.Xmin + 2, Y: 12}))
	require.InDelta(t, 2, e.Value, 0)
	// press outside: no change
	e.Class.Press(e, &kit.InputEvent{X: 5, Y: 12})
	require.InDelta(t, 2, e.Value, 0)

	// hover marks the segment hot and redraws
	require.Equal(t, 1, e.Class.Move(e, &kit.InputEvent{X: s1.Xmin + 2, Y: 12}))
	require.Equal(t, 1, e.Hot)
	require.Zero(t, e.Class.Move(e, &kit.InputEvent{X: s1.Xmin + 2, Y: 12}))
	require.Equal(t, 1, e.Class.Leave(e))
	require.Equal(t, -1, e.Hot)

	// vertical layout stacks under the label
	ev := kit.NewNode("enum")
	ev.Flags |= kit.NFVertical
	ev.Label = "Mode"
	ev.Items.V = []string{"A", "B"}
	vw, vh := kit.Natural(ev, testRD)
	require.GreaterOrEqual(t, vw, int(testRD.TextWidth("Mode", false)))
	require.Equal(t, 2*kit.Unit()+kit.Unit(), vh)
}

func TestSwatchMeasureHexAndDraw(t *testing.T) {
	sw := kit.NewNode("swatch")
	require.Equal(t, [4]float32{1, 1, 1, 1}, sw.Color)
	require.NotZero(t, sw.Flags&kit.NFAlpha)

	w, h := kit.Natural(sw, testRD)
	require.Equal(t, 3*kit.Unit(), w)
	require.Equal(t, kit.Unit(), h)
	sw.Label = "Color"
	w, _ = sw.Class.Measure(testRD, sw)
	require.Equal(t, int(testRD.TextWidth("Color", false))+2*kit.Pad()+3*kit.Unit(), w)

	s, ok := sw.Class.ToText(sw)
	require.True(t, ok)
	require.Equal(t, "#ffffffff", s)

	c, ok := kit.ParseHex("#ff8000", 0.5)
	require.True(t, ok)
	require.InDelta(t, 1, c[0], 1e-6)
	require.InDelta(t, 128.0/255, c[1], 1e-6)
	require.InDelta(t, 0, c[2], 1e-6)
	require.InDelta(t, 128.0/255, c[3], 1e-6)
	_, ok = kit.ParseHex("#ff80", 1)
	require.False(t, ok)
	_, ok = kit.ParseHex("#zzzzzz", 1)
	require.False(t, ok)
	_, ok = kit.ParseHex("  #00ff00ff", 1)
	require.True(t, ok)

	require.True(t, sw.Class.FromText(sw, "#ff8000"))
	require.InDelta(t, 1, sw.Color[0], 1e-6)
	require.InDelta(t, 128.0/255, sw.Color[1], 1e-6)
	require.InDelta(t, 1, sw.Color[3], 1e-6)

	// opaque red: the whole well is red
	r := drawRig(96, 20)
	sw.Color = [4]float32{1, 0, 0, 1}
	sw.Label = ""
	sw.X, sw.Y, sw.W, sw.H = 0, 0, 96, 20
	sw.Class.Draw(testRD, sw)
	px := pixel(r, 48, 10)
	require.Greater(t, (px>>16)&0xFF, uint32(240), "red channel")
	require.Less(t, (px>>8)&0xFF, uint32(20), "green channel")

	// half alpha: the right half shows the checker through the color
	r = drawRig(96, 20)
	sw.Color = [4]float32{1, 0, 0, 0.5}
	sw.Class.Draw(testRD, sw)
	dark := pixel(r, 52, 4)
	light := pixel(r, 60, 4)
	require.NotEqual(t, dark, light, "alpha checker cells differ")
	require.Greater(t, (light>>8)&0xFF, (dark>>8)&0xFF)
}

func TestPopoverPressOpensAndClosesPanel(t *testing.T) {
	ctx, root := pickerRig(t)
	p := kit.NewNode("popover")
	p.Text = "Options"
	require.Len(t, p.Kids, 1, "init adds the body column")
	body := p.Kids[0]
	root.Add(p)
	ctx.Layout()

	w, h := kit.Natural(p, testRD)
	require.Equal(t, kit.Unit(), h)
	require.GreaterOrEqual(t, w, 2*kit.Unit())

	require.Equal(t, 1, p.Class.Press(p, &kit.InputEvent{}))
	require.Equal(t, 1, ctx.PopupCount())
	pop := ctx.Popup(0)
	require.Equal(t, "popover_panel", pop.Class.Name)
	require.True(t, pop.Class.Has(kit.CapBorrowedBody))
	require.Same(t, p, ctx.PopupOwner(0))
	require.Same(t, pop, body.Parent, "the body moves into the panel")
	require.Zero(t, pop.Class.Flags&kit.ClsPopup^kit.ClsPopup)

	// the panel measures around the body with its padding
	pw, _ := kit.Natural(pop, testRD)
	require.GreaterOrEqual(t, pw, 10*kit.Unit()+2*popoverPad())

	// the panel's hit test finds the body, else itself
	kit.Arrange(pop, 0, 0, pw, kit.Unit()+2*popoverPad(), testRD)
	require.NotNil(t, pop.Class.Hit(pop, 2, 2))

	// a second press closes it and returns the body to its owner
	require.Equal(t, 1, p.Class.Press(p, &kit.InputEvent{}))
	require.Zero(t, ctx.PopupCount())
	require.Same(t, p, body.Parent)

	// the popover draws its text over a menubut backdrop
	r := drawRig(160, 40)
	p.X, p.Y, p.W, p.H = 10, 5, 90, kit.Unit()
	p.Class.DrawTree(testRD, p)
	ink := 0
	for y := p.Y; y < p.Y+p.H; y++ {
		for x := p.X; x < p.X+p.W/2; x++ {
			if pixel(r, x, y) != 0 {
				ink++
			}
		}
	}
	require.Greater(t, ink, 0)
}

func TestMenubuttonItemsOpenAndDraw(t *testing.T) {
	ctx, root := pickerRig(t)
	mb := kit.NewNode("menubutton")
	mb.Text = "File"
	root.Add(mb)
	ctx.Layout()
	SetMenubuttonItems(mb, []kit.MenuItem{
		{Text: "Open", Checked: -1, Enabled: 1},
		{Text: "Save", Checked: -1, Enabled: 1},
	})
	src := []kit.MenuItem{{Text: "Open"}, {Text: "Save"}}
	SetMenubuttonItems(mb, src)
	src[0].Text = "Changed"
	d := pickerMenubuttonOf(mb)
	require.Equal(t, "Open", d.items[0].Text, "items are copied")

	require.Equal(t, 1, mb.Class.Press(mb, &kit.InputEvent{}))
	require.Equal(t, 1, ctx.PopupCount())
	menu := ctx.Popup(0)
	require.Same(t, mb, ctx.PopupOwner(0))
	require.Equal(t, 2, menus.MenuRowCount(menu))
	require.Equal(t, "Open", menus.MenuRowText(menu, 0))
	ctx.ClosePopups() // the draw checks the plain, unopened look

	w, h := kit.Natural(mb, testRD)
	require.Equal(t, kit.Unit(), h)
	require.Greater(t, w, 2*kit.Pad())

	// the plain draw shows the centered label
	r := drawRig(120, 40)
	mb.X, mb.Y, mb.W, mb.H = 10, 5, 80, kit.Unit()
	mb.Class.Draw(testRD, mb)
	ink := 0
	for y := mb.Y; y < mb.Y+mb.H; y++ {
		for x := mb.X; x < mb.X+mb.W; x++ {
			if pixel(r, x, y) != 0 {
				ink++
			}
		}
	}
	require.Greater(t, ink, 0)
	plain := pixel(r, mb.X+4, mb.Y+mb.H/2)
	require.Zero(t, plain, "no pulldown backdrop without hover")

	// hover paints the pulldown's selected inner color
	ctx.Hover = mb
	r = drawRig(120, 40)
	mb.Class.Draw(testRD, mb)
	hover := pixel(r, mb.X+4, mb.Y+mb.H/2)
	require.NotZero(t, hover, "hover draws the pulldown backdrop")
}

func TestMenubuttonHoverSwitchesOpenMenu(t *testing.T) {
	ctx, root := pickerRig(t)
	bar := kit.NewNode("menubar")
	root.Add(bar)
	a, b := kit.NewNode("menubutton"), kit.NewNode("menubutton")
	a.Text, b.Text = "File", "Edit"
	bar.Add(a)
	bar.Add(b)
	SetMenubuttonItems(a, []kit.MenuItem{{Text: "A"}})
	SetMenubuttonItems(b, []kit.MenuItem{{Text: "B"}})
	ctx.Layout()

	// an open menu owned by the first button
	pop := kit.NewNodeOfClass(kit.NewClassFromFuncs(&kit.Funcs{Flags: kit.ClsPopup}))
	ctx.OpenPopup(pop, a, nil)
	require.Equal(t, 1, ctx.PopupCount())

	require.Equal(t, 1, b.Class.Move(b, &kit.InputEvent{}), "hovering switches the menu")
	require.Equal(t, 1, ctx.PopupCount())
	require.Same(t, b, ctx.PopupOwner(0))
	require.Equal(t, "B", menus.MenuRowText(ctx.Popup(0), 0))

	// with no menu open it does nothing
	ctx.ClosePopups()
	require.Zero(t, b.Class.Move(b, &kit.InputEvent{}))
}

func TestMenubarMeasureArrangeDraw(t *testing.T) {
	ctx, root := pickerRig(t)
	bar := kit.NewNode("menubar")
	root.Add(bar)
	file, edit := kit.NewNode("menubutton"), kit.NewNode("menubutton")
	file.Text, edit.Text = "File", "Edit"
	right := kit.NewNode("button")
	right.Text = "Go"
	bar.Add(file)
	bar.Add(edit)
	bar.Add(right)
	ctx.Layout()

	w, h := kit.Natural(bar, testRD)
	p := kit.IRound(0.2 * float32(kit.Unit()))
	fw, _ := kit.Natural(file, testRD)
	ew, _ := kit.Natural(edit, testRD)
	rw, _ := kit.Natural(right, testRD)
	require.Equal(t, fw+ew+rw+2*p, w)
	require.Equal(t, kit.Unit()+2*p, h)

	kit.Arrange(bar, 0, 0, 300, kit.Unit()+2*p, testRD)
	require.Equal(t, p, file.X)
	require.Equal(t, p+fw, edit.X)
	require.Equal(t, 300-p-rw, right.X)
	require.Equal(t, p, file.Y)

	r := drawRig(300, 30)
	bar.Class.Draw(testRD, bar)
	px := pixel(r, bar.W/2, bar.H/2)
	require.Equal(t, kit.RGBA(kit.ActiveTheme().HeaderBg), kit.RGBA([4]uint8{uint8(px >> 16), uint8(px >> 8), uint8(px), 255}))
}

func TestSwatchPressOpensTheColorPicker(t *testing.T) {
	ctx, root := pickerRig(t)
	sw := kit.NewNode("swatch")
	root.Add(sw)
	ctx.Layout()
	require.Equal(t, 1, sw.Class.Press(sw, &kit.InputEvent{}))
	require.Equal(t, 1, ctx.PopupCount())
	require.Equal(t, "picker", ctx.Popup(0).Type())
	require.Same(t, sw, ctx.PopupOwner(0))
	require.NotNil(t, colorpicker.PickerPart(ctx.Popup(0), "area"))
}

func TestSwatchPressWithoutColorPicker(t *testing.T) {
	ctx, root := pickerRig(t)
	old := kit.ColorPickerOpener
	kit.ColorPickerOpener = nil
	t.Cleanup(func() { kit.ColorPickerOpener = old })
	sw := kit.NewNode("swatch")
	root.Add(sw)
	ctx.Layout()
	require.Equal(t, 1, sw.Class.Press(sw, &kit.InputEvent{}))
	require.Zero(t, ctx.PopupCount())
}

func TestEnumVerticalMeasureAndPress(t *testing.T) {
	en := kit.NewNode("enum")
	en.Items.V = []string{"One", "Two", "Three"}
	en.Flags |= kit.NFVertical
	en.Value = 2
	w, h := kit.Natural(en, testRD)
	require.Equal(t, 3*kit.Unit(), h)
	// a vertical press picks by y
	en.X, en.Y, en.W, en.H = 0, 0, w, h
	require.Equal(t, 1, en.Class.Press(en, &kit.InputEvent{Y: kit.Unit() + 2}))
	require.InDelta(t, 1.0, en.Value, 0)
}

func TestMenubuttonKeyOpens(t *testing.T) {
	ctx, root := pickerRig(t)
	mb := kit.NewNode("menubutton")
	mb.Text = "File"
	root.Add(mb)
	ctx.Layout()
	SetMenubuttonItems(mb, []kit.MenuItem{{Text: "Open"}, {Text: "Quit"}})
	require.Equal(t, 1, mb.Class.Key(mb, &kit.InputEvent{Keysym: "Return"}))
	require.Equal(t, 1, ctx.PopupCount())
	require.Same(t, mb, ctx.PopupOwner(0))
	require.Equal(t, 2, menus.MenuRowCount(ctx.Popup(0)))
}

func TestPopoverPanelDrawsMenuBack(t *testing.T) {
	r := drawRig(200, 120)
	ctx, root := pickerRig(t)
	ctx.WinW, ctx.WinH = 200, 120
	_ = root
	pop := kit.NewNode("popover")
	pop.X, pop.Y, pop.W, pop.H = 0, 0, 80, 24
	body := kit.NewNode("column")
	body.Add(kit.NewNode("label"))
	pop.Add(body)
	root.Add(pop)
	ctx.Layout()
	require.Equal(t, 1, pop.Class.Press(pop, &kit.InputEvent{Inside: true}))
	require.Equal(t, 1, ctx.PopupCount())
	// the panel paints the menu background (its placement is the deferred part)
	pp := ctx.Popups[0]
	pp.X, pp.Y, pp.W, pp.H = 10, 10, 100, 40
	pp.Class.Draw(testRD, pp)
	bg := kit.RGBA(kit.ActiveTheme().MenuBack.Inner)
	px := pixel(r, pp.X+pp.W/2, pp.Y+pp.H/2)
	require.InDelta(t, bg[2], float64(px&0xFF)/255, 0.03)
}

func a11yRig() (*kit.Context, *kit.Node) {
	kit.SetScale(1)
	kit.MeasureReset()
	root := kit.NewNode("column")
	ctx := kit.NewContext(root)
	ctx.WinW, ctx.WinH = 400, 300
	ctx.Host = kit.HostFuncs{RequestFunc: func() {}}
	return ctx, root
}

func a11yByName(t *testing.T, nodes []kit.A11yNode, name string) kit.A11yNode {
	t.Helper()
	for _, n := range nodes {
		if n.Name == name {
			return n
		}
	}
	t.Fatalf("no accessibility node named %q", name)
	return kit.A11yNode{}
}

func TestA11yEnumSegmentsAndSelection(t *testing.T) {
	ctx, root := a11yRig()
	enum := kit.NewNode("enum")
	enum.Items.V = []string{"Low", "Mid", "High"}
	enum.Value = 1
	enum.X, enum.Y, enum.W, enum.H = 5, 6, 150, 20
	root.Add(enum)

	nodes, _ := kit.A11yTree(ctx, "")
	var group kit.A11yNode
	found := false
	for _, n := range nodes {
		if n.Role == uint16(kit.RoleRadioGroup) {
			group, found = n, true
			break
		}
	}
	require.True(t, found)
	require.Equal(t, uint16(kit.RoleRadioGroup), group.Role)

	for i, name := range enum.Items.V {
		s := pickerEnumSegment(testRD, enum, i)
		item := a11yByName(t, nodes, name)
		require.Equal(t, uint16(kit.RoleRadio), item.Role)
		require.Equal(t, float32(s.Xmin), item.X)
		require.Equal(t, float32(s.Ymin), item.Y)
		require.Equal(t, float32(s.W()), item.W)
		require.Equal(t, float32(s.H()), item.H)
		require.NotZero(t, item.Flags&kit.A11yCheckable)
		if i == int(enum.Value) {
			require.NotZero(t, item.Flags&kit.A11yChecked)
		}
	}

	high := a11yByName(t, nodes, "High")
	require.True(t, kit.A11yAction(ctx, &kit.A11yRequest{ID: high.ID, Action: kit.A11yClick}))
	require.Equal(t, 2.0, enum.Value)
}
