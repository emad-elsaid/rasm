// SPDX-License-Identifier: GPL-3.0-or-later

package nodeeditor

import (
	"fmt"
	"image"
	"image/color"
	"testing"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/coretest"
	"github.com/emad-elsaid/rasm/gpu"
	"github.com/emad-elsaid/rasm/input"
	"github.com/emad-elsaid/rasm/widgets/button"
	"github.com/emad-elsaid/rasm/widgets/checkbox"
	"github.com/emad-elsaid/rasm/widgets/column"
	"github.com/emad-elsaid/rasm/widgets/dropdown"
	"github.com/emad-elsaid/rasm/widgets/graphnode"
	"github.com/emad-elsaid/rasm/widgets/menu"
	"github.com/emad-elsaid/rasm/widgets/text"
	"github.com/emad-elsaid/rasm/widgets/textfield"
	"github.com/emad-elsaid/rasm/widgets/zoomview"
	"github.com/stretchr/testify/require"
)

func TestNodeEditor_Layout(t *testing.T) {
	t.Run("header-only viewport", func(t *testing.T) {
		editor := rasm.Init(&NodeEditor{})
		s := coretest.New(editor, 320, 240)

		defer s.Close()

		header := rasm.Init(&text.Text{String: "Header"})
		header.SetGeometry(rasm.Geom{Reqh: 25})
		s.Ctx.SetHeader(header)
		s.Frame()
		require.InDelta(t, 215, editor.LayoutRect.H(), 0.01)

		s.Resize(320, 25)
		s.Frame()
		require.InDelta(t, 0, editor.LayoutRect.H(), 0.01)
		require.Equal(t, 25, editor.Y)

		s.Resize(320, 240)
		s.Frame()
		require.InDelta(t, 215, editor.LayoutRect.H(), 0.01)
		require.Equal(t, 25, editor.Y)

		_, h := rasm.Natural(editor, s.Ctx.RD)
		require.InDelta(t, 14*s.Ctx.RD.LayoutUnit(), h, 0.01)

		editor.HeightUnits = 20

		s.Resize(320, 25)
		s.Frame()
		require.InDelta(t, 20*s.Ctx.RD.LayoutUnit(), editor.LayoutRect.H(), 0.01)
	})

	t.Run("initial header-only viewport", func(t *testing.T) {
		ctx, editor := nodeRig(t, 320, 20)
		defer ctx.Free()

		header := rasm.Init(&text.Text{String: "Header"})
		header.SetGeometry(rasm.Geom{Reqh: 25})
		ctx.SetHeader(header)

		node := nodeAdd(t, editor, "Value", 0, 0, []string{"o|Out|float"})
		node.SetWidth(554)
		ctx.Layout()
		require.InDelta(t, 0, editor.LayoutRect.H(), 0.01)

		ctx.Configure(320, 240)
		require.InDelta(t, 0.5, editor.Zoom(), 0.01)

		x, y, _, h := graphnode.ScreenRect(editor, node)
		require.InDelta(t, 21.5, x, 0.01)
		require.InDelta(t, editor.LayoutRect.Ymin+editor.LayoutRect.H()/2, y+h/2, 0.01)
	})

	t.Run("node spacing", func(t *testing.T) {
		ctx, editor := nodeRig(t, 700, 500)
		defer ctx.Free()

		node := nodeAdd(t, editor, "Math", 20, 20, []string{
			"o|A|float", "o|B|float", "i|A|float|0.500", "i|B|float|0.250",
		})
		body := rasm.Init(&checkbox.Checkbox{})
		node.Add(body)
		nodeLayout(t, ctx, editor, 0, 0, 1)

		require.Equal(t, rasm.R(32, 130, 116, 28), body.LayoutRect)
		require.InDelta(t, 216, node.GraphHeight(), 0.001)
		require.InDelta(t, 76, node.SocketY(false, 0), 0.001)
		require.InDelta(t, 110, node.SocketY(false, 1), 0.001)
		require.InDelta(t, 178, node.SocketY(true, 0), 0.001)
		require.InDelta(t, 212, node.SocketY(true, 1), 0.001)

		_, _, ok := fieldAt(editor, 32, 178)
		require.True(t, ok)

		_, _, ok = fieldAt(editor, 31, 178)
		require.False(t, ok)

		_, _, ok = fieldAt(editor, 147, 178)
		require.True(t, ok)

		_, _, ok = fieldAt(editor, 148, 178)
		require.False(t, ok)

		_, _, ok = fieldAt(editor, 32, 164)
		require.True(t, ok)

		_, _, ok = fieldAt(editor, 32, 192)
		require.False(t, ok)
	})

	t.Run("scaled graph rows", func(t *testing.T) {
		ctx, editor := nodeRig(t, 700, 500)
		defer ctx.Free()

		node := nodeAdd(t, editor, "Math", 20, 20, []string{"o|Result|float", "i|A|float|0.500"})
		body := rasm.Init(&checkbox.Checkbox{})
		node.Add(body)
		nodeLayout(t, ctx, editor, 0, 0, 1)

		require.InDelta(t, 28, node.State.RowHeight, 0.001)
		require.InDelta(t, 56, node.SocketY(false, 0)-node.State.Y, 0.001)

		x, y := sx(editor, node.State.X+20), sy(editor, node.SocketY(true, 0))
		_, _, ok := fieldAt(editor, int(x), int(y+9))
		require.True(t, ok)

		editor.SetFontScale(2)
		ctx.Layout()
		require.Greater(t, node.State.RowHeight, float32(28))
		require.Greater(t, node.HeaderHeight(), float32(32))
		require.InDelta(t, 12, node.ContentInset(), 0)

		x = sx(editor, node.State.X+node.ContentInset()+1)
		y = sy(editor, node.SocketY(true, 0))
		_, _, ok = fieldAt(editor, int(x), int(y+node.State.RowHeight/2-2))
		require.True(t, ok)

		_, _, ok = fieldAt(editor, int(x), int(y+node.State.RowHeight/2+2))
		require.False(t, ok)

		node.SetFontScale(1.5)
		ctx.Layout()

		row := node.State.RowHeight
		header := node.HeaderHeight()

		require.Greater(t, row, float32(28))
		node.SocketLabel.SetFontScale(2)
		ctx.Layout()
		require.Greater(t, node.State.RowHeight, row)
		require.InDelta(t, header, node.HeaderHeight(), 0)
		node.SocketLabel.SetFontScale(0)
		node.SetCollapsed(true)

		ctx.Layout()

		require.InDelta(t, header, node.GraphHeight(), 0.001)
		node.SetCollapsed(false)
		ctx.SetFontSize(24)
		ctx.Layout()
		require.Greater(t, node.State.RowHeight, row)

		height := node.GraphHeight()

		row = node.State.RowHeight

		ctx.SetScale(2)
		editor.SetZoom(1.5)
		ctx.Layout()
		require.InDelta(t, row, node.State.RowHeight, 0.001)
		require.InDelta(t, height, node.GraphHeight(), 0.001)

		_, _, _, screenHeight := graphnode.ScreenRect(editor, node)
		require.InDelta(t, height*3, screenHeight, 0.001)

		require.InDelta(t, 20, node.State.X, 0)
		require.InDelta(t, 20, node.State.Y, 0)
		require.InDelta(t, 140, node.State.Width, 0)
	})

	t.Run("caption geometry is independent", func(t *testing.T) {
		ctx, editor := nodeRig(t, 700, 500)
		defer ctx.Free()

		node := nodeAdd(t, editor, "Title", 20, 20, []string{"o||float", "o|Named|float", "i|Value|float|1"})
		nodeLayout(t, ctx, editor, 0, 0, 1)

		node.Label.SetFontScale(3)
		ctx.Layout()
		require.Greater(t, node.HeaderHeight(), float32(32))
		require.InDelta(t, 28, node.State.RowHeight, 0)
		require.InDelta(t, 34, node.SocketY(false, 1)-node.SocketY(false, 0), 0)
		require.InDelta(t, 140, node.Width(), 0)
		require.InDelta(t, 12, node.ContentInset(), 0)

		header := node.HeaderHeight()
		node.SocketLabel.SetFontScale(3)
		ctx.Layout()
		require.InDelta(t, header, node.HeaderHeight(), 0)

		empty, _ := node.Socket(false, 0)
		named, _ := node.Socket(false, 1)
		require.InDelta(t, 28, empty.RowHeight(node.State.RowHeight), 0)
		require.Greater(t, named.RowHeight(node.State.RowHeight), float32(28))
		require.InDelta(t, 6, node.SocketY(false, 1)-named.RowHeight(node.State.RowHeight)/2-
			(node.SocketY(false, 0)+14), 0.001)
	})

	ctx, editor := nodeRig(t, 700, 500)
	defer ctx.Free()

	node := nodeAdd(t, editor, "Math", 20, 20, nil)
	body := rasm.Init(&checkbox.Checkbox{})
	node.Add(body)
	editor.SetPan(0.125, 0.25)
	editor.SetZoom(1.25)
	rasm.Arrange(editor, 0.25, 0.125, 700, 500, ctx.RD)

	want := rasm.R(40.375, 77.875, 145, 34.5)
	require.Equal(t, want, body.LayoutRect)
	require.Equal(t, want.Snap(), rasm.NodeRect(body))
}

