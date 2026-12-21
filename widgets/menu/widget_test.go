// SPDX-License-Identifier: GPL-3.0-or-later

package menu

import (
	"strings"
	"testing"
	"time"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/a11y"
	"github.com/emad-elsaid/rasm/anim"
	"github.com/emad-elsaid/rasm/gpu"
	"github.com/emad-elsaid/rasm/icons"
	"github.com/emad-elsaid/rasm/widgets/internal/menutest"
	"github.com/emad-elsaid/rasm/widgets/label"
	"github.com/stretchr/testify/require"
)

// shared: frame setup and drawing assertions use the same renderer in serial tests.
var testRD = rasm.NewRenderer()

func TestMenu_Measure(t *testing.T) {
	menu := New([]rasm.MenuItem{
		{Text: "Alpha", Icon: icons.Checkmark, Checked: -1, Shortcut: "Ctrl+A", Enabled: 1},
		{Text: "-"},
		{Text: "Beta", Checked: 1, Enabled: 1},
		{Text: "Gamma", Enabled: 0},
	}, Opt{Title: "Title", Current: "Beta"})
	w, h := rasm.Natural(menu, testRD)
	u, pad := rasm.Unit(), menuPad(menu)
	require.Equal(t, u+3*u+rasm.IRound(0.5*float32(u))+2*pad, h)
	require.GreaterOrEqual(t, w, 9*u+2*pad)
	require.Equal(t, 2, menu.Hot) // the current item

	rasm.Arrange(menu, 10, 20, w, h, testRD)

	r0 := RowRect(menu, 0)
	require.Equal(t, rasm.R(10+pad, 20+pad+u, w-2*pad, u), r0)

	r1 := RowRect(menu, 1)
	require.Equal(t, rasm.IRound(0.5*float32(u)), r1.H())
	require.Equal(t, r0.Ymin+u, r1.Ymin)

	// icons widen the rows' text start; the check row still measures to the title.
	require.Equal(t, 4, RowCount(menu))
	require.Equal(t, "Gamma", RowText(menu, 3))
}

