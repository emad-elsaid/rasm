// SPDX-License-Identifier: GPL-3.0-or-later

package nodeeditor

import (
	"testing"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/coretest"
	"github.com/emad-elsaid/rasm/gpu"
	"github.com/emad-elsaid/rasm/widgets/column"
	"github.com/emad-elsaid/rasm/widgets/graphnode"
	"github.com/stretchr/testify/require"
)

func TestNodeEditorNodes(t *testing.T) {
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
	ctx.Deliver(&editor.Base, rasm.NewEvent(&editor.Base, rasm.EvChange, nil, NodeEventDelete, 0))
	require.Equal(t, []*graphnode.GraphNode{a, c}, deleted)
	require.Equal(t, []*graphnode.GraphNode{a, b, c}, NodeEditorNodes(editor))
}

func TestNodeEditorNodeLinks(t *testing.T) {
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

func TestNodeEditorReplace(t *testing.T) {
	t.Run("NodeEditorReplaceWithNewBeforeOld", func(t *testing.T) {
		a := graphnode.New("A", graphnode.Opt{})
		b := graphnode.New("B", graphnode.Opt{})
		c := graphnode.New("C", graphnode.Opt{})
		editor := New(Opt{}, a)
		NodeEditorAddNode(editor, b)
		NodeEditorAddNode(editor, c) // [a b c]
		require.True(t, NodeEditorReplace(editor, c, b))
		require.Equal(t, []*graphnode.GraphNode{a, b}, NodeEditorNodes(editor),
			"replacing with an earlier child keeps its slot")
	})

	t.Run("NodeEditorReplaceNewBeforeOld", func(t *testing.T) {
		a := graphnode.New("A", graphnode.Opt{})
		b := graphnode.New("B", graphnode.Opt{})
		c := graphnode.New("C", graphnode.Opt{})
		d := graphnode.New("D", graphnode.Opt{})
		editor := New(Opt{}, a, b, c, d)
		require.True(t, NodeEditorReplace(editor, b, a))
		require.Equal(t, []*graphnode.GraphNode{a, c, d}, NodeEditorNodes(editor),
			"new leaves its old place before the slot is counted")
	})
}

func TestNodeEditorClear(t *testing.T) {
	out := Output[int]("N")
	out.Set(1)
	src := graphnode.New("Source", graphnode.Opt{Outputs: []Socket{out.Socket}})
	var editor *NodeEditor
	dest := graphnode.New(
		"Sink",
		graphnode.Opt{Location: [2]float64{250, 0}, Inputs: []Socket{Input("N", func(v int) {
			if v == 0 {
				NodeEditorClear(editor)
			}
		})}},
	)
	editor = New(Opt{Links: []NodeLink{{To: dest}}}, src, dest)
	ctx := rasm.NewContext(editor)
	t.Cleanup(ctx.Free)
	r := gpu.NewRaster(600, 400)
	_, drawErr := ctx.Render(r, 600, 400, true)
	require.NoError(t, drawErr)
	x, y, _ := graphnode.GraphNodeSocketPos(editor, dest, true, 0)
	ctx.Press(int(x), int(y), 0)
	require.Empty(t, editor.Kids)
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

	var events []nodeEmit
	ctx.Tap = func(e rasm.Event) {
		if c, ok := e.(rasm.ChangeEvent); ok {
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

	// Ignore links to missing nodes.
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

func TestNodeEditorRemoveNode(t *testing.T) {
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
