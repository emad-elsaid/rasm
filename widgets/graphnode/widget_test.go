// SPDX-License-Identifier: GPL-3.0-or-later

package graphnode

import (
	"strings"
	"testing"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/coretest"
	"github.com/emad-elsaid/rasm/widgets/popoverpanel"
	"github.com/emad-elsaid/rasm/widgets/text"
	"github.com/stretchr/testify/require"
)

func TestGraphNode_Accept(t *testing.T) {
	body, next := text.New("Body", text.Opt{}), text.New("Next", text.Opt{})
	node, source := New("Node", Opt{Body: body}), New("Source", Opt{Body: next})
	s := coretest.New(node, 480, 320)

	defer s.Close()

	s.Frame()
	s.Ctx.Popups.Open(popoverpanel.New(&node.Base, &body.Base), node, nil)
	require.True(t, body.Borrowed())
	require.Nil(t, node.Body())
	require.False(t, node.Add(next))
	require.Same(t, source, next.ParentWidget())

	s.Ctx.Popups.CloseAll()
	require.Same(t, &body.Base, node.Body())
	require.Equal(t, 2, node.ChildCount())
}

func TestNew(t *testing.T) {
	t.Run("GraphNode", func(t *testing.T) {
		a := New("Value", Opt{
			Outputs:  []Socket{{Name: "Value", Type: "float"}},
			Location: [2]float64{-200, 0},
			Kind:     "input",
		})
		v := 0.5
		b := New("Math", Opt{
			Inputs:  []Socket{{Name: "Value", Type: "float", Value: &v}},
			Outputs: []Socket{{Name: "Value", Type: "float"}},
			Kind:    "converter",
		})

		require.Equal(t, "graphnode", a.Type())
		require.Equal(t, "Value", a.Label)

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
		b := New("Math", Opt{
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
