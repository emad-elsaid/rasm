// SPDX-License-Identifier: GPL-3.0-or-later

package nodeedit

import (
	"testing"

	"github.com/emad-elsaid/bui-go/gpu"
	"github.com/emad-elsaid/bui-go/kit"
	"github.com/stretchr/testify/require"
)

func TestSocketPropagation(t *testing.T) {
	a, b := Output[int]("A"), Output[int]("B")
	a.Set(2)
	b.Set(7)
	var values []int
	input := Input("N", func(v int) { values = append(values, v) }, -1)
	source := NewGraphNodeWith("Source", GraphNodeOpts{Outputs: []Socket{a.Socket, b.Socket}})
	dest := NewGraphNodeWith("Destination", GraphNodeOpts{Inputs: []Socket{input}})
	link := NodeLink{From: source, To: dest}
	editor := NewNodeEditorWith([]*GraphNode{source, dest}, NodeEditorOpts{Links: []NodeLink{link}})
	require.Equal(t, []int{2}, values)
	a.Set(3)
	NodeEditorInsert(editor, 0, NewGraphNodeWith("Other", GraphNodeOpts{}))
	link.Out = 1
	SetNodeEditorLinks(editor, []NodeLink{link})
	a.Set(4)
	b.Set(8)
	require.Equal(t, []int{2, 3, 7, 8}, values)
	NodeEditorRemoveNode(editor, source)
	b.Set(9)
	require.Equal(t, []int{2, 3, 7, 8, -1}, values)
}

func TestSocketGesture(t *testing.T) {
	out := Output[float64]("Factor")
	out.Set(.75)
	var values []float64
	source := NewGraphNodeWith("Noise", GraphNodeOpts{Outputs: []Socket{out.Socket}})
	dest := NewGraphNodeWith("Preview", GraphNodeOpts{
		Inputs:   []Socket{Input("Factor", func(v float64) { values = append(values, v) })},
		Location: [2]float64{250, 0},
	})
	editor := NewNodeEditorWith([]*GraphNode{source, dest}, NodeEditorOpts{})
	ctx := kit.NewContext(editor)
	t.Cleanup(ctx.Free)
	ctx.Render(gpu.NewRaster(600, 400), 600, 400, true)
	x, y, _ := GraphNodeSocketPos(editor, source, false, 0)
	u, v, _ := GraphNodeSocketPos(editor, dest, true, 0)
	ctx.Press(int(x), int(y), 0)
	ctx.Motion(int(u), int(v), 0)
	ctx.Release(int(u), int(v), 0)
	require.Equal(t, []float64{.75}, values)
	ctx.Press(int(u), int(v), 0)
	ctx.Motion(10, 10, 0)
	ctx.Release(10, 10, 0)
	out.Set(1)
	require.Equal(t, []float64{.75, 0}, values)
}

func TestSocketTypesAndFanout(t *testing.T) {
	out := Output[[]int]("Samples")
	out.Set([]int{4})
	var got []int
	collect := func(v []int) {
		if v != nil {
			got = append(got, v...)
		}
	}
	source := NewGraphNodeWith("Source", GraphNodeOpts{Outputs: []Socket{out.Socket}})
	dest := NewGraphNodeWith("Sink", GraphNodeOpts{Inputs: []Socket{
		Input("A", collect), Input("B", collect), Input("Wrong", func(string) { t.Fatal("unexpected input") }),
	}})
	editor := NewNodeEditorWith([]*GraphNode{source, dest}, NodeEditorOpts{
		Links: []NodeLink{{To: dest}, {To: dest, In: 1}, {To: dest, In: 2}},
	})
	require.Len(t, NodeEditorNodeLinks(editor), 2)
	out.Set([]int{8})
	editor.Free()
	out.Set([]int{12})
	require.Equal(t, []int{4, 4, 8, 8}, got)
}

