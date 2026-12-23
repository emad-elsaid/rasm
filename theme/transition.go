// SPDX-License-Identifier: GPL-3.0-or-later

package theme

import "time"

// Transition eases out unless Smooth requests ease-in-out; nonpositive durations snap.
type Transition struct {
	Duration time.Duration
	Smooth   bool
}
