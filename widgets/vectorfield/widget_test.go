// SPDX-License-Identifier: GPL-3.0-or-later

package vectorfield

import (
	"strings"
	"testing"
	"time"

	"github.com/emad-elsaid/rasm/widgets/column"
	"github.com/emad-elsaid/rasm/widgets/text"
	"github.com/emad-elsaid/rasm/widgets/tooltip"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/coretest"
	"github.com/emad-elsaid/rasm/input"
	"github.com/stretchr/testify/require"
)

func TestVectorField_Init(t *testing.T) {
	t.Run("VectorFieldOptions", func(t *testing.T) {
		vec := []float64{1, 2, 3}

		var gotVec []float64

		vf := rasm.Init(&VectorField{
			Title:      "Location",
			Initial:    vec,
			Tooltip:    tooltip.Text("axis"),
			Disabled:   true,
			Hidden:     true,
			Axes:       "XY",
			Default:    9.0,
			DefaultSet: true,
			OnChange:   func(v []float64) { gotVec = v },
		})
		require.Equal(t, "vectorfield", vf.Type())
		require.Equal(t, 2, vf.ChildCount())
		require.Equal(t, "Location", rasm.As[*text.Text](vf.Child(0)).Text)

		block := rasm.As[*column.Column](vf.Child(1))
		require.True(t, block.Align)
		require.Equal(t, 3, block.ChildCount())

		x, y, z := vf.fields[0], vf.fields[1], vf.fields[2]

		require.Equal(t, "X", x.Label)
		require.Equal(t, "Y", y.Label)
		require.Equal(t, "2", z.Label)

		require.Equal(t, "axis", x.TooltipText())
		require.Zero(t, x.Enabled())
		require.Zero(t, x.Visible())
		require.InDelta(t, 9, x.Defval, 1e-9)
		require.InDelta(t, 9, z.Defval, 1e-9)

		require.Len(t, vf.Values(), 3)

		require.Empty(t, tooltip.Of(vf))

		ctx := coretest.Bind(vf)

		defer ctx.Free()

		x.SetValue(4)
		require.Equal(t, []float64{4, 2, 3}, gotVec)
	})
	t.Run("DefaultAxes", func(t *testing.T) {
		def := rasm.Init(&VectorField{Initial: []float64{0, 0, 0, 0, 0}})
		require.Equal(t, "X", def.fields[0].Label)
		require.Equal(t, "W", def.fields[3].Label)
		require.Equal(t, "4", def.fields[4].Label)
	})

	t.Run("ScaledLayout", func(t *testing.T) {
		w := rasm.Init(&VectorField{Title: "Axes", Initial: []float64{1, 2}})
		s := coretest.New(w, 240, 100)

		defer s.Close()

		s.Frame()

		title := w.ChildBase(0)
		x, y := w.fields[0], w.fields[1]
		w.SetTooltip(tooltip.Text("Position"))
		require.Same(t, w.Tooltip, x.Tooltip)
		require.Equal(t, "Position", x.TooltipText())
		require.Equal(t, "Position", y.TooltipText())
		require.Equal(t, 2, x.Y-title.Y-title.H)
		require.Equal(t, x.Y+x.H, y.Y)

		s.Ctx.SetScale(2)
		s.Resize(480, 200)
		s.Frame()
		require.Equal(t, 4, x.Y-title.Y-title.H)
		require.Equal(t, x.Y+x.H, y.Y)
	})
}

func TestVectorField_SetTooltip(t *testing.T) {
	w := rasm.Init(&VectorField{Initial: []float64{1, 2, 3}, Tooltip: tooltip.Text("Original")})
	s := coretest.New(w, 400, 300)

	defer s.Close()

	s.Motion(2, 2, 0)
	s.Advance(time.Second)
	require.True(t, tooltip.Visible(s.Ctx))

	for _, field := range w.fields {
		require.Equal(t, "Original", field.AccessibleDescription())
	}

	w.SetTooltip(tooltip.Text("Updated"))

	for _, field := range w.fields {
		require.Equal(t, "Updated", field.TooltipText())
	}

	s.Ctx.DismissHover()

	for _, field := range w.fields {
		s.Motion(field.X+2, field.Y+2, 0)
		s.Advance(time.Second)
		require.True(t, tooltip.Visible(s.Ctx))
		require.Equal(t, "Updated", tooltip.Of(field))
	}
}

func TestVectorField_Values(t *testing.T) {
	var changes [][]float64

	w := rasm.Init(&VectorField{
		Title:    "Position",
		Initial:  []float64{1, 2},
		OnChange: func(v []float64) { changes = append(changes, v) },
	})
	ctx := rasm.NewContext(w)

	defer ctx.Free()

	rasm.Bind(ctx)

	w.SetValuesSilent([]float64{3})
	require.Empty(t, changes)
	require.Equal(t, []float64{3, 2}, w.Values())

	w.SetValues([]float64{4, 5})
	w.fields[1].SetValue(6)
	require.Equal(t, [][]float64{{4, 5}, {4, 6}}, changes)
}

