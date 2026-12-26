// SPDX-License-Identifier: GPL-3.0-or-later

package widgetstate

import (
	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/icons"
)

// ChoiceItems stores ordered item labels.
type ChoiceItems struct {
	rasm.Binding
	Items []string
}

// SetItems replaces the ordered list of item labels.
func (v *ChoiceItems) SetItems(value []string) {
	n := v.OwnerBase()
	n.Stale()

	v.Items = append([]string(nil), value...)
	if s, ok := n.Widget.(interface{ clampItems(int) }); ok {
		s.clampItems(len(value))
	}

	n.Relayout()
	n.Invalidate()
}

// ItemText returns the item at index i or an empty string outside the list.
func (n *ChoiceItems) ItemText(i int) string {
	if n == nil {
		return ""
	}

	items := n.Items
	if i >= 0 && i < len(items) {
		return items[i]
	}

	return ""
}

// ItemIcon asks the widget for an item's icon or returns the zero icon without a provider.
func (n *ChoiceItems) ItemIcon(i int) icons.Icon {
	if n != nil {
		if w, ok := n.OwnerBase().Widget.(interface{ ItemIconAt(int) icons.Icon }); ok {
			return w.ItemIconAt(i)
		}
	}

	return icons.Icon{}
}
