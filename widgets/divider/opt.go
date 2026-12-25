// SPDX-License-Identifier: GPL-3.0-or-later

package divider

import "github.com/emad-elsaid/rasm"

// Opt configures a draggable vertical divider.
type Opt struct {
	rasm.Opt
	Tooltip rasm.Widget
	OnPress func()
	OnDrag  func(dx int) // Horizontal travel in pixels from the press; zero on cancellation.
	OnReset func()
}
