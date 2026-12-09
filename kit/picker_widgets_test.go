// Tests for the choice widgets: dropdown, enum, swatch, popover,
// menu button and menu bar.
// SPDX-License-Identifier: GPL-3.0-or-later
package kit

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func pixelRGB(p uint32) [4]uint8 {
	return [4]uint8{uint8(p >> 16), uint8(p >> 8), uint8(p), 255}
}

func pickerRig(t *testing.T) (*Context, *Node) {
	t.Helper()
	root := NewNode("column")
	ctx := NewContext(root)
	ctx.WinW, ctx.WinH = 320, 200
	root.X, root.Y, root.W, root.H = 0, 0, 320, 200
	return ctx, root
}

func captureOpenMenu(t *testing.T) *[]struct {
	owner   *Node
	items   []MenuItem
	label   string
	current string
	x, y    int
} {
	t.Helper()
	var calls []struct {
		owner   *Node
		items   []MenuItem
		label   string
		current string
		x, y    int
	}
	old := openMenu
	openMenu = func(ctx *Context, owner *Node, items []MenuItem, label, current string, x, y int) {
		calls = append(calls, struct {
			owner   *Node
			items   []MenuItem
			label   string
			current string
			x, y    int
		}{owner, items, label, current, x, y})
	}
	t.Cleanup(func() { openMenu = old })
	return &calls
}

func TestDropdownMeasureAndDraw(t *testing.T) {
	dd := NewNode("dropdown")
	dd.Items.V = []string{"Alpha", "Beta"}
	dd.ItemIcons = []int{0, IconsLookup("CHECKMARK")}
	dd.Label = "Mode"
	w, h := Natural(dd, testRD)
	widest := testRD.ContentWidth("Beta", dd.ItemIcons[1], false)
	expected := int(widest + testRD.TextWidth("Mode", false) + testRD.TextWidth(": ", false) + 2.5*float32(Unit()))
	require.InDelta(t, expected, w, 1)
	require.Equal(t, Unit(), h)

	iconOnly := NewNode("dropdown")
	iconOnly.Flags |= NFIconOnly
	iconOnly.Items.V = []string{"A"}
	w, h = Natural(iconOnly, testRD)
	require.Equal(t, int(1.6*float32(Unit())), w)
	require.Equal(t, Unit(), h)

	r := drawRig(160, 40)
	dd.X, dd.Y, dd.W, dd.H = 10, 5, 120, Unit()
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
	calls := captureOpenMenu(t)
	dd := NewNode("dropdown")
	dd.Items.V = []string{"One", "Two"}
	dd.ItemIcons = []int{0, 7}
	dd.Label = "Mode"
	dd.Value = 1
	root.Add(dd)
	ctx.Layout()

	require.Equal(t, 1, dd.Class.Press(dd, &InputEvent{}))
	require.Len(t, *calls, 1)
	c := (*calls)[0]
	require.Equal(t, dd, c.owner)
	require.Equal(t, "Mode", c.label)
	require.Equal(t, "Two", c.current) // the selected row is highlighted by the menu
	require.Len(t, c.items, 2)
	require.Equal(t, "One", c.items[0].Text)
	require.Equal(t, "Two", c.items[1].Text)
	require.Equal(t, 7, c.items[1].Icon)
	require.Equal(t, -1, c.items[0].Checked)
	require.Equal(t, 1, c.items[0].Enabled)
	require.Equal(t, 0, c.items[0].Data)
	require.Equal(t, 1, c.items[1].Data)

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
	e := NewNode("enum")
	e.Items.V = []string{"Low", "Mid", "High"}
	root.Add(e)
	ctx.Layout()
	e.X, e.Y, e.W, e.H = 10, 10, 90, Unit()

	w, h := e.Class.Measure(testRD, e)
	expected := 0
	for i := range e.Items.V {
		expected += testRD.pickerEnumSegW(e, i)
	}
	require.Equal(t, expected, w)
	require.Equal(t, Unit(), h)

	// horizontal segments split the width evenly
	s0, s1, s2 := testRD.pickerEnumSegment(e, 0), testRD.pickerEnumSegment(e, 1), testRD.pickerEnumSegment(e, 2)
	require.Equal(t, 10, s0.Xmin)
	require.Equal(t, s0.Xmax, s1.Xmin)
	require.Equal(t, s1.Xmax, s2.Xmin)
	require.Equal(t, 100, s2.Xmax)

	// press the third segment
	require.Equal(t, 1, e.Class.Press(e, &InputEvent{X: s2.Xmin + 2, Y: 12}))
	require.InDelta(t, 2, e.Value, 0)
	// press outside: no change
	e.Class.Press(e, &InputEvent{X: 5, Y: 12})
	require.InDelta(t, 2, e.Value, 0)

	// hover marks the segment hot and redraws
	require.Equal(t, 1, e.Class.Move(e, &InputEvent{X: s1.Xmin + 2, Y: 12}))
	require.Equal(t, 1, e.Hot)
	require.Zero(t, e.Class.Move(e, &InputEvent{X: s1.Xmin + 2, Y: 12}))
	require.Equal(t, 1, e.Class.Leave(e))
	require.Equal(t, -1, e.Hot)

	// vertical layout stacks under the label
	ev := NewNode("enum")
	ev.Flags |= NFVertical
	ev.Label = "Mode"
	ev.Items.V = []string{"A", "B"}
	vw, vh := Natural(ev, testRD)
	require.GreaterOrEqual(t, vw, int(testRD.TextWidth("Mode", false)))
	require.Equal(t, 2*Unit()+Unit(), vh)
}