func TestOpenMenu(t *testing.T) {
	t.Run("surface settles without moving the hit area", func(t *testing.T) {
		ctx, root := menutest.MenuRig(t)
		defer ctx.Free()

		var now time.Duration

		ctx.SetAnimationClock(func() time.Duration { return now })
		OpenMenu(ctx, root, []rasm.MenuItem{{Text: "One", Enabled: 1}}, "", "", 40, 40)

		m := rasm.As[*Menu](ctx.Popup(ctx.PopupCount() - 1))
		r := gpu.NewRaster(400, 300)
		_, err := ctx.Render(r, 400, 300, true)
		require.NoError(t, err)

		row := m.RowRect(0)
		x, y := m.X+m.W/2, m.Y+1

		start := menutest.Pixel(r, x, y)

		now += time.Second

		_, err = ctx.Render(r, 400, 300, false)
		require.NoError(t, err)
		require.Equal(t, row, m.RowRect(0))

		if anim.Available() {
			require.NotEqual(t, start, menutest.Pixel(r, x, y))
		}

		require.False(t, ctx.Animating())
	})

	t.Run("MenuNavigationAndReturn", func(t *testing.T) {
		ctx, root := menutest.MenuRig(t)

		var picked []string

		items := []rasm.MenuItem{
			{Text: "-", Enabled: 1},
			{Text: "Alpha", Enabled: 1, Fn: func(any) { picked = append(picked, "Alpha") }},
			{Text: "Beta", Enabled: 0, Fn: func(any) { picked = append(picked, "Beta") }},
			{Text: "Gamma", Enabled: 1, Fn: func(any) { picked = append(picked, "Gamma") }},
			{Text: "Delta", Enabled: 1, Fn: func(any) { picked = append(picked, "Delta") }},
		}
		OpenMenu(ctx, root, items, "", "", 20, 20)

		menu := rasm.As[*Menu](ctx.Popup(ctx.PopupCount() - 1))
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
		OpenMenu(ctx, root, items, "", "", 20, 20)

		menu = rasm.As[*Menu](ctx.Popup(ctx.PopupCount() - 1))
		ctx.Layout()
		ctx.Key("", "Escape", 0)
		require.Zero(t, ctx.PopupCount())

		_ = menu
	})

	t.Run("MenuClickSelects", func(t *testing.T) {
		ctx, root := menutest.MenuRig(t)

		var picked []string

		items := []rasm.MenuItem{
			{Text: "-"},
			{Text: "Alpha", Enabled: 1},
			{Text: "Beta", Enabled: 1, Fn: func(any) { picked = append(picked, "Beta") }},
		}
		OpenMenu(ctx, root, items, "", "", 30, 30)

		menu := rasm.As[*Menu](ctx.Popup(ctx.PopupCount() - 1))
		ctx.Layout()

		row := RowRect(menu, 2)

		x, y := row.Xmin+5, row.Ymin+row.H()/2
		ctx.Press(x, y, 0)
		ctx.Release(x, y, 0)
		require.Equal(t, []string{"Beta"}, picked)
		require.Zero(t, ctx.PopupCount())
	})

	t.Run("MenuRefEmitsCall", func(t *testing.T) {
		ctx, root := menutest.MenuRig(t)
		ref := struct{ name string }{"target"}

		var (
			gotRef  any
			gotNode *rasm.Base
		)

		ctx.On = func(e rasm.Event) {
			if c, ok := e.(rasm.CallEvent); ok {
				gotNode, gotRef = c.N, c.Fn
			}
		}
		OpenMenu(ctx, root, []rasm.MenuItem{{Text: "Call", Enabled: 1, Ref: ref}}, "", "", 20, 20)

		menu := rasm.As[*Menu](ctx.Popup(ctx.PopupCount() - 1))
		ctx.Layout()
		ctx.Key("", "Down", 0)
		ctx.Key("", "Return", 0)
		require.Equal(t, ref, gotRef)
		require.Equal(t, root, gotNode) // the owner is the root when none was given

		_ = menu
	})

	t.Run("MenuHoverChangesPixels", func(t *testing.T) {
		ctx, root := menutest.MenuRig(t)

		var now time.Duration

		ctx.SetAnimationClock(func() time.Duration { return now })
		OpenMenu(ctx, root, []rasm.MenuItem{
			{Text: "One", Enabled: 1},
			{Text: "Two", Enabled: 1},
		}, "", "", 40, 40)

		menu := rasm.As[*Menu](ctx.Popup(ctx.PopupCount() - 1))
		ctx.Layout()

		r := gpu.NewRaster(400, 300)
		_, drawErr := ctx.Render(r, 400, 300, true)
		require.NoError(t, drawErr)

		now += time.Second

		_, drawErr = ctx.Render(r, 400, 300, false)
		require.NoError(t, drawErr)

		row := RowRect(menu, 1)
		x, y := row.Xmin+4, row.Ymin+row.H()/2
		before := menutest.Pixel(r, x, y)

		menu.Hot = 1
		rasm.Invalidate(menu)

		ctx.FullDirty = true
		_, drawErr = ctx.Render(r, 400, 300, true)
		require.NoError(t, drawErr)

		now += 100 * time.Millisecond

		_, drawErr = ctx.Render(r, 400, 300, false)
		require.NoError(t, drawErr)
		require.NotEqual(t, before, menutest.Pixel(r, x, y), "the hovered row is filled")
	})

	t.Run("MenuSearchLeafUnderDisabledSubmenuNotPickable", func(t *testing.T) {
		ctx, root := menutest.MenuRig(t)

		var picked []string

		pick := func(s string) func(any) { return func(any) { picked = append(picked, s) } }

		items := []rasm.MenuItem{
			{Text: "Off", Enabled: 0, Sub: []rasm.MenuItem{
				{Text: "Gear", Enabled: 1, Fn: pick("Gear")},
				{Text: "Inner", Enabled: 1, Sub: []rasm.MenuItem{{Text: "Gadget", Enabled: 1, Fn: pick("Gadget")}}},
			}},
			{Text: "On", Enabled: 1, Sub: []rasm.MenuItem{{Text: "Gizmo", Enabled: 1, Fn: pick("Gizmo")}}},
		}
		for _, q := range []string{"gear", "gadget"} {
			OpenMenu(ctx, root, items, "", "", 20, 20)

			menu := rasm.As[*Menu](ctx.Popup(ctx.PopupCount() - 1))
			ctx.Layout()

			for _, c := range q {
				ctx.Key(string(c), string(c), 0)
			}

			require.Equal(t, 1, RowCount(menu), q)
			ctx.Key("", "Return", 0)
			require.Empty(t, picked, q)
			require.Equal(t, 1, ctx.PopupCount(), q)
			ctx.ClosePopups()
		}

		OpenMenu(ctx, root, items, "", "", 20, 20)

		menu := rasm.As[*Menu](ctx.Popup(ctx.PopupCount() - 1))
		ctx.Layout()

		for _, c := range "gizmo" {
			ctx.Key(string(c), string(c), 0)
		}

		ctx.Key("", "Return", 0)
		require.Equal(t, []string{"Gizmo"}, picked)

		_ = menu
	})
}