func TestNodeEditor_Node(t *testing.T) {
	t.Run("automatic and fixed widths", func(t *testing.T) {
		ctx, editor := nodeRig(t, 700, 500)
		defer ctx.Free()

		body := rasm.Init(&checkbox.Checkbox{})
		auto := rasm.Init(&graphnode.GraphNode{
			Label: text.Text{String: "Principled"}, Location: [2]float64{20, 20}, Content: body,
		})
		initial := rasm.Init(&graphnode.GraphNode{InitialWidth: 140})
		fixed := rasm.Init(&graphnode.GraphNode{})
		minimum := rasm.Init(&graphnode.GraphNode{})

		fixed.SetWidth(140)
		minimum.SetWidth(10)

		require.True(t, editor.Add(auto))
		require.True(t, editor.Add(initial))
		require.True(t, editor.Add(fixed))
		require.True(t, editor.Add(minimum))
		nodeLayout(t, ctx, editor, 0, 0, 1)

		require.InDelta(t, 140, auto.Width(), 0)
		require.InDelta(t, 116, body.LayoutRect.W(), 0)
		ctx.SetFontSize(24)
		ctx.Layout()

		require.GreaterOrEqual(t, auto.Width(), float64(140))
		require.InDelta(t, auto.Width()-24, body.LayoutRect.W(), 0.001)
		require.LessOrEqual(t, ctx.RD.TextWidth("Principled", false)+44, float32(auto.Width()))
		require.InDelta(t, 140, initial.Width(), 0)
		require.InDelta(t, 140, fixed.Width(), 0)
		require.InDelta(t, 40, minimum.Width(), 0)

		ctx.SetFontSize(12)
		ctx.SetScale(2)
		editor.SetZoom(1.5)
		ctx.Layout()
		require.InDelta(t, 140, auto.Width(), 0)
		require.InDelta(t, 140, initial.Width(), 0)
		require.InDelta(t, 140, fixed.Width(), 0)
		require.InDelta(t, 40, minimum.Width(), 0)

		require.InDelta(t, 20, auto.State.X, 0)
		require.InDelta(t, 20, auto.State.Y, 0)

		auto.SetFontScale(0.5)
		ctx.SetFontSize(6)
		ctx.Layout()
		require.InDelta(t, 140, auto.Width(), 0)

		auto.SetWidth(140)
		auto.SetFontScale(0)
		ctx.SetFontSize(24)
		ctx.Layout()
		require.InDelta(t, 140, auto.Width(), 0)
	})

	t.Run("automatic width follows socket captions and edited values", func(t *testing.T) {
		ctx, editor := nodeRig(t, 900, 600)
		defer ctx.Free()

		auto := rasm.Init(&graphnode.GraphNode{Label: text.Text{String: "N"}})
		auto.SetItems([]string{"o|A very long output caption|float", "i|Factor|float|1"})
		auto.SocketLabel.SetFontScale(3)

		fixed := rasm.Init(&graphnode.GraphNode{InitialWidth: 140})
		fixed.SetItems([]string{"i|Factor|float|1"})
		fixed.SocketLabel.SetFontScale(3)
		require.True(t, editor.Add(auto))
		require.True(t, editor.Add(fixed))
		nodeLayout(t, ctx, editor, 0, 0, 1)

		rd := rasm.RendererOf(editor)

		rd.TextScale = 3

		require.GreaterOrEqual(t, float32(auto.Width()), rd.TextWidth("A very long output caption", false)+24)

		before := auto.Width()
		setInputValue(auto, 0, 123456789012345)
		ctx.Layout()

		value, _ := auto.Socket(true, 0)
		want := rd.TextWidth(value.Name, false) + rd.TextWidth(value.Value, false) + 3*float32(rd.Pad()) + 24

		require.Greater(t, auto.Width(), before)
		require.GreaterOrEqual(t, float32(auto.Width()), want)

		setInputValue(fixed, 0, 123456789012345)
		ctx.Layout()
		require.InDelta(t, 140, fixed.Width(), 0)
	})

	t.Run("GraphNodeAndNodeEditor", func(t *testing.T) {
		root := rasm.Init(&column.Column{})
		ctx := coretest.Bind(root)
		a := rasm.Init(&graphnode.GraphNode{
			Label:    text.Text{String: "Value"},
			Outputs:  []graphnode.Socket{{Name: "Value", Type: "float"}},
			Location: [2]float64{-200, 0},
			Kind:     "input",
		})
		v := 0.5
		b := rasm.Init(&graphnode.GraphNode{
			Label:   text.Text{String: "Math"},
			Inputs:  []graphnode.Socket{{Name: "Value", Type: "float", Value: &v}},
			Outputs: []graphnode.Socket{{Name: "Value", Type: "float"}},
			Kind:    "converter",
			Content: rasm.Init(&column.Column{}),
		})

		links := []NodeLink{{From: a, Out: 0, To: b, In: 0}}
		linked := false
		editor := rasm.Init(&NodeEditor{
			Links:   links,
			OnLinks: func(l []NodeLink) { linked = len(l) == 1 },
			Nodes:   []*graphnode.GraphNode{a, nil, b},
		})
		root.Add(editor)
		require.Equal(t, "nodeeditor", editor.Type())
		require.Equal(t, 2, editor.ChildCount())

		got := NodeLinks(editor)

		require.Len(t, got, 1)
		require.Same(t, a, got[0].From)
		require.Same(t, b, got[0].To)
		require.Equal(t, 0, got[0].Out)
		require.Equal(t, 0, got[0].In)

		SetNodeEditorLinks(
			editor,
			[]NodeLink{{From: (*graphnode.GraphNode)(nil), To: (*graphnode.GraphNode)(nil), ToIndex: 1}},
		)
		require.Equal(t, got, NodeLinks(editor))

		require.False(t, linked)
		editor.ReplaceLinks(links)
		require.True(t, linked)

		a.SetSelected(true)
		ctx.Deliver(editor.BaseWidget(), rasm.NewEvent(editor.BaseWidget(), rasm.EvChange, nil, NodeEventDelete, 0))
		require.Equal(t, []*graphnode.GraphNode{b}, Nodes(editor))
		require.Empty(t, NodeLinks(editor), "a deleted node takes its links with it")

		SetNodeEditorLinks(editor, nil)
		require.Empty(t, NodeLinks(editor))
		require.Len(t, Nodes(editor), 1)
		AddNode(editor, a)
		require.Len(t, Nodes(editor), 2)
		RemoveNode(editor, b)
		require.Equal(t, []*graphnode.GraphNode{a}, Nodes(editor))
		RemoveNode(editor, nil)
		require.InDelta(t, 1.0, editor.Zoom(), 0)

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
		require.False(t, editor.Add(rasm.Init(&text.Text{String: "not a graph node"})))
		require.Equal(t, "Value", a.Label.String)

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

		require.InDelta(t, float64(140), mid.Width(), 0)

		px, py := mid.Pos()
		require.Equal(t, [2]float64{300, 20}, [2]float64{px, py})
		require.False(t, mid.IsSelected())

		mid.SetWidth(10)
		require.InDelta(t, float64(40), mid.Width(), 0)

		// removing a node takes it out of the editor's children.
		editor.Remove(a)
		require.Equal(t, 1, editor.ChildCount())
		require.Nil(t, a.Parent())
		require.Same(t, mid, editor.node(0))
	})
}

