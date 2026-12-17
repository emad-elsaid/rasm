// SPDX-License-Identifier: GPL-3.0-or-later

package split

import (
	"testing"

	"github.com/emad-elsaid/bui-go/kit/widgets/label"
	"github.com/stretchr/testify/require"
)

func TestSplitWeights(t *testing.T) {
	left, right := label.New("left", label.Opt{}), label.New("right", label.Opt{})
	w := New(left, right, Opt{Factor: new(0.25)})
	require.Equal(t, float32(0.25), left.Weight)
	require.Equal(t, float32(0.75), right.Weight)
	w.SetSplit(0.5)
	require.Equal(t, left.Weight, right.Weight)
	require.Equal(t, float32(0.5), w.Split)
}