func TestSwatchMeasureHexAndDraw(t *testing.T) {
	sw := NewNode("swatch")
	require.Equal(t, [4]float32{1, 1, 1, 1}, sw.Color)
	require.NotZero(t, sw.Flags&NFAlpha)

	w, h := Natural(sw, testRD)
	require.Equal(t, 3*Unit(), w)
	require.Equal(t, Unit(), h)
	sw.Label = "Color"
	w, _ = sw.Class.Measure(testRD, sw)
	require.Equal(t, int(testRD.TextWidth("Color", false))+2*Pad()+3*Unit(), w)

	s, ok := sw.Class.ToText(sw)
	require.True(t, ok)
	require.Equal(t, "#ffffffff", s)

	c, ok := ParseHex("#ff8000", 0.5)
	require.True(t, ok)
	require.InDelta(t, 1, c[0], 1e-6)
	require.InDelta(t, 128.0/255, c[1], 1e-6)
	require.InDelta(t, 0, c[2], 1e-6)
	require.InDelta(t, 128.0/255, c[3], 1e-6)
	_, ok = ParseHex("#ff80", 1)
	require.False(t, ok)
	_, ok = ParseHex("#zzzzzz", 1)
	require.False(t, ok)
	_, ok = ParseHex("  #00ff00ff", 1)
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
	p := NewNode("popover")
	p.Text = "Options"
	require.Len(t, p.Kids, 1, "init adds the body column")
	body := p.Kids[0]
	root.Add(p)
	ctx.Layout()

	w, h := Natural(p, testRD)
	require.Equal(t, Unit(), h)
	require.GreaterOrEqual(t, w, 2*Unit())

	require.Equal(t, 1, p.Class.Press(p, &InputEvent{}))
	require.Equal(t, 1, ctx.PopupCount())
	pop := ctx.Popup(0)
	require.Equal(t, "popover_panel", pop.Class.Name)
	require.Equal(t, p, ctx.PopupOwner(0))
	require.Equal(t, pop, body.Parent, "the body moves into the panel")
	require.Zero(t, pop.Class.Flags&ClsPopup^ClsPopup)

	// the panel measures around the body with its padding
	pw, _ := Natural(pop, testRD)
	require.GreaterOrEqual(t, pw, 10*Unit()+2*pickerPopoverPad())

	// the panel's hit test finds the body, else itself
	Arrange(pop, 0, 0, pw, Unit()+2*pickerPopoverPad(), testRD)
	require.NotNil(t, pop.Class.Hit(pop, 2, 2))

	// a second press closes it and returns the body to its owner
	require.Equal(t, 1, p.Class.Press(p, &InputEvent{}))
	require.Zero(t, ctx.PopupCount())
	require.Equal(t, p, body.Parent)

	// the popover draws its text over a menubut backdrop
	r := drawRig(160, 40)
	p.X, p.Y, p.W, p.H = 10, 5, 90, Unit()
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
	calls := captureOpenMenu(t)
	mb := NewNode("menubutton")
	mb.Text = "File"
	root.Add(mb)
	ctx.Layout()
	SetMenubuttonItems(mb, []MenuItem{
		{Text: "Open", Checked: -1, Enabled: 1},
		{Text: "Save", Checked: -1, Enabled: 1},
	})
	src := []MenuItem{{Text: "Open"}, {Text: "Save"}}
	SetMenubuttonItems(mb, src)
	src[0].Text = "Changed"
	d := mb.Ext.(*pickerMenuButtonData)
	require.Equal(t, "Open", d.items[0].Text, "items are copied")

	require.Equal(t, 1, mb.Class.Press(mb, &InputEvent{}))
	require.Len(t, *calls, 1)
	require.Equal(t, mb, (*calls)[0].owner)
	require.Len(t, (*calls)[0].items, 2)
	require.Equal(t, "Open", (*calls)[0].items[0].Text)

	w, h := Natural(mb, testRD)
	require.Equal(t, Unit(), h)
	require.Greater(t, w, 2*Pad())

	// the plain draw shows the centered label
	r := drawRig(120, 40)
	mb.X, mb.Y, mb.W, mb.H = 10, 5, 80, Unit()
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
	calls := captureOpenMenu(t)
	bar := NewNode("menubar")
	root.Add(bar)
	a, b := NewNode("menubutton"), NewNode("menubutton")
	a.Text, b.Text = "File", "Edit"
	bar.Add(a)
	bar.Add(b)
	SetMenubuttonItems(a, []MenuItem{{Text: "A"}})
	SetMenubuttonItems(b, []MenuItem{{Text: "B"}})
	ctx.Layout()

	// an open menu owned by the first button
	pop := NewNodeOfClass(NewClassFromFuncs(&Funcs{Flags: ClsPopup}))
	ctx.OpenPopup(pop, a, nil)
	require.Equal(t, 1, ctx.PopupCount())

	require.Equal(t, 1, b.Class.Move(b, &InputEvent{}), "hovering switches the menu")
	require.Len(t, *calls, 1)
	require.Equal(t, b, (*calls)[0].owner)

	// with no menu open it does nothing
	ctx.ClosePopups()
	require.Zero(t, b.Class.Move(b, &InputEvent{}))
}

