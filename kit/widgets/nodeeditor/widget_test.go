// SPDX-License-Identifier: GPL-3.0-or-later

package nodeeditor

import (
	"testing"

	"github.com/emad-elsaid/bui-go/gpu"
	"github.com/emad-elsaid/bui-go/kit"
	"github.com/emad-elsaid/bui-go/kit/widgets/button"
	"github.com/emad-elsaid/bui-go/kit/widgets/checkbox"
	"github.com/emad-elsaid/bui-go/kit/widgets/column"
	"github.com/emad-elsaid/bui-go/kit/widgets/dropdown"
	"github.com/emad-elsaid/bui-go/kit/widgets/graphnode"
	"github.com/emad-elsaid/bui-go/kit/widgets/label"
	"github.com/emad-elsaid/bui-go/kit/widgets/menu"
	"github.com/emad-elsaid/bui-go/kit/widgets/text"
	"github.com/stretchr/testify/require"
)

type nodeEmit struct {
	node *kit.Base
	kind int
	a, b float64
}

func nodeRig(t *testing.T, w, h int) (*kit.Context, *NodeEditor) {
	t.Helper()
	kit.MeasureReset()
	editor := New(Opt{})
	require.NotNil(t, editor)
	ctx := kit.NewContext(editor)
	require.True(t, ctx.SetTheme("dark"))
	ctx.SetScale(1)
	ctx.WinW, ctx.WinH = w, h
	ctx.Host = kit.HostFuncs{RequestFunc: func() {}}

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

// nodeLayout lays the editor out with a fixed view (no view_all).
func nodeLayout(t *testing.T, ctx *kit.Context, editor *NodeEditor, panx, pany, zoom float32) {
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

func TestNodeHeaderChevronHit(t *testing.T) {
	ctx, editor := nodeRig(t, 400, 250)
	t.Cleanup(ctx.Free)
	n := nodeAdd(t, editor, "Value", 20, 20, nil)
	nodeLayout(t, ctx, editor, 12, 16, 1.5)
	click := func(offset float32) {
		x, y, _, _ := graphnode.GraphNodeScreenRect(editor, n)
		px, py := int(x+offset*1.5), int(y+15)
		ctx.Press(px, py, 0)
		ctx.Release(px, py, 0)
	}
	click(22)
	require.True(t, n.Collapsed)
	click(24)
	require.False(t, n.Collapsed)
	click(4)
	require.False(t, n.Collapsed)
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

	editor.ReplaceLinks([]NodeLink{{From: a, To: b}})
	links := linksGet(editor)
	require.Len(t, links, 1)
	require.Equal(t, indexedLink{0, 0, 1, 0}, links[0])
	require.Equal(t, []string{"0 0 1 0"}, editor.Items)
	require.Equal(t, NodeEventLinks, int(events[len(events)-1].a))
	require.Equal(t, float64(1), events[len(events)-1].b)

	l, ok := inputLinked(editor, 1, 0)
	require.True(t, ok)
	require.Equal(t, indexedLink{0, 0, 1, 0}, l)

	// an input takes one link: the old one is replaced.
	require.NotNil(t, a)
	addLink(editor, 2, 0, 1, 0)
	links = linksGet(editor)
	require.Equal(t, []indexedLink{{2, 0, 1, 0}}, links)

	// links naming missing nodes are ignored, as links_get does.
	count := len(events)
	editor.SetItems([]string{"2 0 1 0", "9 0 1 0", "0 0 8 0", "bad"})
	require.Len(t, events, count)
	require.Equal(t, []string{"2 0 1 0"}, editor.Items)
	require.Len(t, linksGet(editor), 1)

	removeInputLink(editor, 1, 0)
	require.Empty(t, linksGet(editor))
	require.Equal(t, NodeEventLinks, int(events[len(events)-1].a))
	require.Equal(t, float64(0), events[len(events)-1].b)
}

func TestNodeEditorLinkDragPickAndCancel(t *testing.T) {
	ctx, editor := nodeRig(t, 700, 500)
	nodeAdd(t, editor, "A", 20, 20, []string{"o|Out|float"})
	nodeAdd(t, editor, "B", 300, 20, []string{"i|In|float"})
	nodeAdd(t, editor, "C", 300, 200, []string{"i|In|float"})
	nodeLayout(t, ctx, editor, 40, 30, 1)

	ax, ay, ok := graphnode.GraphNodeSocketPos(editor, editor.node(0), false, 0)
	require.True(t, ok)
	bx, by, ok := graphnode.GraphNodeSocketPos(editor, editor.node(1), true, 0)
	require.True(t, ok)
	ctx.Press(int(ax), int(ay), 0)
	ctx.Motion(int(bx), int(by), 0)
	ctx.Release(int(bx), int(by), 0)
	require.Equal(t, []indexedLink{{0, 0, 1, 0}}, linksGet(editor))

	// dragging off a linked input picks the link up; Escape puts it back.
	cx, cy, ok := graphnode.GraphNodeSocketPos(editor, editor.node(2), true, 0)
	require.True(t, ok)
	bx, by, _ = graphnode.GraphNodeSocketPos(editor, editor.node(1), true, 0)
	ctx.Press(int(bx), int(by), 0)
	require.Empty(t, linksGet(editor)) // picked up at once
	ctx.Motion(int(cx), int(cy), 0)
	ctx.Cancel(0)
	require.Equal(t, []indexedLink{{0, 0, 1, 0}}, linksGet(editor))

	// and dropping it on another input moves the link.
	ctx.Press(int(bx), int(by), 0)
	ctx.Motion(int(cx), int(cy), 0)
	ctx.Release(int(cx), int(cy), 0)
	require.Equal(t, []indexedLink{{0, 0, 2, 0}}, linksGet(editor))
}

func TestNodeEditorLinkCut(t *testing.T) {
	ctx, editor := nodeRig(t, 700, 500)
	nodeAdd(t, editor, "A", 20, 20, []string{"o|Out|float"})
	nodeAdd(t, editor, "B", 300, 20, []string{"i|In|float"})
	nodeLayout(t, ctx, editor, 40, 30, 1)
	linksSet(editor, []indexedLink{{0, 0, 1, 0}})

	x0, y0, ok := graphnode.GraphNodeSocketPos(editor, editor.node(0), false, 0)
	require.True(t, ok)
	x1, y1, ok := graphnode.GraphNodeSocketPos(editor, editor.node(1), true, 0)
	require.True(t, ok)
	midX, midY := int((x0+x1)/2), int((y0+y1)/2)

	// kit.Ctrl+RMB drag: WM_gesture_lines through the noodle.
	ctx.ContextMenu(midX, midY-30, kit.Ctrl)
	ctx.Motion(midX, midY-10, kit.Ctrl)
	ctx.Motion(midX, midY+20, kit.Ctrl)
	ctx.Button(midX, midY+20, 3, true, kit.Ctrl)
	require.Empty(t, linksGet(editor))

	// a stroke that misses leaves the link.
	linksSet(editor, []indexedLink{{0, 0, 1, 0}})
	ctx.ContextMenu(midX, midY-70, kit.Ctrl)
	ctx.Motion(midX, midY-60, kit.Ctrl)
	ctx.Motion(midX, midY-50, kit.Ctrl)
	ctx.Button(midX, midY-50, 3, true, kit.Ctrl)
	require.Len(t, linksGet(editor), 1)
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
	require.Equal(t, float64(0.5), editor.Zoom())

	// zoom_at keeps the graph point under the cursor pinned.
	beforeX, beforeY := gxOf(editor, 200), gyOf(editor, 150)
	zoomAt(editor, 1.5, 200, 150)
	require.InDelta(t, 0.75, editor.Zoom(), 1e-4)
	require.InDelta(t, beforeX, gxOf(editor, 200), 1e-4)
	require.InDelta(t, beforeY, gyOf(editor, 150), 1e-4)

	// the wheel zooms about the pointer through the input path.
	beforeX, beforeY = gxOf(editor, 260), gyOf(editor, 180)
	ctx.Wheel(260, 180, 1, 0)
	require.InDelta(t, 0.9375, editor.Zoom(), 1e-4)
	require.InDelta(t, beforeX, gxOf(editor, 260), 1e-4)
	require.InDelta(t, beforeY, gyOf(editor, 180), 1e-4)

	// zoom clamps to the SpaceNode range.
	editor.SetZoom(100)
	require.InDelta(t, 2.31, editor.Zoom(), 1e-4)
	editor.SetZoom(-1)
	require.InDelta(t, 0.09, editor.Zoom(), 1e-4)

	// a pinch magnifies, a rotate is ignored.
	editor.SetZoom(1)
	require.Equal(t, 1, editorGesture(editor, &kit.InputEvent{X: 200, Y: 150}, gestureMagnify, 0.25))
	require.InDelta(t, 1.25, editor.Zoom(), 1e-4)
	require.Equal(t, 0, editorGesture(editor, &kit.InputEvent{X: 200, Y: 150}, 2, -15))
}

func TestNodeEditorViewAll(t *testing.T) {
	ctx, editor := nodeRig(t, 400, 300)
	nodeAdd(t, editor, "A", 0, 0, []string{"o|Out|float"})
	nodeAdd(t, editor, "B", 1000, 600, []string{"o|Out|float"})
	nodeLayout(t, ctx, editor, 0, 0, 1)

	editor.ViewAll()
	z := editor.Zoom()
	require.GreaterOrEqual(t, z, 0.09)
	require.LessOrEqual(t, z, 1.0)

	for _, kid := range editor.nodes {
		x, y, w, h := graphnode.GraphNodeScreenRect(editor, kid)
		require.GreaterOrEqual(t, x, float32(editor.X))
		require.GreaterOrEqual(t, y, float32(editor.Y))
		require.LessOrEqual(t, x+w, float32(editor.X+editor.W)+1)
		require.LessOrEqual(t, y+h, float32(editor.Y+editor.H)+1)
	}

	// an empty editor centers at zoom 1, as the C does.
	ctx2, editor2 := nodeRig(t, 400, 300)
	nodeLayout(t, ctx2, editor2, 0, 0, 1)
	editor2.ViewAll()
	require.Equal(t, float64(1), editor2.Zoom())
	x, y := editor2.Pan()
	require.Equal(t, 200.0, x)
	require.Equal(t, 150.0, y)
}

func TestNodeEditorHitNodeAndSocket(t *testing.T) {
	ctx, editor := nodeRig(t, 700, 500)
	a := nodeAdd(t, editor, "A", 20, 20, []string{"o|Out|float", "i|In|float|0.500"})
	nodeLayout(t, ctx, editor, 40, 30, 1)

	cx, cy := nodeCenter(editor, a)
	require.Equal(t, 0, nodeAt(editor, cx, cy))
	require.Equal(t, -1, nodeAt(editor, 690, 490))

	nx, ny, ok := graphnode.GraphNodeSocketPos(editor, a, false, 0)
	require.True(t, ok)
	ni, input, k, found := socketAt(editor, int(nx), int(ny))
	require.True(t, found)
	require.Equal(t, 0, ni)
	require.False(t, input)
	require.Equal(t, 0, k)

	ix, iy, ok := graphnode.GraphNodeSocketPos(editor, a, true, 0)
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
	px, py := n.Pos()
	require.Equal(t, [2]float64{140, 130}, [2]float64{px, py})
	ctx.Cancel(0)
	px, py = n.Pos()
	require.Equal(t, [2]float64{100, 100}, [2]float64{px, py})
}

func TestNodeEditorSelectionActiveAndRaise(t *testing.T) {
	ctx, editor := nodeRig(t, 700, 500)
	n0 := nodeAdd(t, editor, "A", 100, 100, []string{"o|Out|float"})
	n1 := nodeAdd(t, editor, "B", 300, 100, []string{"o|Out|float"})
	n2 := nodeAdd(t, editor, "C", 100, 300, []string{"o|Out|float"})
	nodeLayout(t, ctx, editor, 0, 0, 1)
	linksSet(editor, []indexedLink{{0, 0, 2, 0}})

	// click the middle node: only it is selected, active, and raised last.
	cx, cy := nodeCenter(editor, n1)
	ctx.Press(cx, cy, 0)
	ctx.Release(cx, cy, 0)
	require.False(t, n0.IsSelected())
	require.True(t, n1.IsSelected())
	require.NotZero(t, kit.StateOf(n1)&kit.STSelect)
	require.Zero(t, kit.StateOf(n0)&kit.STSelect)
	require.False(t, n2.IsSelected())
	require.True(t, n1.Active())
	require.False(t, n0.Active())
	require.False(t, n2.Active())
	require.Same(t, n1, editor.node(2))
	require.Same(t, n0, editor.node(0))
	require.Same(t, n2, editor.node(1))
	require.Equal(t, []indexedLink{{0, 0, 1, 0}}, linksGet(editor)) // remapped

	// kit.Shift adds to the selection; the new node becomes active.
	c2x, c2y := nodeCenter(editor, n2)
	ctx.Press(c2x, c2y, kit.Shift)
	ctx.Release(c2x, c2y, kit.Shift)
	require.True(t, n1.IsSelected())
	require.True(t, n2.IsSelected())
	require.True(t, n2.Active())
	require.False(t, n1.Active())

	// A selects all, kit.Alt+A deselects all.
	ctx.Key("", "a", 0)

	for _, kid := range editor.nodes {
		require.True(t, kid.IsSelected())
	}
	ctx.Key("", "a", kit.Alt)

	for _, kid := range editor.nodes {
		require.False(t, kid.IsSelected())
	}

	checkBoxSelection(t, ctx, editor)
}

func TestGraphBodyPan(t *testing.T) {
	ctx, editor := nodeRig(t, 700, 500)
	n := nodeAdd(t, editor, "Math", 20, 20, nil)
	check := checkbox.New("", false, checkbox.Opt{})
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
	field := text.New("", "", text.Opt{})
	n.Add(field)
	nodeLayout(t, ctx, editor, 30, 30, 1.16)
	ctx.Render(gpu.NewRaster(400, 250), 400, 250, true)
	_, y, ok := graphnode.GraphNodeSocketPos(editor, n, false, 0)
	require.True(t, ok)
	require.InDelta(t, y, float64(field.Y)+float64(field.H)/2, 1)
	require.Equal(t, 23, field.H)
	require.Equal(t, 58, n.H)
}

func TestGraphBodyZoom(t *testing.T) {
	ctx, editor := nodeRig(t, 700, 500)
	n := nodeAdd(t, editor, "Preview", 20, 20, nil)
	body := column.New(column.Opt{})
	body.Add(button.New("", button.Opt{}))
	body.Add(checkbox.New("", false, checkbox.Opt{}))
	field := text.New("", "", text.Opt{})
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
			field := text.New("", "", text.Opt{})
			n.Add(field)
			nodeLayout(t, ctx, editor, 30, 30, 1)
			r := gpu.NewRaster(700, 500)
			ctx.Render(r, 700, 500, true)
			clickWidget(t, ctx, field)
			require.Same(t, field.BaseWidget(), ctx.Focus)
			ctx.Key("x", "x", 0)
			if hide == "zoom" {
				editor.SetZoom(.25)
			} else {
				n.SetCollapsed(true)
			}
			ctx.Render(r, 700, 500, false)
			require.Nil(t, ctx.Focus)
			require.Equal(t, "x", field.Text)
			require.False(t, field.Visible())
			n.SetCollapsed(false)
			editor.SetZoom(1)
			ctx.Render(r, 700, 500, false)
			clickWidget(t, ctx, field)
		})
	}
}

