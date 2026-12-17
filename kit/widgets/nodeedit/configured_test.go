// SPDX-License-Identifier: GPL-3.0-or-later
package nodeedit

import (
	"testing"

	"github.com/emad-elsaid/bui-go/kit/coretest"

	"github.com/emad-elsaid/bui-go/kit"
	"github.com/stretchr/testify/require"
)

func TestGraphNodeAndNodeEditor(t *testing.T) {
	root := kit.NewColumn()
	ctx := coretest.Bind(root)
	a := NewGraphNodeWith("Value", GraphNodeOpts{
		Outputs:  []Socket{{Name: "Value", Type: "float"}},
		Location: [2]float64{-200, 0},
		Kind:     "input",
	})
	v := 0.5
	b := NewGraphNodeWith("Math", GraphNodeOpts{
		Inputs:  []Socket{{Name: "Value", Type: "float", Value: &v}},
		Outputs: []Socket{{Name: "Value", Type: "float"}},
		Kind:    "converter",
		Body:    kit.NewColumn(),
	})
	checkGraphNodes(t, a, b)

	checkGraphEvents(t, ctx, b)

	links := []NodeLink{{From: a, Out: 0, To: b, In: 0}}
	linked := false
	editor := NewNodeEditorWith([]*GraphNode{a, nil, b}, NodeEditorOpts{
		Links:   links,
		OnLinks: func(l []NodeLink) { linked = len(l) == 1 },
	})
	root.Add(editor)
	require.Equal(t, "nodeeditor", editor.Type())
	require.Len(t, editor.Kids, 2)
	got := NodeEditorNodeLinks(editor)
	require.Len(t, got, 1)
	require.Same(t, a, got[0].From)
	require.Same(t, b, got[0].To)
	require.Equal(t, 0, got[0].Out)
	require.Equal(t, 0, got[0].In)

	SetNodeEditorLinks(editor, []NodeLink{{From: (*GraphNode)(nil), To: (*GraphNode)(nil), ToIndex: 1}})
	require.Equal(t, got, NodeEditorNodeLinks(editor))

	require.False(t, linked)
	editor.ReplaceLinks(links)
	require.True(t, linked)

	a.SetSelected(true)
	ctx.Deliver(editor.BaseWidget(), kit.NewEvent(editor.BaseWidget(), kit.EvChange, nil, NodeEventDelete, 0))
	require.Equal(t, []*GraphNode{b}, NodeEditorNodes(editor))
	require.Empty(t, NodeEditorNodeLinks(editor), "a deleted node takes its links with it")

	SetNodeEditorLinks(editor, nil)
	require.Empty(t, NodeEditorNodeLinks(editor))
	require.Len(t, NodeEditorNodes(editor), 1)
	NodeEditorAddNode(editor, a)
	require.Len(t, NodeEditorNodes(editor), 2)
	NodeEditorRemoveNode(editor, b)
	require.Equal(t, []*GraphNode{a}, NodeEditorNodes(editor))
	NodeEditorRemoveNode(editor, nil)
	require.Equal(t, 1.0, editor.Zoom())
	editor.SetZoom(2)
	require.InDelta(t, 2, editor.Zoom(), 1e-6)
	editor.ViewAll()
}

func TestNodeEditorDeleteSelection(t *testing.T) {
	a, b, c := NewGraphNode(), NewGraphNode(), NewGraphNode()
	a.SetSelected(true)
	c.SetSelected(true)
	var deleted []*GraphNode
	editor := NewNodeEditorWith([]*GraphNode{a, b, c}, NodeEditorOpts{
		OnDelete: func(nodes []*GraphNode) { deleted = nodes },
	})
	ctx := coretest.Bind(editor)
	ctx.Deliver(&editor.Base, kit.NewEvent(&editor.Base, kit.EvChange, nil, NodeEventDelete, 0))
	require.Equal(t, []*GraphNode{a, c}, deleted)
	require.Equal(t, []*GraphNode{a, b, c}, NodeEditorNodes(editor))
}

