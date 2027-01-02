// SPDX-License-Identifier: GPL-3.0-or-later

package number

import (
	"fmt"
	"image/color"
	"strings"
	"testing"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/coretest"
	"github.com/emad-elsaid/rasm/gpu"
	"github.com/emad-elsaid/rasm/input"
	"github.com/emad-elsaid/rasm/widgets/column"
	"github.com/emad-elsaid/rasm/widgets/flex"
	"github.com/emad-elsaid/rasm/widgets/text"
	"github.com/stretchr/testify/require"
)

func TestClamp(t *testing.T) {
	require.InDelta(t, -1, Clamp(-4, -1.5, 0, true, false, true), 0)
	require.InDelta(t, 2, Clamp(6, 0, 2.5, false, true, true), 0)
	require.InDelta(t, 1, Clamp(0, .2, 1.8, true, true, true), 0)
	require.Panics(t, func() { Clamp(0, .2, .8, true, true, true) })
	require.InDelta(t, 8, Clamp(8, 0, 1, true, false, false), 0)
	require.InDelta(t, -8, Clamp(-8, 0, 1, false, true, false), 0)
}

func TestField_Measure(t *testing.T) {
	for _, tc := range []struct {
		name   string
		field  Field
		change func(*Number)
	}{
		{"suffix", Field{Suffix: " m"}, func(w *Number) { w.SetSuffix(" exceptionally long measurement unit") }},
		{"precision", Field{Value: 1.23456789}, func(w *Number) { w.SetPrecision(18) }},
		{"integer", Field{Value: 1, Integer: true, Precision: 18}, func(w *Number) { w.SetInteger(false) }},
	} {
		t.Run(tc.name+" changes mounted natural width", func(t *testing.T) {
			w := &Number{Field: tc.field}
			s := coretest.New(&flex.Flex{Content: []rasm.Widget{w}}, 1200, 100)

			defer s.Close()

			s.Ctx.SetFontSize(24)
			s.Frame()

			before := w.W

			tc.change(w)
			s.Frame()
			require.Equal(t, w.Display(), w.ValueCaption.String)
			require.Greater(t, w.W, before)

			width, _ := rasm.Natural(w, s.Ctx.RD)
			require.InDelta(t, width, w.W, 1)
		})
	}

	rd := rasm.NewRenderer()

	rd.TextScale = 3

	w := rasm.Init(&Number{Value: 123456})
	width, height := w.Measure(rd)
	require.InDelta(t, rd.RowHeight(), height, 0)
	require.InDelta(t, max(text.PlainWidth(rd, w.Display())+2*rd.LayoutUnit(), 5*rd.LayoutUnit()), width, 0)

	for _, scales := range [][2]float32{{1, 1}, {4, 1}, {1, 4}, {0, 0}} {
		t.Run(fmt.Sprint(scales), func(t *testing.T) {
			w.Label.String = "Long numeric label"
			w.Label.FontScale, w.ValueCaption.FontScale = scales[0], scales[1]
			w.ValueCaption.Bold = true

			restore := w.ValueCaption.UseScale(rd)
			vw, vh := w.ValueCaption.Width(rd, w.Display()), rd.LineHeight()

			restore()

			lw, lh := w.Label.CaptionSize(rd)
			width, height := w.Measure(rd)
			require.InDelta(t, max(lw+vw+text.PlainWidth(rd, ": ")+2*rd.LayoutUnit(), 5*rd.LayoutUnit()), width, 0)
			require.InDelta(t, max(rd.LayoutUnit(), lh, vh), height, 0)
			require.InDelta(t, 3, rd.TextScale, 0)
		})
	}
}

func TestCalcFloatPrecision(t *testing.T) {
	require.Equal(t, 2, calcFloatPrecision(2, 0.5))
	require.Equal(t, 2, calcFloatPrecision(2, 0))
	require.Equal(t, 4, calcFloatPrecision(2, 0.00001))
	require.Equal(t, 6, calcFloatPrecision(2, 0.0000123456))
	require.Equal(t, 6, calcFloatPrecision(6, 0.00001))
	require.Equal(t, 6, calcFloatPrecision(99, 5))
}