func TestGraphBodyContextMenu(t *testing.T) {
	ctx, editor := nodeRig(t, 700, 500)
	n := nodeAdd(t, editor, "Math", 20, 20, nil)
	check := checkbox.New("", false, checkbox.Opt{})
	check.SetEvents(true)
	n.Add(check)
	nodeLayout(t, ctx, editor, 40, 30, 1)
	ctx.Render(gpu.NewRaster(700, 500), 700, 500, true)
	ctx.ContextMenu(check.X+5, check.Y+5, 0)
	require.Nil(t, ctx.Grab)
	ctx.ContextMenu(check.X+5, check.Y+5, kit.Ctrl)
	require.Same(t, &editor.Base, ctx.Grab)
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
	render := func() { ctx.Render(r, 700, 500, true) }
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
}

func TestGraphBodyTransforms(t *testing.T) {
	ctx, editor := nodeRig(t, 700, 500)
	n := nodeAdd(t, editor, "Math", 20, 20, nil)
	body := column.New(column.Opt{})
	check := checkbox.New("", false, checkbox.Opt{})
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
	editor.SetZoom(1.5)
	render()
	require.Greater(t, body.W, old.W())
	require.Greater(t, body.H, old.H())
	clickWidget(t, ctx, check)
	require.Equal(t, 1.0, check.Value)
	n.SetCollapsed(true)
	render()
	require.Same(t, &editor.Base, kit.Hit(editor, check.X+5, check.Y+5))
}

