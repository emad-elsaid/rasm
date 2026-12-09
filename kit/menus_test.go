// Tests for the menu, pie and tooltip ports: measure, rows, keyboard
// navigation, selection, submenus, search, placement clamping, pie
// geometry and direction picking, tooltip wrap/rect and drawing.
// SPDX-License-Identifier: GPL-3.0-or-later
package kit

import (
	"strconv"

	"strings"
	"testing"

	"github.com/emad-elsaid/bui-go/gpu"
	"github.com/stretchr/testify/require"
)

func menuRig(t *testing.T) (*Context, *Node) {
	t.Helper()
	SetScale(1)
	MeasureReset()
	root := NewNode("column")
	ctx := NewContext(root)
	ctx.WinW, ctx.WinH = 400, 300
	ctx.Host = HostFuncs{RequestFunc: func() {}}
	return ctx, root
}

func TestMenuMeasureAndRows(t *testing.T) {
	menu := menuNew([]MenuItem{
		{Text: "Alpha", Icon: IconsLookup("CHECKMARK"), Checked: -1, Shortcut: "Ctrl+A", Enabled: 1},
		{Text: "-"},
		{Text: "Beta", Checked: 1, Enabled: 1},
		{Text: "Gamma", Enabled: 0},
	}, "Title", "Beta")
	w, h := Natural(menu, testRD)
	u, pad := Unit(), menuPad(menu)
	require.Equal(t, u+3*u+iround(0.5*float32(u))+2*pad, h)
	require.GreaterOrEqual(t, w, 9*u+2*pad)
	require.Equal(t, 2, menu.Hot) // the current item

	Arrange(menu, 10, 20, w, h, testRD)
	r0 := MenuRowRect(menu, 0)
	require.Equal(t, R(10+pad, 20+pad+u, w-2*pad, u), r0)
	r1 := MenuRowRect(menu, 1)
	require.Equal(t, iround(0.5*float32(u)), r1.H())
	require.Equal(t, r0.Ymin+u, r1.Ymin)

	// icons widen the rows' text start; the check row still measures to the title.
	require.Equal(t, 4, MenuRowCount(menu))
	require.Equal(t, "Gamma", MenuRowText(menu, 3))
}

func TestMenuNavigationAndReturn(t *testing.T) {
	ctx, root := menuRig(t)
	var picked []string
	items := []MenuItem{
		{Text: "-", Enabled: 1},
		{Text: "Alpha", Enabled: 1, Fn: func(any) { picked = append(picked, "Alpha") }},
		{Text: "Beta", Enabled: 0, Fn: func(any) { picked = append(picked, "Beta") }},
		{Text: "Gamma", Enabled: 1, Fn: func(any) { picked = append(picked, "Gamma") }},
		{Text: "Delta", Enabled: 1, Fn: func(any) { picked = append(picked, "Delta") }},
	}
	menu := OpenMenu(ctx, root, items, "", "", 20, 20)
	ctx.Layout()
	require.Equal(t, 1, ctx.PopupCount())

	ctx.Key("", "Down", 0)
	require.Equal(t, 1, menu.Hot) // skipped the separator
	ctx.Key("", "Down", 0)
	require.Equal(t, 3, menu.Hot) // skipped the disabled row
	ctx.Key("", "Up", 0)
	require.Equal(t, 1, menu.Hot)
	ctx.Key("", "Home", 0)
	require.Equal(t, 1, menu.Hot)
	ctx.Key("", "End", 0)
	require.Equal(t, 4, menu.Hot)
	ctx.Key("", "Home", 0)
	ctx.Key("", "Return", 0)
	require.Equal(t, []string{"Alpha"}, picked)
	require.Zero(t, ctx.PopupCount())

	// Escape closes the menu (the input handler's popup walk).
	menu = OpenMenu(ctx, root, items, "", "", 20, 20)
	ctx.Layout()
	ctx.Key("", "Escape", 0)
	require.Zero(t, ctx.PopupCount())
	_ = menu
}