func TestMenuChildRow(t *testing.T) {
	ctx, root := menutest.MenuRig(t)

	var picked string

	items := []rasm.MenuItem{{
		Text: "Sub", Enabled: 1,
		Sub: []rasm.MenuItem{{Text: "Child", Enabled: 1, Fn: func(any) { picked = "child" }}},
	}}
	OpenMenu(ctx, root, items, "", "", 20, 20)

	menu := rasm.As[*Menu](ctx.Popup(ctx.PopupCount() - 1))
	ctx.Layout()
	ctx.Key("", "Down", 0)
	ctx.Key("", "Right", 0)
	require.Equal(t, 2, ctx.PopupCount())

	sub := ctx.Popup(1)
	require.Same(t, &menu.Base, sub.Parent)
	require.Equal(t, menu.X+menu.W, sub.X) // beside the row
	require.Equal(t, 0, rasm.As[*Menu](sub).fromRow)
	require.Equal(t, 0, menuChildRow(menu))

	ctx.Key("", "Left", 0) // back to the parent menu
	require.Equal(t, 1, ctx.PopupCount())
	require.Same(t, &menu.Base, ctx.Popup(0))

	ctx.Key("", "Right", 0)
	ctx.Key("", "Down", 0)
	ctx.Key("", "Return", 0)
	require.Equal(t, "child", picked)
	require.Zero(t, ctx.PopupCount())
}

func TestRowCount(t *testing.T) {
	ctx, root := menutest.MenuRig(t)

	var picked string

	items := []rasm.MenuItem{
		{Text: "Cube", Enabled: 1, Fn: func(any) { picked = "Cube" }},
		{Text: "Sphere", Enabled: 1, Fn: func(any) { picked = "Sphere" }},
		{Text: "Tools", Enabled: 1, Sub: []rasm.MenuItem{
			{Text: "Cylinder", Enabled: 1, Fn: func(any) { picked = "Cylinder" }},
		}},
	}
	OpenMenu(ctx, root, items, "", "", 20, 20)

	menu := rasm.As[*Menu](ctx.Popup(ctx.PopupCount() - 1))
	ctx.Layout()
	require.Equal(t, 3, RowCount(menu))

	ctx.Key("s", "s", 0)
	ctx.Key("p", "p", 0)
	require.Equal(t, 1, RowCount(menu))
	require.Equal(t, 0, menu.Hot)
	require.Equal(t, "Sphere", RowText(menu, 0))
	ctx.Key("", "Return", 0)
	require.Equal(t, "Sphere", picked)
	// submenu leaves are searchable by their full path
	OpenMenu(ctx, root, items, "", "", 20, 20)

	menu = rasm.As[*Menu](ctx.Popup(ctx.PopupCount() - 1))
	ctx.Layout()
	ctx.Key("l", "l", 0)
	ctx.Key("i", "i", 0)
	ctx.Key("n", "n", 0)
	ctx.Key("d", "d", 0)
	require.Equal(t, 1, RowCount(menu))
	require.Equal(t, "Tools \u25b8 Cylinder", RowText(menu, 0))

	ctx.Key("", "Return", 0)
	require.Equal(t, "Cylinder", picked)

	// Escape clears the query before closing
	OpenMenu(ctx, root, items, "", "", 20, 20)

	menu = rasm.As[*Menu](ctx.Popup(ctx.PopupCount() - 1))
	ctx.Layout()
	ctx.Key("l", "l", 0)
	ctx.Key("i", "i", 0)
	ctx.Key("n", "n", 0)
	ctx.Key("d", "d", 0)
	require.Equal(t, 1, RowCount(menu))
	ctx.Key("", "Escape", 0)

	require.Equal(t, 1, ctx.PopupCount())
	require.Equal(t, 3, RowCount(menu))
	ctx.Key("", "Escape", 0)
	require.Zero(t, ctx.PopupCount())
}

