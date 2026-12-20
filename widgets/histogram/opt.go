// SPDX-License-Identifier: GPL-3.0-or-later

package histogram

import (
	"github.com/emad-elsaid/rasm"
)

// Opt sets the plot height and the channel count per bin.
type Opt struct {
	rasm.Opt
	Height   *float64 // widget units; nil uses 5
	Channels int      // 1 (default) luma, 3 interleaved RGB
}