func TestMenuClickSelects(t *testing.T) {
	ctx, root := menuRig(t)
	var picked []string
	items := []MenuItem{
		{Text: "-"},
		{Text: "Alpha", Enabled: 1},
		{Text: "Beta", Enabled: 1, Fn: func(any) { picked = append(picked, "Beta") }},
	}
	menu := OpenMenu(ctx, root, items, "", "", 30, 30)
	ctx.Layout()
	row := MenuRowRect(menu, 2)
	x, y := row.Xmin+5, row.Ymin+row.H()/2
	ctx.Press(x, y, 0)
	ctx.Release(x, y, 0)
	require.Equal(t, []string{"Beta"}, picked)
	require.Zero(t, ctx.PopupCount())
}

func TestMenuRefEmitsCall(t *testing.T) {
	ctx, root := menuRig(t)
	ref := struct{ name string }{"target"}
	var gotRef any
	var gotNode *Node
	ctx.On = func(e Event) {
		if c, ok := e.(CallEvent); ok {
			gotNode, gotRef = c.N, c.Fn
		}
	}
	menu := OpenMenu(ctx, root, []MenuItem{{Text: "Call", Enabled: 1, Ref: ref}}, "", "", 20, 20)
	ctx.Layout()
	ctx.Key("", "Down", 0)
	ctx.Key("", "Return", 0)
	require.Equal(t, ref, gotRef)
	require.Equal(t, root, gotNode) // the owner is the root when none was given
	_ = menu
}

func TestMenuSubmenuOpensAndCloses(t *testing.T) {
	ctx, root := menuRig(t)
	var picked string
	items := []MenuItem{{
		Text: "Sub", Enabled: 1,
		Sub: []MenuItem{{Text: "Child", Enabled: 1, Fn: func(any) { picked = "child" }}},
	}}
	menu := OpenMenu(ctx, root, items, "", "", 20, 20)
	ctx.Layout()
	ctx.Key("", "Down", 0)
	ctx.Key("", "Right", 0)
	require.Equal(t, 2, ctx.PopupCount())
	sub := ctx.Popup(1)
	require.Equal(t, menu, sub.Parent)
	require.Equal(t, menu.X+menu.W, sub.X) // beside the row
	require.Equal(t, 0, menuDataOf(sub).fromRow)
	require.Equal(t, 0, menuChildRow(menu))

	ctx.Key("", "Left", 0) // back to the parent menu
	require.Equal(t, 1, ctx.PopupCount())
	require.Equal(t, menu, ctx.Popup(0))

	ctx.Key("", "Right", 0)
	ctx.Key("", "Down", 0)
	ctx.Key("", "Return", 0)
	require.Equal(t, "child", picked)
	require.Zero(t, ctx.PopupCount())
}

func TestMenuSearchFiltersAndPicks(t *testing.T) {
	ctx, root := menuRig(t)
	var picked string
	items := []MenuItem{
		{Text: "Cube", Enabled: 1, Fn: func(any) { picked = "Cube" }},
		{Text: "Sphere", Enabled: 1, Fn: func(any) { picked = "Sphere" }},
		{Text: "Tools", Enabled: 1, Sub: []MenuItem{
			{Text: "Cylinder", Enabled: 1, Fn: func(any) { picked = "Cylinder" }},
		}},
	}
	menu := OpenMenu(ctx, root, items, "", "", 20, 20)
	ctx.Layout()
	require.Equal(t, 3, MenuRowCount(menu))

	ctx.Key("s", "s", 0)
	ctx.Key("p", "p", 0)
	require.Equal(t, 1, MenuRowCount(menu))
	require.Equal(t, 0, menu.Hot)
	require.Equal(t, "Sphere", MenuRowText(menu, 0))
	ctx.Key("", "Return", 0)
	require.Equal(t, "Sphere", picked)
	// submenu leaves are searchable by their full path
	menu = OpenMenu(ctx, root, items, "", "", 20, 20)
	ctx.Layout()
	ctx.Key("l", "l", 0)
	ctx.Key("i", "i", 0)
	ctx.Key("n", "n", 0)
	ctx.Key("d", "d", 0)
	require.Equal(t, 1, MenuRowCount(menu))
	require.Equal(t, "Tools \u25b8 Cylinder", MenuRowText(menu, 0))
	ctx.Key("", "Return", 0)
	require.Equal(t, "Cylinder", picked)

	// Escape clears the query before closing
	menu = OpenMenu(ctx, root, items, "", "", 20, 20)
	ctx.Layout()
	ctx.Key("l", "l", 0)
	ctx.Key("i", "i", 0)
	ctx.Key("n", "n", 0)
	ctx.Key("d", "d", 0)
	require.Equal(t, 1, MenuRowCount(menu))
	ctx.Key("", "Escape", 0)
	require.Equal(t, 1, ctx.PopupCount())
	require.Equal(t, 3, MenuRowCount(menu))
	ctx.Key("", "Escape", 0)
	require.Zero(t, ctx.PopupCount())
}

