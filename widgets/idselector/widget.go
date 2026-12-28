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
	initial   string
	selection *byte // Stable across renames, distinct for each new selection.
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

	w.initial = w.Name.Text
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
	w.bindChanges()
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

// ChildUndo captures the selected name and identity for browser and name edits.
func (w *IDSelector) ChildUndo(child *rasm.Base) func() {
	if child != &w.Browse.Base && child != &w.Name.Base {
		return nil
	}

	if w.selection == nil {
		w.selection = new(byte)
	}

	name, selection := w.Name.Text, w.selection

	return func() { w.restoreChildUndo(child, name, selection) }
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
	w.Browse.SetValueInitial(w.choiceIndex(w.Name.Text))
}

func (w *IDSelector) choiceIndex(name string) float64 {
	if i := slices.Index(w.Browse.Items, name); name != "" && i >= 0 {
		return float64(i)
	}

	// Reset must still change the dropdown when both names are missing.
	return float64(len(w.Browse.Items) + scalar.Btoi(name != w.initial))
}

// Only a pick or reset supplies a name by index; history restores other names.
func (w *IDSelector) choiceName(index float64) (string, bool) {
	if i := int(index); i >= 0 && i < len(w.Browse.Items) {
		return w.Browse.Items[i], true
	}

	return w.initial, index == w.Browse.Defval
}

func (w *IDSelector) choiceForItems(items []string) string {
	name := w.Name.Text
	picked, known := w.choiceName(w.Browse.Value)

	if !known || picked == name {
		return name
	}

	// Remap a pending pick in BeforeChange only if neither label was added or removed.
	for _, label := range []string{picked, name} {
		if slices.Contains(w.Browse.Items, label) != slices.Contains(items, label) {
			return name
		}
	}

	return picked
}

func (w *IDSelector) restoreChildUndo(child *rasm.Base, name string, selection *byte) {
	index := w.choiceIndex(name)
	selecting := selection != w.selection

	switch child {
	case &w.Name.Base:
		if selecting {
			w.Browse.SetValueInitial(index)
		}

		w.Name.SetValueString(name)
	case &w.Browse.Base:
		if _, known := w.choiceName(index); known {
			w.Browse.SetValue(index)
		} else if name != w.Name.Text {
			w.Browse.SetValueInitial(index)
			rasm.Changed(&w.Browse)
			SetIDSelectorValue(w, name)
		}
	}

	if selecting && w.Name.Text == name {
		w.selection = selection
	}
}

func (w *IDSelector) bindChanges() {
	browse := w.Browse.On

	w.Browse.On = func(e rasm.Event) {
		change, changed := e.(rasm.ChangeEvent)
		name, known := w.choiceName(change.A)

		browse(e)

		if changed && known {
			SetIDSelectorValue(w, name)
		}
	}

	rename := w.Name.On

	w.Name.On = func(e rasm.Event) {
		_, changed := e.(rasm.ChangeEvent)

		var previous string

		if changed && !slices.Contains(w.Browse.Items, w.Name.Text) {
			previous = w.Browse.ItemText(int(w.Browse.Value))
		}

		rename(e)

		if changed {
			idSelectorRenamed(w, previous)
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

	selected := n.choiceForItems(items)
	n.Browse.SetItems(items)
	n.Browse.SetValueInitial(n.choiceIndex(selected))
	n.Browse.SetDefault(n.choiceIndex(n.initial))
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
	changed := n != nil && n.Name.Text != name
	SetIDSelectorValueSilent(n, name)

	if changed {
		rasm.ChangeEvent{N: &n.Base}.Deliver()
	}
}

// SetIDSelectorValueSilent sets the name and selection without notifying.
func SetIDSelectorValueSilent(n *IDSelector, name string) {
	if n == nil {
		return
	}

	if n.Name.Text != name {
		n.selection = nil
	}

	n.Name.SetTextValue(name)
	n.syncBrowse()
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

// idSelectorRenamed renames the selected item in place when the name is unused.
func idSelectorRenamed(n *IDSelector, previous string) {
	name := n.Name.Text
	oldIndex := slices.Index(n.Browse.Items, previous)

	if previous != "" && oldIndex >= 0 && name != "" && !slices.Contains(n.Browse.Items, name) {
		items := Items(n)

		items[oldIndex] = name
		SetIDSelectorItems(n, items)
	} else {
		n.selection = nil
		n.syncBrowse()
	}

	rasm.ChangeEvent{N: &n.Base}.Deliver()
}