func TestDetachDuringValueDrag(t *testing.T) {
	ctx, editor := nodeRig(t, 700, 500)
	n := nodeAdd(t, editor, "Math", 20, 20, []string{"i|A|float|0.500"})
	other := nodeAdd(t, editor, "Other", 300, 20, []string{"i|A|float|0.900"})
	nodeLayout(t, ctx, editor, 40, 30, 1)
	x, y := int(sx(editor, n.State.X+70)), int(sy(editor, n.SocketY(true, 0)))
	ctx.Press(x, y, 0)
	ctx.Motion(x+10, y, 0)
	require.Equal(t, modeValue, editor.data.mode)
	editor.Remove(n)
	ctx.Motion(x+20, y, 0)
	ctx.Cancel(0)
	so, _ := other.Socket(true, 0)
	require.Equal(t, "0.900", so.Value)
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
	linksSet(editor, []indexedLink{{0, 0, 1, 0}})
	sel.SetSelected(true)
	act.SetSelected(true)
	act.SetActive(true)

	r := gpu.NewRaster(700, 500)
	ctx.Render(r, 700, 500, true)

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
}

func TestNodeEditorViewAllInvalidates(t *testing.T) {
	ctx, editor := nodeRig(t, 400, 300)
	ctx.LayoutDirty = true
	ctx.Layout() // the editor needs its rect before damage can land
	ctx.FullDirty = false
	ctx.Dirty = ctx.Dirty[:0]
	editor.ViewAll()
	require.NotEmpty(t, ctx.Dirty, "view_all repaints the editor")
}

