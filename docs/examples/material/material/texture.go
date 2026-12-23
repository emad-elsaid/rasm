// SPDX-License-Identifier: GPL-3.0-or-later

package material

import (
	"math"
)

// Texture controls the noise used for marble veins.
type Texture struct {
	Scale, Detail, Roughness float64
}

// Marble evaluates the texture at the given coordinates.
func (m Texture) Marble(u, v float64) float64 {
	vein, amplitude, frequency := v*.55, .7, 2.0
	for range 2 + int(math.Round(m.Detail)) {
		vein += amplitude * noise(frequency*u, frequency*(v+vein))

		amplitude *= .35 + .39*m.Roughness
		frequency *= 2
	}

	return .5 + .5*math.Sin(vein*m.Scale*3)
}
