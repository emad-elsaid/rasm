// SPDX-License-Identifier: GPL-3.0-or-later

package split

import (
	"testing"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/coretest"
	"github.com/emad-elsaid/rasm/input"
	"github.com/emad-elsaid/rasm/widgets/column"
	"github.com/emad-elsaid/rasm/widgets/flex"
	"github.com/emad-elsaid/rasm/widgets/scroll"
	"github.com/emad-elsaid/rasm/widgets/text"
	"github.com/stretchr/testify/require"
)

func TestSplit_Arrange(t *testing.T) {
	t.Run("Short divider stays inside the row", func(t *testing.T) {
		left, right := rasm.Init(&text.Text{Text: "A"}), rasm.Init(&text.Text{Text: "B"})
		w := New(left, right, Opt{Resizable: true})
		s := coretest.New(
			rasm.Init(&column.Column{Content: []rasm.Widget{rasm.Init(&text.Text{}), w, rasm.Init(&text.Text{})}}),
			400,
			200,
		)

		defer s.Close()

		frame := s.Frame()
		x := (left.X + left.W + right.X) / 2

		for _, y := range []int{w.Y - 2, w.Y + w.H + 2} {
			require.Equal(t, coretest.Pixel(frame, x+4, y), coretest.Pixel(frame, x, y))
		}
	})
}

func TestSplit_Resize(t *testing.T) {
	t.Run("Swipe on disabled divider scrolls parent", func(t *testing.T) {
		left, right := rasm.Init(&text.Text{Text: "A"}), rasm.Init(&text.Text{Text: "B"})
		w := New(left, right, Opt{Resizable: true, Disabled: true})
		w.SetGeometry(rasm.Geom{Reqh: 800})

		parent := rasm.Init(&scroll.Scroll{Content: w, Height: 200})
		s := coretest.New(parent, 1010, 200)

		defer s.Close()

		x := float32(left.X + left.W + 2)
		s.Touch(1, input.TouchDown, x, 150, 0)
		s.Touch(1, input.TouchMove, x, 100, 0)
		s.Touch(1, input.TouchMove, x, 50, 0)
		s.Touch(1, input.TouchUp, x, 50, 0)
		require.Positive(t, parent.Scroll)
	})
	t.Run("Narrow pane follows the pointer", func(t *testing.T) {
		left, right := rasm.Init(&text.Text{Text: "A"}), rasm.Init(&text.Text{Text: "B"})
		w := New(left, right, Opt{Resizable: true, Factor: new(0.2)})
		s := coretest.New(w, 400, 100)

		defer s.Close()

		x := (left.X + left.W + right.X) / 2
		start := left.W

		s.Press(x, 40, 0)
		s.Motion(x-6, 40, 0)
		s.Release(x-6, 40, 0)
		s.Frame()
		require.Equal(t, start-6, left.W)
	})
	t.Run("Touch scroll outside divider", func(t *testing.T) {
		left, right := rasm.Init(&text.Text{Text: "A"}), rasm.Init(&text.Text{Text: "B"})
		w := New(left, right, Opt{Resizable: true, Events: true})
		w.SetGeometry(rasm.Geom{Reqh: 800})

		parent := rasm.Init(&scroll.Scroll{Content: w, Height: 200})
		s := coretest.New(parent, 1010, 200)

		defer s.Close()

		require.Same(t, &w.Base, rasm.Hit(parent, 100, 150))
		s.Touch(1, input.TouchDown, 100, 150, 0)
		s.Touch(1, input.TouchMove, 100, 100, 0)
		s.Touch(1, input.TouchMove, 100, 50, 0)
		s.Touch(1, input.TouchUp, 100, 50, 0)
		require.Positive(t, parent.Scroll)
	})

	t.Run("Touch", func(t *testing.T) {
		left, right := rasm.Init(&text.Text{Text: "A"}), rasm.Init(&text.Text{Text: "B"})
		w := New(left, right, Opt{Resizable: true, Factor: new(0.5), Spacing: 10})
		s := coretest.New(w, 1010, 100)

		defer s.Close()

		s.Touch(1, input.TouchDown, 505, 40, 0)
		s.Touch(1, input.TouchMove, 605, 40, 0)
		s.Touch(1, input.TouchUp, 605, 40, 0)
		require.InDelta(t, 0.6, w.Factor(), 1e-6)
	})

	t.Run("Only the handle resizes, cancels and resets", func(t *testing.T) {
		left, right := rasm.Init(&text.Text{Text: "A"}), rasm.Init(&text.Text{Text: "B"})
		w := New(left, right, Opt{Resizable: true, Factor: new(0.5), Spacing: 10, Events: true})
		s := coretest.New(w, 1010, 100)

		defer s.Close()

		require.Same(t, &w.grip.Base, s.Ctx.HitAt(505, 40))
		s.Press(505, 40, 0)
		s.Motion(605, 40, 0)
		require.InDelta(t, 0.6, w.Factor(), 1e-6)
		s.Ctx.CancelPress(0)
		require.InDelta(t, 0.5, w.Factor(), 1e-6)

		s.Press(100, 40, 0)
		s.Motion(200, 40, 0)
		s.Release(200, 40, 0)
		require.InDelta(t, 0.5, w.Factor(), 1e-6)

		w.SetSplit(0.6)
		s.Frame()
		s.Click(100, 40, 0)
		s.Click(100, 40, 0)
		require.InDelta(t, 0.6, w.Factor(), 1e-6)
		s.Click(605, 40, 0)
		s.Click(605, 40, 0)
		require.InDelta(t, 0.5, w.Factor(), 1e-6)
	})
}

