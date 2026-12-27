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
	suspended [5]bool
}

// Init binds the controls and selects the name in the browser.
func (w *IDSelector) Init() {
	if w.Widget() != nil {
		return
	}

	w.Browse.Initial = ""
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
	w.syncBrowse()
	w.Browse.SetDefault(w.Browse.Value)

	if w.Disabled {
		w.SetEnabled(false)
	}

	rasm.On(w, rasm.Handlers{Change: func(rasm.Widget) {
		if w.OnChange != nil {
			w.OnChange(w.Name.Text)
		}
	}})
	afterChange(&w.Browse.Base, func() {
		updateIDSelection(w, w.Browse.ItemText(int(w.Browse.Value)), true)
	})
	afterChange(&w.Name.Base, func() { idSelectorRenamed(w, w.Name.Text) })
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

// SetEnabled suspends input without enabling controls disabled individually.
func (w *IDSelector) SetEnabled(on bool) {
	w.Base.SetEnabled(on)

	for i, child := range w.ChildBases() {
		if !on && child.Enabled() || on && w.suspended[i] {
			w.suspended[i] = !on
			child.SetEnabled(on)
		}
	}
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

func (w *IDSelector) syncBrowse() {
	if w.Name.Text == "" {
		// An index past the last item lets any pick change the empty selection.
		w.Browse.SetValueInitial(float64(len(w.Browse.Items)))
	} else if i := slices.Index(w.Browse.Items, w.Name.Text); i >= 0 {
		w.Browse.SetValueInitial(float64(i))
	}
}

// Run after the child's callbacks without taking a replaceable handler slot.
func afterChange(child *rasm.Base, changed func()) {
	dispatch := child.On

	child.On = func(e rasm.Event) {
		dispatch(e)

		if _, ok := e.(rasm.ChangeEvent); ok {
			changed()
		}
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
	n.syncBrowse()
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

	SetIDSelectorValueSilent(n, "")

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
	n.syncBrowse()

	if notify && changed {
		rasm.ChangeEvent{N: &n.Base}.Deliver()
	}
}

// idSelectorRenamed renames the selected item in place when the name is unused.
func idSelectorRenamed(n *IDSelector, name string) {
	items := Items(n)
	oldIndex := int(n.Browse.Value)

	if oldIndex >= 0 && oldIndex < len(items) && name != "" && !slices.Contains(items, name) {
		items[oldIndex] = name
		SetIDSelectorItems(n, items)
	} else {
		n.syncBrowse()
	}

	rasm.ChangeEvent{N: &n.Base}.Deliver()
}