func pxAt(r *gpu.Raster, x, y int) uint32 {
	return r.Pixels()[y*r.Width()+x]
}

func TestNodeEditorMagnifyZooms(t *testing.T) {
	ctx, editor := nodeRig(t, 400, 300)
	ctx.LayoutDirty = true
	ctx.Layout()
	before := editor.data.zoom
	require.Equal(t, 1, ctx.Magnify(200, 150, 0.5, 0))
	require.NotEqual(t, before, editor.data.zoom, "the editor gesture zooms")
}

func TestNodeEditorRemoveNodeRemapsLinks(t *testing.T) {
	build := func(t *testing.T) (*NodeEditor, []*graphnode.GraphNode) {
		_, editor := nodeRig(t, 700, 500)

		var nodes []*graphnode.GraphNode
		for i, l := range []string{"A", "B", "C", "D"} {
			nodes = append(nodes, nodeAdd(t, editor, l, float32(20+i*10), 20, []string{"o|Out|float", "i|In|float"}))
		}
		// B->C, C->D, A->D
		linksSet(editor, []indexedLink{{1, 0, 2, 1}, {2, 0, 3, 1}, {0, 0, 3, 1}})

		return editor, nodes
	}

	tests := []struct {
		name   string
		remove int
		want   []indexedLink
	}{
		{"before link endpoints", 0, []indexedLink{{0, 0, 1, 1}, {1, 0, 2, 1}}},
		{"at an endpoint", 2, []indexedLink{{0, 0, 2, 1}}},
		{"after link endpoints", 3, []indexedLink{{1, 0, 2, 1}}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			editor, nodes := build(t)
			NodeEditorRemoveNode(editor, nodes[tt.remove])
			require.Len(t, editor.Kids, 3)
			require.Equal(t, tt.want, linksGet(editor))

			for _, l := range linksGet(editor) {
				require.Less(t, l.From, len(editor.Kids))
				require.Less(t, l.To, len(editor.Kids))
			}
		})
	}
	t.Run("surviving links keep their nodes", func(t *testing.T) {
		editor, nodes := build(t)
		NodeEditorRemoveNode(editor, nodes[0])
		l := linksGet(editor)[0]
		require.Same(t, nodes[1], editor.node(l.From))
		require.Same(t, nodes[2], editor.node(l.To))
	})
}

func checkBoxSelection(t *testing.T, ctx *kit.Context, editor *NodeEditor) {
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

func checkValueDrags(t *testing.T, ctx *kit.Context, editor *NodeEditor, n *graphnode.GraphNode) {
	t.Helper()
	// dragging a float field steps 0.01 per pixel; the last value is written.
	ax, ay := int(sx(editor, n.State.X+70)), int(sy(editor, n.SocketY(true, 0)))
	ctx.Press(ax, ay, 0)
	ctx.Motion(ax+10, ay, 0)
	ctx.Release(ax+10, ay, 0)
	so, _ := n.Socket(true, 0)
	require.Equal(t, "0.600", so.Value)

	// kit.Ctrl quantizes the float to 0.1.
	ctx.Press(ax, ay, 0)
	ctx.Motion(ax+17, ay, kit.Ctrl)
	ctx.Release(ax+17, ay, kit.Ctrl)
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