func TestNew(t *testing.T) {
	left, right := rasm.Init(&text.Text{Text: "l"}), rasm.Init(&text.Text{Text: "r"})
	w := New(left, right, Opt{Factor: new(0.3)})
	require.Equal(t, "split", w.Type())
	require.InDelta(t, 0.3, w.Factor(), 1e-6)
	require.InDelta(t, 0.3, w.Item(left).Grow, 1e-6)
	require.InDelta(t, 0.7, w.Item(right).Grow, 1e-6)
	w.SetSplit(0.8)
	require.InDelta(t, 0.8, w.Item(left).Grow, 1e-6)
	require.InDelta(t, 0.2, w.Item(right).Grow, 1e-6)

	left2, right2 := rasm.Init(&text.Text{Text: "l"}), rasm.Init(&text.Text{Text: "r"})
	sp2 := New(left2, right2, Opt{})
	require.InDelta(t, 0.4, sp2.Item(left2).Grow, 1e-6)
}

func TestSplit_Factor(t *testing.T) {
	left, right := rasm.Init(&text.Text{Text: "left"}), rasm.Init(&text.Text{Text: "right"})
	w := New(left, right, Opt{})
	w.SetItem(left, flex.Portion(3))
	w.SetItem(right, flex.Portion(1))
	require.InDelta(t, 0.75, w.Factor(), 0)

	w.SetItem(left, flex.Item{})
	w.SetItem(right, flex.Item{})
	require.Zero(t, w.Factor())
}

