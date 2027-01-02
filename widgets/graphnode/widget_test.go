// SPDX-License-Identifier: GPL-3.0-or-later

package graphnode

import (
	"strings"
	"testing"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/coretest"
	"github.com/emad-elsaid/rasm/widgets/column"
	"github.com/emad-elsaid/rasm/widgets/popoverpanel"
	"github.com/emad-elsaid/rasm/widgets/text"
	"github.com/stretchr/testify/require"
)

func TestGraphNode_Add(t *testing.T) {
	body, next := &text.Text{String: "Body"}, &text.Text{String: "Next"}
	node := &GraphNode{Label: text.Text{String: "Node"}, Content: body}
	source := rasm.Init(&column.Column{Content: []rasm.Widget{next}})
	s := coretest.New(node, 480, 320)

	defer s.Close()

	s.Frame()
	s.Ctx.Popups.Open(&popoverpanel.PopoverPanel{Owner: &node.Base, Body: &body.Base}, node, nil)
	require.Same(t, s.Ctx.Popups.At(0), body.Parent())
	require.Nil(t, node.Body())
	require.False(t, node.Add(next))
	require.Same(t, source, next.ParentWidget())

	s.Ctx.Popups.CloseAll()
	require.Same(t, &body.Base, node.Body())
	require.Equal(t, 3, node.ChildCount())
}

func TestGraphNode_GraphHeight(t *testing.T) {
	n := rasm.Init(&GraphNode{})
	require.InDelta(t, 52, n.GraphHeight(), 0.001)
	require.InDelta(t, 32, n.HeaderHeight(), 0.001)
	require.InDelta(t, 12, n.ContentInset(), 0.001)

	n.Items = []string{"o|A|float", "o|B|float", "i|A|float", "i|B|float"}
	n.State.BodyHeight = 40

	body, inputs, bottom := nodeRows(n)
	require.InDelta(t, 110, body, 0.001)
	require.InDelta(t, 156, inputs, 0.001)
	require.InDelta(t, 228, bottom, 0.001)
	require.InDelta(t, bottom, n.GraphHeight(), 0.001)
	require.InDelta(t, 56, n.SocketY(false, 0), 0.001)
	require.InDelta(t, 90, n.SocketY(false, 1), 0.001)
	require.InDelta(t, 170, n.SocketY(true, 0), 0.001)
	require.InDelta(t, 204, n.SocketY(true, 1), 0.001)

	n.Items = []string{"o||float", "i|A|float"}
	body, inputs, bottom = nodeRows(n)
	require.InDelta(t, 42, body, 0.001)
	require.InDelta(t, 88, inputs, 0.001)
	require.InDelta(t, 126, bottom, 0.001)
	require.InDelta(t, 62, n.SocketY(false, 0), 0.001)

	n.Collapsed = true
	require.InDelta(t, 32, n.GraphHeight(), 0.001)
	require.InDelta(t, 16, n.SocketY(false, 0), 0.001)
}

func TestGraphNode_Init(t *testing.T) {
	t.Run("GraphNode", func(t *testing.T) {
		a := rasm.Init(&GraphNode{
			Label:    text.Text{String: "Value"},
			Outputs:  []Socket{{Name: "Value", Type: "float"}},
			Location: [2]float64{-200, 0},
			Kind:     "input",
		})
		v := 0.5
		b := rasm.Init(&GraphNode{
			Label:   text.Text{String: "Math"},
			Inputs:  []Socket{{Name: "Value", Type: "float", Value: &v}},
			Outputs: []Socket{{Name: "Value", Type: "float"}},
			Kind:    "converter",
		})

		require.Equal(t, "graphnode", a.Type())
		require.Equal(t, "Value", a.Label.String)

		posX, _ := a.Pos()
		require.InDelta(t, -200.0, posX, 0)
		require.Equal(t, []string{"o|Value|float"}, a.Items)
		require.Equal(t, 1, Outputs(a))

		require.Equal(t, 0, Inputs(a))
		require.Equal(t, 1, Inputs(b))
		require.Equal(t, 1, Outputs(b))
		require.Equal(t,
			[]string{"o|Value|float", "i|Value|float|0.500"},
			b.Items)
		require.InDelta(t, 0.5, InputValue(b, 0), 0)
		require.False(t, a.IsSelected())
		a.SetSelected(true)
		require.True(t, a.IsSelected())
		b.SetCollapsed(true)

		require.True(t, b.Collapsed)
	})

	t.Run("GraphNodeChange", func(t *testing.T) {
		var (
			what  string
			value any
		)

		v := 0.5
		b := rasm.Init(&GraphNode{
			Label:  text.Text{String: "Math"},
			Inputs: []Socket{{Name: "Value", Type: "float", Value: &v}},
			OnChange: func(_ *GraphNode, kind string, payload any) {
				what, value = kind, payload
			},
		})
		ctx := coretest.Bind(b)
		ctx.Deliver(b.BaseWidget(), rasm.NewEvent(b.BaseWidget(), rasm.EvChange, nil, NodeEventValue, 0))
		require.Equal(t, "value", what)
		require.Equal(t, NodeValue{Index: 0, Value: v}, value)
	})
}

func TestSockParse(t *testing.T) {
	name := strings.Repeat("n", 62) + "é"
	kind := strings.Repeat("t", 22) + "é"
	value := strings.Repeat("v", 30) + "é"
	got, ok := sockParse("i|" + name + "|" + kind + "|" + value + "|ignored")
	require.True(t, ok)
	require.Equal(t, Sock{Input: true, Name: name, Type: kind, Value: value}, got)
}
