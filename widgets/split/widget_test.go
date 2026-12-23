// SPDX-License-Identifier: GPL-3.0-or-later

package split

import (
	"testing"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/widgets/label"
	"github.com/stretchr/testify/require"
)

func TestNew(t *testing.T) {
	left, right := label.New("l", label.Opt{}), label.New("r", label.Opt{})
	sp := New(left, right, Opt{Factor: new(0.3)})
	require.Equal(t, "split", sp.Type())
	require.InDelta(t, 0.3, sp.Factor(), 1e-6)
	require.InDelta(t, 0.3, left.Weight, 1e-6)
	require.InDelta(t, 0.7, right.Weight, 1e-6)
	sp.SetSplit(0.8)
	require.InDelta(t, 0.8, left.Weight, 1e-6)
	require.InDelta(t, 0.2, right.Weight, 1e-6)

	left2, right2 := label.New("l", label.Opt{}), label.New("r", label.Opt{})
	New(left2, right2, Opt{})
	require.InDelta(t, 0.4, left2.Weight, 1e-6)
}

func TestSplit_Factor(t *testing.T) {
	left, right := label.New("left", label.Opt{}), label.New("right", label.Opt{})
	w := New(left, right, Opt{})
	left.SetWeight(3)
	right.SetWeight(1)
	require.InDelta(t, 0.75, w.Factor(), 0)

	left.SetWeight(0)
	right.SetWeight(0)
	require.Zero(t, w.Factor())
}

func TestSplit_SetSplit(t *testing.T) {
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
	require.InDelta(t, float32(0.25), left.Weight, 0)
	require.InDelta(t, float32(0.75), right.Weight, 0)
	w.SetSplit(0.5)
	require.InDelta(t, left.Weight, right.Weight, 0)
	require.InDelta(t, float32(0.5), w.Factor(), 0)
}