func TestSplit_SetSplit(t *testing.T) {
	t.Run("Sole pane expands and later rules win", func(t *testing.T) {
		a, b := rasm.Init(&text.Text{Text: "A"}), rasm.Init(&text.Text{Text: "B"})
		w := New(a, b, Opt{Resizable: true, Factor: new(0.0), Spacing: 10})
		s := coretest.New(w, 400, 100)

		defer s.Close()

		w.Remove(b)
		s.Frame()
		require.Equal(t, 400, a.W)
		w.Add(b)
		w.SetItem(a, flex.Portion(3))
		w.SetItem(b, flex.Portion(1))
		s.Frame()
		require.InDelta(t, 0.75, w.Factor(), 1e-6)
	})
	t.Run("Explicit weights replace pending ratio", func(t *testing.T) {
		a, b := rasm.Init(&text.Text{Text: "A"}), rasm.Init(&text.Text{Text: "B"})
		w := New(a, b, Opt{Resizable: true})
		s := coretest.New(w, 400, 100)

		defer s.Close()

		w.Remove(b)
		w.SetSplit(0.3)
		w.Add(b)
		w.SetItem(a, flex.Portion(3))
		w.SetItem(b, flex.Portion(1))
		s.Frame()
		require.InDelta(t, 0.75, w.Factor(), 1e-6)
	})

	for _, side := range []string{"left", "right"} {
		t.Run("Replace "+side, func(t *testing.T) {
			a, b := rasm.Init(&text.Text{Text: "A"}), rasm.Init(&text.Text{Text: "B"})
			w := New(a, b, Opt{Resizable: true, Spacing: 10})
			s := coretest.New(w, 400, 100)

			defer s.Close()

			if side == "left" {
				w.Remove(a)
			} else {
				w.Remove(b)
			}

			w.SetSplit(0.3)
			s.Frame()
			require.Zero(t, w.Divider().W)
			require.InDelta(t, 0.3, w.Factor(), 1e-6)

			if side == "left" {
				w.AddAt(a, 0)
			} else {
				w.Add(b)
			}

			s.Frame()
			require.Equal(t, 10, w.Divider().W)
			require.Equal(t, 117, a.W)
			require.InDelta(t, 0.3, w.Item(a).Grow, 1e-6)
			require.InDelta(t, 0.7, w.Item(b).Grow, 1e-6)
			require.InDelta(t, 0.3, w.Factor(), 1e-6)
		})
	}

	t.Run("collapsed pane does not set height or join corners", func(t *testing.T) {
		a, b := rasm.Init(&text.Text{Text: "A"}), rasm.Init(&text.Text{Text: "B"})
		a.SetGeometry(rasm.Geom{Reqh: 75})
		b.SetGeometry(rasm.Geom{Reqh: 20})

		w := New(a, b, Opt{Align: true})
		w.SetSplit(0)

		rd := rasm.NewRenderer()
		_, h := rasm.Natural(w, rd)
		require.InDelta(t, 20, h, 0)
		rasm.Arrange(w, 0, 0, 100, 20, rd)
		require.Equal(t, rasm.CnrAll, b.Corners)
		w.SetAlign(false)
		w.SetSpacing(12)
		w.SetSplit(1)
		w.SetSplit(0.5)

		rasm.Arrange(w, 0, 0, 100, 20, rd)
		require.Equal(t, 44, a.W)
	})
	t.Run("Endpoints collapse the opposite pane", func(t *testing.T) {
		left, right := rasm.Init(&text.Text{Text: "left"}), rasm.Init(&text.Text{Text: "right"})
		w := New(left, right, Opt{})
		rd := rasm.NewRenderer()

		for _, f := range []float32{0, 1, 0.5} {
			w.SetSplit(f)
			rasm.Arrange(w, 0.25, 0, 300, 40, rd)

			usable := float32(300)
			if f == 0.5 {
				usable -= rd.SpaceX()
			}

			require.InDelta(t, f*usable, left.LayoutRect.W(), 0.001)
			require.InDelta(t, (1-f)*usable, right.LayoutRect.W(), 0.001)
			require.InDelta(t, 0.25, left.LayoutRect.Xmin, 0.001)
			require.InDelta(t, 300.25, right.LayoutRect.Xmax, 0.001)
		}
	})

	left, right := rasm.Init(&text.Text{Text: "left"}), rasm.Init(&text.Text{Text: "right"})
	w := New(left, right, Opt{Factor: new(0.25)})
	require.InDelta(t, float32(0.25), w.Item(left).Grow, 0)
	require.InDelta(t, float32(0.75), w.Item(right).Grow, 0)
	w.SetSplit(0.5)
	require.InDelta(t, w.Item(left).Grow, w.Item(right).Grow, 0)
	require.InDelta(t, float32(0.5), w.Factor(), 0)
}
