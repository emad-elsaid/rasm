// Tests for the graph nodes, the node editor and its edits.
//
// SPDX-License-Identifier: GPL-3.0-or-later
package nodes

import (
	"testing"

	"github.com/emad-elsaid/bui-go/ui/core/coretest"

	. "github.com/emad-elsaid/bui-go/ui/core"

	"github.com/emad-elsaid/bui-go/kit"
	"github.com/stretchr/testify/require"
)

func TestGraphNodeAndNodeEditor(t *testing.T) {
	root := Column()
	ctx := coretest.Bind(root)
	a := GraphNode("Value", GraphNodeOpts{
		Outputs:  []Socket{{Name: "Value", Type: "float"}},
		Location: [2]float64{-200, 0},
		Kind:     "input",
	})
	v := 0.5
	b := GraphNode("Math", GraphNodeOpts{
		Inputs:  []Socket{{Name: "Value", Type: "float", Value: &v}},
		Outputs: []Socket{{Name: "Value", Type: "float"}},
		Kind:    "converter",
		Controls: []Control{
			{Kind: "button", Label: "Run"},
			{Kind: "checkbox", Label: "On", Checked: true},
			{Kind: "dropdown", Label: "Mode", Options: []string{"Fast", "Exact"}, Index: 1},
		},
	})
	checkGraphNodes(t, a, b)

	checkGraphEvents(t, ctx, b)

	links := []NodeLink{{From: a, Out: 0, To: b, In: 0}}
	linked := false
	editor := NodeEditor([]*kit.Node{a, b}, NodeEditorOpts{
		Links:   links,
		OnLinks: func(l []NodeLink) { linked = len(l) == 1 },
	})
	root.Add(editor)
	require.Equal(t, "nodeeditor", editor.Type())
	require.Len(t, editor.Kids, 2)
	got := NodeEditorLinks(editor)
	require.Len(t, got, 1)
	require.Same(t, a, got[0].From)
	require.Same(t, b, got[0].To)
	require.Equal(t, 0, got[0].Out)
	require.Equal(t, 0, got[0].In)

	ctx.Deliver(editor, kit.NewEvent(editor, kit.EvChange, nil, NodeEventLinks, 1))
	require.True(t, linked)

	SetGraphNodeSelected(a, true)
	ctx.Deliver(editor, kit.NewEvent(editor, kit.EvChange, nil, NodeEventDelete, 0))
	require.Len(t, editor.Kids, 1)
	require.Same(t, b, editor.Kids[0])
	require.Empty(t, NodeEditorLinks(editor), "a deleted node takes its links with it")

	SetNodeEditorLinks(editor, nil)
	require.Empty(t, NodeEditorLinks(editor))
	require.Len(t, NodeEditorNodes(editor), 1)
	NodeEditorAddNode(editor, a)
	require.Len(t, NodeEditorNodes(editor), 2)
	NodeEditorRemoveNode(editor, b)
	require.Equal(t, []*kit.Node{a}, NodeEditorNodes(editor))
	NodeEditorRemoveNode(editor, nil)
	require.Equal(t, 1.0, NodeEditorZoom(editor))
	SetNodeEditorZoom(editor, 2)
	require.InDelta(t, 2, NodeEditorZoom(editor), 1e-6)
	NodeEditorViewAll(editor)
}

func TestViewSettersAndNodeEditorEdit(t *testing.T) {
	root := Column()
	ctx := coretest.Bind(root)

	a := GraphNode("N", GraphNodeOpts{})
	b := GraphNode("N", GraphNodeOpts{})
	editor := NodeEditor([]*kit.Node{a, b}, NodeEditorOpts{
		Links: []NodeLink{{From: a, Out: 0, To: b, In: 0}},
	})
	root.Add(editor)
	c := GraphNode("N", GraphNodeOpts{})
	NodeEditorInsert(editor, 1, c)
	require.Equal(t, []*kit.Node{a, c, b}, NodeEditorNodes(editor))
	require.Len(t, NodeEditorLinks(editor), 1, "the link survives the insert")
	d := GraphNode("N", GraphNodeOpts{})
	require.True(t, NodeEditorReplace(editor, c, d))
	require.Equal(t, []*kit.Node{a, d, b}, NodeEditorNodes(editor))
	require.Len(t, NodeEditorLinks(editor), 1)
	NodeEditorClear(editor)
	require.Empty(t, NodeEditorNodes(editor))
	require.Empty(t, NodeEditorLinks(editor))
	_ = ctx
}

