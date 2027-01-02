// SPDX-License-Identifier: GPL-3.0-or-later

package vectorfield

import (
	"strings"
	"testing"
	"time"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/coretest"
	"github.com/emad-elsaid/rasm/input"
	"github.com/emad-elsaid/rasm/widgets/number"
	"github.com/emad-elsaid/rasm/widgets/text"
	"github.com/emad-elsaid/rasm/widgets/tooltip"
	"github.com/stretchr/testify/require"
)

func TestVectorField_Layout(t *testing.T) {
	rd := rasm.NewRenderer()
	w := rasm.Init(&VectorField{
		Title:  text.Text{String: "one two three four five six", Wrap: true},
		Fields: []number.Number{{}},
	})
	_, height := rasm.NaturalAtWidth(w, rd, 60)
	rasm.Arrange(w, 0, 0, 60, height, rd)
	require.InDelta(t, height, w.Fields[0].LayoutRect.Ymax, 0.001)
}

func TestVectorField_Init(t *testing.T) {
	t.Run("Axis events are independent", func(t *testing.T) {
		w := rasm.Init(&VectorField{
			Events:     true,
			ViewEvents: true,
			Fields:     []number.Number{{}, {Events: true, ViewEvents: true}},
		})
		require.False(t, w.Fields[0].EventsEnabled())
		require.False(t, w.Fields[0].ViewEventsEnabled())
		w.SetEvents(false)
		w.SetViewEvents(false)
		require.True(t, w.Fields[1].EventsEnabled())
		require.True(t, w.Fields[1].ViewEventsEnabled())
	})

	t.Run("Inline controls", func(t *testing.T) {
		var gotVec []float64

		vf := rasm.Init(&VectorField{
			Title: text.Text{String: "Location"},
			Fields: []number.Number{
				{Value: 1, Tooltip: tooltip.Text("axis"), Defval: 9, DefaultSet: true},
				{Value: 2},
				{Value: 3, Label: text.Text{String: "2"}, Defval: 9, DefaultSet: true},
			},
			Disabled: true,
			Hidden:   true,
			OnChange: func(v []float64) { gotVec = v },
		})
		vf.Init()
		require.Equal(t, "vectorfield", vf.Type())
		require.Equal(t, 4, vf.ChildCount())
		require.Nil(t, vf.Child(-1))
		require.Nil(t, vf.Child(4))
		require.Same(t, &vf.Title, vf.Child(0))

		for i := range vf.Fields {
			require.Same(t, &vf.Fields[i], vf.Child(i+1))
			require.Same(t, vf, vf.Fields[i].ParentWidget())
		}

		x, y, z := &vf.Fields[0], &vf.Fields[1], &vf.Fields[2]

		require.Equal(t, "X", x.Label.String)
		require.Equal(t, "Y", y.Label.String)
		require.Equal(t, "2", z.Label.String)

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
		x.Reset()
		require.Equal(t, []float64{9, 2, 3}, gotVec)
	})
	t.Run("DefaultAxes", func(t *testing.T) {
		def := rasm.Init(&VectorField{Fields: make([]number.Number, 5)})
		require.Equal(t, "X", def.Fields[0].Label.String)
		require.Equal(t, "W", def.Fields[3].Label.String)
		require.Equal(t, "4", def.Fields[4].Label.String)
	})

	t.Run("Linked drag uses current limits and callbacks", func(t *testing.T) {
		w := rasm.Init(&VectorField{Fields: []number.Number{{Value: 10}, {Value: 20}}})
		s := coretest.New(w, 300, 100)

		defer s.Close()

		var (
			changes [][]float64
			axis    []float64
		)

		w.OnChange = func(values []float64) { changes = append(changes, values) }
		w.Fields[1].OnChange = func(value float64) { axis = append(axis, value) }
		w.Fields[1].SetMax(20.1)
		s.Press(150, 10, input.Alt)
		s.Motion(190, 10, input.Alt)

		x := w.Fields[0].Value
		require.Greater(t, x, 10.1)
		require.Equal(t, [][]float64{{x, 20}, {x, 20.1}}, changes)
		require.Equal(t, []float64{20.1}, axis)

		s.Cancel(0)
		require.Equal(t, []float64{10, 20}, w.Values())
		require.Equal(t, []float64{20.1, 20}, axis)
	})

	t.Run("ScaledLayout", func(t *testing.T) {
		w := rasm.Init(&VectorField{Title: text.Text{String: "Axes"}, Fields: []number.Number{{Value: 1}, {Value: 2}}})
		s := coretest.New(w, 240, 100)

		defer s.Close()

		s.Frame()

		title := &w.Title
		x, y := &w.Fields[0], &w.Fields[1]
		hint := tooltip.Text("Position")
		w.SetTooltip(hint)
		require.Same(t, hint, x.Tooltip)
		require.Equal(t, "Position", x.TooltipText())
		require.Equal(t, "Position", y.TooltipText())
		require.Equal(t, int(rasm.RendererOf(w).SpaceY()), x.Y-title.Y-title.H)
		require.Equal(t, x.Y+x.H, y.Y)

		s.Ctx.SetScale(2)
		s.Resize(480, 200)
		s.Frame()
		require.Equal(t, int(rasm.RendererOf(w).SpaceY()), x.Y-title.Y-title.H)
		require.Equal(t, x.Y+x.H, y.Y)

		title.SetText("")
		s.Frame()
		require.Zero(t, x.Y)
		require.Equal(t, rasm.CnrTL|rasm.CnrTR, x.Corners)
		title.SetText("Position")
		s.Frame()
		require.Equal(t, int(rasm.RendererOf(w).SpaceY()), x.Y-title.Y-title.H)
		require.Equal(t, rasm.CnrTL|rasm.CnrTR, x.Corners)
	})
}

