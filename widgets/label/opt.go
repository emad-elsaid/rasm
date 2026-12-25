// SPDX-License-Identifier: GPL-3.0-or-later

package label

import (
	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/icons"
)

// Opt configures Label.
type Opt struct {
	rasm.Opt
	Tooltip   rasm.Widget
	Icon      icons.Icon
	Align     int
	Color     *rasm.Color
	Muted     bool // Reduce theme text opacity for supporting labels; explicit Color takes precedence.
	Bold      bool
	Padded    bool // Use control padding for text without an icon.
	CaptionOf *rasm.Base
}
