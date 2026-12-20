// SPDX-License-Identifier: GPL-3.0-or-later

package nodeeditor

import (
	"testing"

	"github.com/emad-elsaid/rasm/widgets/text"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/gpu"
	"github.com/emad-elsaid/rasm/widgets/graphnode"
	"github.com/stretchr/testify/require"
)

func TestOutput(t *testing.T) {
	t.Run("SocketPropagation", func(t *testing.T) {
		a, b := Output[int]("A"), Output[int]("B")
		a.Set(2)
		b.Set(7)
		var values []int
		input := Input("N", func(v int) { values = append(values, v) }, -1)
		source := graphnode.New("Source", graphnode.Opt{Outputs: []Socket{a.Socket, b.Socket}})
		dest := graphnode.New("Destination", graphnode.Opt{Inputs: []Socket{input}})
		link := NodeLink{From: source, To: dest}
		editor := New(Opt{Links: []NodeLink{link}}, source, dest)
		require.Equal(t, []int{2}, values)
		a.Set(3)
		NodeEditorInsert(editor, 0, graphnode.New("Other", graphnode.Opt{}))
		link.Out = 1
		SetNodeEditorLinks(editor, []NodeLink{link})
		a.Set(4)
		b.Set(8)
		require.Equal(t, []int{2, 3, 7, 8}, values)
		NodeEditorRemoveNode(editor, source)
		b.Set(9)
		require.Equal(t, []int{2, 3, 7, 8, -1}, values)
	})

	t.Run("SocketGesture", func(t *testing.T) {
		out := Output[float64]("Factor")
		out.Set(.75)
		var values []float64
		source := graphnode.New("Noise", graphnode.Opt{Outputs: []Socket{out.Socket}})
		dest := graphnode.New("Preview", graphnode.Opt{
			Inputs:   []Socket{Input("Factor", func(v float64) { values = append(values, v) })},
			Location: [2]float64{250, 0},
		})
		editor := New(Opt{}, source, dest)
		ctx := rasm.NewContext(editor)
		t.Cleanup(ctx.Free)
		_, drawErr := ctx.Render(gpu.NewRaster(600, 400), 600, 400, true)
		require.NoError(t, drawErr)
		x, y, _ := graphnode.GraphNodeSocketPos(editor, source, false, 0)
		u, v, _ := graphnode.GraphNodeSocketPos(editor, dest, true, 0)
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
		src := graphnode.New("Source", graphnode.Opt{Outputs: []Socket{a.Socket}})
		other := graphnode.New("Other", graphnode.Opt{Outputs: []Socket{b.Socket}})
		var editor *NodeEditor
		var dest *graphnode.GraphNode
		var values []int
		dest = graphnode.New("Sink", graphnode.Opt{Inputs: []Socket{Input("N", func(v int) {
			values = append(values, v)
			if v == 0 {
				SetNodeEditorLinks(editor, []NodeLink{{From: other, To: dest}})
			}
		})}})
		editor = New(Opt{Links: []NodeLink{{From: src, To: dest}}}, src, other, dest)
		NodeEditorRemoveNode(editor, src)
		require.Equal(t, []int{1, 0, 2}, values)
		require.Len(t, NodeEditorNodeLinks(editor), 1)
		require.Same(t, other, NodeEditorNodeLinks(editor)[0].From)
	})

	t.Run("UnnamedOutputSharesBodyRow", func(t *testing.T) {
		ctx, editor := nodeRig(t, 400, 250)
		t.Cleanup(ctx.Free)
		n := nodeAdd(t, editor, "Value", 20, 20, []string{"o||float"})
		field := text.New("", "", text.Opt{})
		n.Add(field)
		nodeLayout(t, ctx, editor, 30, 30, 1.16)
		_, drawErr := ctx.Render(gpu.NewRaster(400, 250), 400, 250, true)
		require.NoError(t, drawErr)
		_, y, ok := graphnode.GraphNodeSocketPos(editor, n, false, 0)
		require.True(t, ok)
		require.InDelta(t, y, float64(field.Y)+float64(field.H)/2, 1)
		require.Equal(t, 23, field.H)
		require.Equal(t, 58, n.H)
	})
}