func TestSocketRewireInCallback(t *testing.T) {
	out := Output[int]("N")
	src := NewGraphNodeWith("Source", GraphNodeOpts{Outputs: []Socket{out.Socket}})
	var received []int
	var editor *NodeEditor
	dest := NewGraphNodeWith("Sink", GraphNodeOpts{Inputs: []Socket{
		Input("A", func(v int) {
			if v == 1 {
				SetNodeEditorLinks(editor, nil)
			}
		}),
		Input("B", func(v int) { received = append(received, v) }),
	}})
	editor = NewNodeEditorWith([]*GraphNode{src, dest}, NodeEditorOpts{})
	out.Set(1)
	SetNodeEditorLinks(editor, []NodeLink{{To: dest}, {To: dest, In: 1}})
	out.Set(2)
	require.Empty(t, NodeEditorNodeLinks(editor))
	require.NotContains(t, received, 2)
}

func TestSocketRemovalCallbacks(t *testing.T) {
	a, b := Output[int]("A"), Output[int]("B")
	a.Set(1)
	b.Set(2)
	src := NewGraphNodeWith("Source", GraphNodeOpts{Outputs: []Socket{a.Socket}})
	other := NewGraphNodeWith("Other", GraphNodeOpts{Outputs: []Socket{b.Socket}})
	var editor *NodeEditor
	var dest *GraphNode
	var values []int
	dest = NewGraphNodeWith("Sink", GraphNodeOpts{Inputs: []Socket{Input("N", func(v int) {
		values = append(values, v)
		if v == 0 {
			SetNodeEditorLinks(editor, []NodeLink{{From: other, To: dest}})
		}
	})}})
	editor = NewNodeEditorWith([]*GraphNode{src, other, dest}, NodeEditorOpts{Links: []NodeLink{{From: src, To: dest}}})
	NodeEditorRemoveNode(editor, src)
	require.Equal(t, []int{1, 0, 2}, values)
	require.Len(t, NodeEditorNodeLinks(editor), 1)
	require.Same(t, other, NodeEditorNodeLinks(editor)[0].From)
}

func TestSocketBulkDisconnect(t *testing.T) {
	out := Output[int]("N")
	out.Set(1)
	src := NewGraphNodeWith("Source", GraphNodeOpts{Outputs: []Socket{out.Socket}})
	var received []int
	receive := func(v int) {
		received = append(received, v)
		if v == 0 {
			out.Set(2)
		}
	}
	dest := NewGraphNodeWith("Sink", GraphNodeOpts{Inputs: []Socket{Input("A", receive), Input("B", receive)}})
	editor := NewNodeEditorWith(
		[]*GraphNode{src, dest},
		NodeEditorOpts{Links: []NodeLink{{To: dest}, {To: dest, In: 1}}},
	)
	SetNodeEditorLinks(editor, nil)
	require.Equal(t, []int{1, 1, 0, 0}, received)
}

func TestSocketClearWhileDragging(t *testing.T) {
	out := Output[int]("N")
	out.Set(1)
	src := NewGraphNodeWith("Source", GraphNodeOpts{Outputs: []Socket{out.Socket}})
	var editor *NodeEditor
	dest := NewGraphNodeWith(
		"Sink",
		GraphNodeOpts{Location: [2]float64{250, 0}, Inputs: []Socket{Input("N", func(v int) {
			if v == 0 {
				NodeEditorClear(editor)
			}
		})}},
	)
	editor = NewNodeEditorWith([]*GraphNode{src, dest}, NodeEditorOpts{Links: []NodeLink{{To: dest}}})
	ctx := kit.NewContext(editor)
	t.Cleanup(ctx.Free)
	r := gpu.NewRaster(600, 400)
	ctx.Render(r, 600, 400, true)
	x, y, _ := GraphNodeSocketPos(editor, dest, true, 0)
	ctx.Press(int(x), int(y), 0)
	require.Empty(t, editor.Kids)
	ctx.Render(r, 600, 400, true)
	ctx.Release(10, 10, 0)
}
