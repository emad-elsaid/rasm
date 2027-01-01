// SPDX-License-Identifier: GPL-3.0-or-later

package reorderable

import (
	"image"
	"runtime"
	"testing"
	"time"
	"weak"

	"github.com/emad-elsaid/rasm/widgets/badge"
	"github.com/emad-elsaid/rasm/widgets/tooltip"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/coretest"
	"github.com/emad-elsaid/rasm/input"
	"github.com/emad-elsaid/rasm/widgets/checkbox"
	"github.com/emad-elsaid/rasm/widgets/column"
	"github.com/emad-elsaid/rasm/widgets/scroll"
	"github.com/emad-elsaid/rasm/widgets/text"
	"github.com/emad-elsaid/rasm/widgets/textarea"
	"github.com/emad-elsaid/rasm/widgets/textfield"
	"github.com/stretchr/testify/require"
)

func TestReorderable_Layout(t *testing.T) {
	rd := rasm.NewRenderer()
	label := &text.Text{String: "one two three four five six seven eight", Wrap: true}
	n := rasm.Init(&Reorderable{Content: []rasm.Widget{label}})
	_, height := rasm.NaturalAtWidth(n, rd, 60+rd.LayoutUnit())
	_, want := rasm.NaturalAtWidth(label, rd, 60)
	require.InDelta(t, want, height, 0.001)
}

func TestReorderable_Init(t *testing.T) {
	t.Run("Layout", func(t *testing.T) {
		row := rasm.Init(&badge.Badge{String: "A", Tooltip: tooltip.Text("Row A")})
		w := rasm.Init(&Reorderable{Content: []rasm.Widget{row}})
		s := coretest.New(w, 240, 100)

		defer s.Close()

		s.Motion(row.X+5, row.Y+5, 0)
		s.Advance(time.Second)
		require.Same(t, &w.Base, s.Ctx.Hover)
		require.True(t, tooltip.Visible(s.Ctx))
		row.SetTooltip(nil)
		require.False(t, tooltip.Visible(s.Ctx))
	})

	var w Reorderable

	w.Init()
	require.Same(t, &w, w.Widget())
	require.Equal(t, "reorderable", w.Type())
}

func TestReorderable_Detach(t *testing.T) {
	w := rasm.Init(
		&Reorderable{Content: []rasm.Widget{rasm.Init(&text.Text{String: "A"}), rasm.Init(&text.Text{String: "B"})}},
	)
	s := coretest.New(rasm.Init(&scroll.Scroll{Content: w}), 200, 16)

	defer s.Close()

	ref := func() weak.Pointer[rasm.Base] {
		row := rasm.Init(&text.Text{String: "C"})
		w.Add(row)
		s.Frame()
		require.Greater(t, w.H, 16)
		w.Remove(row)

		return weak.Make(&row.Base)
	}()

	require.Eventually(t, func() bool {
		runtime.GC()

		return ref.Value() == nil
	}, time.Second, 10*time.Millisecond)
}

