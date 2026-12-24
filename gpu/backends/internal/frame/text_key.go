// SPDX-License-Identifier: GPL-3.0-or-later

package frame

import (
	"github.com/emad-elsaid/rasm/text"
)

// TextKey identifies a rasterized run within one generation of font resources.
type TextKey struct {
	Generation *text.Generation
	Family     string
	Flags      int
	Size       float32
	Text       string
}
