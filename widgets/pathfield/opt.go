// SPDX-License-Identifier: GPL-3.0-or-later

package pathfield

import (
	"github.com/emad-elsaid/rasm"
)

// Opt selects the picker mode and path callbacks.
type Opt struct {
	rasm.Opt
	Align     bool
	Spacing   *int
	Padding   int
	Directory bool
	OnBrowse  func() string // "" means the user picked nothing
	OnChange  func(path string)
}
