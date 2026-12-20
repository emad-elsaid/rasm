// SPDX-License-Identifier: GPL-3.0-or-later

package orientationcube

import "github.com/emad-elsaid/rasm"

// Opt configures orbit snapping and live camera updates.
type Opt struct {
	rasm.Opt
	Snap     float64 // radians per orbit step; zero allows smooth motion
	OnChange func(View)
}
