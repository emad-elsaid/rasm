// SPDX-License-Identifier: GPL-3.0-or-later

package widgetstate

import (
	"github.com/emad-elsaid/rasm"
)

// IsCollapsed reports whether content is folded.
func (v *Fold) IsCollapsed() bool {
	return v.Collapsed
}

// SetCollapsed hides or reveals collapsible content.
func (v *Fold) SetCollapsed(on bool) {
	n := v.OwnerBase()
	n.UpdateStyle(&v.Collapsed, on, true)
}

// Fold controls whether a panel or graph node shows its contents.
type Fold struct {
	Collapsed bool
	rasm.Binding
}