func TestMenu_Wheel(t *testing.T) {
	ctx, root := menutest.MenuRig(t)
	defer ctx.Free()

	items := make([]rasm.MenuItem, 40)
	for i := range items {
		items[i] = rasm.MenuItem{Text: "Action", Enabled: 1}
	}

	items[1].Text = "-"

	picked := false

	items[39] = rasm.MenuItem{Text: "Last", Enabled: 1, Fn: func(any) { picked = true }}
	OpenMenu(ctx, root, items, "Title", "", 395, 295)

	m := rasm.As[*Menu](ctx.Popup(ctx.PopupCount() - 1))
	ctx.Layout()
	require.LessOrEqual(t, m.Y+m.H, ctx.WinH)
	ctx.Key("", "End", 0)

	require.Equal(t, 39, m.Hot)
	require.LessOrEqual(t, m.RowRect(39).Ymax, ctx.WinH)
	ctx.Key("", "Home", 0)
	require.Equal(t, m.Y+menuPad(m)+menuTitleH(m), m.RowRect(0).Ymin)

	x, y := m.X+m.W/2, m.Y+m.H/2
	require.Equal(t, 1, ctx.Wheel(x, y, -100, 0))

	_, drawErr := ctx.Render(gpu.NewRaster(400, 300), 400, 300, true)
	require.NoError(t, drawErr)
	require.Equal(t, -1, menuRowAt(m, m.Y+menuPad(m)+1))

	last := m.RowRect(39)
	require.LessOrEqual(t, last.Ymax, ctx.WinH)

	y = last.Ymin + last.H()/2
	ctx.Press(x, y, 0)
	ctx.Release(x, y, 0)
	require.True(t, picked)
}

func TestMenu_Placement(t *testing.T) {
	t.Run("WideFilteredPath", func(t *testing.T) {
		ctx, root := menutest.MenuRig(t)
		defer ctx.Free()

		parent := strings.Repeat("é", 300)
		leaf := rasm.MenuItem{Text: "Target", Shortcut: "Ctrl+T", Enabled: 1}
		OpenMenu(
			ctx,
			root,
			[]rasm.MenuItem{{Text: parent, Enabled: 1, Sub: []rasm.MenuItem{leaf}}},
			"",
			"",
			10,
			10,
		)

		m := rasm.As[*Menu](ctx.Popup(ctx.PopupCount() - 1))
		ctx.Key("target", "t", 0)

		_, drawErr := ctx.Render(gpu.NewRaster(400, 300), 400, 300, true)
		require.NoError(t, drawErr)
		require.Equal(t, parent+" ▸ Target", m.RowText(0))
		require.LessOrEqual(t, m.X+m.W, ctx.WinW)
	})

	ctx, root := menutest.MenuRig(t)

	var items []rasm.MenuItem

	for range 6 {
		items = append(items, rasm.MenuItem{Text: "Item", Enabled: 1})
	}

	OpenMenu(ctx, root, items, "", "", 395, 295)

	menu := rasm.As[*Menu](ctx.Popup(ctx.PopupCount() - 1))
	ctx.Layout()

	w, h := rasm.Natural(menu, testRD)

	require.Equal(t, 400-w, menu.X)
	require.Equal(t, max(0, 295-h), menu.Y)
	require.GreaterOrEqual(t, menu.X, 0)
	require.LessOrEqual(t, menu.X+menu.W, 400)
	require.GreaterOrEqual(t, menu.Y, 0)
	require.LessOrEqual(t, menu.Y+menu.H, 300)

	// below the owner
	owner := label.New("Menu", label.Opt{}).BaseWidget()

	owner.Weight = 0
	root.Add(owner)
	ctx.Layout()
	OpenMenu(ctx, owner, items, "", "", 0, 0)

	menu2 := rasm.As[*Menu](ctx.Popup(ctx.PopupCount() - 1))
	ctx.Layout()
	require.Equal(t, owner.Y+owner.H, menu2.Y)
	require.Equal(t, owner.X, menu2.X)

	// a submenu beside the row flips left when it does not fit
	sub := New(items, Opt{})
	pl := sub.Placement()

	pl.SideX, pl.SideY, pl.SideXL = 380, 100, 300

	ctx.OpenPopup(sub, root, nil)

	sw, _ := rasm.Natural(sub, testRD)
	require.Equal(t, max(0, 300-sw), sub.X)
	require.Equal(t, max(0, min(100, 300-sub.H)), sub.Y)
}

func TestMenuFitPath(t *testing.T) {
	path := strings.Repeat("é", 80) + " ▸ Target"
	short := "… ▸ Target"

	require.Equal(t, path, menuFitPath(testRD, path, 2000))
	require.Equal(t, short, menuFitPath(testRD, path, 150))
	require.Equal(t, "Target", menuFitPath(testRD, path, 10))
}

