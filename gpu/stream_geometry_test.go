// SPDX-License-Identifier: GPL-3.0-or-later

package gpu

import (
	"math"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestCurveSegs(t *testing.T) {
	const r = 8192

	for _, tc := range []struct {
		name  string
		sweep float64
		n     int
	}{
		{"corner", math.Pi / 2, arcSegs(r)},
		{"ellipse", 2 * math.Pi, circleSegs(1, r)},
		{"stroke", 2 * math.Pi, curveSegs(r, 2*math.Pi, 6, 16)},
		{"line cap", 2 * math.Pi, curveSegs(r, 2*math.Pi, 24, 16)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			require.LessOrEqual(t, r*(1-math.Cos(tc.sweep/(2*float64(tc.n)))), 1.0/1024)
		})
	}

	require.LessOrEqual(t, circleSegs(math.MaxFloat32, 1)*3*24, 1<<20)
}
