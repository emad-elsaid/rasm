// SPDX-License-Identifier: GPL-3.0-or-later

package text

import (
	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/colors"
	"github.com/emad-elsaid/rasm/icons"
)

// Opt configures Text.
type Opt struct {
	rasm.Opt
	Icon      icons.Icon
	Align     int
	Color     *colors.Color
	Muted     bool // Reduce theme text opacity for supporting labels; explicit Color takes precedence.
	Bold      bool
	Wrap      bool // Wrap long paragraphs at the arranged width.
	CaptionOf *rasm.Container
}