func TestField_SetValueInitial(t *testing.T) {
	t.Run("InitialValueKeepsFirstDefault", func(t *testing.T) {
		w := rasm.Init(&Number{Value: 0.5})
		require.InDelta(t, 0.5, w.Defval, 0)
		w.SetValueInitial(2)
		require.InDelta(t, 2.0, w.Value, 0)

		w.SetRange(0, 1)
		w.SetValueInitial(2)
		require.InDelta(t, 1.0, w.Value, 0)
		w.SetValueSilent(-1)
		require.Zero(t, w.Value)
		w.Reset()
		require.InDelta(t, 0.5, w.Value, 0)
	})
	t.Run("IntegerValueRounds", func(t *testing.T) {
		w := rasm.Init(&Number{Value: 1.6, Integer: true})
		require.InDelta(t, 2.0, w.Value, 0)
		w.SetValueInitial(1.4)
		require.InDelta(t, 1.0, w.Value, 0)
	})
}

func TestField_SetValue(t *testing.T) {
	t.Run("CustomWidgetProperties", func(t *testing.T) {
		w := rasm.Init(&Number{})
		w.SetRange(-2, 4)
		w.SetValue(8)
		require.InDelta(t, 4.0, w.Value, 0)
		require.InDelta(t, 4.0, w.Vmax, 0)
		w.SetPrecision(99)
		require.Equal(t, 99, w.Precision)
	})
	t.Run("NoChangeSetValueIsSilent", func(t *testing.T) {
		w := rasm.Init(&Number{})

		w.BeforeChange = func() { t.Error("unexpected change notification") }
		w.SetValueInitial(1)
		w.SetValue(1)
		w.SetValueSilent(2)
		require.InDelta(t, 2.0, w.Value, 0)
	})
	t.Run("ChangedPayloadCarriesValue", func(t *testing.T) {
		w := rasm.Init(&Number{})
		s := coretest.New(w, 240, 40)

		defer s.Close()

		var got float64

		s.Ctx.Tap = func(e rasm.Event) {
			if ev, ok := e.(rasm.ChangeEvent); ok {
				got = ev.A
			}
		}

		w.SetValue(3.5)
		require.InDelta(t, 3.5, got, 0)
	})
	t.Run("SetValueComparesTheClampedValue", func(t *testing.T) {
		n := rasm.Init(&Number{Value: 10, Vmax: 10.0, HasMax: true, Step: 0.4})
		s := coretest.New(n, 240, 40)

		defer s.Close()

		changes := 0

		n.BeforeChange = func() { changes++ }

		s.Click(230, 20, 0)

		undo, _ := s.Ctx.History.Depth()
		require.Zero(t, undo)
		require.Zero(t, changes)
		require.InDelta(t, 10.0, n.Value, 0)

		s.Click(10, 20, 0)

		undo, _ = s.Ctx.History.Depth()
		require.Equal(t, 1, undo)
		require.Equal(t, 1, changes)
		require.True(t, s.Ctx.History.Undo())

		changes = 0

		s.Click(230, 20, 0)

		_, redo := s.Ctx.History.Depth()
		require.Equal(t, 1, redo)

		n.SetInteger(true)
		n.SetValueSilent(3)
		s.Click(230, 20, 0)
		require.InDelta(t, 3.0, n.Value, 0)
		require.Zero(t, changes)
	})
}

func TestNumber_SetStep(t *testing.T) {
	w := rasm.Init(&Number{})
	w.SetRange(-4, 12)
	w.SetStep(0.25)
	w.SetPrecision(5)

	require.InDelta(t, -4.0, w.Vmin, 0)
	require.InDelta(t, 12.0, w.Vmax, 0)
	require.InDelta(t, 0.25, w.Step, 0)
	require.Equal(t, 5, w.Precision)
	require.True(t, w.HasMin)
	require.True(t, w.HasMax)

	var nilNumber *Number

	nilNumber.SetRange(0, 1)
	nilNumber.SetStep(1)
	nilNumber.SetPrecision(0)
}

func TestField_Display(t *testing.T) {
	num := rasm.Init(&Number{})

	num.Value = 1.25
	require.Equal(t, "1.250", num.Display())

	num.Integer = true
	num.Value = 2.6
	require.Equal(t, "3", num.Display(), "integers round to nearest")

	num.Suffix = " px"
	require.Equal(t, "3 px", num.Display(), "integers keep the suffix")

	unit := rasm.Init(&Number{})

	unit.Value = 1.25
	unit.Suffix = " m"
	require.Equal(t, "1.25 m", unit.Display(), "trailing zeros stripped")

	deg := rasm.Init(&Number{})

	deg.Value = 90
	deg.Suffix = "°"
	require.Equal(t, "90°", deg.Display())
}