func TestNodeEditorReplaceWithNewBeforeOld(t *testing.T) {
	a := GraphNode("A", GraphNodeOpts{})
	b := GraphNode("B", GraphNodeOpts{})
	c := GraphNode("C", GraphNodeOpts{})
	editor := NodeEditor([]*kit.Node{a}, NodeEditorOpts{})
	NodeEditorAddNode(editor, b)
	NodeEditorAddNode(editor, c) // [a b c]
	require.True(t, NodeEditorReplace(editor, c, b))
	require.Equal(t, []*kit.Node{a, b}, NodeEditorNodes(editor),
		"replacing with an earlier child keeps its slot")
}

func TestNodeEditorReplaceNewBeforeOld(t *testing.T) {
	a := GraphNode("A", GraphNodeOpts{})
	b := GraphNode("B", GraphNodeOpts{})
	c := GraphNode("C", GraphNodeOpts{})
	d := GraphNode("D", GraphNodeOpts{})
	editor := NodeEditor([]*kit.Node{a, b, c, d}, NodeEditorOpts{})
	require.True(t, NodeEditorReplace(editor, b, a))
	require.Equal(t, []*kit.Node{a, c, d}, NodeEditorNodes(editor),
		"new leaves its old place before the slot is counted")
}

func checkGraphNodes(t *testing.T, a, b *kit.Node) {
	t.Helper()
	require.Equal(t, "graphnode", a.Type())
	require.Equal(t, "Value", a.Label)
	require.Equal(t, -200.0, GraphNodeLocation(a)[0])
	require.Equal(t, []string{"o|Value|float"}, a.Items.V)
	require.Equal(t, 1, GraphNodeOutputs(a))
	require.Equal(t, 0, GraphNodeInputs(a))
	require.Equal(t, 1, GraphNodeInputs(b))
	require.Equal(t, 1, GraphNodeOutputs(b))
	require.Equal(t,
		[]string{"o|Value|float", "b|Run", "c|On|1", "d|Mode|1|Fast;Exact", "i|Value|float|0.500"},
		b.Items.V)
	require.Equal(t, 0.5, GraphNodeInputValue(b, 0))
	require.Nil(t, GraphNodeControlValue(b, 0))
	require.Equal(t, true, GraphNodeControlValue(b, 1))
	require.Equal(t, 1, GraphNodeControlValue(b, 2))
	require.False(t, GraphNodeSelected(a))
	SetGraphNodeSelected(a, true)
	require.True(t, GraphNodeSelected(a))
	SetGraphNodeCollapsed(b, true)
	require.True(t, GraphNodeCollapsed(b))
}

func checkGraphEvents(t *testing.T, ctx *kit.Context, b *kit.Node) {
	t.Helper()
	var what string
	var value any
	On(b, Handlers{ChangeArgs: func(_ *kit.Node, kind, payload float64) {
		switch int(kind) {
		case NodeEventValue:
			what, value = "value", GraphNodeInputValue(b, int(payload))
		case NodeEventControl:
			what, value = "control", NodeValue{Index: int(payload), Value: GraphNodeControlValue(b, int(payload))}
		}
	}})
	ctx.Deliver(b, kit.NewEvent(b, kit.EvChange, nil, NodeEventValue, 0))
	require.Equal(t, "value", what)
	require.Equal(t, 0.5, value)
	ctx.Deliver(b, kit.NewEvent(b, kit.EvChange, nil, NodeEventControl, 2))
	require.Equal(t, "control", what)
	require.Equal(t, NodeValue{Index: 2, Value: 1}, value)
}