func TestViewSettersAndNodeEditorEdit(t *testing.T) {
	root := kit.NewColumn()
	ctx := coretest.Bind(root)

	a := NewGraphNodeWith("N", GraphNodeOpts{})
	b := NewGraphNodeWith("N", GraphNodeOpts{})
	editor := NewNodeEditorWith([]*GraphNode{a, b}, NodeEditorOpts{
		Links: []NodeLink{{From: a, Out: 0, To: b, In: 0}},
	})
	root.Add(editor)
	c := NewGraphNodeWith("N", GraphNodeOpts{})
	NodeEditorInsert(editor, 1, c)
	require.Equal(t, []*GraphNode{a, c, b}, NodeEditorNodes(editor))
	require.Len(t, NodeEditorNodeLinks(editor), 1, "the link survives the insert")
	d := NewGraphNodeWith("N", GraphNodeOpts{})
	require.True(t, NodeEditorReplace(editor, c, d))
	require.Equal(t, []*GraphNode{a, d, b}, NodeEditorNodes(editor))
	require.Len(t, NodeEditorNodeLinks(editor), 1)
	require.True(t, NodeEditorReplace(editor, a, c))
	require.True(t, NodeEditorReplace(editor, b, a))
	links := NodeEditorNodeLinks(editor)
	require.Len(t, links, 1)
	require.Same(t, c, links[0].From)
	require.Same(t, a, links[0].To)
	NodeEditorClear(editor)
	require.Empty(t, NodeEditorNodes(editor))
	require.Empty(t, NodeEditorNodeLinks(editor))
	_ = ctx
}

func TestNodeEditorReplaceWithNewBeforeOld(t *testing.T) {
	a := NewGraphNodeWith("A", GraphNodeOpts{})
	b := NewGraphNodeWith("B", GraphNodeOpts{})
	c := NewGraphNodeWith("C", GraphNodeOpts{})
	editor := NewNodeEditorWith([]*GraphNode{a}, NodeEditorOpts{})
	NodeEditorAddNode(editor, b)
	NodeEditorAddNode(editor, c) // [a b c]
	require.True(t, NodeEditorReplace(editor, c, b))
	require.Equal(t, []*GraphNode{a, b}, NodeEditorNodes(editor),
		"replacing with an earlier child keeps its slot")
}

func TestNodeEditorReplaceNewBeforeOld(t *testing.T) {
	a := NewGraphNodeWith("A", GraphNodeOpts{})
	b := NewGraphNodeWith("B", GraphNodeOpts{})
	c := NewGraphNodeWith("C", GraphNodeOpts{})
	d := NewGraphNodeWith("D", GraphNodeOpts{})
	editor := NewNodeEditorWith([]*GraphNode{a, b, c, d}, NodeEditorOpts{})
	require.True(t, NodeEditorReplace(editor, b, a))
	require.Equal(t, []*GraphNode{a, c, d}, NodeEditorNodes(editor),
		"new leaves its old place before the slot is counted")
}

func checkGraphNodes(t *testing.T, a, b *GraphNode) {
	t.Helper()
	require.Equal(t, "graphnode", a.Type())
	require.Equal(t, "Value", a.Label)
	posX, _ := a.Pos()
	require.Equal(t, -200.0, posX)
	require.Equal(t, []string{"o|Value|float"}, a.Items)
	require.Equal(t, 1, GraphNodeOutputs(a))
	require.Equal(t, 0, GraphNodeInputs(a))
	require.Equal(t, 1, GraphNodeInputs(b))
	require.Equal(t, 1, GraphNodeOutputs(b))
	require.Equal(t,
		[]string{"o|Value|float", "i|Value|float|0.500"},
		b.Items)
	require.Equal(t, 0.5, GraphNodeInputValue(b, 0))
	require.False(t, a.IsSelected())
	a.SetSelected(true)
	require.True(t, a.IsSelected())
	b.SetCollapsed(true)
	require.True(t, b.Collapsed)
}

func checkGraphEvents(t *testing.T, ctx *kit.Context, b *GraphNode) {
	t.Helper()
	var what string
	var value any
	kit.On(b, kit.Handlers{ChangeArgs: func(_ kit.Widget, kind, payload float64) {
		if int(kind) == NodeEventValue {
			what, value = "value", GraphNodeInputValue(b, int(payload))
		}
	}})
	ctx.Deliver(b.BaseWidget(), kit.NewEvent(b.BaseWidget(), kit.EvChange, nil, NodeEventValue, 0))
	require.Equal(t, "value", what)
	require.Equal(t, 0.5, value)
}
