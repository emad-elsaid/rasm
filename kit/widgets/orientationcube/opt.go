// SPDX-License-Identifier: GPL-3.0-or-later

package orientationcube

import "github.com/emad-elsaid/bui-go/kit"

// Opt configures orbit snapping and live camera updates.
type Opt struct {
	kit.Opt
	Snap     float64 // radians per orbit step; zero allows smooth motion
	OnChange func(View)
}
