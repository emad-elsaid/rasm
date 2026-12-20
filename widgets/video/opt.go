// SPDX-License-Identifier: GPL-3.0-or-later

package video

import "github.com/emad-elsaid/rasm"

// Opt configures video playback and fitting.
type Opt struct {
	rasm.Opt
	Autoplay     *bool // nil enables autoplay
	Loop         bool
	Muted        bool
	Volume       *float64 // nil is 1
	AudioEffects bool
	Poster       string
	Fit          string // fill, contain (default), cover, none, scale-down
	OnState      func(state int)
	OnEnded      func()
}
