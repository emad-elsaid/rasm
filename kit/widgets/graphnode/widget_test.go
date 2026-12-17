// SPDX-License-Identifier: GPL-3.0-or-later

package graphnode

import (
	"testing"

	"github.com/emad-elsaid/bui-go/kit"
	"github.com/emad-elsaid/bui-go/kit/coretest"
	"github.com/emad-elsaid/bui-go/kit/widgets/internal/nodegraph"
	"github.com/stretchr/testify/require"
)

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
	})

	t.Run("GraphNodeChange", func(t *testing.T) {
		var what string
		var value any
		v := 0.5
		b := New("Math", Opt{
			Inputs: []Socket{{Name: "Value", Type: "float", Value: &v}},
			OnChange: func(_ *GraphNode, kind string, payload any) {
				what, value = kind, payload
			},
		})
		ctx := coretest.Bind(b)
		ctx.Deliver(b.BaseWidget(), kit.NewEvent(b.BaseWidget(), kit.EvChange, nil, nodegraph.NodeEventValue, 0))
		require.Equal(t, "value", what)
		require.Equal(t, NodeValue{Index: 0, Value: v}, value)
	})
}