func TestField_FromText(t *testing.T) {
	t.Run("input units convert to the displayed unit", func(t *testing.T) {
		w := rasm.Init(
			&Number{
				Label:  text.Text{String: "Length"},
				Suffix: " m",
				Units:  map[string]float64{"cm": 0.01, "mm": 0.001},
			},
		)
		ctx := rasm.NewContext(w)

		defer ctx.Free()

		_, drawErr := ctx.Render(gpu.NewRaster(220, 40), 220, 40, true)
		require.NoError(t, drawErr)
		require.True(t, w.FromText("2 * 125cm"))
		require.Equal(t, "2.5 m", w.Display())
		require.True(t, w.FromText("250 mm"))
		require.False(t, w.FromText("100 kg"))
		require.InDelta(t, 0.25, w.Value, 0)
	})

	n := rasm.Init(&Number{})

	n.Suffix = " m"
	require.True(t, n.FromText("2.5 m"), "the suffix comes off")
	require.InDelta(t, 2.5, n.Value, 1e-12)

	require.True(t, n.FromText("1/3 + 2**2"))
	require.InDelta(t, 1.0/3.0+4.0, n.Value, 1e-12)

	before := n.Value
	require.False(t, n.FromText("1 +"), "a bad expression is no number")
	require.InDelta(t, before, n.Value, 0)

	require.False(t, n.FromText("1/0"), "a division by zero is no number")
	require.InDelta(t, before, n.Value, 0)

	i := rasm.Init(&Number{})

	i.Integer = true
	require.True(t, i.FromText("7"))
	require.InDelta(t, 7.0, i.Value, 0)
}

func TestNumber_Snap(t *testing.T) {
	integer := rasm.Init(&Number{})

	integer.Integer = true
	integer.Vmin, integer.Vmax = -100, 100
	require.InDelta(t, 20.0, integer.Snap(27, input.Ctrl), 1e-12)
	require.InDelta(t, 0.0, integer.Snap(27, input.Ctrl|input.Shift), 1e-12)

	float := rasm.Init(&Number{})

	float.Vmin, float.Vmax = 0, 1
	require.InDelta(t, 0.4, float.Snap(0.37, input.Ctrl), 1e-12)
	require.InDelta(t, 0.37, float.Snap(0.37, input.Ctrl|input.Shift), 1e-12)

	float.Vmax = 1.04 // off the 0.1 snap grid, so the limit guard is visible
	require.InDelta(t, 1.04, float.Snap(1.04, input.Ctrl), 1e-12, "a limit never snaps")

	wide := rasm.Init(&Number{})

	wide.Vmin, wide.Vmax = 0, 100
	require.InDelta(t, 37.0, wide.Snap(37.4, input.Ctrl), 1e-12, "unbounded floats snap as 20 wide")

	deg := rasm.Init(&Number{})

	deg.Vmin, deg.Vmax = 0, 360
	deg.Suffix = "°"
	require.InDelta(t, 40.0, deg.Snap(37.4, input.Ctrl), 1e-12, "degrees keep their range")

	require.InDelta(t, 0.374, float.Snap(0.374, 0), 1e-12, "no input.Ctrl, no snap")
}

func TestField_Activate(t *testing.T) {
	w := rasm.Init(&Number{})

	w.Value = 123456789
	w.Activate()

	s := coretest.New(w, 80, 24)

	defer s.Close()

	require.True(t, w.Edit.Ime.CaretValid)
	require.Positive(t, w.Edit.Scroll)

	scroll := w.Edit.Scroll

	s.Frame()
	require.InDelta(t, scroll, w.Edit.Scroll, 1e-6)
}

