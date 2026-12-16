// Tests for the choice widgets: dropdown, enum, popover, menu
// button and menu bar.
// SPDX-License-Identifier: GPL-3.0-or-later
package menus

import (
	"testing"

	"github.com/emad-elsaid/bui-go/gpu"
	"github.com/emad-elsaid/bui-go/kit"
	"github.com/emad-elsaid/bui-go/kit/a11y"
	"github.com/emad-elsaid/bui-go/kit/widgets/controls"
	"github.com/stretchr/testify/require"
)

type popupFixture struct{ kit.Base }

func (*popupFixture) WidgetInfo() kit.Metadata {
	return kit.Metadata{Name: "test-popup", Flags: kit.ClsPopup}
}

func drawRig(w, h int) *gpu.Raster {
	r := gpu.NewRaster(w, h)
	testRD.BeginFrame(r, w, h)
	testRD.ClipReset(w, h)
	return r
}

func pickerRig(t *testing.T) (*kit.Context, *kit.Node) {
	t.Helper()
	root := kit.NewColumn().BaseWidget()
	ctx := kit.NewContext(root)
	ctx.WinW, ctx.WinH = 320, 200
	root.X, root.Y, root.W, root.H = 0, 0, 320, 200
	return ctx, root
}

func popoverPad() int { return 2 * kit.IRound(0.2*float32(kit.Unit())) }

