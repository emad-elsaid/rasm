// SPDX-License-Identifier: GPL-3.0-or-later

// Package idselector combines data-block selection and renaming controls.
package idselector

import (
	"fmt"
	"slices"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/icons"
	"github.com/emad-elsaid/rasm/internal/scalar"
	"github.com/emad-elsaid/rasm/widgets/button"
	"github.com/emad-elsaid/rasm/widgets/dropdown"
	"github.com/emad-elsaid/rasm/widgets/flex"
	"github.com/emad-elsaid/rasm/widgets/textfield"
	"github.com/emad-elsaid/rasm/widgets/toggle"
	"github.com/emad-elsaid/rasm/widgets/tooltip"
)

// IDSelector combines a data-block name, a browser and a fake-user toggle.
type IDSelector struct {
	rasm.Base
	Browse    dropdown.Dropdown
	Name      textfield.TextField
	FakeUser  toggle.Toggle
	OnChange  func(string)
	OnNew     func(string)
	OnUnlink  func()
	duplicate button.Button
	unlink    button.Button
	layout    flex.Layout
}

// Init binds the controls and selects the name in the browser.
func (w *IDSelector) Init() {
	if w.Widget() != nil {
		return
	}

	if i := slices.Index(w.Browse.Items, w.Name.Text); w.Name.Text != "" && i >= 0 {
		w.Browse.Value = float64(i)
	}

	w.Browse.IconOnly = true
	w.defaults()

	w.duplicate.Icon = icons.Duplicate()
	w.duplicate.Tooltip = tooltip.Text("Duplicate the data-block")
	w.duplicate.OnClick = func() { Duplicate(w) }

	w.unlink.Icon = icons.X()
	w.unlink.Tooltip = tooltip.Text("Unlink the data-block")
	w.unlink.OnClick = func() { Unlink(w) }

	w.layout = flex.Layout{Align: true, Items: []flex.Item{{}, flex.Portion(1)}}
	w.layout.Bind(w, nil)

	rasm.On(w, rasm.Handlers{Change: func(rasm.Widget) {
		if w.OnChange != nil {
			w.OnChange(w.Name.Text)
		}
	}})
	rasm.On(&w.Browse, rasm.Handlers{ChangeArgs: func(rasm.Widget, float64, float64) {
		updateIDSelection(w, w.Browse.ItemText(int(w.Browse.Value)), true)
	}})
	rasm.On(&w.Name, rasm.Handlers{ChangeArgs: func(rasm.Widget, float64, float64) {
		idSelectorRenamed(w, w.Name.Text)
	}})
}

// ChildCount returns the number of controls in the selector.
func (*IDSelector) ChildCount() int {
	return 5
}

// Child returns a control in display order or nil outside the row.
func (w *IDSelector) Child(i int) rasm.Widget {
	switch i {
	case 0:
		return &w.Browse
	case 1:
		return &w.Name
	case 2:
		return &w.FakeUser
	case 3:
		return &w.duplicate
	case 4:
		return &w.unlink
	}

	return nil
}

// Measure returns the preferred size of the controls.
func (w *IDSelector) Measure(rd *rasm.Renderer) (width, height float32) {
	return w.layout.Measure(rd)
}

// Arrange places the controls in the assigned bounds.
func (w *IDSelector) Arrange(rd *rasm.Renderer) {
	w.layout.Arrange(rd)
}

// WidgetInfo identifies the idselector composite.
func (*IDSelector) WidgetInfo() rasm.Metadata {
	return rasm.Metadata{Name: "idselector"}
}

func (w *IDSelector) defaults() {
	if w.Browse.Tooltip == nil {
		w.Browse.Tooltip = tooltip.Text("Browse data-blocks")
	}

	if w.Name.Tooltip == nil {
		w.Name.Tooltip = tooltip.Text("Data-block name")
	}

	if w.FakeUser.Tooltip == nil {
		w.FakeUser.Tooltip = tooltip.Text("Save this data-block even if it has no users")
	}

	if w.FakeUser.Icon.IsZero() {
		w.FakeUser.Icon = icons.FakeUserOff()
	}

	if w.FakeUser.IconOn.IsZero() {
		w.FakeUser.IconOn = icons.FakeUserOn()
	}
}

// Items returns the available names.
func Items(n *IDSelector) []string {
	if n == nil {
		return nil
	}

	return slices.Clone(n.Browse.Items)
}

// SetIDSelectorItems replaces the names and extends the first data-block icon to new entries.
func SetIDSelectorItems(n *IDSelector, items []string) {
	if n == nil {
		return
	}

	marks := n.Browse.ItemIcons
	if len(marks) > 0 {
		for len(marks) < len(items) {
			marks = append(marks, marks[0])
		}

		n.Browse.ItemIcons = marks[:len(items)]
	}

	n.Browse.SetItems(items)
}

// Value returns the text in the name field.
func Value(n *IDSelector) string {
	if n == nil {
		return ""
	}

	return n.Name.Text
}

// SetIDSelectorValue sets the name and selection and reports the change.
func SetIDSelectorValue(n *IDSelector, name string) {
	updateIDSelection(n, name, true)
}

// SetIDSelectorValueSilent sets the name and selection without notifying.
func SetIDSelectorValueSilent(n *IDSelector, name string) {
	updateIDSelection(n, name, false)
}

// FakeUser is the fake-user toggle's state.
func FakeUser(n *IDSelector) bool {
	return n != nil && n.FakeUser.Value != 0
}

// SetIDSelectorFakeUser presses or releases the fake-user toggle.
func SetIDSelectorFakeUser(n *IDSelector, v bool) {
	if n != nil {
		n.FakeUser.SetValueInitial(scalar.Btof(v))
	}
}

// Duplicate adds and selects a name formatted as "base.%03d".
func Duplicate(n *IDSelector) {
	if n == nil {
		return
	}

	base := Value(n)
	if base == "" {
		base = "Data"
	}

	items := n.Browse.Items

	var name string

	for i := 1; ; i++ {
		name = fmt.Sprintf("%s.%03d", base, i)
		if !slices.Contains(items, name) {
			break
		}
	}

	SetIDSelectorItems(n, append(slices.Clip(items), name))
	SetIDSelectorValue(n, name)

	if n.OnNew != nil {
		n.OnNew(name)
	}
}

// Unlink clears the name and calls OnUnlink.
func Unlink(n *IDSelector) {
	if n == nil {
		return
	}

	n.Name.SetTextValue("")

	if n.OnUnlink != nil {
		n.OnUnlink()
	}
}

// updateIDSelection writes the name and selection, optionally notifying.
func updateIDSelection(n *IDSelector, name string, notify bool) {
	if n == nil {
		return
	}

	changed := name != n.Name.Text
	n.Name.SetTextValue(name)

	if i := slices.Index(n.Browse.Items, name); i >= 0 {
		n.Browse.SetValueInitial(float64(i))
	}

	if notify && changed {
		rasm.ChangeEvent{N: &n.Base}.Deliver()
	}
}

// idSelectorRenamed renames the selected item in place when the name is unused.
func idSelectorRenamed(n *IDSelector, name string) {
	items := Items(n)
	old := n.Browse.ItemText(int(n.Browse.Value))
	oldIndex := slices.Index(items, old)

	if oldIndex >= 0 && name != "" && slices.Index(items, name) < 0 {
		items[oldIndex] = name
		SetIDSelectorItems(n, items)
		updateIDSelection(n, name, false)
	}

	rasm.ChangeEvent{N: &n.Base}.Deliver()
}