func TestField_Press(t *testing.T) {
	t.Run("edit opened before mount", func(t *testing.T) {
		w := rasm.Init(&Number{})

		w.Value = 123456
		w.Activate()

		s := coretest.New(w, 300, 40)

		defer s.Close()

		require.Nil(t, s.Ctx.Focus)
		s.Click(s.Ctx.RD.Pad(), 20, 0)
		s.Ctx.Layout()
		require.Zero(t, w.Edit.Caret)
		require.Equal(t, s.Ctx.RD.Pad(), w.Edit.Ime.CaretX)
	})
	t.Run("CaretMatchesPaintedScroll", func(t *testing.T) {
		click := func(paint bool) int {
			w := rasm.Init(&Number{})
			s := coretest.New(w, 80, 24)

			defer s.Close()

			s.Frame()
			w.Activate()
			s.Key(strings.Repeat("1234567890", 6), "", 0)

			if paint {
				s.Frame()
			}

			s.Click(10, 12, 0)

			return w.Edit.Caret
		}

		painted := click(true)
		require.Positive(t, painted)
		require.Less(t, painted, 60)
		require.Equal(t, painted, click(false))
	})
	t.Run("NumberDragKeepsPressTarget", func(t *testing.T) {
		ctx, n := numberRig(t)
		other := rasm.Init(&Number{})
		rasm.As[*column.Column](ctx.Root()).Add(other)

		ctx.WinH, ctx.Root().H = 120, 120
		ctx.Layout()

		n.Vmin, n.Vmax = 0, 100
		n.SetValue(50)

		x, y := n.X+n.W/2, n.Y+n.H/2

		oy := other.Y + other.H/2

		var wx, wy int

		ctx.SetHost(rasm.HostFuncs{WarpFunc: func(x, y int) { wx, wy = x, y }})

		ctx.Press(x, y, 0)
		ctx.Motion(x+30, y, 0)

		first := n.Value

		ctx.Motion(x+40, oy, 0)
		require.Greater(t, n.Value, first)
		require.Same(t, n.BaseWidget(), ctx.Hover)
		require.Equal(t, [2]int{x, y}, [2]int{ctx.PointerX, ctx.PointerY})

		ctx.Motion(ctx.WinW+10, oy, 0)

		before := n.Value

		ctx.Motion(ctx.WinW+12, oy, 0)

		edge := n.Value
		require.Less(t, edge-before, 1.0)
		ctx.Motion(wx, wy, 0)
		require.InDelta(t, edge, n.Value, 0)
		ctx.Motion(wx-10, wy, 0)
		require.Less(t, n.Value, edge)

		ctx.Release(wx-10, wy, 0)
		require.Equal(t, [2]int{x, y}, [2]int{wx, wy})
		ctx.Motion(x, oy, 0)
		require.Same(t, other.BaseWidget(), ctx.Hover)
	})

	t.Run("NumberCtrlClickBeginsEdit", func(t *testing.T) {
		ctx, n := numberRig(t)
		n.SetValue(3.5)
		require.Equal(t, 1, n.Press(&input.Event{Mods: input.Ctrl}))
		require.NotNil(t, n.Edit)
		require.Equal(t, -1, n.dragMode)
		require.Same(t, n.BaseWidget(), ctx.Focus)
		require.Equal(t, "3.500", n.Edit.Text)
		require.Equal(t, 0, n.Edit.Anchor)
		require.Equal(t, len(n.Edit.Text), n.Edit.Caret)
	})
}

func TestNumber_DragValue(t *testing.T) {
	intNode := rasm.Init(&Number{})

	intNode.Integer = true
	intNode.Vmin, intNode.Vmax = 0, 10
	intNode.dragStart, intNode.dragX0 = 5, 100
	require.InDelta(t, 10.0, intNode.dragValue(200, 0), 1e-12)
	require.InDelta(t, 116.0, intNode.dragX0, 1e-12, "the start point moved past the limit")
	require.InDelta(t, 9.0, intNode.dragValue(190, 0), 1e-12, "dragging back responds at once")

	float := rasm.Init(&Number{})

	float.Vmin, float.Vmax = 0, 1
	float.Step = 0.01
	float.dragStart, float.dragX0 = 0.9, 100
	require.InDelta(t, 1.0, float.dragValue(120, 0), 1e-12)
	require.InDelta(t, 110.0, float.dragX0, 1e-9)
	require.InDelta(t, 0.99, float.dragValue(119, 0), 1e-9)
}

func TestField_Key(t *testing.T) {
	_, n := numberRig(t)
	n.SetValue(3.5)
	n.Press(&input.Event{Mods: input.Ctrl})
	require.NotNil(t, n.Edit)

	n.Key(&input.Event{Text: "2.5", Keysym: "2"})
	require.Equal(t, "2.5", n.Edit.Text)
	require.InDelta(t, 3.5, n.Value, 1e-12, "typing does not touch the value yet")

	require.Equal(t, 1, n.Key(&input.Event{Keysym: "Return"}))
	require.Nil(t, n.Edit)
	require.InDelta(t, 2.5, n.Value, 1e-12)
}