func TestPopupPlacementClamps(t *testing.T) {
	ctx, root := menuRig(t)
	var items []MenuItem
	for i := 0; i < 6; i++ {
		items = append(items, MenuItem{Text: "Item", Enabled: 1})
	}
	menu := OpenMenu(ctx, root, items, "", "", 395, 295)
	ctx.Layout()
	w, h := Natural(menu, testRD)
	require.Equal(t, 400-w, menu.X)
	require.Equal(t, max(0, 295-h), menu.Y)
	require.GreaterOrEqual(t, menu.X, 0)
	require.LessOrEqual(t, menu.X+menu.W, 400)
	require.GreaterOrEqual(t, menu.Y, 0)
	require.LessOrEqual(t, menu.Y+menu.H, 300)

	// below the owner
	owner := NewNode("menubutton")
	owner.Text = "Menu"
	owner.Weight = 0
	root.Add(owner)
	ctx.Layout()
	menu2 := OpenMenu(ctx, owner, items, "", "", 0, 0)
	ctx.Layout()
	require.Equal(t, owner.Y+owner.H, menu2.Y)
	require.Equal(t, owner.X, menu2.X)

	// a submenu beside the row flips left when it does not fit
	sub := menuNew(items, "", "")
	pl := popupPlaceOf(sub)
	pl.SideX, pl.SideY, pl.SideXL = 380, 100, 300
	ctx.OpenPopup(sub, root, nil)
	sw, _ := Natural(sub, testRD)
	require.Equal(t, max(0, 300-sw), sub.X)
	require.Equal(t, max(0, min(100, 300-sub.H)), sub.Y)
}

func TestDropdownOpensRealMenu(t *testing.T) {
	ctx, root := menuRig(t)
	dd := NewNode("dropdown")
	dd.Items.V = []string{"One", "Two"}
	dd.Value = 1
	root.Add(dd)
	ctx.Layout()

	require.Equal(t, 1, dd.Class.Press(dd, &InputEvent{}))
	require.Equal(t, 1, ctx.PopupCount())
	menu := ctx.Popup(0)
	require.Equal(t, menuClass, menu.Class)
	require.Equal(t, 1, menu.Hot) // the current item
	require.Equal(t, dd, ctx.PopupOwner(0))
}

