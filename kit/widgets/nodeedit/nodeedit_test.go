// Tests for the node editor: nodes, sockets, controls, links, picking,
// selection, transforms, the bezier and the drawn pixels.
// SPDX-License-Identifier: GPL-3.0-or-later
package nodeedit

import (
	"testing"

	"github.com/emad-elsaid/bui-go/gpu"
	"github.com/emad-elsaid/bui-go/kit"
	"github.com/emad-elsaid/bui-go/kit/widgets/controls"
	"github.com/emad-elsaid/bui-go/kit/widgets/menus"
	"github.com/emad-elsaid/bui-go/kit/widgets/text"
	"github.com/stretchr/testify/require"
)

type nodeEmit struct {
	node *kit.Node
	kind int
	a, b float64
}

func nodeRig(t *testing.T, w, h int) (*kit.Context, *kit.Node) {
	t.Helper()
	kit.MeasureReset()
	editor := NewNodeEditor().BaseWidget()
	require.NotNil(t, editor)
	ctx := kit.NewContext(editor)
	require.True(t, ctx.SetTheme("dark"))
	ctx.SetScale(1)
	ctx.WinW, ctx.WinH = w, h
	ctx.Host = kit.HostFuncs{RequestFunc: func() {}}

	return ctx, editor
}

func nodeAdd(t *testing.T, editor *kit.Node, label string, x, y float32, items []string) *kit.Node {
	t.Helper()
	n := NewGraphNode().BaseWidget()
	require.NotNil(t, n)
	n.Label = label
	n.Items.V = append([]string(nil), items...)
	require.True(t, kit.SetPropNum(n, "nx", float64(x)))
	require.True(t, kit.SetPropNum(n, "ny", float64(y)))
	require.True(t, kit.SetPropNum(n, "nwidth", 140))
	require.True(t, editor.Add(n))

	return n
}

// nodeLayout lays the editor out with a fixed view (no view_all).
func nodeLayout(t *testing.T, ctx *kit.Context, editor *kit.Node, panx, pany, zoom float32) {
	t.Helper()
	require.True(t, kit.SetPropNum(editor, "panx", float64(panx)))
	require.True(t, kit.SetPropNum(editor, "pany", float64(pany)))
	require.True(t, kit.SetPropNum(editor, "zoom", float64(zoom)))
	ctx.Layout()
}

