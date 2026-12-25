// SPDX-License-Identifier: GPL-3.0-or-later

package widgets

import (
	"math"

	"github.com/emad-elsaid/rasm"
)

// Sweep samples a stroke at two-pixel intervals, skipping the owner and disabled controls.
func Sweep(owner *rasm.Base, x0, y0, x, y int, apply func(*rasm.Base) bool) bool {
	ctx := owner.Ctx()
	if ctx == nil {
		return false
	}

	dx, dy := float64(x-x0), float64(y-y0)
	steps := max(int(math.Hypot(dx, dy)/2), 1)
	changed := false

	for i := 0; i <= steps; i++ {
		sx := x0 + int(math.Round(dx*float64(i)/float64(steps)))
		sy := y0 + int(math.Round(dy*float64(i)/float64(steps)))
		target := ctx.HitAt(sx, sy)

		if target != nil && target != owner && target.Enabled() && apply(target) {
			changed = true

			if ctx.Grab != owner {
				break
			}
		}
	}

	return changed
}
