// SPDX-License-Identifier: GPL-3.0-or-later

package widgets

import (
	"github.com/emad-elsaid/rasm"
)

// IsCollapsed reports whether content is folded.
func (v *Disclosure) IsCollapsed() bool {
	return v.Collapsed
}

// SetCollapsed hides or reveals collapsible content.
func (v *Disclosure) SetCollapsed(on bool) {
	n := v.OwnerBase()
	n.UpdateStyle(&v.Collapsed, on, true)
}

// Disclosure controls whether a panel or graph node shows its contents.
type Disclosure struct {
	Collapsed bool
	rasm.Binding
}