func TestLinkFields(t *testing.T) {
	t.Run("Relink on change", func(t *testing.T) {
		a, b, c := rasm.Init(&Number{Value: 10}), rasm.Init(&Number{Value: 20}), rasm.Init(&Number{Value: 30})
		fields := []*Field{&a.Field, &b.Field, &c.Field}
		LinkFields(fields)

		s := coretest.New(rasm.Init(&column.Column{Content: []rasm.Widget{a, b, c}}), 300, 120)

		defer s.Close()

		s.Frame()

		b.BeforeChange = func() { LinkFields(fields) }

		s.Press(150, 10, input.Alt)
		s.Motion(190, 10, input.Alt)
		s.Release(190, 10, input.Alt)
		require.InDelta(t, 30, c.Value, 0)
	})

	t.Run("Detach on scrub start", func(t *testing.T) {
		root := rasm.Init(&column.Column{})
		a, b := rasm.Init(&Number{Value: 10}), rasm.Init(&Number{Value: 20})
		root.Add(a)
		root.Add(b)
		LinkFields([]*Field{&a.Field, &b.Field})

		s := coretest.New(root, 300, 120)

		defer s.Close()

		s.Frame()

		b.OnScrubStart = func() func() {
			root.Remove(b)

			return nil
		}

		s.Press(150, 10, input.Alt)
		s.Motion(190, 10, input.Alt)
		s.Cancel(0)
		require.InDelta(t, 20, b.Value, 0)
		require.Nil(t, b.rollback)
	})

	for _, mode := range []string{"disabled", "hidden", "removed", "freed", "relinked", "foreign", "callback", "cancel", "during", "history"} {
		t.Run(mode, func(t *testing.T) {
			a, b := rasm.Init(&Number{Value: 10}), rasm.Init(&Number{Value: 20})
			LinkFields([]*Field{&a.Field, &b.Field})

			root := rasm.Init(&column.Column{Content: []rasm.Widget{a, b}})
			s := coretest.New(root, 300, 100)

			defer s.Close()

			s.Frame()

			s.Ctx.History.Limit = 1

			mods := input.Alt

			switch mode {
			case "disabled":
				b.SetEnabled(false)
			case "hidden":
				b.SetVisible(false)
			case "removed":
				root.Remove(b)
			case "freed":
				b.Free()
			case "relinked":
				LinkFields([]*Field{&b.Field})
			case "foreign":
				root.Remove(b)

				other := coretest.New(b, 300, 100)

				defer other.Close()

				other.Frame()
			case "callback":
				a.BeforeChange = func() { root.Remove(b) }
			case "cancel":
				mods = 0
			}

			s.Press(150, 10, mods)
			s.Motion(190, 10, mods)
			require.Greater(t, a.Value, 10.0)

			if mode == "during" {
				require.Greater(t, b.Value, 20.0)
				root.Remove(b)
				root.Add(b)
				b.SetValue(77)
				s.Motion(210, 10, mods)
				s.Cancel(0)
				require.InDelta(t, 77, b.Value, 0)

				return
			}

			if mode == "cancel" {
				b.SetValue(77)
				s.Cancel(0)
				require.InDelta(t, 77, b.Value, 0)

				return
			}

			s.Motion(210, 10, mods)
			s.Release(210, 10, mods)

			if mode != "history" {
				require.InDelta(t, 20, b.Value, 0)

				return
			}

			end := []float64{a.Value, b.Value}

			depth, _ := s.Ctx.History.Depth()
			require.Equal(t, 2, depth)
			require.Greater(t, b.Value, 20.0)
			require.True(t, s.Ctx.History.Undo())
			require.Equal(t, []float64{10, 20}, []float64{a.Value, b.Value})
			require.True(t, s.Ctx.History.Redo())

			redone := []float64{a.Value, b.Value}
			require.Equal(t, end, redone)

			root.Remove(b)
			require.True(t, s.Ctx.History.Undo())
			require.InDelta(t, 10, a.Value, 0)
			require.InDelta(t, end[1], b.Value, 0)
		})
	}
}

