// SPDX-License-Identifier: GPL-3.0-or-later

package nodeeditor

import (
	"testing"

	"github.com/emad-elsaid/rasm/coretest"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/gpu"
	"github.com/emad-elsaid/rasm/widgets/button"
	"github.com/emad-elsaid/rasm/widgets/checkbox"
	"github.com/emad-elsaid/rasm/widgets/column"
	"github.com/emad-elsaid/rasm/widgets/dropdown"
	"github.com/emad-elsaid/rasm/widgets/graphnode"
	"github.com/emad-elsaid/rasm/widgets/label"
	"github.com/emad-elsaid/rasm/widgets/menu"
	"github.com/stretchr/testify/require"
)

type nodeEmit struct {
	node *rasm.Base
	kind int
	a, b float64
}

func nodeRig(t *testing.T, w, h int) (*rasm.Context, *NodeEditor) {
	t.Helper()
	rasm.MeasureReset()
	editor := New(Opt{})
	require.NotNil(t, editor)
	ctx := rasm.NewContext(editor)
	require.True(t, ctx.SetTheme("dark"))
	ctx.SetScale(1)
	ctx.WinW, ctx.WinH = w, h
	ctx.Host = rasm.HostFuncs{RequestFunc: func() {}}

	return ctx, editor
}

func nodeAdd(t *testing.T, editor *NodeEditor, label string, x, y float32, items []string) *graphnode.GraphNode {
	t.Helper()
	node := graphnode.New("", graphnode.Opt{})
	require.NotNil(t, node)
	node.Label = label
	node.Items = append([]string(nil), items...)
	node.SetPos(float64(x), float64(y))
	node.SetWidth(140)
	require.True(t, editor.Add(node))

	return node
}

// nodeLayout lays out the editor without fitting the view to its nodes.
func nodeLayout(t *testing.T, ctx *rasm.Context, editor *NodeEditor, panx, pany, zoom float32) {
	t.Helper()
	editor.SetPan(float64(panx), float64(pany))
	editor.SetZoom(float64(zoom))
	ctx.Layout()
}

func nodeCenter(editor *NodeEditor, n *graphnode.GraphNode) (int, int) {
	x, y, w, _ := graphnode.GraphNodeScreenRect(editor, n)

	return int(x + w/2), int(y + 45)
}

func nodePx(r *gpu.Raster, x, y int) uint32 {
	return pxAt(r, x, y)
}

func nodeRGBA(c [4]uint8) uint32 {
	return uint32(c[0])<<16 | uint32(c[1])<<8 | uint32(c[2])
}

func nodeNear(a uint32, c [4]uint8, d int) bool {
	ar, ag, ab := int((a>>16)&255), int((a>>8)&255), int(a&255)
	for _, v := range [][3]int{{ar, int(c[0]), d}, {ag, int(c[1]), d}, {ab, int(c[2]), d}} {
		if v[0]-v[1] > v[2] || v[1]-v[0] > v[2] {
			return false
		}
	}

	return true
}

