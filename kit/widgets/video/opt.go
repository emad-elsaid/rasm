// SPDX-License-Identifier: GPL-3.0-or-later

package video

import (
	"io/fs"

	"github.com/emad-elsaid/bui-go/kit"
)

// Opt configures video playback and fitting.
type Opt struct {
	kit.Opt
	FS           fs.FS
	Autoplay     *bool // nil plays, upstream's default
	Loop         bool
	Muted        bool
	Volume       *float64 // nil is 1
	AudioEffects bool
	Controls     bool
	Poster       string
	Fit          string // fill, contain (default), cover, none, scale-down
	OnState      func(state int)
	OnEnded      func()
}