func TestNodeEditor_DrawTree(t *testing.T) {
	t.Run("zoomed socket centers", func(t *testing.T) {
		ctx, editor := nodeRig(t, 700, 500)
		defer ctx.Free()

		node := nodeAdd(t, editor, "Math", 20, 80, []string{"o|Result|float", "i|A|float"})
		nodeLayout(t, ctx, editor, 40, 30, 1.5)

		r := gpu.NewRaster(700, 500)
		_, err := ctx.Render(r, 700, 500, true)
		require.NoError(t, err)

		x, y, ok := graphnode.SocketPos(editor, node, false, 0)
		require.True(t, ok)
		require.True(t, nodeNear(nodePx(r, int(x), int(y)), color.NRGBA{161, 161, 161, 255}, 2),
			"socket at %v,%v: %08x", x, y, nodePx(r, int(x), int(y)))
	})

	t.Run("socket centers in zoomview", func(t *testing.T) {
		editor := rasm.Init(&NodeEditor{})
		root := rasm.Init(&zoomview.ZoomView{Content: editor, Scale: 1.25})
		ctx := rasm.NewContext(root)

		defer ctx.Free()

		ctx.SetScale(1)

		ctx.WinW, ctx.WinH = 700, 500
		ctx.Host = rasm.HostFuncs{RequestFunc: func() {}}

		node := nodeAdd(t, editor, "Math", 20, 80, []string{"o|Result|float", "i|A|float"})
		nodeLayout(t, ctx, editor, 40, 30, 1.5)

		r := gpu.NewRaster(700, 500)
		_, err := ctx.Render(r, 700, 500, true)
		require.NoError(t, err)

		x, y, ok := graphnode.SocketPos(editor, node, true, 0)
		require.True(t, ok)
		require.True(t, nodeNear(nodePx(r, int(x), int(y)), color.NRGBA{161, 161, 161, 255}, 2),
			"socket at %v,%v: %08x", x, y, nodePx(r, int(x), int(y)))
	})

	t.Run("GraphBodyContextMenu", func(t *testing.T) {
		ctx, editor := nodeRig(t, 700, 500)
		n := nodeAdd(t, editor, "Math", 20, 20, nil)
		check := rasm.Init(&checkbox.Checkbox{})
		check.SetEvents(true)
		n.Add(check)
		nodeLayout(t, ctx, editor, 40, 30, 1)

		_, drawErr := ctx.Render(gpu.NewRaster(700, 500), 700, 500, true)
		require.NoError(t, drawErr)
		ctx.ContextMenu(check.X+5, check.Y+5, 0)

		require.Nil(t, ctx.Grab)
		ctx.ContextMenu(check.X+5, check.Y+5, input.Ctrl)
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
		require.Equal(t, "A", a.LabelValue())
		require.Equal(t, "B", b.LabelValue())

		theme := ctx.ThemeSnapshot()
		// node body: a blank spot below A's socket row.
		ax, ay, aw, ah := graphnode.ScreenRect(editor, a)
		body := nodePx(r, int(ax+aw/2), int(ay+ah-5))
		require.True(t, nodeNear(body, theme.NodeBody, 1), "body %06x", body)
		require.NotEqual(t, nodeRGBA(theme.NodeBack), body)

		// selected border: orange on the straight left edge.
		sx0, sy0, _, sh := graphnode.ScreenRect(editor, sel)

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
		kx, ky, _, kh := graphnode.ScreenRect(editor, act)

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

func TestFieldAt(t *testing.T) {
	ctx, editor := nodeRig(t, 700, 500)
	defer ctx.Free()

	node := nodeAdd(t, editor, "Math", 20, 80, []string{"i|Value|float|0.500"})
	nodeLayout(t, ctx, editor, 40.25, 30.25, 1.25)

	s := scaleOf(editor)
	socket, _ := node.Socket(true, 0)
	row := socketRow(node, socket, sx(editor, node.State.X), sy(editor, node.SocketY(true, 0)), s)

	for _, tc := range []struct {
		point image.Point
		hit   bool
	}{
		{row.Min, true},
		{image.Pt(row.Max.X-1, row.Max.Y-1), true},
		{image.Pt(row.Max.X, row.Min.Y), false},
		{image.Pt(row.Min.X, row.Max.Y), false},
	} {
		_, _, ok := fieldAt(editor, tc.point.X, tc.point.Y)
		require.Equal(t, tc.hit, ok, "point %v in %v", tc.point, row)
	}
}

func TestNodeEditor_Gesture(t *testing.T) {
	t.Run("GraphBodyGestures", func(t *testing.T) {
		ctx, editor := nodeRig(t, 700, 500)
		n := nodeAdd(t, editor, "Math", 20, 20, []string{"o|Result|float", "i|A|float"})
		body := rasm.Init(&column.Column{})
		button := rasm.Init(&button.Button{})
		check := rasm.Init(&checkbox.Checkbox{})
		choice := rasm.Init(&dropdown.Dropdown{Items: []string{"Fast", "Exact"}, Initial: "Fast"})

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

		_, out, _ := graphnode.SocketPos(editor, n, false, 0)
		_, in, _ := graphnode.SocketPos(editor, n, true, 0)

		require.Greater(t, float32(body.Y), out)
		require.Less(t, float32(body.Y+body.H), in)
		clickWidget(t, ctx, button)
		clickWidget(t, ctx, check)
		require.InDelta(t, 1.0, check.Value, 0)
		clickWidget(t, ctx, choice)
		require.Equal(t, 1, ctx.Popups.Len())

		mr := menu.RowRect(ctx.Popups.At(0), 1)
		x, y := (mr.Min.X+mr.Max.X)/2, (mr.Min.Y+mr.Max.Y)/2
		ctx.Press(x, y, 0)
		ctx.Release(x, y, 0)
		require.InDelta(t, 1.0, choice.Value, 0)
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

func TestNodeEditor_Press(t *testing.T) {
	t.Run("narrow header chevron", func(t *testing.T) {
		for _, zoom := range []float32{0.2, 1.5} {
			t.Run(fmt.Sprint(zoom), func(t *testing.T) {
				ctx, editor := nodeRig(t, 600, 500)
				defer ctx.Free()

				ctx.SetFontSize(48)

				n := nodeAdd(t, editor, "Value", 100, 100, []string{"o|Out|float", "i|In|float"})

				n.SetWidth(40)
				nodeLayout(t, ctx, editor, 0, 0, zoom)

				x, y, _, _ := graphnode.ScreenRect(editor, n)
				px, py := int(x+16*zoom), int(y+n.HeaderHeight()*zoom/2)
				ctx.Press(px, py, 0)
				ctx.Release(px, py, 0)
				require.True(t, n.Collapsed)

				ctx.Layout()

				for _, input := range []bool{false, true} {
					sx, sy, ok := graphnode.SocketPos(editor, n, input, 0)
					require.True(t, ok)
					ctx.Press(int(sx), int(sy), 0)
					require.Equal(t, modeLink, editor.data.mode)
					require.Equal(t, !input, editor.data.linkFromOutput)
					ctx.Release(int(sx), int(sy), 0)
				}

				ctx.Press(px, py, 0)
				ctx.Release(px, py, 0)
				require.False(t, n.Collapsed)
			})
		}
	})

	t.Run("NodeHeaderChevronHit", func(t *testing.T) {
		ctx, editor := nodeRig(t, 400, 250)
		t.Cleanup(ctx.Free)

		n := nodeAdd(t, editor, "Value", 20, 20, nil)
		nodeLayout(t, ctx, editor, 12, 16, 1.5)

		click := func(offset float32) {
			x, y, _, _ := graphnode.ScreenRect(editor, n)
			px, py := int(x+offset*1.5), int(y+15)
			ctx.Press(px, py, 0)
			ctx.Release(px, py, 0)
		}
		click(22)
		require.True(t, n.Collapsed)
		click(16)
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

		// Shift adds to the selection; the new node becomes active.
		c2x, c2y := nodeCenter(editor, n2)
		ctx.Press(c2x, c2y, input.Shift)
		ctx.Release(c2x, c2y, input.Shift)
		require.True(t, n1.IsSelected())
		require.True(t, n2.IsSelected())
		require.True(t, n2.Active())
		require.False(t, n1.Active())

		// A selects all, Alt+A deselects all.
		ctx.Key("", "a", 0)

		for _, kid := range editor.nodes {
			require.True(t, kid.IsSelected())
		}

		ctx.Key("", "a", input.Alt)

		for _, kid := range editor.nodes {
			require.False(t, kid.IsSelected())
		}

		checkBoxSelection(t, ctx, editor)
	})

	t.Run("GraphBodyTransforms", func(t *testing.T) {
		ctx, editor := nodeRig(t, 700, 500)
		n := nodeAdd(t, editor, "Math", 20, 20, nil)
		body := rasm.Init(&column.Column{})
		check := rasm.Init(&checkbox.Checkbox{})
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
		require.Equal(t, old.Min.X+70, body.X)
		require.Equal(t, old.Min.Y+30, body.Y)

		editor.SetZoom(1.5)
		render()
		require.Greater(t, body.W, old.Dx())
		require.Greater(t, body.H, old.Dy())
		clickWidget(t, ctx, check)
		require.InDelta(t, 1.0, check.Value, 0)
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

	ax, ay, ok := graphnode.SocketPos(editor, editor.node(0), false, 0)
	require.True(t, ok)

	bx, by, ok := graphnode.SocketPos(editor, editor.node(1), true, 0)
	require.True(t, ok)
	ctx.Press(int(ax), int(ay), 0)
	ctx.Motion(int(bx), int(by), 0)
	ctx.Release(int(bx), int(by), 0)
	require.Equal(t, []indexedLink{{0, 0, 1, 0}}, linksGet(editor))

	// dragging off a linked input picks the link up; Escape puts it back.
	cx, cy, ok := graphnode.SocketPos(editor, editor.node(2), true, 0)
	require.True(t, ok)

	bx, by, _ = graphnode.SocketPos(editor, editor.node(1), true, 0)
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

	x0, y0, ok := graphnode.SocketPos(editor, editor.node(0), false, 0)
	require.True(t, ok)

	x1, y1, ok := graphnode.SocketPos(editor, editor.node(1), true, 0)
	require.True(t, ok)

	midX, midY := int((x0+x1)/2), int((y0+y1)/2)

	// Ctrl+right drag cuts through the link.
	ctx.ContextMenu(midX, midY-30, input.Ctrl)

	for i := range 260 {
		ctx.Motion(midX+i%2, midY-25, input.Ctrl)
	}

	ctx.Motion(midX, midY-10, input.Ctrl)
	ctx.Motion(midX, midY+20, input.Ctrl)
	ctx.Button(midX, midY+20, 3, true, input.Ctrl)
	require.Empty(t, linksGet(editor))

	// a stroke that misses leaves the link.
	linksSet(editor, []indexedLink{{0, 0, 1, 0}})
	ctx.ContextMenu(midX, midY-70, input.Ctrl)
	ctx.Motion(midX, midY-60, input.Ctrl)
	ctx.Motion(midX, midY-50, input.Ctrl)
	ctx.Button(midX, midY-50, 3, true, input.Ctrl)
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
	require.InDelta(t, float64(0.5), editor.Zoom(), 0)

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
	require.Equal(t, 1, editorGesture(editor, &input.Event{X: 200, Y: 150}, gestureMagnify, 0.25))
	require.InDelta(t, 1.25, editor.Zoom(), 1e-4)
	require.Equal(t, 0, editorGesture(editor, &input.Event{X: 200, Y: 150}, 2, -15))
}

func TestSocketAt(t *testing.T) {
	ctx, editor := nodeRig(t, 700, 500)
	a := nodeAdd(t, editor, "A", 20, 20, []string{"o|Out|float", "i|In|float|0.500"})
	nodeLayout(t, ctx, editor, 40, 30, 1)

	cx, cy := nodeCenter(editor, a)
	require.Equal(t, 0, nodeAt(editor, cx, cy))
	require.Equal(t, -1, nodeAt(editor, 690, 490))

	nx, ny, ok := graphnode.SocketPos(editor, a, false, 0)
	require.True(t, ok)

	ni, isInput, k, found := socketAt(editor, int(nx), int(ny))
	require.True(t, found)
	require.Equal(t, 0, ni)
	require.False(t, isInput)
	require.Equal(t, 0, k)

	ix, iy, ok := graphnode.SocketPos(editor, a, true, 0)
	require.True(t, ok)

	ni, isInput, k, found = socketAt(editor, int(ix), int(iy))
	require.True(t, found)
	require.Equal(t, 0, ni)
	require.True(t, isInput)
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

func TestNodes(t *testing.T) {
	a, b, c := rasm.Init(&graphnode.GraphNode{}), rasm.Init(&graphnode.GraphNode{}), rasm.Init(&graphnode.GraphNode{})
	a.SetSelected(true)
	c.SetSelected(true)

	var deleted []*graphnode.GraphNode

	editor := rasm.Init(&NodeEditor{
		OnDelete: func(nodes []*graphnode.GraphNode) { deleted = nodes },
		Nodes:    []*graphnode.GraphNode{a, b, c},
	})
	ctx := coretest.Bind(editor)
	ctx.Deliver(&editor.Base, rasm.NewEvent(&editor.Base, rasm.EvChange, nil, NodeEventDelete, 0))
	require.Equal(t, []*graphnode.GraphNode{a, c}, deleted)
	require.Equal(t, []*graphnode.GraphNode{a, b, c}, Nodes(editor))
}

func TestNodeLinks(t *testing.T) {
	root := rasm.Init(&column.Column{})
	ctx := coretest.Bind(root)

	a := rasm.Init(&graphnode.GraphNode{Label: text.Text{String: "N"}})
	b := rasm.Init(&graphnode.GraphNode{Label: text.Text{String: "N"}})
	editor := rasm.Init(
		&NodeEditor{Links: []NodeLink{{From: a, Out: 0, To: b, In: 0}}, Nodes: []*graphnode.GraphNode{a, b}},
	)
	root.Add(editor)

	c := rasm.Init(&graphnode.GraphNode{Label: text.Text{String: "N"}})
	Insert(editor, 1, c)
	require.Equal(t, []*graphnode.GraphNode{a, c, b}, Nodes(editor))
	require.Len(t, NodeLinks(editor), 1, "the link survives the insert")

	d := rasm.Init(&graphnode.GraphNode{Label: text.Text{String: "N"}})

	require.True(t, Replace(editor, c, d))
	require.Equal(t, []*graphnode.GraphNode{a, d, b}, Nodes(editor))
	require.Len(t, NodeLinks(editor), 1)
	require.True(t, Replace(editor, a, c))
	require.True(t, Replace(editor, b, a))

	links := NodeLinks(editor)
	require.Len(t, links, 1)
	require.Same(t, c, links[0].From)
	require.Same(t, a, links[0].To)

	Clear(editor)
	require.Empty(t, Nodes(editor))
	require.Empty(t, NodeLinks(editor))

	_ = ctx
}

func TestInsert(t *testing.T) {
	node := managedNode(t)
	source := node.Parent()
	editor := rasm.Init(&NodeEditor{})

	require.Nil(t, Insert(editor, 0, node))
	require.Zero(t, editor.ChildCount())
	require.Same(t, source, node.Parent())
}

func TestReplace(t *testing.T) {
	t.Run("a managed replacement leaves the original and links intact", func(t *testing.T) {
		node := managedNode(t)
		source := node.Parent()
		a, b := &graphnode.GraphNode{Label: text.Text{String: "A"}}, &graphnode.GraphNode{Label: text.Text{String: "B"}}
		editor := &NodeEditor{Nodes: []*graphnode.GraphNode{a, b}, Links: []NodeLink{{From: a, To: b}}}
		s := coretest.New(editor, 480, 320)

		defer s.Close()

		s.Frame()

		links := NodeLinks(editor)
		require.Len(t, links, 1)
		require.False(t, Replace(editor, a, node))
		require.Same(t, source, node.Parent())
		require.Same(t, a, editor.Child(0))
		require.Equal(t, links, NodeLinks(editor))
	})

	t.Run("replacing an unrelated node does not notify link removal", func(t *testing.T) {
		a, b := &graphnode.GraphNode{Label: text.Text{String: "A"}}, &graphnode.GraphNode{Label: text.Text{String: "B"}}
		old := &graphnode.GraphNode{Label: text.Text{String: "Old"}}
		changes := 0
		editor := &NodeEditor{
			Nodes:   []*graphnode.GraphNode{a, old, b},
			Links:   []NodeLink{{From: a, To: b}},
			OnLinks: func([]NodeLink) { changes++ },
		}
		s := coretest.New(editor, 480, 320)

		defer s.Close()

		s.Frame()
		require.True(t, Replace(editor, old, &graphnode.GraphNode{Label: text.Text{String: "New"}}))
		require.Zero(t, changes)
		require.Same(t, b, NodeLinks(editor)[0].To)
	})

	t.Run("NodeEditorReplaceWithNewBeforeOld", func(t *testing.T) {
		a := rasm.Init(&graphnode.GraphNode{Label: text.Text{String: "A"}})
		b := rasm.Init(&graphnode.GraphNode{Label: text.Text{String: "B"}})
		c := rasm.Init(&graphnode.GraphNode{Label: text.Text{String: "C"}})
		editor := rasm.Init(&NodeEditor{Nodes: []*graphnode.GraphNode{a}})
		AddNode(editor, b)
		AddNode(editor, c) // [a b c]
		require.True(t, Replace(editor, c, b))
		require.Equal(t, []*graphnode.GraphNode{a, b}, Nodes(editor),
			"replacing with an earlier child keeps its slot")
	})

	t.Run("NodeEditorReplaceNewBeforeOld", func(t *testing.T) {
		a := rasm.Init(&graphnode.GraphNode{Label: text.Text{String: "A"}})
		b := rasm.Init(&graphnode.GraphNode{Label: text.Text{String: "B"}})
		c := rasm.Init(&graphnode.GraphNode{Label: text.Text{String: "C"}})
		d := rasm.Init(&graphnode.GraphNode{Label: text.Text{String: "D"}})
		editor := rasm.Init(&NodeEditor{Nodes: []*graphnode.GraphNode{a, b, c, d}})
		require.True(t, Replace(editor, b, a))
		require.Equal(t, []*graphnode.GraphNode{a, c, d}, Nodes(editor),
			"new leaves its old place before the slot is counted")
	})
}

func TestClear(t *testing.T) {
	out := Output[int]("N")
	out.Set(1)

	src := rasm.Init(&graphnode.GraphNode{Label: text.Text{String: "Source"}, Outputs: []graphnode.Socket{out.Socket}})

	var editor *NodeEditor

	dest := rasm.Init(&graphnode.GraphNode{
		Label:    text.Text{String: "Sink"},
		Location: [2]float64{250, 0},
		Inputs: []graphnode.Socket{Input("N", func(v int) {
			if v == 0 {
				Clear(editor)
			}
		})},
	})

	editor = rasm.Init(&NodeEditor{Links: []NodeLink{{To: dest}}, Nodes: []*graphnode.GraphNode{src, dest}})

	ctx := rasm.NewContext(editor)
	t.Cleanup(ctx.Free)

	r := gpu.NewRaster(600, 400)

	_, drawErr := ctx.Render(r, 600, 400, true)
	require.NoError(t, drawErr)

	x, y, _ := graphnode.SocketPos(editor, dest, true, 0)
	ctx.Press(int(x), int(y), 0)
	require.Zero(t, editor.ChildCount())

	_, drawErr = ctx.Render(r, 600, 400, true)
	require.NoError(t, drawErr)
	ctx.Release(10, 10, 0)
}

func TestNodeEditor_ReplaceLinks(t *testing.T) {
	ctx, editor := nodeRig(t, 700, 500)
	a := nodeAdd(t, editor, "A", 20, 20, []string{"o|Out|float"})
	b := nodeAdd(t, editor, "B", 300, 20, []string{"i|In|float"})
	c := nodeAdd(t, editor, "C", 300, 200, []string{"i|In|float"})

	_ = c

	var events []rasm.ChangeEvent

	ctx.Tap = func(e rasm.Event) {
		if c, ok := e.(rasm.ChangeEvent); ok {
			events = append(events, c)
		}
	}

	editor.ReplaceLinks([]NodeLink{{From: a, To: b}})

	links := linksGet(editor)
	require.Len(t, links, 1)
	require.Equal(t, indexedLink{0, 0, 1, 0}, links[0])
	require.Equal(t, []string{"0 0 1 0"}, editor.Items)
	require.Equal(t, NodeEventLinks, int(events[len(events)-1].A))
	require.InDelta(t, float64(1), events[len(events)-1].B, 0)

	l, ok := inputLinked(editor, 1, 0)
	require.True(t, ok)
	require.Equal(t, indexedLink{0, 0, 1, 0}, l)

	// an input takes one link: the old one is replaced.
	require.NotNil(t, a)
	addLink(editor, 2, 0, 1, 0)

	links = linksGet(editor)
	require.Equal(t, []indexedLink{{2, 0, 1, 0}}, links)

	// Ignore links to missing nodes.
	count := len(events)

	editor.SetItems([]string{"2 0 1 0", "9 0 1 0", "0 0 8 0", "bad"})
	require.Len(t, events, count)
	require.Equal(t, []string{"2 0 1 0"}, editor.Items)
	require.Len(t, linksGet(editor), 1)

	removeInputLink(editor, 1, 0)
	require.Empty(t, linksGet(editor))
	require.Equal(t, NodeEventLinks, int(events[len(events)-1].A))
	require.InDelta(t, float64(0), events[len(events)-1].B, 0)
}

func TestRemoveNode(t *testing.T) {
	build := func(t *testing.T) (*NodeEditor, []*graphnode.GraphNode) {
		t.Helper()

		_, editor := nodeRig(t, 700, 500)

		nodes := make([]*graphnode.GraphNode, 0, 4)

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
			RemoveNode(editor, nodes[tt.remove])
			require.Equal(t, 3, editor.ChildCount())
			require.Equal(t, tt.want, linksGet(editor))

			for _, l := range linksGet(editor) {
				require.Less(t, l.From, editor.ChildCount())
				require.Less(t, l.To, editor.ChildCount())
			}
		})
	}

	t.Run("surviving links keep their nodes", func(t *testing.T) {
		editor, nodes := build(t)
		RemoveNode(editor, nodes[0])

		l := linksGet(editor)[0]
		require.Same(t, nodes[1], editor.node(l.From))
		require.Same(t, nodes[2], editor.node(l.To))
	})
}

func TestNodeEditor_ViewAll(t *testing.T) {
	t.Run("root viewport", func(t *testing.T) {
		ctx, editor := nodeRig(t, 256, 192)
		defer ctx.Free()

		node := nodeAdd(t, editor, "Value", 0, 0, []string{
			"o|One|float", "o|Two|float", "o|Three|float",
		})

		ctx.Layout()

		require.LessOrEqual(t, editor.Y+editor.H, 192)
		require.InDelta(t, 1, editor.Zoom(), 0)

		x, y, w, h := graphnode.ScreenRect(editor, node)
		require.InDelta(t, editor.LayoutRect.Xmin+editor.LayoutRect.W()/2, x+w/2, 0.01)
		require.InDelta(t, editor.LayoutRect.Ymin+editor.LayoutRect.H()/2, y+h/2, 0.01)
		require.GreaterOrEqual(t, x, float32(0))
		require.GreaterOrEqual(t, y, float32(0))
		require.LessOrEqual(t, x+w, float32(256))
		require.LessOrEqual(t, y+h, float32(192))
	})

	t.Run("explicit root height", func(t *testing.T) {
		ctx, editor := nodeRig(t, 256, 192)
		defer ctx.Free()

		editor.HeightUnits = 20

		ctx.Layout()
		require.InDelta(t, 20*ctx.RD.LayoutUnit(), editor.LayoutRect.H(), 0.01)
	})

	t.Run("NodeEditorViewAll", func(t *testing.T) {
		ctx, editor := nodeRig(t, 400, 300)
		nodeAdd(t, editor, "A", 0, 0, []string{"o|Out|float"})
		nodeAdd(t, editor, "B", 1000, 600, []string{"o|Out|float"})
		nodeLayout(t, ctx, editor, 0, 0, 1)

		editor.ViewAll()

		z := editor.Zoom()
		require.GreaterOrEqual(t, z, 0.09)
		require.LessOrEqual(t, z, 1.0)

		for _, kid := range editor.nodes {
			x, y, w, h := graphnode.ScreenRect(editor, kid)
			require.GreaterOrEqual(t, x, float32(editor.X))
			require.GreaterOrEqual(t, y, float32(editor.Y))
			require.LessOrEqual(t, x+w, float32(editor.X+editor.W)+1)
			require.LessOrEqual(t, y+h, float32(editor.Y+editor.H)+1)
		}

		// An empty editor centers at zoom 1.
		ctx2, editor2 := nodeRig(t, 400, 300)
		nodeLayout(t, ctx2, editor2, 0, 0, 1)
		editor2.ViewAll()
		require.InDelta(t, float64(1), editor2.Zoom(), 0)

		x, y := editor2.Pan()
		require.InDelta(t, editor2.LayoutRect.W()/2, x, 0)
		require.InDelta(t, editor2.LayoutRect.H()/2, y, 0)
	})

	t.Run("NodeEditorViewAllInvalidates", func(t *testing.T) {
		ctx, editor := nodeRig(t, 400, 300)

		ctx.LayoutDirty = true
		ctx.Layout() // the editor needs its rect before damage can land

		ctx.FullDirty = false
		ctx.Dirty = ctx.Dirty[:0]

		editor.ViewAll()
		require.NotEmpty(t, ctx.Dirty, "view_all repaints the editor")
	})
}

func TestNodeEditor_Pan(t *testing.T) {
	ctx, editor := nodeRig(t, 700, 500)
	n := nodeAdd(t, editor, "Math", 20, 20, nil)
	check := rasm.Init(&checkbox.Checkbox{})
	require.True(t, n.Add(check))
	nodeLayout(t, ctx, editor, 40, 30, 1)

	r := gpu.NewRaster(700, 500)
	_, drawErr := ctx.Render(r, 700, 500, true)
	require.NoError(t, drawErr)

	x, y := check.X+10, check.Y+10
	require.Equal(t, 1, ctx.Button(x, y, 2, false, 0))
	ctx.Motion(x+40, y+25, input.Button2)
	ctx.Button(x+40, y+25, 2, true, 0)

	_, drawErr = ctx.Render(r, 700, 500, false)
	require.NoError(t, drawErr)
	require.Equal(t, x+40, check.X+10)
	require.Equal(t, y+25, check.Y+10)
	require.Zero(t, check.Value)
}

func TestNodeEditor_Zoom(t *testing.T) {
	ctx, editor := nodeRig(t, 700, 500)
	n := nodeAdd(t, editor, "Preview", 20, 20, nil)
	body := rasm.Init(&column.Column{})
	body.Add(rasm.Init(&button.Button{}))
	body.Add(rasm.Init(&checkbox.Checkbox{}))

	field := rasm.Init(&textfield.TextField{})
	body.Add(field)
	n.Add(body)
	nodeLayout(t, ctx, editor, 30, 30, .5)

	_, drawErr := ctx.Render(gpu.NewRaster(700, 500), 700, 500, true)
	require.NoError(t, drawErr)
	require.LessOrEqual(t, field.Y+field.H, body.Y+body.H)
	require.InDelta(t, float32(.5), rasm.RendererOf(field.BaseWidget()).Scale(), 0)
	require.InDelta(t, float32(1), rasm.RendererOf(editor).Scale(), 0)
}

func TestNodeEditor_SetZoom(t *testing.T) {
	for _, hide := range []string{"collapse", "zoom"} {
		t.Run(hide, func(t *testing.T) {
			ctx, editor := nodeRig(t, 700, 500)
			n := nodeAdd(t, editor, "Name", 20, 20, nil)
			field := rasm.Init(&textfield.TextField{})
			n.Add(field)
			nodeLayout(t, ctx, editor, 30, 30, 1)

			r := gpu.NewRaster(700, 500)
			_, drawErr := ctx.Render(r, 700, 500, true)
			require.NoError(t, drawErr)
			clickWidget(t, ctx, field)

			require.Same(t, field.BaseWidget(), ctx.Focus)
			ctx.Key("x", "x", 0)

			if hide == "zoom" {
				editor.SetZoom(.25)
			} else {
				n.SetCollapsed(true)
			}

			_, drawErr = ctx.Render(r, 700, 500, false)
			require.NoError(t, drawErr)
			require.Nil(t, ctx.Focus)
			require.Equal(t, "x", field.Text)
			require.False(t, field.Visible())
			n.SetCollapsed(false)
			editor.SetZoom(1)

			_, drawErr = ctx.Render(r, 700, 500, false)
			require.NoError(t, drawErr)

			clickWidget(t, ctx, field)
		})
	}
}

func TestOutput(t *testing.T) {
	t.Run("SocketPropagation", func(t *testing.T) {
		a, b := Output[int]("A"), Output[int]("B")
		a.Set(2)
		b.Set(7)

		var values []int

		input := Input("N", func(v int) { values = append(values, v) }, -1)
		source := rasm.Init(
			&graphnode.GraphNode{Label: text.Text{String: "Source"}, Outputs: []graphnode.Socket{a.Socket, b.Socket}},
		)
		dest := rasm.Init(
			&graphnode.GraphNode{Label: text.Text{String: "Destination"}, Inputs: []graphnode.Socket{input}},
		)
		link := NodeLink{From: source, To: dest}
		editor := rasm.Init(&NodeEditor{Links: []NodeLink{link}, Nodes: []*graphnode.GraphNode{source, dest}})

		require.Equal(t, []int{2}, values)
		a.Set(3)
		Insert(editor, 0, rasm.Init(&graphnode.GraphNode{Label: text.Text{String: "Other"}}))

		link.Out = 1
		SetNodeEditorLinks(editor, []NodeLink{link})
		a.Set(4)
		b.Set(8)
		require.Equal(t, []int{2, 3, 7, 8}, values)

		RemoveNode(editor, source)
		b.Set(9)
		require.Equal(t, []int{2, 3, 7, 8, -1}, values)
	})

	t.Run("SocketGesture", func(t *testing.T) {
		out := Output[float64]("Factor")
		out.Set(.75)

		var values []float64

		source := rasm.Init(
			&graphnode.GraphNode{Label: text.Text{String: "Noise"}, Outputs: []graphnode.Socket{out.Socket}},
		)
		dest := rasm.Init(&graphnode.GraphNode{
			Label:    text.Text{String: "Preview"},
			Inputs:   []graphnode.Socket{Input("Factor", func(v float64) { values = append(values, v) })},
			Location: [2]float64{250, 0},
		})
		editor := rasm.Init(&NodeEditor{Nodes: []*graphnode.GraphNode{source, dest}})
		ctx := rasm.NewContext(editor)
		t.Cleanup(ctx.Free)

		_, drawErr := ctx.Render(gpu.NewRaster(600, 400), 600, 400, true)

		require.NoError(t, drawErr)

		x, y, _ := graphnode.SocketPos(editor, source, false, 0)
		u, v, _ := graphnode.SocketPos(editor, dest, true, 0)

		ctx.Press(int(x), int(y), 0)
		ctx.Motion(int(u), int(v), 0)
		ctx.Release(int(u), int(v), 0)
		require.Equal(t, []float64{.75}, values)

		ctx.Press(int(u), int(v), 0)
		ctx.Motion(10, 10, 0)
		ctx.Release(10, 10, 0)
		out.Set(1)
		require.Equal(t, []float64{.75, 0}, values)
	})

	t.Run("SocketRemovalCallbacks", func(t *testing.T) {
		a, b := Output[int]("A"), Output[int]("B")
		a.Set(1)
		b.Set(2)

		src := rasm.Init(
			&graphnode.GraphNode{Label: text.Text{String: "Source"}, Outputs: []graphnode.Socket{a.Socket}},
		)

		other := rasm.Init(
			&graphnode.GraphNode{Label: text.Text{String: "Other"}, Outputs: []graphnode.Socket{b.Socket}},
		)

		var (
			editor *NodeEditor
			dest   *graphnode.GraphNode
			values []int
		)

		dest = rasm.Init(&graphnode.GraphNode{
			Label: text.Text{String: "Sink"},
			Inputs: []graphnode.Socket{Input("N", func(v int) {
				values = append(values, v)
				if v == 0 {
					SetNodeEditorLinks(editor, []NodeLink{{From: other, To: dest}})
				}
			})},
		})
		editor = rasm.Init(
			&NodeEditor{Links: []NodeLink{{From: src, To: dest}}, Nodes: []*graphnode.GraphNode{src, other, dest}},
		)
		RemoveNode(editor, src)

		require.Equal(t, []int{1, 0, 2}, values)
		require.Len(t, NodeLinks(editor), 1)
		require.Same(t, other, NodeLinks(editor)[0].From)
	})

	t.Run("UnnamedOutputSharesBodyRow", func(t *testing.T) {
		ctx, editor := nodeRig(t, 400, 250)
		t.Cleanup(ctx.Free)

		n := nodeAdd(t, editor, "Value", 20, 20, []string{"o||float"})
		field := rasm.Init(&textfield.TextField{})
		n.Add(field)
		nodeLayout(t, ctx, editor, 30, 30, 1.16)

		_, drawErr := ctx.Render(gpu.NewRaster(400, 250), 400, 250, true)
		require.NoError(t, drawErr)

		_, y, ok := graphnode.SocketPos(editor, n, false, 0)

		require.True(t, ok)
		require.InDelta(t, y, float64(field.Y)+float64(field.H)/2, 1)
		require.Equal(t, 32, field.H)
		require.InDelta(t, n.GraphHeight()*1.16, n.H, 1)
	})
}

func TestSocketType(t *testing.T) {
	t.Run("VisualTypeIsIndependentOfLinkType", func(t *testing.T) {
		type gain float64

		require.Equal(t, "float", Output[float64]("Value").Type)
		require.Equal(t, "float", Output[float32]("Factor").Type)
		require.Equal(t, "int", Output[int64]("Count").Type)
		require.Equal(t, "bool", Output[bool]("Enabled").Type)

		out := Output[gain]("Gain")
		require.Empty(t, out.Type)

		out.Type = "float"

		var got gain

		src := rasm.Init(
			&graphnode.GraphNode{Label: text.Text{String: "Source"}, Outputs: []graphnode.Socket{out.Socket}},
		)
		dst := rasm.Init(&graphnode.GraphNode{
			Label: text.Text{String: "Sink"},
			Inputs: []graphnode.Socket{
				Input("Gain", func(v gain) { got = v }),
				Input("Float", func(float64) { t.Fatal("different Go types must not link") }),
			},
		})
		editor := rasm.Init(
			&NodeEditor{Links: []NodeLink{{To: dst}, {To: dst, In: 1}}, Nodes: []*graphnode.GraphNode{src, dst}},
		)

		defer editor.Free()

		require.Len(t, NodeLinks(editor), 1)
		out.Set(0.5)
		require.InDelta(t, 0.5, float64(got), 0)
	})

	out := Output[[]int]("Samples")
	out.Set([]int{4})

	var got []int

	collect := func(v []int) {
		if v != nil {
			got = append(got, v...)
		}
	}
	source := rasm.Init(
		&graphnode.GraphNode{Label: text.Text{String: "Source"}, Outputs: []graphnode.Socket{out.Socket}},
	)
	dest := rasm.Init(&graphnode.GraphNode{
		Label: text.Text{String: "Sink"},
		Inputs: []graphnode.Socket{
			Input("A", collect), Input("B", collect), Input("Wrong", func(string) { t.Fatal("unexpected input") }),
		},
	})
	editor := rasm.Init(&NodeEditor{
		Links: []NodeLink{{To: dest}, {To: dest, In: 1}, {To: dest, In: 2}},
		Nodes: []*graphnode.GraphNode{source, dest},
	})
	require.Len(t, NodeLinks(editor), 2)

	out.Set([]int{8})
	editor.Free()
	out.Set([]int{12})
	require.Equal(t, []int{4, 4, 8, 8}, got)
}

func TestInput(t *testing.T) {
	t.Run("SocketRewireInCallback", func(t *testing.T) {
		out := Output[int]("N")
		src := rasm.Init(
			&graphnode.GraphNode{Label: text.Text{String: "Source"}, Outputs: []graphnode.Socket{out.Socket}},
		)

		var (
			received []int
			editor   *NodeEditor
		)

		dest := rasm.Init(&graphnode.GraphNode{
			Label: text.Text{String: "Sink"},
			Inputs: []graphnode.Socket{
				Input("A", func(v int) {
					if v == 1 {
						SetNodeEditorLinks(editor, nil)
					}
				}),
				Input("B", func(v int) { received = append(received, v) }),
			},
		})

		editor = rasm.Init(&NodeEditor{Nodes: []*graphnode.GraphNode{src, dest}})

		out.Set(1)
		SetNodeEditorLinks(editor, []NodeLink{{To: dest}, {To: dest, In: 1}})
		out.Set(2)

		require.Empty(t, NodeLinks(editor))
		require.NotContains(t, received, 2)
	})

	t.Run("SocketBulkDisconnect", func(t *testing.T) {
		out := Output[int]("N")
		out.Set(1)

		src := rasm.Init(
			&graphnode.GraphNode{Label: text.Text{String: "Source"}, Outputs: []graphnode.Socket{out.Socket}},
		)

		var received []int

		receive := func(v int) {
			received = append(received, v)
			if v == 0 {
				out.Set(2)
			}
		}
		dest := rasm.Init(
			&graphnode.GraphNode{
				Label:  text.Text{String: "Sink"},
				Inputs: []graphnode.Socket{Input("A", receive), Input("B", receive)},
			},
		)
		editor := rasm.Init(&NodeEditor{
			Links: []NodeLink{{To: dest}, {To: dest, In: 1}},
			Nodes: []*graphnode.GraphNode{src, dest},
		})
		SetNodeEditorLinks(editor, nil)
		require.Equal(t, []int{1, 1, 0, 0}, received)
	})
}

func nodeRig(t *testing.T, w, h int) (*rasm.Context, *NodeEditor) {
	t.Helper()

	editor := rasm.Init(&NodeEditor{})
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

	node := rasm.Init(&graphnode.GraphNode{})
	require.NotNil(t, node)

	node.Label.String = label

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

func nodeCenter(editor *NodeEditor, n *graphnode.GraphNode) (centerX, centerY int) {
	x, y, w, _ := graphnode.ScreenRect(editor, n)

	return int(x + w/2), int(y + 45)
}

func nodePx(r *gpu.Raster, x, y int) uint32 {
	return pxAt(r, x, y)
}

func nodeRGBA(c color.NRGBA) uint32 {
	return uint32(c.R)<<16 | uint32(c.G)<<8 | uint32(c.B)
}

func nodeNear(a uint32, c color.NRGBA, d int) bool {
	ar, ag, ab := int((a>>16)&255), int((a>>8)&255), int(a&255)
	for _, v := range [][3]int{{ar, int(c.R), d}, {ag, int(c.G), d}, {ab, int(c.B), d}} {
		if v[0]-v[1] > v[2] || v[1]-v[0] > v[2] {
			return false
		}
	}

	return true
}

func clickWidget(t *testing.T, ctx *rasm.Context, w rasm.Widget) {
	t.Helper()

	child := w.BaseWidget()
	x, y := child.X+child.W/2, child.Y+child.H/2
	require.Same(t, child, rasm.Hit(ctx.Root(), x, y))
	ctx.Press(x, y, 0)
	ctx.Release(x, y, 0)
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

	// Ctrl quantizes the float to 0.1.
	ctx.Press(ax, ay, 0)
	ctx.Motion(ax+17, ay, input.Ctrl)
	ctx.Release(ax+17, ay, input.Ctrl)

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
	lx0, ly0, ok := graphnode.SocketPos(editor, a, false, 0)
	require.True(t, ok)

	lx1, ly1, ok := graphnode.SocketPos(editor, b, true, 0)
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

func managedNode(t *testing.T) *graphnode.GraphNode {
	t.Helper()

	owner := &struct {
		rasm.Base

		nodes rasm.ChildList
	}{}
	rasm.InitBase(owner, &owner.nodes)

	node := &graphnode.GraphNode{Label: text.Text{String: "Managed"}}
	require.True(t, owner.nodes.Add(node))

	return node
}