func nodeCenter(editor, n *kit.Node) (int, int) {
	x, y, w, _ := GraphNodeScreenRect(editor, n)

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

func TestNodeHeaderChevronHit(t *testing.T) {
	ctx, editor := nodeRig(t, 400, 250)
	t.Cleanup(ctx.Free)
	n := nodeAdd(t, editor, "Value", 20, 20, nil)
	nodeLayout(t, ctx, editor, 12, 16, 1.5)
	click := func(offset float32) {
		x, y, _, _ := GraphNodeScreenRect(editor, n)
		px, py := int(x+offset*1.5), int(y+15)
		ctx.Press(px, py, 0)
		ctx.Release(px, py, 0)
	}
	click(22)
	require.True(t, GraphNodeCollapsed(n))
	click(24)
	require.False(t, GraphNodeCollapsed(n))
	click(4)
	require.False(t, GraphNodeCollapsed(n))
}

func TestNodeEditorNodesAndSockets(t *testing.T) {
	_, editor := nodeRig(t, 700, 500)
	a := nodeAdd(t, editor, "Value", 20, 20, []string{"o|Value|float"})
	mid := nodeAdd(t, editor, "Math", 300, 20, []string{
		"o|Result|float",
		"i|A|float|0.500",
		"i|B|int|3",
	})
	require.Equal(t, 2, editor.ChildCount())
	require.Equal(t, "Value", a.Label)

	require.Equal(t, 1, sockCount(a, false))
	require.Equal(t, 0, sockCount(a, true))
	require.Equal(t, 1, sockCount(mid, false))
	require.Equal(t, 2, sockCount(mid, true))
	so, ok := sockGet(mid, true, 0)
	require.True(t, ok)
	require.Equal(t, "A", so.Name)
	require.Equal(t, "float", so.Type)
	require.Equal(t, "0.500", so.Value)
	require.Equal(t, 1, so.Item) // outputs then inputs
	so, ok = sockGet(mid, true, 1)
	require.True(t, ok)
	require.Equal(t, "B", so.Name)
	require.Equal(t, "int", so.Type)
	_, ok = sockGet(mid, true, 2)
	require.False(t, ok)

	require.Equal(t, float64(140), kit.GetPropNum(mid, "nwidth"))
	require.Equal(t, float64(300), kit.GetPropNum(mid, "nx"))
	require.Equal(t, float64(20), kit.GetPropNum(mid, "ny"))
	require.Equal(t, float64(0), kit.GetPropNum(mid, "selected"))

	// nwidth is clamped the way the C does.
	require.True(t, kit.SetPropNum(mid, "nwidth", 10))
	require.Equal(t, float64(40), kit.GetPropNum(mid, "nwidth"))

	// removing a node takes it out of the editor's children.
	editor.Remove(a)
	require.Equal(t, 1, editor.ChildCount())
	require.Nil(t, a.Parent)
	require.Same(t, mid, editor.Child(0))
}

func TestNodeEditorLinkStorageAndNotify(t *testing.T) {
	ctx, editor := nodeRig(t, 700, 500)
	a := nodeAdd(t, editor, "A", 20, 20, []string{"o|Out|float"})
	b := nodeAdd(t, editor, "B", 300, 20, []string{"i|In|float"})
	c := nodeAdd(t, editor, "C", 300, 200, []string{"i|In|float"})
	_ = c

	var events []nodeEmit
	ctx.Tap = func(e kit.Event) {
		if c, ok := e.(kit.ChangeEvent); ok {
			events = append(events, nodeEmit{c.N, int(c.A), c.A, c.B})
		}
	}

	NodeEditorSetLinks(editor, []Link{{From: 0, Out: 0, To: 1, In: 0}})
	links := NodeEditorLinks(editor)
	require.Len(t, links, 1)
	require.Equal(t, Link{0, 0, 1, 0}, links[0])
	require.Equal(t, []string{"0 0 1 0"}, editor.Items.V)
	require.Equal(t, evLinks, int(events[len(events)-1].a))
	require.Equal(t, float64(1), events[len(events)-1].b)

	l, ok := inputLinked(editor, 1, 0)
	require.True(t, ok)
	require.Equal(t, Link{0, 0, 1, 0}, l)

	// an input takes one link: the old one is replaced.
	require.NotNil(t, a)
	addLink(editor, 2, 0, 1, 0)
	links = NodeEditorLinks(editor)
	require.Equal(t, []Link{{2, 0, 1, 0}}, links)

	// links naming missing nodes are ignored, as links_get does.
	editor.Items.V = append(editor.Items.V, "9 0 1 0", "0 0 8 0")
	require.Len(t, NodeEditorLinks(editor), 1)
	require.Equal(t, "2 0 1 0", editor.Items.V[0])

	removeInputLink(editor, 1, 0)
	require.Empty(t, NodeEditorLinks(editor))
	require.Equal(t, evLinks, int(events[len(events)-1].a))
	require.Equal(t, float64(0), events[len(events)-1].b)
	_ = b
}

func TestNodeEditorLinkDragPickAndCancel(t *testing.T) {
	ctx, editor := nodeRig(t, 700, 500)
	nodeAdd(t, editor, "A", 20, 20, []string{"o|Out|float"})
	nodeAdd(t, editor, "B", 300, 20, []string{"i|In|float"})
	nodeAdd(t, editor, "C", 300, 200, []string{"i|In|float"})
	nodeLayout(t, ctx, editor, 40, 30, 1)

	ax, ay, ok := GraphNodeSocketPos(editor, editor.Kids[0], false, 0)
	require.True(t, ok)
	bx, by, ok := GraphNodeSocketPos(editor, editor.Kids[1], true, 0)
	require.True(t, ok)
	ctx.Press(int(ax), int(ay), 0)
	ctx.Motion(int(bx), int(by), 0)
	ctx.Release(int(bx), int(by), 0)
	require.Equal(t, []Link{{0, 0, 1, 0}}, NodeEditorLinks(editor))

	// dragging off a linked input picks the link up; Escape puts it back.
	cx, cy, ok := GraphNodeSocketPos(editor, editor.Kids[2], true, 0)
	require.True(t, ok)
	bx, by, _ = GraphNodeSocketPos(editor, editor.Kids[1], true, 0)
	ctx.Press(int(bx), int(by), 0)
	require.Empty(t, NodeEditorLinks(editor)) // picked up at once
	ctx.Motion(int(cx), int(cy), 0)
	ctx.Cancel(0)
	require.Equal(t, []Link{{0, 0, 1, 0}}, NodeEditorLinks(editor))

	// and dropping it on another input moves the link.
	ctx.Press(int(bx), int(by), 0)
	ctx.Motion(int(cx), int(cy), 0)
	ctx.Release(int(cx), int(cy), 0)
	require.Equal(t, []Link{{0, 0, 2, 0}}, NodeEditorLinks(editor))
}

func TestNodeEditorLinkCut(t *testing.T) {
	ctx, editor := nodeRig(t, 700, 500)
	nodeAdd(t, editor, "A", 20, 20, []string{"o|Out|float"})
	nodeAdd(t, editor, "B", 300, 20, []string{"i|In|float"})
	nodeLayout(t, ctx, editor, 40, 30, 1)
	NodeEditorSetLinks(editor, []Link{{0, 0, 1, 0}})

	x0, y0, ok := GraphNodeSocketPos(editor, editor.Kids[0], false, 0)
	require.True(t, ok)
	x1, y1, ok := GraphNodeSocketPos(editor, editor.Kids[1], true, 0)
	require.True(t, ok)
	midX, midY := int((x0+x1)/2), int((y0+y1)/2)

	// kit.Ctrl+RMB drag: WM_gesture_lines through the noodle.
	ctx.ContextMenu(midX, midY-30, kit.Ctrl)
	ctx.Motion(midX, midY-10, kit.Ctrl)
	ctx.Motion(midX, midY+20, kit.Ctrl)
	ctx.Button(midX, midY+20, 3, true, kit.Ctrl)
	require.Empty(t, NodeEditorLinks(editor))

	// a stroke that misses leaves the link.
	NodeEditorSetLinks(editor, []Link{{0, 0, 1, 0}})
	ctx.ContextMenu(midX, midY-70, kit.Ctrl)
	ctx.Motion(midX, midY-60, kit.Ctrl)
	ctx.Motion(midX, midY-50, kit.Ctrl)
	ctx.Button(midX, midY-50, 3, true, kit.Ctrl)
	require.Len(t, NodeEditorLinks(editor), 1)
}

func TestNodeEditorTransformsAndZoomPins(t *testing.T) {
	ctx, editor := nodeRig(t, 600, 400)
	nodeAdd(t, editor, "A", 100, 100, []string{"o|Out|float"})
	nodeLayout(t, ctx, editor, 30, 40, 0.5)

	gx := gxOf(editor, 230)
	require.InDelta(t, 230, sx(editor, gx), 1e-4)
	gy := gyOf(editor, 210)
	require.InDelta(t, 210, sy(editor, gy), 1e-4)
	require.InDelta(t, float64(editor.X)+30+100*0.5, float64(sx(editor, 100)), 1e-4)
	require.Equal(t, float64(0.5), kit.GetPropNum(editor, "zoom"))

	// zoom_at keeps the graph point under the cursor pinned.
	beforeX, beforeY := gxOf(editor, 200), gyOf(editor, 150)
	zoomAt(editor, 1.5, 200, 150)
	require.InDelta(t, 0.75, kit.GetPropNum(editor, "zoom"), 1e-4)
	require.InDelta(t, beforeX, gxOf(editor, 200), 1e-4)
	require.InDelta(t, beforeY, gyOf(editor, 150), 1e-4)

	// the wheel zooms about the pointer through the input path.
	beforeX, beforeY = gxOf(editor, 260), gyOf(editor, 180)
	ctx.Wheel(260, 180, 1, 0)
	require.InDelta(t, 0.9375, kit.GetPropNum(editor, "zoom"), 1e-4)
	require.InDelta(t, beforeX, gxOf(editor, 260), 1e-4)
	require.InDelta(t, beforeY, gyOf(editor, 180), 1e-4)

	// zoom clamps to the SpaceNode range.
	require.True(t, kit.SetPropNum(editor, "zoom", 100))
	require.InDelta(t, 2.31, kit.GetPropNum(editor, "zoom"), 1e-4)
	require.True(t, kit.SetPropNum(editor, "zoom", -1))
	require.InDelta(t, 0.09, kit.GetPropNum(editor, "zoom"), 1e-4)

	// a pinch magnifies, a rotate is ignored.
	require.True(t, kit.SetPropNum(editor, "zoom", 1))
	require.Equal(t, 1, editorGesture(editor, &kit.InputEvent{X: 200, Y: 150}, gestureMagnify, 0.25))
	require.InDelta(t, 1.25, kit.GetPropNum(editor, "zoom"), 1e-4)
	require.Equal(t, 0, editorGesture(editor, &kit.InputEvent{X: 200, Y: 150}, 2, -15))
}

func TestNodeEditorViewAll(t *testing.T) {
	ctx, editor := nodeRig(t, 400, 300)
	nodeAdd(t, editor, "A", 0, 0, []string{"o|Out|float"})
	nodeAdd(t, editor, "B", 1000, 600, []string{"o|Out|float"})
	nodeLayout(t, ctx, editor, 0, 0, 1)

	NodeEditorViewAll(editor)
	z := kit.GetPropNum(editor, "zoom")
	require.GreaterOrEqual(t, z, 0.09)
	require.LessOrEqual(t, z, 1.0)

	for _, kid := range editor.Kids {
		x, y, w, h := GraphNodeScreenRect(editor, kid)
		require.GreaterOrEqual(t, x, float32(editor.X))
		require.GreaterOrEqual(t, y, float32(editor.Y))
		require.LessOrEqual(t, x+w, float32(editor.X+editor.W)+1)
		require.LessOrEqual(t, y+h, float32(editor.Y+editor.H)+1)
	}

	// an empty editor centers at zoom 1, as the C does.
	ctx2, editor2 := nodeRig(t, 400, 300)
	nodeLayout(t, ctx2, editor2, 0, 0, 1)
	NodeEditorViewAll(editor2)
	require.Equal(t, float64(1), kit.GetPropNum(editor2, "zoom"))
	require.Equal(t, float64(200), kit.GetPropNum(editor2, "panx"))
	require.Equal(t, float64(150), kit.GetPropNum(editor2, "pany"))
}

func TestNodeEditorHitNodeAndSocket(t *testing.T) {
	ctx, editor := nodeRig(t, 700, 500)
	a := nodeAdd(t, editor, "A", 20, 20, []string{"o|Out|float", "i|In|float|0.500"})
	nodeLayout(t, ctx, editor, 40, 30, 1)

	cx, cy := nodeCenter(editor, a)
	require.Equal(t, 0, nodeAt(editor, cx, cy))
	require.Equal(t, -1, nodeAt(editor, 690, 490))

	nx, ny, ok := GraphNodeSocketPos(editor, a, false, 0)
	require.True(t, ok)
	ni, input, k, found := socketAt(editor, int(nx), int(ny))
	require.True(t, found)
	require.Equal(t, 0, ni)
	require.False(t, input)
	require.Equal(t, 0, k)

	ix, iy, ok := GraphNodeSocketPos(editor, a, true, 0)
	require.True(t, ok)
	ni, input, k, found = socketAt(editor, int(ix), int(iy))
	require.True(t, found)
	require.Equal(t, 0, ni)
	require.True(t, input)
	require.Equal(t, 0, k)

	// the unlinked input's field is inside the node, away from the socket.
	ni, k, found = fieldAt(editor, int(ix)+40, int(iy))
	require.True(t, found)
	require.Equal(t, 0, ni)
	require.Equal(t, 0, k)
	// inside the node, on the output row: not a field
	require.False(t, func() bool {
		_, _, ok := fieldAt(editor, int(nx)-40, int(ny))

		return ok
	}())
	require.True(t, func() bool {
		_, _, ok := fieldAt(editor, int(ix), int(iy))

		return !ok
	}())
}

func TestNodeDragUsesPressOrigin(t *testing.T) {
	ctx, editor := nodeRig(t, 700, 500)
	defer ctx.Free()
	n := nodeAdd(t, editor, "A", 100, 100, []string{"o|Out|float"})
	nodeLayout(t, ctx, editor, 0, 0, 1)
	x, y := nodeCenter(editor, n)
	ctx.Press(x, y, 0)
	ctx.Motion(x+20, y+10, 0)
	ctx.Motion(x+40, y+30, 0)
	require.Equal(t, 140.0, kit.GetPropNum(n, "nx"))
	require.Equal(t, 130.0, kit.GetPropNum(n, "ny"))
	ctx.Cancel(0)
	require.Equal(t, 100.0, kit.GetPropNum(n, "nx"))
	require.Equal(t, 100.0, kit.GetPropNum(n, "ny"))
}

func TestNodeEditorSelectionActiveAndRaise(t *testing.T) {
	ctx, editor := nodeRig(t, 700, 500)
	n0 := nodeAdd(t, editor, "A", 100, 100, []string{"o|Out|float"})
	n1 := nodeAdd(t, editor, "B", 300, 100, []string{"o|Out|float"})
	n2 := nodeAdd(t, editor, "C", 100, 300, []string{"o|Out|float"})
	nodeLayout(t, ctx, editor, 0, 0, 1)
	NodeEditorSetLinks(editor, []Link{{0, 0, 2, 0}})

	// click the middle node: only it is selected, active, and raised last.
	cx, cy := nodeCenter(editor, n1)
	ctx.Press(cx, cy, 0)
	ctx.Release(cx, cy, 0)
	require.Equal(t, float64(0), kit.GetPropNum(n0, "selected"))
	require.Equal(t, float64(1), kit.GetPropNum(n1, "selected"))
	require.Equal(t, float64(0), kit.GetPropNum(n2, "selected"))
	require.Equal(t, float64(1), kit.GetPropNum(n1, "active"))
	require.Equal(t, float64(0), kit.GetPropNum(n0, "active"))
	require.Equal(t, float64(0), kit.GetPropNum(n2, "active"))
	require.Same(t, n1, editor.Kids[2])
	require.Same(t, n0, editor.Kids[0])
	require.Same(t, n2, editor.Kids[1])
	require.Equal(t, []Link{{0, 0, 1, 0}}, NodeEditorLinks(editor)) // remapped

	// kit.Shift adds to the selection; the new node becomes active.
	c2x, c2y := nodeCenter(editor, n2)
	ctx.Press(c2x, c2y, kit.Shift)
	ctx.Release(c2x, c2y, kit.Shift)
	require.Equal(t, float64(1), kit.GetPropNum(n1, "selected"))
	require.Equal(t, float64(1), kit.GetPropNum(n2, "selected"))
	require.Equal(t, float64(1), kit.GetPropNum(n2, "active"))
	require.Equal(t, float64(0), kit.GetPropNum(n1, "active"))

	// A selects all, kit.Alt+A deselects all.
	ctx.Key("", "a", 0)

	for _, kid := range editor.Kids {
		require.Equal(t, float64(1), kit.GetPropNum(kid, "selected"))
	}
	ctx.Key("", "a", kit.Alt)

	for _, kid := range editor.Kids {
		require.Equal(t, float64(0), kit.GetPropNum(kid, "selected"))
	}

	checkBoxSelection(t, ctx, editor)
}

func TestGraphBodyPan(t *testing.T) {
	ctx, editor := nodeRig(t, 700, 500)
	n := nodeAdd(t, editor, "Math", 20, 20, nil)
	check := controls.NewCheckbox()
	require.True(t, n.Add(check))
	nodeLayout(t, ctx, editor, 40, 30, 1)
	r := gpu.NewRaster(700, 500)
	ctx.Render(r, 700, 500, true)

	x, y := check.X+10, check.Y+10
	require.Equal(t, 1, ctx.Button(x, y, 2, false, 0))
	ctx.Motion(x+40, y+25, kit.Button2)
	ctx.Button(x+40, y+25, 2, true, 0)
	ctx.Render(r, 700, 500, false)
	require.Equal(t, x+40, check.X+10)
	require.Equal(t, y+25, check.Y+10)
	require.Zero(t, check.Value)
}

func TestUnnamedOutputSharesBodyRow(t *testing.T) {
	ctx, editor := nodeRig(t, 400, 250)
	t.Cleanup(ctx.Free)
	n := nodeAdd(t, editor, "Value", 20, 20, []string{"o||float"})
	field := text.NewText()
	n.Add(field)
	nodeLayout(t, ctx, editor, 30, 30, 1.16)
	ctx.Render(gpu.NewRaster(400, 250), 400, 250, true)
	_, y, ok := GraphNodeSocketPos(editor, n, false, 0)
	require.True(t, ok)
	require.InDelta(t, y, float64(field.Y)+float64(field.H)/2, 1)
	require.Equal(t, 23, field.H)
	require.Equal(t, 58, n.H)
}

func TestGraphBodyZoom(t *testing.T) {
	ctx, editor := nodeRig(t, 700, 500)
	n := nodeAdd(t, editor, "Preview", 20, 20, nil)
	body := kit.NewColumn()
	body.Add(controls.NewButton())
	body.Add(controls.NewCheckbox())
	field := text.NewText()
	body.Add(field)
	n.Add(body)
	nodeLayout(t, ctx, editor, 30, 30, .5)
	ctx.Render(gpu.NewRaster(700, 500), 700, 500, true)
	require.LessOrEqual(t, field.Y+field.H, body.Y+body.H)
	require.Equal(t, float32(.5), kit.RendererOf(field.BaseWidget()).Scale())
	require.Equal(t, float32(1), kit.RendererOf(editor).Scale())
}

func TestGraphBodyHidesEditor(t *testing.T) {
	for _, hide := range []string{"collapse", "zoom"} {
		t.Run(hide, func(t *testing.T) {
			ctx, editor := nodeRig(t, 700, 500)
			n := nodeAdd(t, editor, "Name", 20, 20, nil)
			field := text.NewText()
			n.Add(field)
			nodeLayout(t, ctx, editor, 30, 30, 1)
			r := gpu.NewRaster(700, 500)
			ctx.Render(r, 700, 500, true)
			clickWidget(t, ctx, field)
			require.Same(t, field.BaseWidget(), ctx.Focus)
			ctx.Key("x", "x", 0)
			if hide == "zoom" {
				NodeEditorSetZoom(editor, .25)
			} else {
				n.SetCollapsed(true)
			}
			ctx.Render(r, 700, 500, false)
			require.Nil(t, ctx.Focus)
			require.Equal(t, "x", field.Text)
			require.False(t, field.Visible())
			n.SetCollapsed(false)
			NodeEditorSetZoom(editor, 1)
			ctx.Render(r, 700, 500, false)
			clickWidget(t, ctx, field)
		})
	}
}

func TestGraphBodyContextMenu(t *testing.T) {
	ctx, editor := nodeRig(t, 700, 500)
	n := nodeAdd(t, editor, "Math", 20, 20, nil)
	check := controls.NewCheckbox()
	check.SetEvents(true)
	n.Add(check)
	nodeLayout(t, ctx, editor, 40, 30, 1)
	ctx.Render(gpu.NewRaster(700, 500), 700, 500, true)
	ctx.ContextMenu(check.X+5, check.Y+5, 0)
	require.Nil(t, ctx.Grab)
	ctx.ContextMenu(check.X+5, check.Y+5, kit.Ctrl)
	require.Same(t, editor, ctx.Grab)
}

func clickWidget(t *testing.T, ctx *kit.Context, w kit.Widget) {
	t.Helper()
	child := w.BaseWidget()
	x, y := child.X+child.W/2, child.Y+child.H/2
	require.Same(t, child, kit.Hit(ctx.Root, x, y))
	ctx.Press(x, y, 0)
	ctx.Release(x, y, 0)
}

func TestGraphBodyGestures(t *testing.T) {
	ctx, editor := nodeRig(t, 700, 500)
	n := nodeAdd(t, editor, "Math", 20, 20, []string{"o|Result|float", "i|A|float"})
	body := kit.NewColumn()
	button := controls.NewButton()
	check := controls.NewCheckbox()
	menu := menus.NewDropdown()
	menu.SetItems([]string{"Fast", "Exact"})
	body.Add(button)
	body.Add(check)
	body.Add(menu)
	require.True(t, n.Add(body))
	nodeLayout(t, ctx, editor, 40, 30, 1)
	r := gpu.NewRaster(700, 500)
	render := func() { ctx.Render(r, 700, 500, true) }
	render()

	_, out, _ := GraphNodeSocketPos(editor, n, false, 0)
	_, in, _ := GraphNodeSocketPos(editor, n, true, 0)
	require.Greater(t, float32(body.Y), out)
	require.Less(t, float32(body.Y+body.H), in)
	clickWidget(t, ctx, button)
	clickWidget(t, ctx, check)
	require.Equal(t, 1.0, check.Value)
	clickWidget(t, ctx, menu)
	require.Equal(t, 1, ctx.PopupCount())
	mr := menus.MenuRowRect(ctx.Popup(0), 1)
	x, y := (mr.Xmin+mr.Xmax)/2, (mr.Ymin+mr.Ymax)/2
	ctx.Press(x, y, 0)
	ctx.Release(x, y, 0)
	require.Equal(t, 1.0, menu.Value)
}

func TestGraphBodyTransforms(t *testing.T) {
	ctx, editor := nodeRig(t, 700, 500)
	n := nodeAdd(t, editor, "Math", 20, 20, nil)
	body := kit.NewColumn()
	check := controls.NewCheckbox()
	body.Add(check)
	n.Add(body)
	nodeLayout(t, ctx, editor, 40, 30, 1)
	r := gpu.NewRaster(700, 500)
	render := func() { ctx.Render(r, 700, 500, true) }
	render()
	old := kit.NodeRect(body)
	ctx.Press(120, 60, 0)
	ctx.Motion(190, 90, 0)
	ctx.Release(190, 90, 0)
	render()
	require.Equal(t, old.Xmin+70, body.X)
	require.Equal(t, old.Ymin+30, body.Y)
	NodeEditorSetZoom(editor, 1.5)
	render()
	require.Greater(t, body.W, old.W())
	require.Greater(t, body.H, old.H())
	clickWidget(t, ctx, check)
	require.Equal(t, 1.0, check.Value)
	n.SetCollapsed(true)
	render()
	require.Same(t, editor, kit.Hit(editor, check.X+5, check.Y+5))
}

func TestGraphInputValueDrags(t *testing.T) {
	ctx, editor := nodeRig(t, 700, 500)
	n := nodeAdd(t, editor, "Math", 20, 20, []string{"i|A|float|0.500", "i|Count|int|3"})
	nodeLayout(t, ctx, editor, 40, 30, 1)
	checkValueDrags(t, ctx, editor, n)
}

func TestNodeEditorBezierEndpoints(t *testing.T) {
	pts := bezierPoints(100, 100, 300, 200)
	require.Len(t, pts, nodeLinkResol*2+1)
	require.InDelta(t, 100, pts[0][0], 1e-5)
	require.InDelta(t, 100, pts[0][1], 1e-5)
	last := pts[len(pts)-1]
	require.InDelta(t, 300, last[0], 1e-5)
	require.InDelta(t, 200, last[1], 1e-5)
	// symmetric handles: the midpoint is the straight midpoint.
	mid := pts[nodeLinkResol]
	require.InDelta(t, 200, mid[0], 1e-4)
	require.InDelta(t, 150, mid[1], 1e-4)

	// a vertical link keeps its x (slope 0, no curving).
	pts = bezierPoints(120, 50, 120, 250)
	for _, p := range pts {
		require.InDelta(t, 120, p[0], 1e-4)
	}
	require.InDelta(t, 50, pts[0][1], 1e-5)
	require.InDelta(t, 250, pts[len(pts)-1][1], 1e-5)
}

func TestNodeEditorDrawPixels(t *testing.T) {
	ctx, editor := nodeRig(t, 700, 500)
	a := nodeAdd(t, editor, "A", 20, 20, []string{"o|Out|float"})
	b := nodeAdd(t, editor, "B", 300, 20, []string{"i|In|float"})
	sel := nodeAdd(t, editor, "Selected", 20, 220, []string{"o|Out|float"})
	act := nodeAdd(t, editor, "Active", 300, 220, []string{"o|Out|float"})
	nodeLayout(t, ctx, editor, 40, 30, 1)
	NodeEditorSetLinks(editor, []Link{{0, 0, 1, 0}})
	require.True(t, kit.SetPropNum(sel, "selected", 1))
	require.True(t, kit.SetPropNum(act, "selected", 1))
	require.True(t, kit.SetPropNum(act, "active", 1))

	r := gpu.NewRaster(700, 500)
	ctx.Render(r, 700, 500, true)

	theme := ctx.ThemeSnapshot()
	// node body: a blank spot below A's socket row.
	ax, ay, aw, ah := GraphNodeScreenRect(editor, a)
	body := nodePx(r, int(ax+aw/2), int(ay+ah-5))
	require.True(t, nodeNear(body, theme.NodeBody, 1), "body %06x", body)
	require.NotEqual(t, nodeRGBA(theme.NodeBack), body)

	// selected border: orange on the straight left edge.
	sx0, sy0, _, sh := GraphNodeScreenRect(editor, sel)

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
	kx, ky, _, kh := GraphNodeScreenRect(editor, act)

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
}

func TestNodeEditorViewAllInvalidates(t *testing.T) {
	ctx, editor := nodeRig(t, 400, 300)
	ctx.LayoutDirty = true
	ctx.Layout() // the editor needs its rect before damage can land
	ctx.FullDirty = false
	ctx.Dirty = ctx.Dirty[:0]
	NodeEditorViewAll(editor)
	require.NotEmpty(t, ctx.Dirty, "view_all repaints the editor")
}

func pxAt(r *gpu.Raster, x, y int) uint32 {
	return r.Pixels()[y*r.Width()+x]
}

func TestNodeEditorMagnifyZooms(t *testing.T) {
	ctx, editor := nodeRig(t, 400, 300)
	ctx.LayoutDirty = true
	ctx.Layout()
	before := ed(editor).zoom
	require.Equal(t, 1, ctx.Magnify(200, 150, 0.5, 0))
	require.NotEqual(t, before, ed(editor).zoom, "the editor gesture zooms")
}

func TestNodeEditorRemoveNodeRemapsLinks(t *testing.T) {
	build := func(t *testing.T) (*kit.Node, []*kit.Node) {
		_, editor := nodeRig(t, 700, 500)

		var nodes []*kit.Node
		for i, l := range []string{"A", "B", "C", "D"} {
			nodes = append(nodes, nodeAdd(t, editor, l, float32(20+i*10), 20, []string{"o|Out|float", "i|In|float"}))
		}
		// B->C, C->D, A->D
		NodeEditorSetLinks(editor, []Link{{1, 0, 2, 1}, {2, 0, 3, 1}, {0, 0, 3, 1}})

		return editor, nodes
	}

	tests := []struct {
		name   string
		remove int
		want   []Link
	}{
		{"before link endpoints", 0, []Link{{0, 0, 1, 1}, {1, 0, 2, 1}}},
		{"at an endpoint", 2, []Link{{0, 0, 2, 1}}},
		{"after link endpoints", 3, []Link{{1, 0, 2, 1}}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			editor, nodes := build(t)
			RemoveGraphNode(editor, nodes[tt.remove])
			require.Len(t, editor.Kids, 3)
			require.Equal(t, tt.want, NodeEditorLinks(editor))

			for _, l := range NodeEditorLinks(editor) {
				require.Less(t, l.From, len(editor.Kids))
				require.Less(t, l.To, len(editor.Kids))
			}
		})
	}
	t.Run("surviving links keep their nodes", func(t *testing.T) {
		editor, nodes := build(t)
		RemoveGraphNode(editor, nodes[0])
		l := NodeEditorLinks(editor)[0]
		require.Same(t, nodes[1], editor.Kids[l.From])
		require.Same(t, nodes[2], editor.Kids[l.To])
	})
}

