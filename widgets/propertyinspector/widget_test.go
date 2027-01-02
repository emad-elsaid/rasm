// SPDX-License-Identifier: GPL-3.0-or-later

package propertyinspector

import (
	"testing"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/coretest"
	"github.com/emad-elsaid/rasm/widgets/column"
	"github.com/stretchr/testify/require"
)

func TestPropertyInspector_Layout(t *testing.T) {
	w := &PropertyInspector{Fields: []Field{
		{Name: "Width", Values: []float64{1, 2}},
		{Name: "Height", Values: []float64{3, 3}},
		{Name: "A substantially longer field name", Values: []float64{1, 2}},
	}}
	s := coretest.New(w, 256, 100)

	defer s.Close()

	s.Frame()

	for i := range w.rows {
		r := &w.rows[i]
		require.Positive(t, r.editor.W)
		require.Positive(t, r.name.W)
		require.Greater(t, r.name.X, r.mark.X+r.mark.W)
		require.LessOrEqual(t, r.key.X+r.key.W, r.group.X+r.group.W)
	}

	for i := range 2 {
		r := &w.rows[i]
		require.GreaterOrEqual(t, r.editor.W, 120)
		require.GreaterOrEqual(t, float32(r.name.W), s.Ctx.RD.TextWidth(r.name.String, false))
	}

	require.Equal(t, "Mixed", w.rows[0].editor.Label.String)

	r := &w.rows[2]
	require.Less(t, float32(r.name.W), s.Ctx.RD.TextWidth(r.name.String, false))
	require.Equal(t, "Mixed", r.editor.Label.String)

	s.Resize(600, 100)
	s.Frame()
	require.GreaterOrEqual(t, float32(r.name.W), s.Ctx.RD.TextWidth(r.name.String, false))
}

func TestPropertyInspector_Init(t *testing.T) {
	t.Run("the inspector owns each row and its editors", func(t *testing.T) {
		w := rasm.Init(&PropertyInspector{Fields: []Field{{Name: "X"}, {Name: "Y"}}})
		dest := rasm.Init(&column.Column{})

		for i := range w.Fields {
			group := w.Child(i)
			require.False(t, dest.Add(group))
			require.Equal(t, 3, group.ChildCount())

			for j := range group.ChildCount() {
				require.False(t, dest.Add(group.Child(j)))
			}
		}
	})

	for _, action := range []string{"cancel scrub", "confirm first value", "leave blank", "commit then cancel"} {
		t.Run(action, func(t *testing.T) {
			fields := []Field{{Name: "Width", Values: []float64{4, 8}}, {Name: "Height", Values: []float64{1, 2}}}

			var changes [][2]float64

			w := rasm.Init(&PropertyInspector{
				Fields: fields,
				OnChange: func(i int) {
					require.Equal(t, fields[0].Values, fields[1].Values)

					changes = append(changes, [2]float64(fields[i].Values))
				},
			})
			s := coretest.New(w, 400, 180)

			defer s.Close()

			require.True(t, w.Link(0, 1))

			changes = nil

			s.Frame()

			n := &w.rows[0].editor
			x, y := n.X+n.W/2, n.Y+n.H/2

			switch action {
			case "cancel scrub":
				s.Press(x, y, 0)
				s.Motion(x+20, y, 0)
				s.Motion(x+60, y, 0)
				require.False(t, fields[0].Mixed())
				require.NotEqual(t, 4.0, fields[0].Values[0])

				before := len(changes)

				s.Cancel(0)

				require.Equal(t, []float64{4, 8}, fields[0].Values)
				require.Equal(t, "Mixed", w.rows[1].editor.Label.String)
				require.Equal(t, [][2]float64{{4, 8}}, changes[before:])
			case "commit then cancel":
				s.Press(x, y, 0)
				s.Motion(x+40, y, 0)
				s.Release(x+40, y, 0)

				committed := fields[0].Values[0]
				require.NotEqual(t, 4.0, committed)
				s.Press(x, y, 0)
				s.Motion(x-40, y, 0)
				require.NotEqual(t, committed, fields[0].Values[0])
				s.Cancel(0)

				require.Equal(t, []float64{committed, committed}, fields[0].Values)
			case "leave blank":
				s.Click(x, y, 0)
				s.Key("", "Return", 0)
				require.Equal(t, []float64{4, 8}, fields[0].Values)
				require.Empty(t, changes)
			case "confirm first value":
				s.Click(x, y, 0)
				s.Key("4", "4", 0)
				s.Key("", "Return", 0)
				require.Equal(t, []float64{4, 4}, fields[0].Values)
				require.Empty(t, w.rows[1].editor.Label.String)
				require.Equal(t, [][2]float64{{4, 4}}, changes)
			}

			require.Equal(t, fields[0].Values, fields[1].Values)
		})
	}
}

