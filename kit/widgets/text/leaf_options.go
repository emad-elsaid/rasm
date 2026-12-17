// SPDX-License-Identifier: GPL-3.0-or-later

package text

import "github.com/emad-elsaid/bui-go/kit"

// TextOpts configures TextField, SearchField and HotkeyField.
type TextOpts struct {
	kit.Opts
	Placeholder string
	Icon        string
	Live        bool
	OnChange    func(value string)
}

// NewTextField creates a single-line text field.
func NewTextField(label, value string, options ...TextOpts) *Text {
	o := kit.OneOption(options)

	n := NewText()
	n.configure(label, value, o)

	return n
}

// NewSearchField creates a search box without a default placeholder.
func NewSearchField(value string, options ...TextOpts) *Search {
	o := kit.OneOption(options)
	n := NewSearch()
	n.configure("", value, o)
	if o.Placeholder == "" { // the kit search box defaults to "Search"
		n.SetPlaceholder("")
	}

	return n
}

// HotkeyCapturing reports whether the field is listening for a key combination.
func HotkeyCapturing(n *Hotkey) bool {
	return n != nil && n.capturing
}

// NewHotkeyField creates a key binding captured by a click then a combination.
func NewHotkeyField(label, value string, options ...TextOpts) *Hotkey {
	o := kit.OneOption(options)

	n := NewHotkey()
	n.configure(label, value, o)

	return n
}

func (n *field) configure(label, value string, o TextOpts) {
	o.Apply(n.Widget)
	if label != "" {
		n.SetLabel(label)
	}
	n.SetTextValue(value)
	if o.OnChange != nil {
		cb := o.OnChange
		kit.On(n.Widget, kit.Handlers{Change: func(kit.Widget) { cb(n.Text) }})
	}
}

func (n *Text) configure(label, value string, o TextOpts) {
	n.field.configure(label, value, o)
	if o.Placeholder != "" {
		n.SetPlaceholder(o.Placeholder)
	}
	if o.Icon != "" {
		n.SetIconName(o.Icon)
	}
	if o.Live {
		n.SetLive(true)
	}
}

// TextAreaOpts configures TextArea.
type TextAreaOpts struct {
	kit.Opts
	Rows     int // natural height in lines; 0 keeps the kit's 8
	OnChange func(value string)
}

// NewTextArea creates a multiline text field.
func NewTextArea(value string, options ...TextAreaOpts) *Textarea {
	o := kit.OneOption(options)
	n := NewEmptyTextArea()
	o.Apply(n)
	if o.Rows > 0 {
		n.SetRows(o.Rows)
	}
	n.SetTextValue(value)
	if o.OnChange != nil {
		cb := o.OnChange
		kit.On(n, kit.Handlers{Change: func(kit.Widget) {
			cb(n.TextValue())
		}})
	}

	return n
}