func TestDropdownMeasureAndDraw(t *testing.T) {
	dd := NewDropdown().BaseWidget()
	dd.Items.V = []string{"Alpha", "Beta"}
	dropdown := dd.Widget.(*Dropdown)
	dropdown.SetItemIconNames([]string{"", "CHECKMARK"})
	dd.Label = "Mode"
	w, h := kit.Natural(dd, testRD)
	widest := testRD.ContentWidth("Beta", dropdown.ItemIconAt(1), false)
	expected := int(widest + testRD.TextWidth("Mode", false) + testRD.TextWidth(": ", false) + 2.5*float32(kit.Unit()))
	require.InDelta(t, expected, w, 1)
	require.Equal(t, kit.Unit(), h)

	iconOnly := NewDropdown().BaseWidget()
	iconOnly.Flags |= kit.NFIconOnly
	iconOnly.Items.V = []string{"A"}
	w, h = kit.Natural(iconOnly, testRD)
	require.Equal(t, int(1.6*float32(kit.Unit())), w)
	require.Equal(t, kit.Unit(), h)

	r := drawRig(160, 40)
	dd.X, dd.Y, dd.W, dd.H = 10, 5, 120, kit.Unit()
	dd.Value = 1
	dd.Widget.(kit.Drawer).Draw(testRD)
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

func TestChoiceWidgetsOwnDynamicIconItems(t *testing.T) {
	for _, widget := range []kit.Widget{NewDropdown(), NewEnum()} {
		require.True(t, kit.SetPropStrs(widget, "icons", []string{"CHECKMARK"}))
		require.Equal(t, 1, kit.PropStrsCount(widget, "icons"))
		require.Equal(t, "CHECKMARK", mustIconName(t, widget, 0))
		require.Equal(t, kit.IconsLookup("CHECKMARK"), widget.BaseWidget().ItemIcon(0))
	}
}

func mustIconName(t *testing.T, widget kit.Widget, index int) string {
	t.Helper()
	name, ok := kit.PropStrsAt(widget, "icons", index)
	require.True(t, ok)
	return name
}

func TestDropdownPressOpensMenu(t *testing.T) {
	ctx, root := pickerRig(t)
	dd := NewDropdown().BaseWidget()
	dd.Items.V = []string{"One", "Two"}
	dd.Label = "Mode"
	dd.Value = 1
	root.Add(dd)
	ctx.Layout()

	require.Equal(t, 1, dd.Widget.(kit.Presser).Press(&kit.InputEvent{}))
	require.Equal(t, 1, ctx.PopupCount())
	menu := ctx.Popup(0)
	require.Same(t, dd, ctx.PopupOwner(0))
	require.Equal(t, 2, MenuRowCount(menu))
	require.Equal(t, "One", MenuRowText(menu, 0))
	require.Equal(t, "Two", MenuRowText(menu, 1))
	require.Equal(t, 1, menu.Hot) // the selected row is highlighted by the menu

	// value behavior: wheel step, text round trip, reset
	dd.Widget.(kit.Stepper).StepBy(1)
	require.InDelta(t, 0, dd.Value, 0)
	dd.Widget.(kit.Stepper).StepBy(-1)
	require.InDelta(t, 1, dd.Value, 0)
	require.True(t, dd.Widget.(kit.TextParser).FromText("Two"))
	require.InDelta(t, 1, dd.Value, 0)
	s, ok := dd.Widget.(kit.TextProvider).ToText()
	require.True(t, ok)
	require.Equal(t, "Two", s)
	dd.Defval = 1
	dd.Value = 0
	dd.Widget.(kit.Resetter).Reset()
	require.InDelta(t, 1, dd.Value, 0)
}

func TestEnumSegmentsSelectAndHover(t *testing.T) {
	ctx, root := pickerRig(t)
	e := NewEnum().BaseWidget()
	e.Items.V = []string{"Low", "Mid", "High"}
	root.Add(e)
	ctx.Layout()
	e.X, e.Y, e.W, e.H = 10, 10, 90, kit.Unit()

	w, h := e.Widget.(kit.Measurer).Measure(testRD)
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
	require.Equal(t, 1, e.Widget.(kit.Presser).Press(&kit.InputEvent{X: s2.Xmin + 2, Y: 12}))
	require.InDelta(t, 2, e.Value, 0)
	// press outside: no change
	e.Widget.(kit.Presser).Press(&kit.InputEvent{X: 5, Y: 12})
	require.InDelta(t, 2, e.Value, 0)

	// hover marks the segment hot and redraws
	require.Equal(t, 1, e.Widget.(kit.Mover).PointerMove(&kit.InputEvent{X: s1.Xmin + 2, Y: 12}))
	require.Equal(t, 1, e.Hot)
	require.Zero(t, e.Widget.(kit.Mover).PointerMove(&kit.InputEvent{X: s1.Xmin + 2, Y: 12}))
	require.Equal(t, 1, e.Widget.(kit.Leaver).Leave())
	require.Equal(t, -1, e.Hot)

	// vertical layout stacks under the label
	ev := NewEnum().BaseWidget()
	ev.Flags |= kit.NFVertical
	ev.Label = "Mode"
	ev.Items.V = []string{"A", "B"}
	vw, vh := kit.Natural(ev, testRD)
	require.GreaterOrEqual(t, vw, int(testRD.TextWidth("Mode", false)))
	require.Equal(t, 2*kit.Unit()+kit.Unit(), vh)
}

func TestPopoverPressOpensAndClosesPanel(t *testing.T) {
	ctx, root := pickerRig(t)
	p := NewPopover().BaseWidget()
	p.Text = "Options"
	require.Len(t, p.Kids, 1, "init adds the body column")
	body := p.Kids[0]
	root.Add(p)
	ctx.Layout()

	w, h := kit.Natural(p, testRD)
	require.Equal(t, kit.Unit(), h)
	require.GreaterOrEqual(t, w, 2*kit.Unit())

	require.Equal(t, 1, p.Widget.(kit.Presser).Press(&kit.InputEvent{}))
	require.Equal(t, 1, ctx.PopupCount())
	pop := ctx.Popup(0)
	require.Equal(t, "popover_panel", pop.Meta.Name)
	require.True(t, pop.Meta.Has(kit.CapBorrowedBody))
	require.Same(t, p, ctx.PopupOwner(0))
	require.Same(t, pop, body.Parent, "the body moves into the panel")
	require.Zero(t, pop.Meta.Flags&kit.ClsPopup^kit.ClsPopup)

	// the panel measures around the body with its padding
	pw, _ := kit.Natural(pop, testRD)
	require.GreaterOrEqual(t, pw, 10*kit.Unit()+2*popoverPad())

	// the panel's hit test finds the body, else itself
	kit.Arrange(pop, 0, 0, pw, kit.Unit()+2*popoverPad(), testRD)
	require.NotNil(t, pop.Widget.(kit.HitTester).Hit(2, 2))

	// a second press closes it and returns the body to its owner
	require.Equal(t, 1, p.Widget.(kit.Presser).Press(&kit.InputEvent{}))
	require.Zero(t, ctx.PopupCount())
	require.Same(t, p, body.Parent)

	// the popover draws its text over a menubut backdrop
	r := drawRig(160, 40)
	p.X, p.Y, p.W, p.H = 10, 5, 90, kit.Unit()
	p.Widget.(kit.TreeDrawer).DrawTree(testRD)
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
	mb := NewMenubutton().BaseWidget()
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

	require.Equal(t, 1, mb.Widget.(kit.Presser).Press(&kit.InputEvent{}))
	require.Equal(t, 1, ctx.PopupCount())
	menu := ctx.Popup(0)
	require.Same(t, mb, ctx.PopupOwner(0))
	require.Equal(t, 2, MenuRowCount(menu))
	require.Equal(t, "Open", MenuRowText(menu, 0))
	ctx.ClosePopups() // the draw checks the plain, unopened look

	w, h := kit.Natural(mb, testRD)
	require.Equal(t, kit.Unit(), h)
	require.Greater(t, w, 2*kit.Pad())

	// the plain draw shows the centered label
	r := drawRig(120, 40)
	mb.X, mb.Y, mb.W, mb.H = 10, 5, 80, kit.Unit()
	mb.Widget.(kit.Drawer).Draw(testRD)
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
	mb.Widget.(kit.Drawer).Draw(testRD)
	hover := pixel(r, mb.X+4, mb.Y+mb.H/2)
	require.NotZero(t, hover, "hover draws the pulldown backdrop")
}

func TestMenubuttonHoverSwitchesOpenMenu(t *testing.T) {
	ctx, root := pickerRig(t)
	bar := NewMenubar().BaseWidget()
	root.Add(bar)
	a, b := NewMenubutton().BaseWidget(), NewMenubutton().BaseWidget()
	a.Text, b.Text = "File", "Edit"
	bar.Add(a)
	bar.Add(b)
	SetMenubuttonItems(a, []kit.MenuItem{{Text: "A"}})
	SetMenubuttonItems(b, []kit.MenuItem{{Text: "B"}})
	ctx.Layout()

	// an open menu owned by the first button
	pop := kit.InitBase(&popupFixture{})
	ctx.OpenPopup(pop, a, nil)
	require.Equal(t, 1, ctx.PopupCount())

	require.Equal(t, 1, b.Widget.(kit.Mover).PointerMove(&kit.InputEvent{}), "hovering switches the menu")
	require.Equal(t, 1, ctx.PopupCount())
	require.Same(t, b, ctx.PopupOwner(0))
	require.Equal(t, "B", MenuRowText(ctx.Popup(0), 0))

	// with no menu open it does nothing
	ctx.ClosePopups()
	require.Zero(t, b.Widget.(kit.Mover).PointerMove(&kit.InputEvent{}))
}

func TestMenubarMeasureArrangeDraw(t *testing.T) {
	ctx, root := pickerRig(t)
	bar := NewMenubar().BaseWidget()
	root.Add(bar)
	file, edit := NewMenubutton().BaseWidget(), NewMenubutton().BaseWidget()
	file.Text, edit.Text = "File", "Edit"
	right := controls.NewButton().BaseWidget()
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
	bar.Widget.(kit.Drawer).Draw(testRD)
	px := pixel(r, bar.W/2, bar.H/2)
	require.Equal(t, kit.RGBA(kit.ActiveTheme().HeaderBg), kit.RGBA([4]uint8{uint8(px >> 16), uint8(px >> 8), uint8(px), 255}))
}

func TestEnumVerticalMeasureAndPress(t *testing.T) {
	en := NewEnum().BaseWidget()
	en.Items.V = []string{"One", "Two", "Three"}
	en.Flags |= kit.NFVertical
	en.Value = 2
	w, h := kit.Natural(en, testRD)
	require.Equal(t, 3*kit.Unit(), h)
	// a vertical press picks by y
	en.X, en.Y, en.W, en.H = 0, 0, w, h
	require.Equal(t, 1, en.Widget.(kit.Presser).Press(&kit.InputEvent{Y: kit.Unit() + 2}))
	require.InDelta(t, 1.0, en.Value, 0)
}

func TestMenubuttonKeyOpens(t *testing.T) {
	ctx, root := pickerRig(t)
	mb := NewMenubutton().BaseWidget()
	mb.Text = "File"
	root.Add(mb)
	ctx.Layout()
	SetMenubuttonItems(mb, []kit.MenuItem{{Text: "Open"}, {Text: "Quit"}})
	require.Equal(t, 1, mb.Widget.(kit.KeyHandler).Key(&kit.InputEvent{Keysym: "Return"}))
	require.Equal(t, 1, ctx.PopupCount())
	require.Same(t, mb, ctx.PopupOwner(0))
	require.Equal(t, 2, MenuRowCount(ctx.Popup(0)))
}

func TestPopoverPanelDrawsMenuBack(t *testing.T) {
	r := drawRig(200, 120)
	ctx, root := pickerRig(t)
	ctx.WinW, ctx.WinH = 200, 120
	_ = root
	pop := NewPopover().BaseWidget()
	pop.X, pop.Y, pop.W, pop.H = 0, 0, 80, 24
	body := kit.NewColumn().BaseWidget()
	body.Add(kit.NewLabel())
	pop.Add(body)
	root.Add(pop)
	ctx.Layout()
	require.Equal(t, 1, pop.Widget.(kit.Presser).Press(&kit.InputEvent{Inside: true}))
	require.Equal(t, 1, ctx.PopupCount())
	// the panel paints the menu background (its placement is the deferred part)
	pp := ctx.Popups[0]
	pp.X, pp.Y, pp.W, pp.H = 10, 10, 100, 40
	pp.Widget.(kit.Drawer).Draw(testRD)
	bg := kit.RGBA(kit.ActiveTheme().MenuBack.Inner)
	px := pixel(r, pp.X+pp.W/2, pp.Y+pp.H/2)
	require.InDelta(t, bg[2], float64(px&0xFF)/255, 0.03)
}

func a11yRig() (*kit.Context, *kit.Node) {
	kit.SetScale(1)
	kit.MeasureReset()
	root := kit.NewColumn().BaseWidget()
	ctx := kit.NewContext(root)
	ctx.WinW, ctx.WinH = 400, 300
	ctx.Host = kit.HostFuncs{RequestFunc: func() {}}
	return ctx, root
}

func TestA11yEnumSegmentsAndSelection(t *testing.T) {
	ctx, root := a11yRig()
	enum := NewEnum().BaseWidget()
	enum.Items.V = []string{"Low", "Mid", "High"}
	enum.Value = 1
	enum.X, enum.Y, enum.W, enum.H = 5, 6, 150, 20
	root.Add(enum)

	nodes, _ := a11y.Tree(ctx, "")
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
	require.True(t, a11y.Action(ctx, &kit.A11yRequest{ID: high.ID, Action: kit.A11yClick}))
	require.Equal(t, 2.0, enum.Value)
}

func TestPopoverBodySurvivesClose(t *testing.T) {
	ctx, root := pickerRig(t)
	pop := NewPopover().BaseWidget()
	pop.X, pop.Y, pop.W, pop.H = 0, 0, 80, 24
	body := kit.NewColumn().BaseWidget()
	keep := kit.NewLabel().BaseWidget()
	keep.Text = "survives"
	body.Add(keep)
	pop.Add(body)
	root.Add(pop)
	ctx.Layout()
	require.Equal(t, 1, pop.Widget.(kit.Presser).Press(&kit.InputEvent{Inside: true}))
	require.Equal(t, 1, ctx.PopupCount())

	ctx.ClosePopups()
	require.Zero(t, ctx.PopupCount())
	require.Same(t, pop, body.Parent)
	require.Contains(t, body.Kids, keep)
}
