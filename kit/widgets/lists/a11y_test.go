// Tests for the list and tree accessibility items.
// SPDX-License-Identifier: GPL-3.0-or-later
package lists

import (
	"testing"

	"github.com/emad-elsaid/bui-go/kit"
	"github.com/emad-elsaid/bui-go/kit/a11y"
	"github.com/stretchr/testify/require"
)

func init() {
	a11y.Install()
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

func a11yIndexOfName(nodes []kit.A11yNode, name string) int {
	for i := range nodes {
		if nodes[i].Name == name {
			return i
		}
	}

	return -1
}

func a11yByRole(t *testing.T, nodes []kit.A11yNode, role uint16) kit.A11yNode {
	t.Helper()

	for _, n := range nodes {
		if n.Role == role {
			return n
		}
	}
	t.Fatalf("no accessibility node with role %d", role)

	return kit.A11yNode{}
}

func TestA11yScrolledListBounds(t *testing.T) {
	ctx, root := a11yRig()
	list := NewList().BaseWidget()
	list.X, list.Y, list.W = 0, 0, 100
	list.H = 2*rvPad() + 2*rvRowH(list)
	list.Scroll = 1
	list.Items.V = []string{"R0", "R1", "R2", "R3"}
	list.Value = 1
	root.Add(list)

	nodes, _ := a11y.Tree(ctx, "")
	row1 := a11yByName(t, nodes, "R1")
	row2 := a11yByName(t, nodes, "R2")
	require.Equal(t, float32(rvRowY(list, 1)), row1.Y)
	require.Equal(t, float32(rvRowY(list, 2)), row2.Y)
	require.GreaterOrEqual(t, row1.Y, float32(list.Y))
	require.LessOrEqual(t, row2.Y+row2.H, float32(list.Y+list.H))
	require.Equal(t, float32(list.W-rvBarW(list)), row1.W)
	require.Equal(t, -1, a11yIndexOfName(nodes, "R0"))
	require.Equal(t, -1, a11yIndexOfName(nodes, "R3"))
}

func TestA11yListAndTreeItems(t *testing.T) {
	ctx, root := a11yRig()

	list := NewList().BaseWidget()
	list.X, list.Y, list.W = 20, 30, 120
	list.H = 2*rvPad() + 2*rvRowH(list) // exactly two rows in view
	list.Items.V = []string{"Alpha", "Beta", "Gamma"}
	list.Value = 1
	root.Add(list)

	nodes, _ := a11y.Tree(ctx, "")
	require.Equal(t, uint16(kit.RoleListBox), a11yByRole(t, nodes, uint16(kit.RoleListBox)).Role)

	// only the rows in view, with their row geometry
	var rows []kit.A11yNode

	for _, n := range nodes {
		if n.Role == kit.RoleListBoxOption {
			rows = append(rows, n)
		}
	}
	require.Len(t, rows, 2)

	for i, name := range []string{"Alpha", "Beta"} {
		item := a11yByName(t, nodes, name)
		require.Equal(t, uint16(kit.RoleListBoxOption), item.Role)
		require.Equal(t, float32(list.X), item.X)
		require.Equal(t, float32(rvRowY(list, i)), item.Y)
		require.Equal(t, float32(list.W-rvBarW(list)), item.W)
		require.Equal(t, float32(rvRowH(list)), item.H)
		require.NotZero(t, item.Flags&kit.A11ySelectable)
		if i == 1 {
			require.NotZero(t, item.Flags&kit.A11ySelected)
		}
	}
	require.Equal(t, -1, a11yIndexOfName(nodes, "Gamma")) // out of view

	alpha := a11yByName(t, nodes, "Alpha")
	require.True(t, a11y.Action(ctx, &kit.A11yRequest{ID: alpha.ID, Action: kit.A11yClick}))
	require.Equal(t, 0.0, list.Value)

	checkTreeItems(t, ctx, root)
}

func checkTreeItems(t *testing.T, ctx *kit.Context, root *kit.Node) {
	t.Helper()
	tree := NewTree().BaseWidget()
	tree.X, tree.Y, tree.W = 20, 140, 150
	tree.H = 4*rvPad() + 4*rvRowH(tree)
	r := NewTreeItem("Scene", 0)
	cam := NewTreeItem("Camera", 0)
	mesh := NewTreeItem("Mesh", 0)
	r.Add(cam)
	r.Add(mesh)
	TreeSetRoots(tree, []*TreeItem{r})
	root.Add(tree)

	nodes, _ := a11y.Tree(ctx, "")
	require.Equal(t, uint16(kit.RoleTree), a11yByRole(t, nodes, uint16(kit.RoleTree)).Role)
	camItem := a11yByName(t, nodes, "Camera")
	require.Equal(t, uint16(kit.RoleTreeItem), camItem.Role)
	require.True(t, a11y.Action(ctx, &kit.A11yRequest{ID: camItem.ID, Action: kit.A11yClick}))
	require.Equal(t, cam, TreeSelected(tree))
}
