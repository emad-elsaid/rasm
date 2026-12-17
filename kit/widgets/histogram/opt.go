// SPDX-License-Identifier: GPL-3.0-or-later

package histogram

import (
	"github.com/emad-elsaid/bui-go/kit"
)

// Opt sets the plot height and the channel count per bin.
type Opt struct {
	kit.Opt
	Height   *float64 // widget units; nil uses 5
	Channels int      // 1 (default) luma, 3 interleaved RGB
}