func TestNumber_Drag(t *testing.T) {
	t.Run("EditBeyond32Fields", func(t *testing.T) {
		root := rasm.Init(&column.Column{})

		fields := make([]*Number, 33)
		for i := range fields {
			fields[i] = rasm.Init(&Number{Value: 10})
			fields[i].SetRange(0, 100)
			root.Add(fields[i])
		}

		ctx := rasm.NewContext(root)

		defer ctx.Free()

		ctx.WinW, ctx.WinH = 200, 1200
		root.W, root.H = ctx.WinW, ctx.WinH
		ctx.Layout()

		first, last := fields[0], fields[32]
		first.Press(&input.Event{X: 100, Y: first.Y + 5})
		first.Drag(&input.Event{X: 100, Y: fields[1].Y + 5, Dy: 20})

		for _, field := range fields[1:] {
			first.Drag(&input.Event{X: 100, Y: field.Y + 5, Dy: 20})
		}

		first.Drag(&input.Event{X: 110, Y: last.Y + 5, Dx: 10})
		first.Drag(&input.Event{X: 120, Y: last.Y + 5, Dx: 10})
		require.Greater(t, last.Value, 10.0)
		first.Release(&input.Event{Dragged: true})
		require.False(t, last.Selected)
	})

	t.Run("AltDragLinkedFields", func(t *testing.T) {
		_, n := numberRig(t)
		peer := rasm.Init(&Number{})
		rasm.As[*column.Column](n.Parent()).Add(peer)
		LinkFields([]*Field{&n.Field, &peer.Field})
		n.SetValue(3)
		peer.SetValue(7)
		n.Press(&input.Event{Mods: input.Alt})
		n.Drag(&input.Event{Mods: input.Alt, X: 40, Dx: 40})
		n.Drag(&input.Event{Mods: input.Alt, X: 70, Dx: 70})

		require.NotEqual(t, 3.0, n.Value)
		require.InDelta(t, 7+n.Value-3, peer.Value, 1e-12)
		n.Cancel()
		require.InDelta(t, 7.0, peer.Value, 0)
	})

	t.Run("MultiDragStopsWhenCallbackRemovesField", func(t *testing.T) {
		for _, action := range []string{"drag", "cancel"} {
			t.Run(action, func(t *testing.T) {
				root := rasm.Init(&column.Column{})
				owner, other := rasm.Init(&Number{}), rasm.Init(&Number{})
				root.Add(owner)
				root.Add(other)

				ctx := rasm.NewContext(root)

				defer ctx.Free()

				ctx.Grab = owner.BaseWidget()
				owner.dragMode = 3
				owner.Value, other.Value = 5, 9
				owner.multi = []dragField{{owner, 1}, {other, 2}}
				owner.BeforeChange = func() { root.Remove(other) }

				if action == "cancel" {
					owner.Cancel()
				} else {
					owner.Drag(&input.Event{X: 10})
				}

				require.Nil(t, other.Parent())
				require.InDelta(t, 9.0, other.Value, 0)
			})
		}
	})

	t.Run("NumberMultiDragCollectsAndEdits", func(t *testing.T) {
		a := rasm.Init(&Number{})

		b := rasm.Init(&Number{})
		for _, n := range []*Number{a, b} {
			n.Vmin, n.Vmax = 0, 100
		}

		a.Value, b.Value = 10, 20

		root := rasm.Init(&column.Column{})

		a.Label.String = "A"
		b.Label.String = "B"

		root.Add(a)
		root.Add(b)

		ctx := rasm.NewContext(root)
		ctx.SetAnimations(false)

		ctx.WinW, ctx.WinH = 200, 200
		root.X, root.Y, root.W, root.H = 0, 0, 200, 200

		ctx.Layout()

		require.Equal(t, 1, a.Press(&input.Event{X: a.X + 10, Y: a.Y + 5}))
		require.Zero(t, a.dragMode)

		// a mostly vertical drag starts the gesture, collects B under the pointer
		ev := &input.Event{X: a.X + 11, Y: b.Y + 5, Dx: 1, Dy: b.Y - a.Y}
		a.Drag(ev) // the gesture decides: collects the start field
		a.Drag(ev) // and the field under the pointer
		require.Equal(t, 2, a.dragMode)
		require.Equal(t, []dragField{{a, 10}, {b, 20}}, a.multi)
		require.NotZero(t, rasm.StateOf(b)&rasm.STSelect)

		// moving past the x threshold edits them all by the same motion
		ev2 := &input.Event{X: ev.X + 10, Y: b.Y + 5, Dx: 10, Dy: b.Y - a.Y}
		a.Drag(ev2) // crosses the threshold: switch to editing
		require.Equal(t, 3, a.dragMode)

		ev2.X += 10
		a.Drag(ev2)
		require.InDelta(t, 11.0, a.Value, 1e-9)
		require.InDelta(t, 21.0, b.Value, 1e-9)

		// release clears the collection and the selection flags
		require.Equal(t, 1, a.Release(&input.Event{Dragged: true}))
		require.Empty(t, a.multi)
		require.Zero(t, rasm.StateOf(b)&rasm.STSelect)
	})
}

