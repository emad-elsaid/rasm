// Tests for the tabs class and its accessibility hooks.
//
// SPDX-License-Identifier: GPL-3.0-or-later
package panel

import (
	"testing"

	"github.com/emad-elsaid/bui-go/kit"
	"github.com/emad-elsaid/bui-go/kit/a11y"
	"github.com/stretchr/testify/require"
)

func init() {
	a11y.Install()
}

func TestTabsSelectAndPages(t *testing.T) {
	tabs := NewTabs().BaseWidget()
	require.NotNil(t, tabs)
	tabs.Items.V = []string{"One", "Two"}
	p1, p2 := labelNode("page one"), labelNode("page two")
	tabs.Add(p1)
	tabs.Add(p2)
	tabs.X, tabs.Y, tabs.W, tabs.H = 0, 0, 200, 100
	tabs.Current = 0
	kit.Natural(tabs, testRD)
	tabsArrange(testRD, tabs)
	require.NotZero(t, p1.Flags&kit.NFVisible)
	require.Zero(t, p2.Flags&kit.NFVisible)

	// the second tab starts after the first's text width + 2 units + 2 px
	tx, tw := tabGeom(testRD, tabs, 1)
	require.Greater(t, tx, 0)
	tabsPress(tabs, &kit.InputEvent{X: tx + tw/2, Y: 5})
	require.Equal(t, 1, tabs.Current)
	tabsArrange(testRD, tabs)
	require.NotZero(t, p2.Flags&kit.NFVisible)
	require.Zero(t, p1.Flags&kit.NFVisible)

	// Ctrl+wheel cycles (delta > 0 goes back)
	tabsWheel(tabs, &kit.InputEvent{Mods: kit.Ctrl, Delta: 1})
	require.Equal(t, 0, tabs.Current)
}

func TestTabsMeasure(t *testing.T) {
	tabs := NewTabs().BaseWidget()
	tabs.Items.V = []string{"A", "BB"}
	page := labelNode("wide page")
	tabs.Add(page)
	w, h := kit.Natural(tabs, testRD)
	pw, ph := kit.Natural(page, testRD)
	require.Equal(t, tabH(tabs)+ph, h)
	require.GreaterOrEqual(t, w, pw)

	tabsW := 0
	for _, s := range tabs.Items.V {
		tabsW += int(testRD.TextWidth(s, false)) + 2*testRD.Unit() + 2
	}
	require.GreaterOrEqual(t, w, tabsW)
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

func a11yByRole(t *testing.T, nodes []kit.A11yNode, role uint16) (int, kit.A11yNode) {
	t.Helper()

	for i, n := range nodes {
		if n.Role == role {
			return i, n
		}
	}
	t.Fatalf("no accessibility node with role %d", role)

	return -1, kit.A11yNode{}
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

func TestA11yTabItemsAndSelection(t *testing.T) {
	ctx, root := a11yRig()
	tabs := NewTabs().BaseWidget()
	tabs.Items.V = []string{"One", "Two"}
	tabs.X, tabs.Y, tabs.W, tabs.H = 10, 10, 200, 100
	page1, page2 := kit.NewColumn().BaseWidget(), kit.NewColumn().BaseWidget()
	l1, l2 := labelNode("Page1"), labelNode("Page2")
	page1.Add(l1)
	page2.Add(l2)
	page2.Flags &^= kit.NFVisible
	tabs.Add(page1)
	tabs.Add(page2)
	root.Add(tabs)

	nodes, _ := a11y.Tree(ctx, "")
	tli, _ := a11yByRole(t, nodes, kit.RoleTabList)

	for i, name := range tabs.Items.V {
		tx, tw := tabGeom(testRD, tabs, i)
		item := a11yByName(t, nodes, name)
		require.Equal(t, uint16(kit.RoleTab), item.Role)
		require.NotZero(t, item.Flags&kit.A11ySelectable)
		require.Equal(t, int32(tli), item.Parent)
		require.Equal(t, float32(tx), item.X)
		require.Equal(t, float32(tabs.Y), item.Y)
		require.Equal(t, float32(tw), item.W)
		require.Equal(t, float32(tabH(tabs)), item.H)
		if i == tabs.Current {
			require.NotZero(t, item.Flags&kit.A11ySelected)
		} else {
			require.Zero(t, item.Flags&kit.A11ySelected)
		}
	}

	a11yByName(t, nodes, "Page1")

	for _, n := range nodes {
		require.NotEqual(t, "Page2", n.Name)
	}

	two := a11yByName(t, nodes, "Two")
	require.True(t, a11y.Action(ctx, &kit.A11yRequest{ID: two.ID, Action: kit.A11yClick}))
	require.Equal(t, 1, tabs.Current)
}

func TestA11yPanelExpandCollapse(t *testing.T) {
	ctx, root := a11yRig()
	p := NewPanel().BaseWidget()
	root.Add(p)

	nodes, _ := a11y.Tree(ctx, "")
	_, an := a11yByRole(t, nodes, kit.RoleGroup)
	require.NotZero(t, an.Flags&kit.A11yExpandable)
	require.NotZero(t, an.Flags&kit.A11yExpanded)

	require.True(t, a11y.Action(ctx, &kit.A11yRequest{ID: an.ID, Action: kit.A11yCollapse}))
	nodes, _ = a11y.Tree(ctx, "")
	_, an = a11yByRole(t, nodes, kit.RoleGroup)
	require.NotZero(t, p.Flags&kit.NFCollapsed)
	require.Zero(t, an.Flags&kit.A11yExpanded)

	require.True(t, a11y.Action(ctx, &kit.A11yRequest{ID: an.ID, Action: kit.A11yExpand}))
	require.Zero(t, p.Flags&kit.NFCollapsed)
}