func TestPieGeometryAndDirectionPick(t *testing.T) {
	ctx, _ := menuRig(t)
	ctx.PointerX, ctx.PointerY = 200, 150
	var picked []string
	items := []MenuItem{
		{Text: "West", Enabled: 1, Fn: func(any) { picked = append(picked, "West") }},
		{Text: "East", Enabled: 1, Fn: func(any) { picked = append(picked, "East") }},
		{Text: "South", Enabled: 1, Fn: func(any) { picked = append(picked, "South") }},
		{Text: "North", Enabled: 1, Fn: func(any) { picked = append(picked, "North") }},
	}
	pie := OpenPie(ctx, items, "", placeNone, placeNone)
	pie.Anim = 1 // no animation: the items are on the radius
	ctx.Layout()
	pd := pieDataOf(pie)
	require.InDelta(t, float32(220), pd.cx, 0.01) // 100 * scale + 6 units
	require.InDelta(t, float32(150), pd.cy, 0.01)

	rW, rE, rS, rN := MenuRowRect(pie, 0), MenuRowRect(pie, 1), MenuRowRect(pie, 2), MenuRowRect(pie, 3)
	require.Less(t, rW.Xmin+rW.W()/2, int(pd.cx))
	require.Greater(t, rE.Xmin+rE.W()/2, int(pd.cx))
	require.Greater(t, rS.Ymin+rS.H()/2, int(pd.cy))
	require.Less(t, rN.Ymin+rN.H()/2, int(pd.cy))

	// moving east selects the East item by direction
	ctx.Motion(int(pd.cx)+60, int(pd.cy), 0)
	require.Equal(t, 1, pie.Hot)
	require.Equal(t, 4, MenuRowCount(pie))

	ctx.Press(int(pd.cx)+60, int(pd.cy), 0)
	require.Equal(t, []string{"East"}, picked)
	require.Zero(t, ctx.PopupCount())
}

func TestPieKeyboardAccelsAndMore(t *testing.T) {
	ctx, _ := menuRig(t)
	ctx.PointerX, ctx.PointerY = 200, 150
	var items []MenuItem
	for i := 1; i <= 10; i++ {
		name := "I" + strconv.Itoa(i)
		items = append(items, MenuItem{Text: name, Enabled: 1,
			Fn: func(any) {}})
	}
	pie := OpenPie(ctx, items, "", placeNone, placeNone)
	pie.Anim = 1
	ctx.Layout()
	require.Equal(t, pieMaxItems, MenuRowCount(pie))
	require.Equal(t, "More", MenuRowText(pie, pieMaxItems-1))
	require.Len(t, pieDataOf(pie).menu.all[pieMaxItems-1].Sub, 3)

	// numpad 8 is north: the fourth item (W, E, S, N order)
	ctx.Key("8", "8", 0)
	require.Zero(t, ctx.PopupCount())

	// the first item's accelerator is its first letter
	pie = OpenPie(ctx, items, "", placeNone, placeNone)
	pie.Anim = 1
	ctx.Layout()
	require.Equal(t, byte('i'), pieDataOf(pie).accel[0])
	ctx.Key("i", "i", 0)
	require.Zero(t, ctx.PopupCount())

	// opened with a held key: a quick release turns it into a click pie
	ctx.KeyHeld = "q"
	pie = OpenPie(ctx, items, "Title", placeNone, placeNone)
	pie.Anim = 1
	ctx.Layout()
	pd := pieDataOf(pie)
	require.False(t, pd.clickStyle)
	require.Equal(t, "q", pd.key)
	ctx.KeyRelease("q", 0)
	require.True(t, pd.clickStyle)
	require.Equal(t, 1, ctx.PopupCount())
	ctx.ClosePopups()
}

func TestMenuSearchPathClips(t *testing.T) {
	long := strings.Repeat("x", 400)
	var out []MenuItem
	menuFilterWalk([]MenuItem{{Text: long, Sub: []MenuItem{{Text: long}}}}, "", &out)
	require.Len(t, out, 1)
	require.Len(t, out[0].Text, 511) // snprintf full[512]

	out = nil
	menuFilterWalk([]MenuItem{{Text: strings.Repeat("y", 600)}}, "", &out)
	require.Len(t, out, 1)
	require.Len(t, out[0].Text, 511)
}

func TestOpenPopupTooltipDamagesRawRect(t *testing.T) {
	ctx, _ := menuRig(t)
	ctx.FullDirty = false
	ctx.TipShown = 1
	ctx.TipRect = R(100, 100, 50, 20)

	// hide_tooltip grows the rect by 12 on each side
	ctx.Dirty = nil
	ctx.hideTooltip()
	require.Equal(t, []Rect{R(88, 88, 74, 44)}, ctx.Dirty)

	// bk_open_popup damages only the raw rect
	ctx.TipShown = 1
	ctx.Dirty = nil
	ctx.openPopupTooltip()
	require.Equal(t, []Rect{R(100, 100, 50, 20)}, ctx.Dirty)
}

