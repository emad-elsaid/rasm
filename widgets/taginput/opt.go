// SPDX-License-Identifier: GPL-3.0-or-later

package taginput

import "github.com/emad-elsaid/rasm"

// Opt sets the editor hint and receives a snapshot after each tag change.
type Opt struct {
	rasm.Opt
	Placeholder string
	OnChange    func(tags []string)
}