func TestNodeEditor_Node(t *testing.T) {
	t.Run("GraphNodeAndNodeEditor", func(t *testing.T) {
		root := column.New(column.Opt{})
		ctx := coretest.Bind(root)
		a := graphnode.New("Value", graphnode.Opt{
			Outputs:  []Socket{{Name: "Value", Type: "float"}},
			Location: [2]float64{-200, 0},
			Kind:     "input",
		})
		v := 0.5
		b := graphnode.New("Math", graphnode.Opt{
			Inputs:  []Socket{{Name: "Value", Type: "float", Value: &v}},
			Outputs: []Socket{{Name: "Value", Type: "float"}},
			Kind:    "converter",
			Body:    column.New(column.Opt{}),
		})

		links := []NodeLink{{From: a, Out: 0, To: b, In: 0}}
		linked := false
		editor := New(Opt{
			Links:   links,
			OnLinks: func(l []NodeLink) { linked = len(l) == 1 },
		}, a, nil, b)
		root.Add(editor)
		require.Equal(t, "nodeeditor", editor.Type())
		require.Len(t, editor.Kids, 2)
		got := NodeEditorNodeLinks(editor)
		require.Len(t, got, 1)
		require.Same(t, a, got[0].From)
		require.Same(t, b, got[0].To)
		require.Equal(t, 0, got[0].Out)
		require.Equal(t, 0, got[0].In)

		SetNodeEditorLinks(
			editor,
			[]NodeLink{{From: (*graphnode.GraphNode)(nil), To: (*graphnode.GraphNode)(nil), ToIndex: 1}},
		)
		require.Equal(t, got, NodeEditorNodeLinks(editor))

		require.False(t, linked)
		editor.ReplaceLinks(links)
		require.True(t, linked)

		a.SetSelected(true)
		ctx.Deliver(editor.BaseWidget(), rasm.NewEvent(editor.BaseWidget(), rasm.EvChange, nil, NodeEventDelete, 0))
		require.Equal(t, []*graphnode.GraphNode{b}, NodeEditorNodes(editor))
		require.Empty(t, NodeEditorNodeLinks(editor), "a deleted node takes its links with it")

		SetNodeEditorLinks(editor, nil)
		require.Empty(t, NodeEditorNodeLinks(editor))
		require.Len(t, NodeEditorNodes(editor), 1)
		NodeEditorAddNode(editor, a)
		require.Len(t, NodeEditorNodes(editor), 2)
		NodeEditorRemoveNode(editor, b)
		require.Equal(t, []*graphnode.GraphNode{a}, NodeEditorNodes(editor))
		NodeEditorRemoveNode(editor, nil)
		require.Equal(t, 1.0, editor.Zoom())
		editor.SetZoom(2)
		require.InDelta(t, 2, editor.Zoom(), 1e-6)
		editor.ViewAll()
	})

	t.Run("NodeEditorNodesAndSockets", func(t *testing.T) {
		_, editor := nodeRig(t, 700, 500)
		a := nodeAdd(t, editor, "Value", 20, 20, []string{"o|Value|float"})
		mid := nodeAdd(t, editor, "Math", 300, 20, []string{
			"o|Result|float",
			"i|A|float|0.500",
			"i|B|int|3",
		})
		require.Equal(t, 2, editor.ChildCount())
		require.False(t, editor.Add(label.New("not a graph node", label.Opt{})))
		require.Equal(t, "Value", a.Label)

		require.Equal(t, 1, a.SocketCount(false))
		require.Equal(t, 0, a.SocketCount(true))
		require.Equal(t, 1, mid.SocketCount(false))
		require.Equal(t, 2, mid.SocketCount(true))
		so, ok := mid.Socket(true, 0)
		require.True(t, ok)
		require.Equal(t, "A", so.Name)
		require.Equal(t, "float", so.Type)
		require.Equal(t, "0.500", so.Value)
		require.Equal(t, 1, so.Item) // outputs then inputs
		so, ok = mid.Socket(true, 1)
		require.True(t, ok)
		require.Equal(t, "B", so.Name)
		require.Equal(t, "int", so.Type)
		_, ok = mid.Socket(true, 2)
		require.False(t, ok)

		require.Equal(t, float64(140), mid.Width())
		px, py := mid.Pos()
		require.Equal(t, [2]float64{300, 20}, [2]float64{px, py})
		require.False(t, mid.IsSelected())

		mid.SetWidth(10)
		require.Equal(t, float64(40), mid.Width())

		// removing a node takes it out of the editor's children.
		editor.Remove(a)
		require.Equal(t, 1, editor.ChildCount())
		require.Nil(t, a.Parent)
		require.Same(t, mid, editor.node(0))
	})
}

