// SPDX-License-Identifier: GPL-3.0-or-later

// Package picker shares selection and popup handling between menu controls.
package picker

import (
	"github.com/emad-elsaid/bui-go/kit"
	"github.com/emad-elsaid/bui-go/kit/widgets/menu"
)

// Choice holds the shared selection state of dropdowns and segmented selectors.
type Choice struct {
	kit.Base
	kit.LabelText
	IconOnly bool
	kit.ChoiceItems
	kit.ItemIndex
	kit.IconItems
}

// ToText returns the current item label.
func (n *Choice) ToText() (string, bool) {
	return n.ItemText(int(n.Value)), true
}

// FromText selects the first exact label match.
func (n *Choice) FromText(s string) bool {
	for i, label := range n.Items {
		if label == s {
			n.SetValue(float64(i))

			return true
		}
	}

	return false
}

// StepBy moves toward earlier choices for positive steps and clamps at either end.
func (n *Choice) StepBy(dir int) {
	labels := n.Items
	if len(labels) > 0 {
		n.SetValue(float64(kit.ClampI(int(n.Value)-dir, 0, len(labels)-1)))
	}
}

// Reset restores the default choice index.
func (n *Choice) Reset() {
	n.SetValue(n.Defval)
}

// PopupPick accepts an integer item index from the menu.
func (n *Choice) PopupPick(data any) {
	if idx, ok := data.(int); ok {
		n.SetValue(float64(idx)) // enum menu: the item index
	}
}

// SetIconOnly hides choice labels when enabled.
func (n *Choice) SetIconOnly(on bool) {
	n.Stale()
	if n.IconOnly == on {
		return
	}
	n.IconOnly = on
	n.Relayout()
	n.Invalidate()
}

// OwnsPopup reports whether the node is the parent of an open popup.
func OwnsPopup(n *kit.Base) bool {
	ctx := n.Ctx()
	if ctx == nil {
		return false
	}

	for _, p := range ctx.Popups {
		if p.Parent == n {
			return true
		}
	}

	return false
}

// Configure initializes the labels, selection and change callback.
func Configure(n *Choice, label string, items []string, value string, o menu.ChoiceOpts) {
	o.Apply(n.Widget)
	if label != "" {
		n.SetLabel(label)
	}
	n.SetItems(items)
	if len(o.Icons) > 0 {
		n.SetIconNames(o.Icons)
	}
	if value == "" {
		n.SetValueInitial(-1)
	} else {
		for i, it := range items {
			if it == value {
				n.SetValueInitial(float64(i))
				break
			}
		}
	}
	n.SetDefault(n.Value)
	if o.OnChange != nil {
		cb := o.OnChange
		kit.On(n.Widget, kit.Handlers{Change: func(kit.Widget) { cb(n.ItemText(int(n.Value))) }})
	}
}

// OpenMenu dispatches to the context menu opener or falls back to a standard menu.
func OpenMenu(ctx *kit.Context, owner *kit.Base, items []kit.MenuItem, title, current string, x, y int) {
	if ctx.ContextMenuOpener != nil {
		ctx.ContextMenuOpener(ctx, owner, items, title, current, x, y)

		return
	}

	menu.OpenMenu(ctx, owner, items, title, current, x, y)
}