func TestMenubarMeasureArrangeDraw(t *testing.T) {
	ctx, root := pickerRig(t)
	bar := NewNode("menubar")
	root.Add(bar)
	file, edit := NewNode("menubutton"), NewNode("menubutton")
	file.Text, edit.Text = "File", "Edit"
	right := NewNode("button")
	right.Text = "Go"
	bar.Add(file)
	bar.Add(edit)
	bar.Add(right)
	ctx.Layout()

	w, h := Natural(bar, testRD)
	p := iround(0.2 * float32(Unit()))
	fw, _ := Natural(file, testRD)
	ew, _ := Natural(edit, testRD)
	rw, _ := Natural(right, testRD)
	require.Equal(t, fw+ew+rw+2*p, w)
	require.Equal(t, Unit()+2*p, h)

	Arrange(bar, 0, 0, 300, Unit()+2*p, testRD)
	require.Equal(t, p, file.X)
	require.Equal(t, p+fw, edit.X)
	require.Equal(t, 300-p-rw, right.X)
	require.Equal(t, p, file.Y)

	r := drawRig(300, 30)
	bar.Class.Draw(testRD, bar)
	px := pixel(r, bar.W/2, bar.H/2)
	require.Equal(t, RGBA(ActiveTheme().HeaderBg), RGBA(pixelRGB(px)))
}

func TestSwatchPressOpensTheColorPicker(t *testing.T) {
	ctx, root := pickerRig(t)
	sw := NewNode("swatch")
	root.Add(sw)
	ctx.Layout()
	require.Equal(t, 1, sw.Class.Press(sw, &InputEvent{}))
	require.Equal(t, 1, ctx.PopupCount())
	require.Equal(t, "picker", ctx.Popup(0).Type())
	require.Same(t, sw, ctx.PopupOwner(0))
	require.NotNil(t, PickerPart(ctx.Popup(0), "area"))
}

func TestEnumVerticalMeasureAndPress(t *testing.T) {
	en := NewNode("enum")
	en.Items.V = []string{"One", "Two", "Three"}
	en.Flags |= NFVertical
	en.Value = 2
	w, h := Natural(en, testRD)
	require.Equal(t, 3*Unit(), h)
	// a vertical press picks by y
	en.X, en.Y, en.W, en.H = 0, 0, w, h
	require.Equal(t, 1, en.Class.Press(en, &InputEvent{Y: Unit() + 2}))
	require.InDelta(t, 1.0, en.Value, 0)
}

func TestMenubuttonKeyOpens(t *testing.T) {
	ctx, root := pickerRig(t)
	calls := captureOpenMenu(t)
	mb := NewNode("menubutton")
	mb.Text = "File"
	root.Add(mb)
	ctx.Layout()
	SetMenubuttonItems(mb, []MenuItem{{Text: "Open"}, {Text: "Quit"}})
	require.Equal(t, 1, mb.Class.Key(mb, &InputEvent{Keysym: "Return"}))
	require.Len(t, *calls, 1)
	require.Equal(t, "", (*calls)[0].label) // C passes no menu title for a menubutton
}

func TestPopoverPanelDrawsMenuBack(t *testing.T) {
	r := drawRig(200, 120)
	ctx, root := pickerRig(t)
	ctx.WinW, ctx.WinH = 200, 120
	_ = root
	pop := NewNode("popover")
	pop.X, pop.Y, pop.W, pop.H = 0, 0, 80, 24
	body := NewNode("column")
	body.Add(labelNode("body"))
	pop.Add(body)
	root.Add(pop)
	ctx.Layout()
	require.Equal(t, 1, pop.Class.Press(pop, &InputEvent{Inside: true}))
	require.Equal(t, 1, ctx.PopupCount())
	// the panel paints the menu background (its placement is the deferred part)
	pp := ctx.Popups[0]
	pp.X, pp.Y, pp.W, pp.H = 10, 10, 100, 40
	pp.Class.Draw(testRD, pp)
	bg := RGBA(ActiveTheme().MenuBack.Inner)
	px := pixel(r, pp.X+pp.W/2, pp.Y+pp.H/2)
	require.InDelta(t, bg[2], float64(px&0xFF)/255, 0.03)
}