func TestSocketType(t *testing.T) {
	t.Run("VisualTypeIsIndependentOfLinkType", func(t *testing.T) {
		type gain float64
		type alias = float64
		require.Equal(t, "float", Output[alias]("Alias").Type)
		require.Equal(t, "float", Output[float32]("Factor").Type)
		require.Equal(t, "int", Output[int64]("Count").Type)
		require.Equal(t, "bool", Output[bool]("Enabled").Type)

		out := Output[gain]("Gain")
		require.Empty(t, out.Type)
		out.Type = "float"
		var got gain
		src := graphnode.New("Source", graphnode.Opt{Outputs: []Socket{out.Socket}})
		dst := graphnode.New("Sink", graphnode.Opt{Inputs: []Socket{
			Input("Gain", func(v gain) { got = v }),
			Input("Float", func(float64) { t.Fatal("different Go types must not link") }),
		}})
		editor := New(Opt{Links: []NodeLink{{To: dst}, {To: dst, In: 1}}}, src, dst)
		defer editor.Free()
		require.Len(t, NodeEditorNodeLinks(editor), 1)
		out.Set(0.5)
		require.Equal(t, gain(0.5), got)
	})

	out := Output[[]int]("Samples")
	out.Set([]int{4})
	var got []int
	collect := func(v []int) {
		if v != nil {
			got = append(got, v...)
		}
	}
	source := graphnode.New("Source", graphnode.Opt{Outputs: []Socket{out.Socket}})
	dest := graphnode.New("Sink", graphnode.Opt{Inputs: []Socket{
		Input("A", collect), Input("B", collect), Input("Wrong", func(string) { t.Fatal("unexpected input") }),
	}})
	editor := New(Opt{
		Links: []NodeLink{{To: dest}, {To: dest, In: 1}, {To: dest, In: 2}},
	}, source, dest)
	require.Len(t, NodeEditorNodeLinks(editor), 2)
	out.Set([]int{8})
	editor.Free()
	out.Set([]int{12})
	require.Equal(t, []int{4, 4, 8, 8}, got)
}

func TestInput(t *testing.T) {
	t.Run("SocketRewireInCallback", func(t *testing.T) {
		out := Output[int]("N")
		src := graphnode.New("Source", graphnode.Opt{Outputs: []Socket{out.Socket}})
		var received []int
		var editor *NodeEditor
		dest := graphnode.New("Sink", graphnode.Opt{Inputs: []Socket{
			Input("A", func(v int) {
				if v == 1 {
					SetNodeEditorLinks(editor, nil)
				}
			}),
			Input("B", func(v int) { received = append(received, v) }),
		}})
		editor = New(Opt{}, src, dest)
		out.Set(1)
		SetNodeEditorLinks(editor, []NodeLink{{To: dest}, {To: dest, In: 1}})
		out.Set(2)
		require.Empty(t, NodeEditorNodeLinks(editor))
		require.NotContains(t, received, 2)
	})

	t.Run("SocketBulkDisconnect", func(t *testing.T) {
		out := Output[int]("N")
		out.Set(1)
		src := graphnode.New("Source", graphnode.Opt{Outputs: []Socket{out.Socket}})
		var received []int
		receive := func(v int) {
			received = append(received, v)
			if v == 0 {
				out.Set(2)
			}
		}
		dest := graphnode.New("Sink", graphnode.Opt{Inputs: []Socket{Input("A", receive), Input("B", receive)}})
		editor := New(Opt{Links: []NodeLink{{To: dest}, {To: dest, In: 1}}}, src, dest)
		SetNodeEditorLinks(editor, nil)
		require.Equal(t, []int{1, 1, 0, 0}, received)
	})
}
