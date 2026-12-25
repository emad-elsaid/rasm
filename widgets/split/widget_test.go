// SPDX-License-Identifier: GPL-3.0-or-later

package split

import (
	"testing"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/coretest"
	"github.com/emad-elsaid/rasm/input"
	"github.com/emad-elsaid/rasm/widgets/flex"
	"github.com/emad-elsaid/rasm/widgets/label"
	"github.com/emad-elsaid/rasm/widgets/scroll"
	"github.com/stretchr/testify/require"
)

func TestSplit_Drag(t *testing.T) {
	t.Run("Touch scroll outside divider", func(t *testing.T) {
		left, right := label.New("A", label.Opt{}), label.New("B", label.Opt{})
		w := New(left, right, Opt{Resizable: true, Events: true})
		w.SetGeometry(rasm.Geom{Reqh: 800})

		parent := scroll.New(w, scroll.Opt{Height: 200})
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
		left, right := label.New("A", label.Opt{}), label.New("B", label.Opt{})
		w := New(left, right, Opt{Resizable: true, Factor: new(0.5), Spacing: new(10)})
		s := coretest.New(w, 1010, 100)

		defer s.Close()

		s.Touch(1, input.TouchDown, 505, 40, 0)
		s.Touch(1, input.TouchMove, 605, 40, 0)
		s.Touch(1, input.TouchUp, 605, 40, 0)
		require.InDelta(t, 0.6, w.Factor(), 1e-6)
	})

	left, right := label.New("A", label.Opt{}), label.New("B", label.Opt{})
	w := New(left, right, Opt{Resizable: true, Factor: new(0.5), Spacing: new(10)})
	rd := rasm.NewRenderer()
	rasm.Arrange(w, 0, 0, 1010, 100, rd)

	gap := &input.Event{X: 505, Y: 40}
	move := &input.Event{X: 605, Y: 40, Dx: 100}

	require.Same(t, &w.Base, rasm.Hit(w, gap.X, gap.Y))
	w.Press(gap)
	w.Drag(move)
	require.InDelta(t, 0.6, w.Factor(), 1e-6)
	w.Cancel()
	require.InDelta(t, 0.5, w.Factor(), 1e-6)

	w.SetEvents(true)

	outside := &input.Event{X: 100, Y: 40}
	require.Same(t, &w.Base, rasm.Hit(w, outside.X, outside.Y))
	w.Press(outside)
	w.Drag(move)
	require.InDelta(t, 0.5, w.Factor(), 1e-6)

	w.SetSplit(0.6)
	rasm.Arrange(w, 0, 0, 1010, 100, rd)
	w.Dbl(outside)
	require.InDelta(t, 0.6, w.Factor(), 1e-6)
	w.Dbl(move)
	require.InDelta(t, 0.5, w.Factor(), 1e-6)
}

func TestNew(t *testing.T) {
	left, right := label.New("l", label.Opt{}), label.New("r", label.Opt{})
	w := New(left, right, Opt{Factor: new(0.3)})
	require.Equal(t, "split", w.Type())
	require.InDelta(t, 0.3, w.Factor(), 1e-6)
	require.InDelta(t, 0.3, w.Item(left).Grow, 1e-6)
	require.InDelta(t, 0.7, w.Item(right).Grow, 1e-6)
	w.SetSplit(0.8)
	require.InDelta(t, 0.8, w.Item(left).Grow, 1e-6)
	require.InDelta(t, 0.2, w.Item(right).Grow, 1e-6)

	left2, right2 := label.New("l", label.Opt{}), label.New("r", label.Opt{})
	sp2 := New(left2, right2, Opt{})
	require.InDelta(t, 0.4, sp2.Item(left2).Grow, 1e-6)
}

func TestSplit_Factor(t *testing.T) {
	left, right := label.New("left", label.Opt{}), label.New("right", label.Opt{})
	w := New(left, right, Opt{})
	w.SetItem(left, flex.Portion(3))
	w.SetItem(right, flex.Portion(1))
	require.InDelta(t, 0.75, w.Factor(), 0)

	w.SetItem(left, flex.Item{})
	w.SetItem(right, flex.Item{})
	require.Zero(t, w.Factor())
}

func TestSplit_SetSplit(t *testing.T) {
	t.Run("collapsed pane does not set height or join corners", func(t *testing.T) {
		a, b := label.New("A", label.Opt{}), label.New("B", label.Opt{})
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
		left, right := label.New("left", label.Opt{}), label.New("right", label.Opt{})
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

	left, right := label.New("left", label.Opt{}), label.New("right", label.Opt{})
	w := New(left, right, Opt{Factor: new(0.25)})
	require.InDelta(t, float32(0.25), w.Item(left).Grow, 0)
	require.InDelta(t, float32(0.75), w.Item(right).Grow, 0)
	w.SetSplit(0.5)
	require.InDelta(t, w.Item(left).Grow, w.Item(right).Grow, 0)
	require.InDelta(t, float32(0.5), w.Factor(), 0)
}
