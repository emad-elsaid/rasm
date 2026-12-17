// Tests for the menu accessibility items.
// SPDX-License-Identifier: GPL-3.0-or-later
package menus

import (
	"testing"

	"github.com/emad-elsaid/bui-go/kit"
	"github.com/emad-elsaid/bui-go/kit/a11y"
	"github.com/stretchr/testify/require"
)

func init() {
	a11y.Install()
}

func TestA11yMenuItemsAndPick(t *testing.T) {
	ctx, root := menuRig(t)
	picked := 0
	items := []kit.MenuItem{
		{Text: "Alpha", Shortcut: "Ctrl+A", Checked: -1, Enabled: 1, Fn: func(any) { picked = 1 }},
		{Text: "-"},
		{Text: "Beta", Checked: 1, Enabled: 1},
		{Text: "Gamma", Enabled: 0},
	}
	menu := OpenMenu(ctx, root, items, "", "", 20, 20)
	w, h := kit.Natural(menu, testRD)
	kit.Arrange(menu, menu.X, menu.Y, w, h, testRD)

	nodes, _ := a11y.Tree(ctx, "")
	require.GreaterOrEqual(t, a11yRoleCount(nodes, uint16(kit.RoleMenu)), 1)

	alpha := a11yByName(t, nodes, "Alpha")
	require.Equal(t, uint16(kit.RoleMenuItem), alpha.Role)
	require.Equal(t, "Ctrl+A", alpha.Description)
	require.NotZero(t, alpha.Flags&kit.A11yClickable)
	require.NotZero(t, alpha.Flags&kit.A11yFocusable)
	r := MenuRowRect(menu, 0)
	require.Equal(t, [4]float32{float32(r.Xmin), float32(r.Ymin), float32(r.W()), float32(r.H())},
		[4]float32{alpha.X, alpha.Y, alpha.W, alpha.H})

	beta := a11yByName(t, nodes, "Beta")
	require.Equal(t, uint16(kit.RoleMenuItemCheckbox), beta.Role)
	require.NotZero(t, beta.Flags&kit.A11yCheckable)
	require.NotZero(t, beta.Flags&kit.A11yChecked)

	gamma := a11yByName(t, nodes, "Gamma")
	require.NotZero(t, gamma.Flags&kit.A11yDisabled)
	require.Equal(t, -1, a11yIndexOfName(nodes, "-")) // separators are looked through

	// a reader focuses and then clicks a row
	require.True(t, a11y.Action(ctx, &kit.A11yRequest{ID: alpha.ID, Action: kit.A11yFocus}))
	require.Equal(t, 0, menu.Hot)
	require.True(t, a11y.Action(ctx, &kit.A11yRequest{ID: alpha.ID, Action: kit.A11yClick}))
	require.Equal(t, 1, picked)
	require.Zero(t, ctx.PopupCount())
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

func a11yRoleCount(nodes []kit.A11yNode, role uint16) int {
	c := 0

	for i := range nodes {
		if nodes[i].Role == role {
			c++
		}
	}

	return c
}

func a11yIndexOfName(nodes []kit.A11yNode, name string) int {
	for i := range nodes {
		if nodes[i].Name == name {
			return i
		}
	}

	return -1
}

func TestMenuOwnsItsCopy(t *testing.T) {
	items := []kit.MenuItem{{Text: "A", Fn: func(any) {}, Sub: []kit.MenuItem{{Text: "B"}}}}
	menu := NewMenu(items, "", "").BaseWidget()
	require.Equal(t, 1, MenuRowCount(menu))
	require.Equal(t, "A", MenuRowText(menu, 0))
	items[0].Text = "changed"
	require.Equal(t, "A", MenuRowText(menu, 0))
}