func TestMenuFilterWalk(t *testing.T) {
	long := strings.Repeat("x", 400)
	out := menuFilterWalk(nil, []rasm.MenuItem{{Text: long, Sub: []rasm.MenuItem{{Text: long}}}}, "", true)
	require.Len(t, out, 1)
	require.Equal(t, long+" ▸ "+long, out[0].Text)

	label := strings.Repeat("y", 510) + "é"

	out = menuFilterWalk(nil, []rasm.MenuItem{{Text: label}}, "", true)
	require.Len(t, out, 1)
	require.Equal(t, label, out[0].Text)
}

func TestMenuSearchKey(t *testing.T) {
	ctx, root := menutest.MenuRig(t)
	label := strings.Repeat("a", 126) + "é"
	OpenMenu(ctx, root, []rasm.MenuItem{{Text: label, Enabled: 1}}, "", "", 20, 20)

	m := rasm.As[*Menu](ctx.Popup(ctx.PopupCount() - 1))
	ctx.Layout()
	ctx.Key(label, "", 0)
	require.Equal(t, label, m.query)
	require.Equal(t, label, m.RowText(0))
}

func init() {
	a11y.Install()
}

func TestMenuItems(t *testing.T) {
	ctx, root := menutest.MenuRig(t)
	picked := 0
	items := []rasm.MenuItem{
		{Text: "Alpha", Shortcut: "Ctrl+A", Checked: -1, Enabled: 1, Fn: func(any) { picked = 1 }},
		{Text: "-"},
		{Text: "Beta", Checked: 1, Enabled: 1},
		{Text: "Gamma", Enabled: 0},
	}
	OpenMenu(ctx, root, items, "", "", 20, 20)

	menu := rasm.As[*Menu](ctx.Popup(ctx.PopupCount() - 1))
	w, h := rasm.Natural(menu, testRD)
	rasm.Arrange(menu, menu.X, menu.Y, w, h, testRD)

	nodes, _ := a11y.Tree(ctx, "")
	require.GreaterOrEqual(t, a11yRoleCount(nodes, uint16(rasm.RoleMenu)), 1)

	alpha := menutest.A11yByName(t, nodes, "Alpha")
	require.Equal(t, uint16(rasm.RoleMenuItem), alpha.Role)
	require.Equal(t, "Ctrl+A", alpha.Description)
	require.NotZero(t, alpha.Flags&rasm.A11yClickable)
	require.NotZero(t, alpha.Flags&rasm.A11yFocusable)

	r := RowRect(menu, 0)
	require.Equal(t, [4]float32{float32(r.Xmin), float32(r.Ymin), float32(r.W()), float32(r.H())},
		[4]float32{alpha.X, alpha.Y, alpha.W, alpha.H})

	beta := menutest.A11yByName(t, nodes, "Beta")
	require.Equal(t, uint16(rasm.RoleMenuItemCheckbox), beta.Role)
	require.NotZero(t, beta.Flags&rasm.A11yCheckable)
	require.NotZero(t, beta.Flags&rasm.A11yChecked)

	gamma := menutest.A11yByName(t, nodes, "Gamma")
	require.NotZero(t, gamma.Flags&rasm.A11yDisabled)
	require.Equal(t, -1, a11yIndexOfName(nodes, "-")) // separators are looked through

	// a reader focuses and then clicks a row
	require.True(t, a11y.Action(ctx, &rasm.A11yRequest{ID: alpha.ID, Action: rasm.A11yFocus}))
	require.Equal(t, 0, menu.Hot)
	require.True(t, a11y.Action(ctx, &rasm.A11yRequest{ID: alpha.ID, Action: rasm.A11yClick}))
	require.Equal(t, 1, picked)
	require.Zero(t, ctx.PopupCount())
}

func a11yRoleCount(nodes []rasm.A11yNode, role uint16) int {
	c := 0

	for i := range nodes {
		if nodes[i].Role == role {
			c++
		}
	}

	return c
}

func a11yIndexOfName(nodes []rasm.A11yNode, name string) int {
	for i := range nodes {
		if nodes[i].Name == name {
			return i
		}
	}

	return -1
}

func TestRowText(t *testing.T) {
	items := []rasm.MenuItem{{Text: "A", Fn: func(any) {}, Sub: []rasm.MenuItem{{Text: "B"}}}}
	menu := New(items, Opt{}).BaseWidget()
	require.Equal(t, 1, RowCount(menu))
	require.Equal(t, "A", RowText(menu, 0))

	items[0].Text = "changed"

	require.Equal(t, "A", RowText(menu, 0))
}