func TestTooltipWrapAndRect(t *testing.T) {
	ctx, root := menuRig(t)
	node := NewNode("button")
	node.Text = "Hover"
	node.Desc = "A tooltip long enough that it wraps over several lines when the window is narrow," +
		" because the wrap width follows the window with a sensible maximum."
	node.Weight = 0
	root.Add(node)
	ctx.Layout()

	ctx.TipNode = node
	ctx.TipX, ctx.TipY = node.X+5, node.Y+5
	var w float32
	h := testRD.tooltipText(ctx, nil, &w)
	require.Greater(t, h, testRD.LineHeight())
	wrap := fmaxf(testRD.LineHeight(), fminf(tipMaxWidth*settingsNow().scale, float32(ctx.WinW)-testRD.LineHeight()*tipPaddingX))
	require.LessOrEqual(t, w, wrap+1)

	// a short tooltip fits the window's clamps exactly
	node.Desc = "Short tip"
	var r Rect
	TooltipRect(ctx, &r)
	require.Greater(t, r.W(), 0)
	require.Greater(t, r.H(), 0)
	mx, my := int(5*settingsNow().scale), int(7*settingsNow().scale)
	require.GreaterOrEqual(t, r.Xmin, mx)
	require.GreaterOrEqual(t, r.Ymin, my)
	require.LessOrEqual(t, r.Xmax, ctx.WinW-mx)
	require.LessOrEqual(t, r.Ymax, ctx.WinH-my)

	// a newline adds the 0.3 line spacer after the first paragraph
	node.Desc = "one\ntwo"
	require.InDelta(t, float64(2*testRD.LineHeight()+testRD.LineHeight()*tipSpacer),
		float64(testRD.tooltipText(ctx, nil, nil)), 0.01)
}

func TestTooltipTimerAndDraw(t *testing.T) {
	ctx, root := menuRig(t)
	node := NewNode("button")
	node.Text = "Hover"
	node.Desc = "Tip"
	node.Weight = 0
	root.Add(node)
	r := gpu.NewRaster(400, 300)
	ctx.Render(r, 400, 300, true)

	ctx.TipNode = node
	ctx.TipX, ctx.TipY = node.X+5, node.Y+3
	ctx.Hover = node
	ctx.TipShown = 0
	ctx.Grab = nil
	ctx.TooltipTimeout()
	require.Equal(t, 1, ctx.TipShown)
	require.NotEmpty(t, ctx.Dirty)
	rr := ctx.TipRect
	require.Greater(t, rr.W(), 0)
	require.Greater(t, rr.H(), 0)

	px, py := rr.Xmin+rr.W()/2, rr.Ymin+rr.H()/2
	before := pixel(r, px, py)
	ctx.FullDirty = true
	ctx.Render(r, 400, 300, true)
	after := pixel(r, px, py)
	require.NotEqual(t, before, after, "the tooltip is drawn")

	// hiding damages its rect again
	ctx.Dirty = ctx.Dirty[:0]
	require.Equal(t, 1, ctx.hideTooltip())
	require.NotEmpty(t, ctx.Dirty)
}

func TestMenuHoverChangesPixels(t *testing.T) {
	ctx, root := menuRig(t)
	menu := OpenMenu(ctx, root, []MenuItem{
		{Text: "One", Enabled: 1},
		{Text: "Two", Enabled: 1},
	}, "", "", 40, 40)
	ctx.Layout()
	r := gpu.NewRaster(400, 300)
	ctx.Render(r, 400, 300, true)

	row := MenuRowRect(menu, 1)
	x, y := row.Xmin+4, row.Ymin+row.H()/2
	before := pixel(r, x, y)
	menu.Hot = 1
	invalidate(menu)
	ctx.FullDirty = true
	ctx.Render(r, 400, 300, true)
	require.NotEqual(t, before, pixel(r, x, y), "the hovered row is filled")
}