func TestNodeEditor_DrawTree(t *testing.T) {
	t.Run("GraphBodyContextMenu", func(t *testing.T) {
		ctx, editor := nodeRig(t, 700, 500)
		n := nodeAdd(t, editor, "Math", 20, 20, nil)
		check := checkbox.New("", false, checkbox.Opt{})
		check.SetEvents(true)
		n.Add(check)
		nodeLayout(t, ctx, editor, 40, 30, 1)
		_, drawErr := ctx.Render(gpu.NewRaster(700, 500), 700, 500, true)
		require.NoError(t, drawErr)
		ctx.ContextMenu(check.X+5, check.Y+5, 0)
		require.Nil(t, ctx.Grab)
		ctx.ContextMenu(check.X+5, check.Y+5, rasm.Ctrl)
		require.Same(t, &editor.Base, ctx.Grab)
	})

	t.Run("NodeEditorDrawPixels", func(t *testing.T) {
		ctx, editor := nodeRig(t, 700, 500)
		a := nodeAdd(t, editor, "A", 20, 20, []string{"o|Out|float"})
		b := nodeAdd(t, editor, "B", 300, 20, []string{"i|In|float"})
		sel := nodeAdd(t, editor, "Selected", 20, 220, []string{"o|Out|float"})
		act := nodeAdd(t, editor, "Active", 300, 220, []string{"o|Out|float"})
		nodeLayout(t, ctx, editor, 40, 30, 1)
		linksSet(editor, []indexedLink{{0, 0, 1, 0}})
		sel.SetSelected(true)
		act.SetSelected(true)
		act.SetActive(true)

		r := gpu.NewRaster(700, 500)
		_, drawErr := ctx.Render(r, 700, 500, true)
		require.NoError(t, drawErr)

		theme := ctx.ThemeSnapshot()
		// node body: a blank spot below A's socket row.
		ax, ay, aw, ah := graphnode.GraphNodeScreenRect(editor, a)
		body := nodePx(r, int(ax+aw/2), int(ay+ah-5))
		require.True(t, nodeNear(body, theme.NodeBody, 1), "body %06x", body)
		require.NotEqual(t, nodeRGBA(theme.NodeBack), body)

		// selected border: orange on the straight left edge.
		sx0, sy0, _, sh := graphnode.GraphNodeScreenRect(editor, sel)

		foundSel := false
		for y := int(sy0) + 10; y < int(sy0+sh)-10 && !foundSel; y++ {
			for x := int(sx0) - 3; x <= int(sx0)+3; x++ {
				if nodeNear(nodePx(r, x, y), theme.NodeSelected, 12) {
					foundSel = true
					break
				}
			}
		}
		require.True(t, foundSel, "selected outline is not the select color")

		// active + selected: the active (white) outline.
		kx, ky, _, kh := graphnode.GraphNodeScreenRect(editor, act)

		foundAct := false
		for y := int(ky) + 10; y < int(ky+kh)-10 && !foundAct; y++ {
			for x := int(kx) - 3; x <= int(kx)+3; x++ {
				p := nodePx(r, x, y)
				if (p>>16)&255 > 235 && (p>>8)&255 > 235 && p&255 > 235 {
					foundAct = true
					break
				}
			}
		}
		require.True(t, foundAct, "active outline is not white")

		checkLinkPixels(t, r, editor, a, b)
		// the background outside every node.
		bg := nodePx(r, 690, 490)
		require.True(t, nodeNear(bg, theme.NodeBack, 20) || nodeNear(bg, theme.NodeGrid, 20),
			"background %06x", bg)
	})
}

func clickWidget(t *testing.T, ctx *rasm.Context, w rasm.Widget) {
	t.Helper()
	child := w.BaseWidget()
	x, y := child.X+child.W/2, child.Y+child.H/2
	require.Same(t, child, rasm.Hit(ctx.Root, x, y))
	ctx.Press(x, y, 0)
	ctx.Release(x, y, 0)
}

func TestNodeEditor_Gesture(t *testing.T) {
	t.Run("GraphBodyGestures", func(t *testing.T) {
		ctx, editor := nodeRig(t, 700, 500)
		n := nodeAdd(t, editor, "Math", 20, 20, []string{"o|Result|float", "i|A|float"})
		body := column.New(column.Opt{})
		button := button.New("", button.Opt{})
		check := checkbox.New("", false, checkbox.Opt{})
		choice := dropdown.New("", []string{"Fast", "Exact"}, "Fast", dropdown.Opt{})
		body.Add(button)
		body.Add(check)
		body.Add(choice)
		require.True(t, n.Add(body))
		nodeLayout(t, ctx, editor, 40, 30, 1)
		r := gpu.NewRaster(700, 500)
		render := func() {
			_, err := ctx.Render(r, 700, 500, true)
			require.NoError(t, err)
		}
		render()

		_, out, _ := graphnode.GraphNodeSocketPos(editor, n, false, 0)
		_, in, _ := graphnode.GraphNodeSocketPos(editor, n, true, 0)
		require.Greater(t, float32(body.Y), out)
		require.Less(t, float32(body.Y+body.H), in)
		clickWidget(t, ctx, button)
		clickWidget(t, ctx, check)
		require.Equal(t, 1.0, check.Value)
		clickWidget(t, ctx, choice)
		require.Equal(t, 1, ctx.PopupCount())
		mr := menu.MenuRowRect(ctx.Popup(0), 1)
		x, y := (mr.Xmin+mr.Xmax)/2, (mr.Ymin+mr.Ymax)/2
		ctx.Press(x, y, 0)
		ctx.Release(x, y, 0)
		require.Equal(t, 1.0, choice.Value)
	})

	t.Run("NodeEditorMagnifyZooms", func(t *testing.T) {
		ctx, editor := nodeRig(t, 400, 300)
		ctx.LayoutDirty = true
		ctx.Layout()
		before := editor.data.zoom
		require.Equal(t, 1, ctx.Magnify(200, 150, 0.5, 0))
		require.NotEqual(t, before, editor.data.zoom, "the editor gesture zooms")
	})
}