func TestNumber_Cancel(t *testing.T) {
	_, n := numberRig(t)
	linked := rasm.Init(&Number{})

	rasm.As[*column.Column](n.Parent()).Add(linked)
	LinkFields([]*Field{&n.Field, &linked.Field})
	n.SetValue(3)
	linked.SetValue(2)
	n.Press(&input.Event{})
	n.ApplyDrag(&input.Event{Mods: input.Alt}, 7)

	n.Cancel()
	require.InDelta(t, 3.0, n.Value, 1e-12)
	require.InDelta(t, 2.0, linked.Value, 1e-12)
	require.Equal(t, -1, n.dragMode)

	// a multi-drag restores every collected field and drops the selection
	other := rasm.Init(&Number{})

	other.Selected = true
	other.SetValue(9)

	n.multi = []dragField{{other, 4}}
	n.dragMode = 2
	n.Cancel()
	require.InDelta(t, 4.0, other.Value, 1e-12)
	require.False(t, other.Selected)
	require.Empty(t, n.multi)

	// Escape while dragged cancels through the class hook
	t.Run("escape", func(t *testing.T) {
		ctx, n := numberRig(t)
		n.SetValue(5)

		cx, cy := n.X+n.W/2, n.Y+n.H/2
		ctx.Press(cx, cy, 0)
		require.Same(t, n.BaseWidget(), ctx.Grab)
		ctx.Motion(cx+40, cy, 0)

		require.Greater(t, n.Value, 5.0)
		require.Equal(t, 1, ctx.Key("", "Escape", 0))
		require.InDelta(t, 5.0, n.Value, 1e-12)
		require.Equal(t, -1, n.dragMode)
		ctx.Release(cx+40, cy, 0)
	})
}

func TestNumber_MultiDrag(t *testing.T) {
	root := rasm.Init(&column.Column{})
	owner, other := rasm.Init(&Number{}), rasm.Init(&Number{})
	root.Add(owner)
	root.Add(other)

	ctx := rasm.NewContext(root)

	defer ctx.Free()

	ctx.Grab = owner.BaseWidget()
	owner.dragMode = 2
	owner.Selected = true
	other.Selected = true
	owner.multi = []dragField{{owner, 1}, {other, 2}}

	root.Remove(other)

	require.Empty(t, owner.multi)
	require.Equal(t, -1, owner.dragMode)
	require.False(t, owner.Selected)
	require.False(t, other.Selected)
}

func TestNumber_DrawTree(t *testing.T) {
	t.Run("tall field keeps arrow zones and caption bounded", func(t *testing.T) {
		w := rasm.Init(&Number{Label: text.Text{String: "Count"}, Value: 3, Integer: true})
		s := coretest.New(w, 200, 200)

		defer s.Close()

		s.Frame()
		require.Equal(t, int(float32(s.Ctx.RD.Unit())*0.7), w.arrowWidth())
		require.Less(t, 2*w.arrowWidth()+int(text.PlainWidth(s.Ctx.RD, "Count 3"))+2*s.Ctx.RD.Pad(), w.W)
		s.Click(10, 100, 0)
		require.InDelta(t, 2, w.Value, 0)
		s.Click(190, 100, 0)
		require.InDelta(t, 3, w.Value, 0)
		s.Click(30, 100, 0)
		require.NotNil(t, w.Edit)
	})

	t.Run("label color invalidates its painted row", func(t *testing.T) {
		w := rasm.Init(&Number{Label: text.Text{String: "Count"}, Value: 3})
		ctx := coretest.Bind(w)

		defer ctx.Free()

		frame := gpu.NewRaster(200, 32)
		_, err := ctx.Render(frame, 200, 32, true)
		require.NoError(t, err)

		before := append([]uint32(nil), frame.Pixels()...)

		w.Label.SetColor(color.NRGBA{255, 0, 0, 255})

		_, err = ctx.Render(frame, 200, 32, false)
		require.NoError(t, err)
		require.NotEqual(t, before, frame.Pixels())

		w.Label.SetGeometry(rasm.Geom{HasClip: true, Clip: rasm.Pixels(100, 0, 100, 32)})

		_, err = ctx.Render(frame, 200, 32, false)
		require.NoError(t, err)

		full := gpu.NewRaster(200, 32)

		_, err = ctx.Render(full, 200, 32, true)
		require.NoError(t, err)
		require.Equal(t, full.Pixels(), frame.Pixels())
	})

	t.Run("Label survives editing", func(t *testing.T) {
		w := rasm.Init(&Number{Label: text.Text{String: "Count"}, Value: 3, Integer: true})
		s := coretest.New(w, 200, 32)

		defer s.Close()

		s.Frame()
		s.Click(100, 16, 0)
		s.Frame()
		require.NotNil(t, w.Edit)
		require.Equal(t, "Count", w.LabelValue())
		require.Empty(t, w.ValueCaption.String)

		s.Key("5", "5", 0)
		s.Key("", "Return", 0)
		s.Frame()
		require.Equal(t, "Count", w.Label.String)
		require.Equal(t, "5", w.ValueCaption.String)

		w.Label.SetVisible(false)
		s.Frame()
		require.Equal(t, rasm.AlignCenter, w.ValueCaption.Align)
	})

	rd := rasm.NewRenderer()
	r := coretest.Frame(rd, 140, 40)

	num := rasm.Init(&Number{})

	num.Value = 3.5
	num.X, num.Y, num.W, num.H = 10, 10, 100, 20
	num.DrawTree(rd)
	require.Equal(t, uint32(0x00545454), pixel(r, num.X+num.W/2, num.Y+3),
		"the number field's inner color")
}