func checkBoxSelection(t *testing.T, ctx *kit.Context, editor *kit.Node) {
	t.Helper()
	// a box over everything selects all; a click on empty space clears.
	x0, y0 := sx(editor, 20), sy(editor, 20)
	x1, y1 := sx(editor, 600), sy(editor, 450)
	ctx.Press(int(x0), int(y0), 0)
	ctx.Motion(int(x1), int(y1), 0)
	ctx.Release(int(x1), int(y1), 0)

	for _, kid := range editor.Kids {
		require.Equal(t, float64(1), kit.GetPropNum(kid, "selected"))
	}
	ex, ey := sx(editor, 620), sy(editor, 470)
	ctx.Press(int(ex), int(ey), 0)
	ctx.Release(int(ex), int(ey), 0)

	for _, kid := range editor.Kids {
		require.Equal(t, float64(0), kit.GetPropNum(kid, "selected"))
	}
}

func checkValueDrags(t *testing.T, ctx *kit.Context, editor, n *kit.Node) {
	t.Helper()
	// dragging a float field steps 0.01 per pixel; the last value is written.
	ax, ay := int(sx(editor, gn(n).x+70)), int(sy(editor, socketY(n, true, 0)))
	ctx.Press(ax, ay, 0)
	ctx.Motion(ax+10, ay, 0)
	ctx.Release(ax+10, ay, 0)
	so, _ := sockGet(n, true, 0)
	require.Equal(t, "0.600", so.Value)

	// kit.Ctrl quantizes the float to 0.1.
	ctx.Press(ax, ay, 0)
	ctx.Motion(ax+17, ay, kit.Ctrl)
	ctx.Release(ax+17, ay, kit.Ctrl)
	so, _ = sockGet(n, true, 0)
	require.Equal(t, "0.800", so.Value) // .6 + .17 = .77, rounded to .8

	// an int field steps 1/16 per pixel and writes an integer.
	ix, iy := int(sx(editor, gn(n).x+70)), int(sy(editor, socketY(n, true, 1)))
	ctx.Press(ix, iy, 0)
	ctx.Motion(ix+16, iy, 0)
	ctx.Release(ix+16, iy, 0)
	so, _ = sockGet(n, true, 1)
	require.Equal(t, "4", so.Value)
	require.Equal(t, "i|Count|int|4", n.Items.V[so.Item])
}

func checkLinkPixels(t *testing.T, r *gpu.Raster, editor, a, b *kit.Node) {
	t.Helper()
	// the link's inner color (float gray) at its midpoint.
	lx0, ly0, ok := GraphNodeSocketPos(editor, a, false, 0)
	require.True(t, ok)
	lx1, ly1, ok := GraphNodeSocketPos(editor, b, true, 0)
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
