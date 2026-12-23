// SPDX-License-Identifier: GPL-3.0-or-later

package material

import (
	"math"
)

// shared: marble samples reuse a precomputed noise field across pixels and frames.
var field = func() [4096]float64 {
	var values [4096]float64

	for i := range values {
		values[i] = .5 * math.Sin(float64(i)*78.233+float64(i*i))
	}

	return values
}()

func noise(x, y float64) float64 {
	i, j := math.Floor(x), math.Floor(y)
	u, v := x-i, y-j
	row := func(k int) float64 {
		a, b := field[k&4095], field[(k+1)&4095]

		return a + (b-a)*u*u*(3-2*u)
	}
	k := int(i) + int(j)*64
	a, b := row(k), row(k+64)

	return a + (b-a)*v*v*(3-2*v)
}
