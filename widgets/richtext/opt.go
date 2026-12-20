// SPDX-License-Identifier: GPL-3.0-or-later

package richtext

import "github.com/emad-elsaid/rasm"

// Opt configures a read-only document.
type Opt struct {
	rasm.Opt
	OnLink func(string) // Called with the target on a click without selection.
}
