// SPDX-License-Identifier: GPL-3.0-or-later

package nodeeditor

import (
	"fmt"
	"testing"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/gpu"
	"github.com/emad-elsaid/rasm/widgets/checkbox"
	"github.com/emad-elsaid/rasm/widgets/column"
	"github.com/emad-elsaid/rasm/widgets/graphnode"
	"github.com/stretchr/testify/require"
)

func TestNodeEditor_Press(t *testing.T) {
	t.Run("NodeHeaderChevronHit", func(t *testing.T) {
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
	})

	t.Run("NodeDragUsesPressOrigin", func(t *testing.T) {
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
	})

	t.Run("NodeEditorSelectionActiveAndRaise", func(t *testing.T) {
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
		require.NotZero(t, rasm.StateOf(n1)&rasm.STSelect)
		require.Zero(t, rasm.StateOf(n0)&rasm.STSelect)
		require.False(t, n2.IsSelected())
		require.True(t, n1.Active())
		require.False(t, n0.Active())
		require.False(t, n2.Active())
		require.Same(t, n1, editor.node(2))
		require.Same(t, n0, editor.node(0))
		require.Same(t, n2, editor.node(1))
		require.Equal(t, []indexedLink{{0, 0, 1, 0}}, linksGet(editor)) // remapped

		// rasm.Shift adds to the selection; the new node becomes active.
		c2x, c2y := nodeCenter(editor, n2)
		ctx.Press(c2x, c2y, rasm.Shift)
		ctx.Release(c2x, c2y, rasm.Shift)
		require.True(t, n1.IsSelected())
		require.True(t, n2.IsSelected())
		require.True(t, n2.Active())
		require.False(t, n1.Active())

		// A selects all, rasm.Alt+A deselects all.
		ctx.Key("", "a", 0)

		for _, kid := range editor.nodes {
			require.True(t, kid.IsSelected())
		}
		ctx.Key("", "a", rasm.Alt)

		for _, kid := range editor.nodes {
			require.False(t, kid.IsSelected())
		}

		checkBoxSelection(t, ctx, editor)
	})

	t.Run("GraphBodyTransforms", func(t *testing.T) {
		ctx, editor := nodeRig(t, 700, 500)
		n := nodeAdd(t, editor, "Math", 20, 20, nil)
		body := column.New(column.Opt{})
		check := checkbox.New("", false, checkbox.Opt{})
		body.Add(check)
		n.Add(body)
		nodeLayout(t, ctx, editor, 40, 30, 1)
		r := gpu.NewRaster(700, 500)
		render := func() {
			_, err := ctx.Render(r, 700, 500, true)
			require.NoError(t, err)
		}
		render()
		old := rasm.NodeRect(body)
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
		require.Same(t, &editor.Base, rasm.Hit(editor, check.X+5, check.Y+5))
	})
}

func TestEditorLinkGrab(t *testing.T) {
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

func TestAddLink(t *testing.T) {
	ctx, editor := nodeRig(t, 700, 500)
	t.Cleanup(ctx.Free)
	nodeAdd(t, editor, "A", 20, 20, []string{"o|Out|float"})
	sockets := make([]string, 1026)
	links := make([]string, 1025)

	for i := range sockets {
		sockets[i] = "i|In|float"
	}

	for i := range links {
		links[i] = fmt.Sprintf("0 0 1 %d", i)
	}
	nodeAdd(t, editor, "B", 300, 20, sockets)
	editor.SetItems(links)
	require.Len(t, linksGet(editor), 1025)
	addLink(editor, 0, 0, 1, 1025)
	require.Len(t, linksGet(editor), 1026)
	removeInputLink(editor, 1, 0)
	require.Equal(t, indexedLink{0, 0, 1, 1025}, linksGet(editor)[1024])
}

func TestCutLinks(t *testing.T) {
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

	// Ctrl+right drag cuts through the link.
	ctx.ContextMenu(midX, midY-30, rasm.Ctrl)

	for i := range 260 {
		ctx.Motion(midX+i%2, midY-25, rasm.Ctrl)
	}
	ctx.Motion(midX, midY-10, rasm.Ctrl)
	ctx.Motion(midX, midY+20, rasm.Ctrl)
	ctx.Button(midX, midY+20, 3, true, rasm.Ctrl)
	require.Empty(t, linksGet(editor))

	// a stroke that misses leaves the link.
	linksSet(editor, []indexedLink{{0, 0, 1, 0}})
	ctx.ContextMenu(midX, midY-70, rasm.Ctrl)
	ctx.Motion(midX, midY-60, rasm.Ctrl)
	ctx.Motion(midX, midY-50, rasm.Ctrl)
	ctx.Button(midX, midY-50, 3, true, rasm.Ctrl)
	require.Len(t, linksGet(editor), 1)
}

func TestZoomAt(t *testing.T) {
	ctx, editor := nodeRig(t, 600, 400)
	nodeAdd(t, editor, "A", 100, 100, []string{"o|Out|float"})
	nodeLayout(t, ctx, editor, 30, 40, 0.5)

	gx := gxOf(editor, 230)
	require.InDelta(t, 230, sx(editor, gx), 1e-4)
	gy := gyOf(editor, 210)
	require.InDelta(t, 210, sy(editor, gy), 1e-4)
	require.InDelta(t, float64(editor.X)+30+100*0.5, float64(sx(editor, 100)), 1e-4)
	require.Equal(t, float64(0.5), editor.Zoom())

	// Zoom keeps the graph point under the cursor pinned.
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

	// Zoom stays within the editor's limits.
	editor.SetZoom(100)
	require.InDelta(t, 2.31, editor.Zoom(), 1e-4)
	editor.SetZoom(-1)
	require.InDelta(t, 0.09, editor.Zoom(), 1e-4)

	// a pinch magnifies, a rotate is ignored.
	editor.SetZoom(1)
	require.Equal(t, 1, editorGesture(editor, &rasm.InputEvent{X: 200, Y: 150}, gestureMagnify, 0.25))
	require.InDelta(t, 1.25, editor.Zoom(), 1e-4)
	require.Equal(t, 0, editorGesture(editor, &rasm.InputEvent{X: 200, Y: 150}, 2, -15))
}

func TestSocketAt(t *testing.T) {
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

func TestNodeEditor_Drag(t *testing.T) {
	t.Run("DetachDuringValueDrag", func(t *testing.T) {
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
	})

	t.Run("GraphInputValueDrags", func(t *testing.T) {
		ctx, editor := nodeRig(t, 700, 500)
		n := nodeAdd(t, editor, "Math", 20, 20, []string{"i|A|float|0.500", "i|Count|int|3"})
		nodeLayout(t, ctx, editor, 40, 30, 1)
		checkValueDrags(t, ctx, editor, n)
	})
}

func TestBezierPoints(t *testing.T) {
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
