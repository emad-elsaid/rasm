// SPDX-License-Identifier: GPL-3.0-or-later
package kit

import (
	"math"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestParseVectorSignsAndHexFractions(t *testing.T) {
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
			require.Equal(t, tc.want, parseVector(tc.in))
		})
	}
	require.True(t, math.IsInf(parseVector("[-inf]")[0], -1))
}

func TestDistributeUsesOnlyUsedWeights(t *testing.T) {
	var w [gridMax]float32
	w[0], w[1], w[5] = 1, 1, 6 // column 5 doesn't exist
	sizes := []int{0, 0}
	distribute(sizes, w[:], 10)
	require.Equal(t, []int{5, 5}, sizes)
}

func TestCanvasDeleteAllClearsBacking(t *testing.T) {
	regionSetup(t)
	c := NewCanvas().BaseWidget()
	CanvasSetItem(c, &CanvasItem{ID: 1, Type: ItemRect, Coords: []float32{0, 0, 10, 10}})
	CanvasSetItem(c, &CanvasItem{ID: 2, Type: ItemRect, Coords: []float32{0, 0, 10, 10}})
	d := canvasOf(c)
	backing := d.items[:2:2]
	require.NotNil(t, backing[0].coords)
	CanvasDelete(c, -1)
	require.Zero(t, CanvasCount(c))

	for _, it := range backing {
		require.Nil(t, it.coords)
		require.Nil(t, it.img)
	}
}