func pxAt(r *gpu.Raster, x, y int) uint32 {
	return r.Pixels()[y*r.Width()+x]
}

func checkBoxSelection(t *testing.T, ctx *rasm.Context, editor *NodeEditor) {
	t.Helper()
	// a box over everything selects all; a click on empty space clears.
	x0, y0 := sx(editor, 20), sy(editor, 20)
	x1, y1 := sx(editor, 600), sy(editor, 450)
	ctx.Press(int(x0), int(y0), 0)
	ctx.Motion(int(x1), int(y1), 0)
	ctx.Release(int(x1), int(y1), 0)

	for _, kid := range editor.nodes {
		require.True(t, kid.IsSelected())
	}
	ex, ey := sx(editor, 620), sy(editor, 470)
	ctx.Press(int(ex), int(ey), 0)
	ctx.Release(int(ex), int(ey), 0)

	for _, kid := range editor.nodes {
		require.False(t, kid.IsSelected())
	}
}

func checkValueDrags(t *testing.T, ctx *rasm.Context, editor *NodeEditor, n *graphnode.GraphNode) {
	t.Helper()
	// dragging a float field steps 0.01 per pixel; the last value is written.
	ax, ay := int(sx(editor, n.State.X+70)), int(sy(editor, n.SocketY(true, 0)))
	ctx.Press(ax, ay, 0)
	ctx.Motion(ax+10, ay, 0)
	ctx.Release(ax+10, ay, 0)
	so, _ := n.Socket(true, 0)
	require.Equal(t, "0.600", so.Value)

	// rasm.Ctrl quantizes the float to 0.1.
	ctx.Press(ax, ay, 0)
	ctx.Motion(ax+17, ay, rasm.Ctrl)
	ctx.Release(ax+17, ay, rasm.Ctrl)
	so, _ = n.Socket(true, 0)
	require.Equal(t, "0.800", so.Value) // .6 + .17 = .77, rounded to .8

	// an int field steps 1/16 per pixel and writes an integer.
	ix, iy := int(sx(editor, n.State.X+70)), int(sy(editor, n.SocketY(true, 1)))
	ctx.Press(ix, iy, 0)
	ctx.Motion(ix+16, iy, 0)
	ctx.Release(ix+16, iy, 0)
	so, _ = n.Socket(true, 1)
	require.Equal(t, "4", so.Value)
	require.Equal(t, "i|Count|int|4", n.Items[so.Item])
}

func checkLinkPixels(t *testing.T, r *gpu.Raster, editor *NodeEditor, a, b *graphnode.GraphNode) {
	t.Helper()
	// the link's inner color (float gray) at its midpoint.
	lx0, ly0, ok := graphnode.GraphNodeSocketPos(editor, a, false, 0)
	require.True(t, ok)
	lx1, ly1, ok := graphnode.GraphNodeSocketPos(editor, b, true, 0)
	require.True(t, ok)
	mx, my := int((lx0+lx1)/2), int((ly0+ly1)/2)

	foundLink := false
	for y := my - 2; y <= my+2 && !foundLink; y++ {
		for x := mx - 2; x <= mx+2; x++ {
			p := nodePx(r, x, y)
			rr, gg, bb := int((p>>16)&255), int((p>>8)&255), int(p&255)
			if min(rr, gg, bb) > 120 && max(rr, gg, bb) < 190 {
				foundLink = true
				break
			}
		}
	}
	require.True(t, foundLink, "link inner color not found at %d,%d", mx, my)
}
