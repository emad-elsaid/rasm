// SPDX-License-Identifier: GPL-3.0-or-later

package split

import (
	"testing"

	"github.com/emad-elsaid/rasm/widgets/label"
	"github.com/stretchr/testify/require"
)

func TestNew(t *testing.T) {
	left, right := label.New("l", label.Opt{}), label.New("r", label.Opt{})
	sp := New(left, right, Opt{Factor: new(0.3)})
	require.Equal(t, "split", sp.Type())
	require.InDelta(t, 0.3, sp.Split, 1e-6)
	require.InDelta(t, 0.3, left.Weight, 1e-6)
	require.InDelta(t, 0.7, right.Weight, 1e-6)
	sp.SetSplit(0.8)
	require.InDelta(t, 0.8, left.Weight, 1e-6)
	require.InDelta(t, 0.2, right.Weight, 1e-6)

	left2, right2 := label.New("l", label.Opt{}), label.New("r", label.Opt{})
	New(left2, right2, Opt{})
	require.InDelta(t, 0.4, left2.Weight, 1e-6)
}

func TestSplit_SetSplit(t *testing.T) {
	left, right := label.New("left", label.Opt{}), label.New("right", label.Opt{})
	w := New(left, right, Opt{Factor: new(0.25)})
	require.InDelta(t, float32(0.25), left.Weight, 0)
	require.InDelta(t, float32(0.75), right.Weight, 0)
	w.SetSplit(0.5)
	require.InDelta(t, left.Weight, right.Weight, 0)
	require.InDelta(t, float32(0.5), w.Split, 0)
}