func TestParseVector(t *testing.T) {
	for _, tc := range []struct {
		name, in string
		want     []float64
	}{
		{"negative hex", "[-0x10, 0x2]", []float64{-16, 2}},
		{"plus hex", "(+0x10)", []float64{16}},
		{"negative hex exponent", "[-0x1p3]", []float64{-8}},
		{"fractional hex no exponent", "[0x1.8, 0x.8]", []float64{1.5, 0.5}},
		{"negative fractional hex", "[-0x1.8]", []float64{-1.5}},
		{"negative decimal", "[-1.5, 2e1]", []float64{-1.5, 20}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			require.Equal(t, tc.want, parseVector(tc.in, len(tc.want)))
		})
	}

	require.Nil(t, parseVector("[-inf]", 1))
}

func TestVectorField_Key(t *testing.T) {
	t.Run("Round trip finite values only", func(t *testing.T) {
		values := []float64{0.123456789, 2}
		w := rasm.Init(&VectorField{Initial: values})
		s := coretest.New(w, 300, 100)

		defer s.Close()

		s.Frame()
		s.Motion(90, 10, 0)
		s.Key("", "c", input.Ctrl|input.Alt)
		s.Key("", "v", input.Ctrl|input.Alt)
		require.Equal(t, values, w.Values())

		for _, clip := range []string{"[NaN,3]", "[Inf,3]", "[4,-Inf]"} {
			s.SetClipboard(clip)
			s.Key("", "v", input.Ctrl|input.Alt)
			require.Equal(t, values, w.Values())
		}

		require.False(t, s.Ctx.History.Undo())
	})

	t.Run("Disabled", func(t *testing.T) {
		root := rasm.Init(&VectorField{Title: "Axes", Initial: []float64{1, 2}, Disabled: true})
		s := coretest.New(root, 240, 100)

		defer s.Close()

		s.Frame()
		s.Motion(80, 30, 0)
		s.SetClipboard("[4, 5]")
		s.Key("", "v", input.Ctrl|input.Alt)
		require.Equal(t, []float64{1, 2}, root.Values())
	})

	t.Run("PasteFullVectorOnly", func(t *testing.T) {
		root := rasm.Init(&VectorField{Initial: make([]float64, 16)})
		s := coretest.New(root, 240, 340)

		defer s.Close()

		s.Frame()
		s.Motion(80, 10, 0)
		s.SetClipboard("[" + strings.Repeat("1,", 16) + "42]")
		s.Key("", "v", input.Ctrl|input.Alt)
		require.Zero(t, root.fields[0].Value)
		s.SetClipboard("[" + strings.Repeat("1,", 15) + "42]")
		s.Key("", "v", input.Ctrl|input.Alt)
		require.InDelta(t, 42, root.fields[15].Value, 0)
	})

	var changes [][]float64

	root := rasm.Init(&VectorField{
		Title:    "Axes",
		Initial:  []float64{1, 2},
		OnChange: func(v []float64) { changes = append(changes, v) },
	})
	s := coretest.New(root, 240, 100)

	defer s.Close()

	s.Frame()

	y := root.fields[1]
	s.Motion(y.X+y.W/2, y.Y+y.H/2, 0)
	require.Same(t, &y.Base, s.Ctx.Hover)
	require.Equal(t, 1, s.Key("", "c", input.Ctrl|input.Alt))
	require.Equal(t, "[1, 2]", s.Clipboard())
	s.Key("", "v", input.Ctrl|input.Alt)
	require.Empty(t, changes)

	s.SetClipboard("[-nan, 5]")
	s.Key("", "v", input.Ctrl|input.Alt)
	require.Equal(t, []float64{1, 2}, root.Values())
	require.Empty(t, changes)

	s.Ctx.History.Limit = 1
	s.SetClipboard("[4, 5]")
	require.Equal(t, 1, s.Key("", "v", input.Ctrl|input.Alt))
	require.Equal(t, []float64{4, 5}, root.Values())
	require.Equal(t, [][]float64{{4, 5}}, changes)

	require.Equal(t, 1, s.Key("", "c", input.Ctrl))
	require.Equal(t, "5.000", s.Clipboard())
	s.Key("", "z", input.Ctrl)
	require.Equal(t, []float64{1, 2}, root.Values())
	require.Equal(t, [][]float64{{4, 5}, {1, 2}}, changes)
	require.True(t, s.Ctx.History.Redo())
	require.Equal(t, []float64{4, 5}, root.Values())
}
