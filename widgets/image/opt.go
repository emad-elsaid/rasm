// SPDX-License-Identifier: GPL-3.0-or-later

package image

import (
	"io/fs"

	"github.com/emad-elsaid/rasm"
)

// Opt configures image playback and fitting.
type Opt struct {
	rasm.Opt
	FS    fs.FS
	Fit   string // fill, contain (default), cover, none, scale-down
	Frame *int   // nil plays animations; n holds frame n
}
