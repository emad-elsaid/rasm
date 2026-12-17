// SPDX-License-Identifier: GPL-3.0-or-later

package menus

import "github.com/emad-elsaid/bui-go/kit"

// ChoiceOpts configures Dropdown and EnumRow.
type ChoiceOpts struct {
	kit.Opts
	Icons    []string // parallel to the items; "" leaves an item iconless
	OnChange func(value string)
}

// DropdownOpts configures Dropdown.
type DropdownOpts struct {
	ChoiceOpts
	IconOnly bool
}

// NewDropdown creates an enum menu button; value is the selected item text.
func NewDropdown(label string, items []string, value string, options ...DropdownOpts) *Dropdown {
	o := kit.OneOption(options)
	n := NewEmptyDropdown()
	n.configure(label, items, value, o.ChoiceOpts)
	if o.IconOnly {
		n.SetIconOnly(true)
	}

	return n
}

// EnumOpts configures EnumRow.
type EnumOpts struct {
	ChoiceOpts
	Vertical bool
	IconOnly bool
}

// NewEnumRow creates joined radio buttons.
func NewEnumRow(label string, items []string, value string, options ...EnumOpts) *Enum {
	o := kit.OneOption(options)
	n := NewEnum()
	n.configure(label, items, value, o.ChoiceOpts)
	if o.Vertical {
		n.SetVertical(true)
	}
	if o.IconOnly {
		n.SetIconOnly(true)
	}

	return n
}

func (n *choice) configure(label string, items []string, value string, o ChoiceOpts) {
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

// SetVertical stacks the enum choices vertically.
func (w *Enum) SetVertical(on bool) {
	w.Stale()
	if w.Vertical == on {
		return
	}
	w.Vertical = on
	w.Relayout()
	kit.Invalidate(w)
}