func TestReorderable_Move(t *testing.T) {
	t.Run("focused editor stays aligned with IME and touch handle", func(t *testing.T) {
		field := rasm.Init(&textfield.TextField{Text: "move this", Live: true})
		other := rasm.Init(&textarea.Textarea{Text: "B", Rows: 5})
		w := rasm.Init(&Reorderable{Content: []rasm.Widget{field, other}})
		s := coretest.New(w, 400, 300)

		defer s.Close()

		s.Ctx.FocusNode(field)
		require.True(t, s.Ctx.ShowTouchOverlay())

		var painted int

		s.Ctx.Trace = &rasm.Trace{Draw: func(n *rasm.Base, _ image.Rectangle) {
			if n == &field.Base {
				painted = n.Y
			}
		}}
		s.Frame()

		initialY := field.Y

		w.Move(0, 1)

		for _, delay := range []time.Duration{0, 100 * time.Millisecond, time.Second} {
			s.Advance(delay)
			s.Frame()

			state, _ := s.Ctx.IME.State()

			require.Greater(t, field.Y, initialY)
			require.Equal(t, field.Y, painted)
			require.Equal(t, painted, state.CaretY)

			layer := s.Ctx.TouchLayer()

			require.Same(t, layer, rasm.Hit(layer, state.CaretX+9, state.CaretY+state.CaretH+9))
		}

		cut := s.Ctx.TouchLayer().ChildBase(0).ChildBase(0)
		x, y := float32(cut.X+cut.W/2), float32(cut.Y+cut.H/2)
		s.Touch(1, input.TouchDown, x, y, 0)
		s.Touch(1, input.TouchUp, x, y, 0)
		require.Equal(t, "move this", s.Clipboard())
		require.Empty(t, field.Text)
	})

	t.Run("nested content moves without changing committed geometry", func(t *testing.T) {
		a := rasm.Init(&text.Text{String: "First"})
		row := rasm.Init(&column.Column{Content: []rasm.Widget{a}})
		w := rasm.Init(&Reorderable{Content: []rasm.Widget{row, rasm.Init(&text.Text{String: "Last"})}})
		s := coretest.New(w, 240, 100)

		defer s.Close()

		var painted int

		s.Ctx.Trace = &rasm.Trace{Draw: func(n *rasm.Base, _ image.Rectangle) {
			if n == &a.Base {
				painted = n.Y
			}
		}}
		s.Frame()

		from := painted

		w.Move(0, 1)
		s.Frame()

		to := a.Y
		require.Greater(t, to, from)

		require.Equal(t, from, painted)
		s.Advance(100 * time.Millisecond)
		s.Frame()
		require.Greater(t, painted, from)
		require.Less(t, painted, to)
		require.Equal(t, to, a.Y)

		s.Advance(time.Second)
		s.Frame()
		require.Equal(t, to, painted)
		require.False(t, s.Ctx.Animating())
	})
}

func TestReorderable_Release(t *testing.T) {
	for _, action := range []string{"drop", "cancel", "outside"} {
		t.Run(action, func(t *testing.T) {
			var moves [][2]int

			first := rasm.Init(&checkbox.Checkbox{Label: text.Text{String: "Bevel"}, Value: 1})
			last := rasm.Init(&text.Text{String: "Smooth"})
			w := rasm.Init(&Reorderable{
				OnMove:  func(from, to int) { moves = append(moves, [2]int{from, to}) },
				Content: []rasm.Widget{first, rasm.Init(&text.Text{String: "Mirror"}), last},
			})
			s := coretest.New(w, 320, 180)

			defer s.Close()

			s.Frame()

			x, y := first.X/2, last.Y+last.H/2
			s.Press(x, first.Y+first.H/2, 0)
			s.Motion(x, y, 0)

			r := s.Frame()
			s.Advance(time.Second)
			s.Frame()
			first.Invalidate()

			var painted bool

			s.Ctx.Trace = &rasm.Trace{Draw: func(n *rasm.Base, _ image.Rectangle) {
				if n == &first.Base {
					painted = true
				}
			}}

			_, err := s.Ctx.Render(r, 320, 180, false)

			require.NoError(t, err)
			require.True(t, painted)
			require.Same(t, &first.Base, w.ChildBase(0))
			require.Empty(t, moves)

			switch action {
			case "cancel":
				s.Cancel(0)
			case "outside":
				s.Release(-1, y, 0)
			case "drop":
				s.Release(x, y, 0)
				s.Frame()
				require.Same(t, &first.Base, w.ChildBase(2))
				require.Greater(t, first.Y, last.Y)
				require.Equal(t, [][2]int{{0, 2}}, moves)
				s.Click(first.X+5, first.Y+first.H/2, 0)
				require.Zero(t, first.Value)
				w.Move(2, 0)
				require.Equal(t, [][2]int{{0, 2}, {2, 0}}, moves)

				return
			}

			require.Empty(t, moves)
			require.Same(t, &first.Base, w.ChildBase(0))
		})
	}
}