func TestPropertyInspector_Refresh(t *testing.T) {
	fields := []Field{{Values: []float64{1}}, {Values: []float64{2}}, {Values: []float64{3}}}
	w := rasm.Init(&PropertyInspector{Fields: fields})
	s := coretest.New(w, 400, 180)

	defer s.Close()

	require.True(t, w.Link(1, 0))
	require.True(t, w.Link(2, 1))
	require.False(t, w.Link(0, 2))

	fields[2].Values[0] = 9

	w.Refresh()
	s.Frame()
	require.InDelta(t, 9.0, fields[0].Values[0], 0)

	fields[1].Values = nil

	w.Refresh()

	require.Equal(t, -1, w.Source(0))
	require.Equal(t, -1, w.Source(1))
	require.False(t, w.rows[1].editor.Enabled())
	require.False(t, w.Link(1, 0))
}

func TestPropertyInspector_Release(t *testing.T) {
	for _, cancel := range []bool{false, true} {
		name := "link"
		if cancel {
			name = "cancel"
		}

		t.Run(name, func(t *testing.T) {
			fields := []Field{{Name: "Width", Values: []float64{1, 2}}, {Name: "Height", Values: []float64{3, 3}}}

			var changes []int

			w := rasm.Init(&PropertyInspector{Fields: fields, OnChange: func(i int) { changes = append(changes, i) }})
			s := coretest.New(w, 400, 180)

			defer s.Close()

			s.Frame()

			a, b := &w.rows[0], &w.rows[1]
			require.Equal(t, "Mixed", a.editor.Label.String)

			x, y := b.editor.X+10, b.editor.Y+b.editor.H/2
			s.Press(a.name.X+5, a.name.Y+a.name.H/2, 0)
			s.Motion(x, y, 0)
			s.Frame()
			require.Empty(t, changes)

			if cancel {
				s.Cancel(0)
				require.Equal(t, -1, w.Source(1))
				require.Equal(t, []float64{3, 3}, fields[1].Values)

				return
			}

			s.Release(x, y, 0)
			s.Frame()
			require.Equal(t, 0, w.Source(1))
			require.Equal(t, fields[0].Values, fields[1].Values)
			require.False(t, b.editor.Enabled())
			require.False(t, w.Link(1, 0))
			s.Click(a.editor.X+a.editor.W-2, a.editor.Y+a.editor.H/2, 0)

			require.False(t, fields[0].Mixed())
			require.Greater(t, fields[0].Values[0], 1.0)
			require.Equal(t, fields[0].Values, fields[1].Values)
			require.Empty(t, b.editor.Label.String)
			s.Click(b.key.X+b.key.W/2, b.key.Y+b.key.H/2, 0)
			require.True(t, fields[1].Keyed)
			s.Click(b.name.X+5, y, 0)

			require.Equal(t, -1, w.Source(1))
			require.True(t, b.editor.Enabled())
			require.Equal(t, []int{1, 0, 1, 1}, changes)
		})
	}
}
