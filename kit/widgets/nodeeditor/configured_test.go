// SPDX-License-Identifier: GPL-3.0-or-later

package nodeeditor

import (
	"testing"

	"github.com/emad-elsaid/bui-go/kit"
	"github.com/emad-elsaid/bui-go/kit/coretest"
	"github.com/emad-elsaid/bui-go/kit/widgets/column"
	"github.com/emad-elsaid/bui-go/kit/widgets/graphnode"
	"github.com/stretchr/testify/require"
)

func TestGraphNodeAndNodeEditor(t *testing.T) {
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
	ctx.Deliver(editor.BaseWidget(), kit.NewEvent(editor.BaseWidget(), kit.EvChange, nil, NodeEventDelete, 0))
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
}

func TestNodeEditorDeleteSelection(t *testing.T) {
	a, b, c := graphnode.New(
		"",
		graphnode.Opt{},
	), graphnode.New(
		"",
		graphnode.Opt{},
	), graphnode.New(
		"",
		graphnode.Opt{},
	)
	a.SetSelected(true)
	c.SetSelected(true)
	var deleted []*graphnode.GraphNode
	editor := New(Opt{
		OnDelete: func(nodes []*graphnode.GraphNode) { deleted = nodes },
	}, a, b, c)
	ctx := coretest.Bind(editor)
	ctx.Deliver(&editor.Base, kit.NewEvent(&editor.Base, kit.EvChange, nil, NodeEventDelete, 0))
	require.Equal(t, []*graphnode.GraphNode{a, c}, deleted)
	require.Equal(t, []*graphnode.GraphNode{a, b, c}, NodeEditorNodes(editor))
}

func TestViewSettersAndNodeEditorEdit(t *testing.T) {
	root := column.New(column.Opt{})
	ctx := coretest.Bind(root)

	a := graphnode.New("N", graphnode.Opt{})
	b := graphnode.New("N", graphnode.Opt{})
	editor := New(Opt{
		Links: []NodeLink{{From: a, Out: 0, To: b, In: 0}},
	}, a, b)
	root.Add(editor)
	c := graphnode.New("N", graphnode.Opt{})
	NodeEditorInsert(editor, 1, c)
	require.Equal(t, []*graphnode.GraphNode{a, c, b}, NodeEditorNodes(editor))
	require.Len(t, NodeEditorNodeLinks(editor), 1, "the link survives the insert")
	d := graphnode.New("N", graphnode.Opt{})
	require.True(t, NodeEditorReplace(editor, c, d))
	require.Equal(t, []*graphnode.GraphNode{a, d, b}, NodeEditorNodes(editor))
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
	a := graphnode.New("A", graphnode.Opt{})
	b := graphnode.New("B", graphnode.Opt{})
	c := graphnode.New("C", graphnode.Opt{})
	editor := New(Opt{}, a)
	NodeEditorAddNode(editor, b)
	NodeEditorAddNode(editor, c) // [a b c]
	require.True(t, NodeEditorReplace(editor, c, b))
	require.Equal(t, []*graphnode.GraphNode{a, b}, NodeEditorNodes(editor),
		"replacing with an earlier child keeps its slot")
}

func TestNodeEditorReplaceNewBeforeOld(t *testing.T) {
	a := graphnode.New("A", graphnode.Opt{})
	b := graphnode.New("B", graphnode.Opt{})
	c := graphnode.New("C", graphnode.Opt{})
	d := graphnode.New("D", graphnode.Opt{})
	editor := New(Opt{}, a, b, c, d)
	require.True(t, NodeEditorReplace(editor, b, a))
	require.Equal(t, []*graphnode.GraphNode{a, c, d}, NodeEditorNodes(editor),
		"new leaves its old place before the slot is counted")
}
