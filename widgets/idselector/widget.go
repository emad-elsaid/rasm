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
	committed string // Name before either child runs BeforeChange.
	unlisted  string // Browser value when its index has no matching item.
	items     map[string]*selectorItem
	editing   *nameEdit
	replaying *selectorItem
	suspended [5]bool
}

type selectorItem struct {
	name string
	redo *string
}

type nameEdit struct {
	item      *selectorItem
	original  string
	previous  *string
	renamed   bool
	discarded bool
}

// Init binds the controls and selects the name in the browser.
func (w *IDSelector) Init() {
	if w.Widget() != nil {
		return
	}

	w.Browse.Initial = ""
	w.Browse.IconOnly = true

	if w.Browse.FallbackIcon.IsZero() && len(w.Browse.ItemIcons) > 0 {
		w.Browse.FallbackIcon = w.Browse.ItemIcons[0]
	}

	w.defaults()

	w.duplicate.Caption.Icon = icons.Duplicate()
	w.duplicate.Tooltip = tooltip.Text("Duplicate the data-block")
	w.duplicate.OnClick = w.Duplicate

	w.unlink.Caption.Icon = icons.X()
	w.unlink.Tooltip = tooltip.Text("Unlink the data-block")
	w.unlink.OnClick = w.Unlink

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

// InvalidateContent selects a directly edited name on redraw.
func (w *IDSelector) InvalidateContent() {
	if w.Name.Text != w.committed && !w.Name.Changing() {
		w.syncBrowse()
	}
}

// CoalesceChildText keeps rewrites and drag steps on the same item together.
func (w *IDSelector) CoalesceChildText(child *rasm.Base) bool {
	return child == &w.Name.Base && w.editing != nil && w.items[w.editTarget()] == w.editing.item
}

// ChildUndo records the original name before an edit, or the item before a pick.
func (w *IDSelector) ChildUndo(child *rasm.Base) func() {
	if child != &w.Name.Base && child != &w.Browse.Base {
		return nil
	}

	if child == &w.Browse.Base {
		item := w.item(w.editTarget())
		if w.Name.Text != item.name && w.editing != nil {
			w.editing.discarded = true
		}

		return func() { w.restoreChildUndo(child, item.name, item) }
	}

	item := w.item(w.editTarget())
	edit := &nameEdit{item: item, original: item.name, previous: item.redo}
	name, selection := w.renameSnapshot(item)

	item.redo = nil
	w.editing = edit

	return func() {
		if !edit.renamed {
			w.restoreChildUndo(child, selection.name, selection)

			return
		}

		item.redo = edit.previous
		w.restoreRename(item, name, selection)
	}
}

// ChildRedo follows the selected item independently of the item being renamed.
func (w *IDSelector) ChildRedo(child *rasm.Base) func() {
	if child != &w.Name.Base || w.editing == nil {
		return w.ChildUndo(child)
	}

	edit := w.editing
	item := edit.item

	name, selection := item.name, item
	if !edit.discarded {
		name, selection = w.renameSnapshot(item)
	}

	edit.renamed = name != edit.original
	if !edit.renamed {
		item.redo = edit.previous

		return func() { w.restoreChildUndo(child, selection.name, selection) }
	}

	item.redo = &name

	return func() {
		item.redo = &name
		w.restoreRename(item, name, selection)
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

// Names returns the available names.
func (w *IDSelector) Names() []string {
	if w == nil {
		return nil
	}

	return slices.Clone(w.Browse.Items)
}

// SetNames replaces the names and extends the first data-block icon to new entries.
func (w *IDSelector) SetNames(items []string) {
	if w == nil {
		return
	}

	if len(w.items) != 0 {
		kept := make(map[string]*selectorItem)

		for _, name := range items {
			if item := w.items[name]; item != nil {
				kept[name] = item
			}
		}

		w.items = kept
	}

	marks := w.Browse.ItemIcons
	if len(marks) > 0 {
		for len(marks) < len(items) {
			marks = append(marks, marks[0])
		}

		w.Browse.ItemIcons = marks[:len(items)]
	}

	w.replaceNames(items)
}

// Value returns the text in the name field.
func (w *IDSelector) Value() string {
	if w == nil {
		return ""
	}

	return w.Name.Text
}

// SetValue sets the name and selection and reports the change.
func (w *IDSelector) SetValue(name string) {
	changed := w != nil && w.Name.Text != name
	w.SetValueSilent(name)

	if changed {
		rasm.ChangeEvent{N: &w.Base}.Deliver()
	}
}

// SetValueSilent sets the name and selection without notifying.
func (w *IDSelector) SetValueSilent(name string) {
	if w == nil {
		return
	}

	w.Name.SetTextValue(name)
	w.syncBrowse()
}

// IsFakeUser is the fake-user toggle's state.
func (w *IDSelector) IsFakeUser() bool {
	return w != nil && w.FakeUser.Value != 0
}

// SetFakeUser presses or releases the fake-user toggle.
func (w *IDSelector) SetFakeUser(v bool) {
	if w != nil {
		w.FakeUser.SetValueInitial(scalar.Btof(v))
	}
}

// Duplicate adds and selects a name formatted as "base.%03d".
func (w *IDSelector) Duplicate() {
	if w == nil {
		return
	}

	base := w.Value()
	if base == "" {
		base = "Data"
	}

	items := w.Browse.Items

	var name string

	for i := 1; ; i++ {
		name = fmt.Sprintf("%s.%03d", base, i)
		if !slices.Contains(items, name) {
			break
		}
	}

	w.SetNames(append(slices.Clip(items), name))
	w.SetValue(name)

	if w.OnNew != nil {
		w.OnNew(name)
	}
}

// Unlink clears the name and calls OnUnlink.
func (w *IDSelector) Unlink() {
	if w == nil {
		return
	}

	w.SetValueSilent("")

	if w.OnUnlink != nil {
		w.OnUnlink()
	}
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

	if w.FakeUser.Label.Icon.IsZero() {
		w.FakeUser.Label.Icon = icons.FakeUserOff()
	}

	if w.FakeUser.IconOn.IsZero() {
		w.FakeUser.IconOn = icons.FakeUserOn()
	}
}

func (w *IDSelector) syncBrowse() {
	w.committed = w.Name.Text
	w.setBrowseName(w.committed)
}

func (w *IDSelector) setBrowseName(name string) {
	w.unlisted = name
	w.Browse.SetValueInitial(w.choiceIndex(name))
}

func (w *IDSelector) choiceIndex(name string) float64 {
	if i := slices.Index(w.Browse.Items, name); name != "" && i >= 0 {
		return float64(i)
	}

	// Reset must still change the dropdown when both names are missing.
	return float64(len(w.Browse.Items) + scalar.Btoi(name != w.initial))
}

func (w *IDSelector) choiceName(index float64) string {
	if i := int(index); i >= 0 && i < len(w.Browse.Items) {
		return w.Browse.Items[i]
	}

	if index == w.Browse.Defval {
		return w.initial
	}

	return w.unlisted
}

func (w *IDSelector) replaceNames(items []string) {
	selected := w.choiceName(w.Browse.Value)
	if w.Name.Text != w.committed && slices.Contains(w.Browse.Items, w.Name.Text) {
		selected = w.Name.Text
	}

	w.Browse.SetItems(items)
	w.setBrowseName(selected)
	w.Browse.SetDefault(w.choiceIndex(w.initial))
}

func (w *IDSelector) item(name string) *selectorItem {
	if item := w.items[name]; item != nil {
		return item
	}

	item := &selectorItem{name: name}
	if slices.Contains(w.Browse.Items, name) {
		if w.items == nil {
			w.items = make(map[string]*selectorItem)
		}

		w.items[name] = item
	}

	return item
}

// The browser still owns the selection while the child dispatches a draft.
func (w *IDSelector) editTarget() string {
	if w.Name.Changing() {
		return w.choiceName(w.Browse.Value)
	}

	return w.Name.Text
}

func (w *IDSelector) renameSnapshot(item *selectorItem) (string, *selectorItem) {
	draft := w.Name.Text
	if draft == item.name || draft != "" && w.items[w.editTarget()] == item && !slices.Contains(w.Browse.Items, draft) {
		return draft, item
	}

	return item.name, w.item(draft)
}

func (w *IDSelector) restoreRename(item *selectorItem, name string, selection *selectorItem) {
	if item == selection {
		w.restoreChildUndo(&w.Name.Base, name, item)

		return
	}

	notify := w.renameItem(item, name) && w.Name.Text == selection.name
	w.restoreChildUndo(&w.Name.Base, selection.name, selection)

	if notify {
		rasm.ChangeEvent{N: &w.Base}.Deliver()
	}
}

func (w *IDSelector) restoreChildUndo(child *rasm.Base, name string, item *selectorItem) {
	w.editing = nil

	switch child {
	case &w.Name.Base:
		if name == w.Name.Text && name != item.name {
			renamed := w.renameItem(item, name)
			w.syncBrowse()

			if renamed {
				rasm.ChangeEvent{N: &w.Base}.Deliver()
			}

			return
		}

		w.setBrowseName(item.name)

		w.replaying = item

		w.Name.SetValueString(name)

		w.replaying = nil
	case &w.Browse.Base:
		if name != w.Name.Text {
			w.setBrowseName(name)
			rasm.Changed(&w.Browse)
		}
	}
}

func (w *IDSelector) bindChanges() {
	browse := w.Browse.On

	w.Browse.On = func(e rasm.Event) {
		change, changed := e.(rasm.ChangeEvent)
		name := w.choiceName(change.A)

		browse(e)

		if changed {
			w.SetValue(name)
		}
	}

	rename := w.Name.On

	w.Name.On = func(e rasm.Event) {
		if _, changed := e.(rasm.ChangeEvent); !changed {
			rename(e)

			return
		}

		previous := w.replaying
		replay := previous != nil

		w.replaying = nil

		if !replay && !slices.Contains(w.Browse.Items, w.Name.Text) {
			previous = w.item(w.Browse.ItemText(int(w.Browse.Value)))
		}

		rename(e)
		idSelectorRenamed(w, previous, replay)
	}
}

func (w *IDSelector) renameItem(item *selectorItem, name string) bool {
	if item == nil || w.items[item.name] != item {
		return false
	}

	if item.name == "" || name == "" || slices.Contains(w.Browse.Items, name) {
		return false
	}

	oldIndex := slices.Index(w.Browse.Items, item.name)
	if oldIndex < 0 {
		return false
	}

	items := w.Names()

	items[oldIndex] = name
	delete(w.items, item.name)

	w.items[name] = item
	item.name = name

	w.replaceNames(items)

	return true
}

// idSelectorRenamed renames the selected item in place when the name is unused.
func idSelectorRenamed(n *IDSelector, previous *selectorItem, replay bool) {
	if n.renameItem(previous, n.Name.Text) && !replay && previous.redo != nil {
		*previous.redo = previous.name
	}

	n.syncBrowse()
	rasm.ChangeEvent{N: &n.Base}.Deliver()
}
