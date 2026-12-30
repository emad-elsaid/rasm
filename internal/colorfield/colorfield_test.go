// SPDX-License-Identifier: GPL-3.0-or-later

package colorfield

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestHue(t *testing.T) {
	for _, tc := range []struct {
		name      string
		x, y, hue float32
	}{
		{"Bottom", 0, 5, 0},
		{"Left", -5, 0, 0.25},
		{"Top", 0, -5, 0.5},
		{"Right", 5, 0, 0.75},
	} {
		t.Run(tc.name, func(t *testing.T) {
			h := Hue(tc.x, -tc.y)
			require.InDelta(t, tc.hue, h, 1e-6)

			x, y := Offset(h, 5)
			require.InDelta(t, tc.x, x, 1e-5)
			require.InDelta(t, tc.y, y, 1e-5)
		})
	}
}
