// SPDX-License-Identifier: GPL-3.0-or-later

package vectorscope

import "github.com/emad-elsaid/rasm"

// Opt configures the chroma graticule.
type Opt struct {
	rasm.Opt
	SkinToneLine bool
}