func TestVectorField_SetTooltip(t *testing.T) {
	w := rasm.Init(&VectorField{Fields: make([]number.Number, 3)})
	w.SetTooltip(tooltip.Text("Original"))

	s := coretest.New(w, 400, 300)

	defer s.Close()

	s.Motion(2, 2, 0)
	s.Advance(time.Second)
	require.True(t, tooltip.Visible(s.Ctx))

	for i := range w.Fields {
		require.Equal(t, "Original", w.Fields[i].AccessibleDescription())
	}

	w.SetTooltip(tooltip.Text("Updated"))

	for i := range w.Fields {
		require.Equal(t, "Updated", w.Fields[i].TooltipText())
	}

	s.Ctx.DismissHover()

	for i := range w.Fields {
		field := &w.Fields[i]
		s.Motion(field.X+2, field.Y+2, 0)
		s.Advance(time.Second)
		require.True(t, tooltip.Visible(s.Ctx))
		require.Equal(t, "Updated", tooltip.Of(field))
	}
}

func TestVectorField_Values(t *testing.T) {
	var changes [][]float64

	w := rasm.Init(&VectorField{
		Title:  text.Text{String: "Position"},
		Fields: []number.Number{{Value: 1}, {Value: 2}},
	})
	ctx := rasm.NewContext(w)

	defer ctx.Free()

	rasm.Bind(ctx)

	w.OnChange = func(v []float64) { changes = append(changes, v) }
	w.SetValuesSilent([]float64{3})
	require.Empty(t, changes)
	require.Equal(t, []float64{3, 2}, w.Values())

	w.SetValues([]float64{4, 5})
	w.Fields[1].SetValue(6)
	require.Equal(t, [][]float64{{4, 5}, {4, 6}}, changes)

	w.Fields[0].Reset()
	require.Equal(t, []float64{1, 6}, w.Values())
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
	t.Run("paste loses focus during host read", func(t *testing.T) {
		for _, mods := range []int{input.Ctrl, input.Ctrl | input.Alt} {
			w := &VectorField{Fields: make([]number.Number, 2)}
			s := coretest.New(w, 240, 100)
			t.Cleanup(s.Close)
			s.Motion(80, 10, 0)
			s.Ctx.SetHost(rasm.HostFuncs{ClipGetFunc: func() (string, bool) {
				require.True(t, s.Ctx.TakeFocus(&w.Fields[1]))

				if mods == input.Ctrl {
					return "7", true
				}

				return "[3, 4]", true
			}})
			s.Key("", "v", mods)
			require.Same(t, w.Fields[1].BaseWidget(), s.Focus())
			require.Equal(t, []float64{0, 0}, w.Values())
			require.False(t, s.Ctx.History.Undo())
		}
	})
	t.Run("Late axis handler", func(t *testing.T) {
		var calls []string

		w := rasm.Init(&VectorField{Fields: make([]number.Number, 2)})
		s := coretest.New(w, 240, 100)

		defer s.Close()

		w.Fields[0].OnChange = func(float64) { calls = append(calls, "axis") }
		w.OnChange = func(v []float64) {
			require.Equal(t, []float64{7, 0}, v)

			calls = append(calls, "vector")
		}
		rasm.On(&w.Fields[0], rasm.Handlers{ChangeArgs: func(rasm.Widget, float64, float64) {
			calls = append(calls, "args")
		}})
		s.Frame()
		s.Motion(80, 10, 0)
		s.SetClipboard("7")
		s.Key("", "v", input.Ctrl)
		require.Equal(t, []string{"axis", "args", "vector"}, calls)
	})

	t.Run("Parent takes vector paste", func(t *testing.T) {
		w := rasm.Init(&VectorField{Fields: make([]number.Number, 2)})
		s := coretest.New(w, 240, 100)

		defer s.Close()

		w.SetEvents(true)
		rasm.On(w, rasm.Handlers{Key: func(rasm.Widget, string, string, int) {
			s.Ctx.KeyTaken()
		}})
		s.Frame()
		s.Motion(80, 10, 0)
		s.SetClipboard("[4, 5]")
		require.Equal(t, 1, s.Key("", "v", input.Ctrl|input.Alt))
		require.Equal(t, []float64{0, 0}, w.Values())
		require.False(t, s.Ctx.History.Undo())
	})

	t.Run("Individually disabled axis stays disabled", func(t *testing.T) {
		w := rasm.Init(&VectorField{Fields: []number.Number{{Disabled: true}, {}}})
		s := coretest.New(w, 240, 100)

		defer s.Close()

		w.SetEnabled(false)
		w.SetEnabled(false)
		w.SetEnabled(true)

		s.Frame()
		s.SetClipboard("7")
		s.Motion(80, 10, 0)
		s.Key("", "v", input.Ctrl)
		s.Motion(80, 30, 0)
		s.Key("", "v", input.Ctrl)
		require.Equal(t, []float64{0, 7}, w.Values())
	})

	t.Run("Round trip finite values only", func(t *testing.T) {
		values := []float64{0.123456789, 2}
		w := rasm.Init(&VectorField{Fields: []number.Number{{Value: values[0]}, {Value: values[1]}}})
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
		root := rasm.Init(&VectorField{
			Title:    text.Text{String: "Axes"},
			Fields:   []number.Number{{Value: 1}, {Value: 2}},
			Disabled: true,
		})
		s := coretest.New(root, 240, 100)

		defer s.Close()

		s.Frame()
		s.Motion(80, 30, 0)
		s.SetClipboard("[4, 5]")
		s.Key("", "v", input.Ctrl|input.Alt)
		require.Equal(t, []float64{1, 2}, root.Values())

		root.SetEnabled(true)
		s.Motion(80, 30, 0)
		s.Key("", "v", input.Ctrl|input.Alt)
		require.Equal(t, []float64{4, 5}, root.Values())
	})

	t.Run("PasteFullVectorOnly", func(t *testing.T) {
		root := rasm.Init(&VectorField{Fields: make([]number.Number, 16)})
		s := coretest.New(root, 240, 340)

		defer s.Close()

		s.Frame()
		s.Motion(80, 10, 0)
		s.SetClipboard("[" + strings.Repeat("1,", 16) + "42]")
		s.Key("", "v", input.Ctrl|input.Alt)
		require.Zero(t, root.Fields[0].Value)
		s.SetClipboard("[" + strings.Repeat("1,", 15) + "42]")
		s.Key("", "v", input.Ctrl|input.Alt)
		require.InDelta(t, 42, root.Fields[15].Value, 0)
	})

	var changes [][]float64

	root := rasm.Init(&VectorField{
		Title:    text.Text{String: "Axes"},
		Fields:   []number.Number{{Value: 1}, {Value: 2}},
		OnChange: func(v []float64) { changes = append(changes, v) },
	})
	s := coretest.New(root, 240, 100)

	defer s.Close()

	s.Frame()

	y := &root.Fields[1]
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