func TestNumber_Init(t *testing.T) {
	t.Run("Default and zero decimal places", func(t *testing.T) {
		n := rasm.Init(&Number{Value: 1.25, Precision: NoDecimals})
		require.Equal(t, "1", n.Display())

		n.Precision = 0
		require.Equal(t, "1.250", n.Display())

		n.Value = .25
		n.Precision = NoDecimals
		require.Equal(t, "0", n.Display())

		n.Suffix = " m"
		require.Equal(t, "0 m", n.Display())
	})

	t.Run("IntegerOption", func(t *testing.T) {
		n := rasm.Init(&Number{
			Label:   text.Text{String: "Count"},
			Value:   5,
			Integer: true,
			Vmin:    0.0,
			HasMin:  true,
			Vmax:    100.0,
			HasMax:  true,
		})
		require.Equal(t, "Count", n.Label.String)
		require.InDelta(t, 5, n.Defval, 1e-9)
		require.True(t, n.HasMin)
		require.True(t, n.HasMax)
		require.InDelta(t, 0, n.Vmin, 1e-9)
		require.InDelta(t, 100, n.Vmax, 1e-9)

		require.Equal(t, "number", n.Type())
		require.InDelta(t, 5, n.Value, 1e-9)
		require.True(t, n.Integer)
		require.InDelta(t, 1, n.Step, 1e-9)
		require.Equal(t, 0, n.Precision)

		// explicit options still win
		n = rasm.Init(&Number{Label: text.Text{String: "Count"}, Value: 2, Integer: true, Precision: 2, Step: 0.5})
		require.InDelta(t, 0.5, n.Step, 1e-9)
		require.Equal(t, 2, n.Precision)
		require.True(t, n.Integer)

		n = rasm.Init(&Number{Label: text.Text{String: "Amount"}, Value: 0.4})
		require.False(t, n.Integer)
		require.False(t, n.HasMin)
		require.False(t, n.HasMax)
		require.InDelta(t, 0.1, n.Step, 1e-9)
		require.Equal(t, "0.400", n.Display())
	})
	t.Run("NumberModes", func(t *testing.T) {
		integer := rasm.Init(&Number{Label: text.Text{String: "Count"}, Value: 4, Integer: true})
		require.True(t, integer.Integer)
		require.InDelta(t, 4.0, integer.Value, 0)
		require.InDelta(t, 1.0, integer.Step, 0)

		decimal := rasm.Init(&Number{Label: text.Text{String: "Amount"}, Value: 0.4})
		require.False(t, decimal.Integer)
		require.InDelta(t, 0.4, decimal.Value, 0)
		require.InDelta(t, 0.1, decimal.Step, 0)
	})
}

func TestEvalNumber(t *testing.T) {
	v, ok := EvalNumber("2*pi")
	require.True(t, ok)
	require.InDelta(t, 6.283185, v, 1e-5)

	v, ok = EvalNumber("1/3 + 2^2")
	require.True(t, ok)
	require.InDelta(t, 1.0/3+4, v, 1e-9)

	_, ok = EvalNumber("not a number")
	require.False(t, ok)

	_, ok = EvalNumber("1/0")

	require.False(t, ok)

	_, ok = EvalNumber("sqrt(-1)")
	require.False(t, ok)
}

func pixel(r *gpu.Raster, x, y int) uint32 {
	return r.Pixels()[y*r.Width()+x]
}

func numberRig(t *testing.T) (*rasm.Context, *Number) {
	t.Helper()

	root := rasm.Init(&column.Column{})
	ctx := rasm.NewContext(root)

	ctx.WinW, ctx.WinH = 160, 40
	root.X, root.Y, root.W, root.H = 0, 0, 160, 40

	n := rasm.Init(&Number{})
	root.Add(n)
	ctx.Layout()

	return ctx, n
}
