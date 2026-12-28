// SPDX-License-Identifier: GPL-3.0-or-later

// Package idselector combines data-block selection and renaming controls.
package idselector

import (
	"fmt"
	"slices"

	"github.com/emad-elsaid/rasm/widgets/tooltip"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/icons"
	"github.com/emad-elsaid/rasm/internal/scalar"
	"github.com/emad-elsaid/rasm/widgets/button"
	"github.com/emad-elsaid/rasm/widgets/dropdown"
	"github.com/emad-elsaid/rasm/widgets/flex"
	"github.com/emad-elsaid/rasm/widgets/textfield"
	"github.com/emad-elsaid/rasm/widgets/toggle"
)

// IDSelector combines a data-block name, a browser and a fake-user toggle.
type IDSelector struct {
	rasm.Base
	layout   flex.Layout
	browse   *dropdown.Dropdown
	name     *textfield.TextField
	initial  string
	fake     *toggle.Toggle
	onNew    func(string)
	onUnlink func()
}

// New combines browsing, renaming, fake-user, duplicate and unlink controls.
func New(items []string, value string, o Opt) *IDSelector {
	items = append([]string(nil), items...)

	icon := o.Icon

	marks := make([]icons.Icon, len(items))
	for i := range marks {
		marks[i] = icon
	}

	browse := dropdown.New("", items, value, dropdown.Opt{
		Tooltip: tooltip.Text("Browse data-blocks"), Icons: marks,
		IconOnly: true,
	})
	name := textfield.New("", value, textfield.Opt{Tooltip: tooltip.Text("Data-block name")})
	fake := toggle.New("", o.FakeUser, toggle.Opt{
		Tooltip: tooltip.Text("Save this data-block even if it has no users"),
		Icon:    icons.FakeUserOff(),
		IconOn:  icons.FakeUserOn(),
	})
	dup := button.New("", button.Opt{
		Icon: icons.Duplicate(), Tooltip: tooltip.Text("Duplicate the data-block"),
	})
	unlink := button.New("", button.Opt{
		Icon: icons.X(), Tooltip: tooltip.Text("Unlink the data-block"),
	})

	root := &IDSelector{
		browse: browse, name: name, fake: fake, initial: value,
		onNew: o.OnNew, onUnlink: o.OnUnlink,
	}

	name.RecordUndo = root.recordEdit
	browse.NoUndo = true
	browse.FallbackIcon = icon

	root.syncBrowse()
	root.setBrowseDefault()

	options := flex.Opt{Opt: o.Opt, Join: true, Items: []flex.Item{{}, flex.Portion(1)}}
	root.layout.InitFor(root, options, []rasm.Widget{browse, name, fake, dup, unlink})

	rasm.On(root, rasm.Handlers{Change: func(rasm.Widget) {
		if o.OnChange != nil {
			o.OnChange(name.Text)
		}
	}})
	rasm.On(browse, rasm.Handlers{Change: func(rasm.Widget) {
		root.browseChanged()
	}})
	rasm.On(name, rasm.Handlers{Change: func(rasm.Widget) {
		idSelectorRenamed(root, name.Text)
	}})
	rasm.On(dup, rasm.Handlers{Click: root.Duplicate})
	rasm.On(unlink, rasm.Handlers{Click: root.Unlink})

	return root
}

// Measure returns the preferred size of the controls.
func (w *IDSelector) Measure(rd *rasm.Renderer) (width, height float32) {
	return w.layout.Measure(rd)
}

// Arrange places the controls in the assigned bounds.
func (w *IDSelector) Arrange(rd *rasm.Renderer) {
	w.layout.Arrange(rd)
}

// Detached clears the removed control's layout rules and cached size.
func (w *IDSelector) Detached(child *rasm.Base) {
	w.layout.Detached(child)
}

// WidgetInfo identifies the idselector composite.
func (*IDSelector) WidgetInfo() rasm.Metadata {
	return rasm.Metadata{Name: "idselector"}
}

// Names returns a copy of the available names.
func (w *IDSelector) Names() []string {
	if w == nil || w.browse == nil {
		return nil
	}

	return append([]string(nil), w.browse.Items...)
}

// SetNames replaces the data-block names.
func (w *IDSelector) SetNames(items []string) {
	setIDItems(w, append([]string(nil), items...))
}

// Value returns the text in the name field.
func (w *IDSelector) Value() string {
	if w == nil || w.name == nil {
		return ""
	}

	return w.name.Text
}

// SetValue sets the name and selection and reports the change.
func (w *IDSelector) SetValue(name string) {
	updateIDSelection(w, name, true)
}

// SetValueSilent sets the name and selection without notifying.
func (w *IDSelector) SetValueSilent(name string) {
	updateIDSelection(w, name, false)
}

// FakeUser is the fake-user toggle's state.
func (w *IDSelector) FakeUser() bool {
	return w != nil && w.fake != nil && w.fake.Value != 0
}

// SetFakeUser presses or releases the fake-user toggle.
func (w *IDSelector) SetFakeUser(v bool) {
	if w != nil && w.fake != nil {
		w.fake.SetValueInitial(scalar.Btof(v))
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

	items := w.Names()

	var name string

	for i := 1; ; i++ {
		name = fmt.Sprintf("%s.%03d", base, i)
		if !slices.Contains(items, name) {
			break
		}
	}

	setIDItems(w, append(items, name))
	w.SetValue(name)

	if w.onNew != nil {
		w.onNew(name)
	}
}

// Unlink clears the name and calls OnUnlink.
func (w *IDSelector) Unlink() {
	if w == nil {
		return
	}

	w.SetValueSilent("")

	if w.onUnlink != nil {
		w.onUnlink()
	}
}

// idBrowseValue is the selected item's text, or "".
func idBrowseValue(b *dropdown.Dropdown) string {
	if b == nil {
		return ""
	}

	i := int(b.Value)
	if i >= 0 && i < len(b.Items) {
		return b.Items[i]
	}

	return ""
}

// setIDItems writes the names and the data-block icons.
func setIDItems(n *IDSelector, items []string) {
	if n == nil || n.browse == nil {
		return
	}

	marks := make([]icons.Icon, len(items))
	for i := range marks {
		marks[i] = n.browse.FallbackIcon
	}

	n.browse.SetItems(items)
	n.browse.SetIcons(marks)
	n.syncBrowse()
	n.setBrowseDefault()
}

func (w *IDSelector) setBrowseDefault() {
	b := w.browse
	i := slices.Index(b.Items, w.initial)

	if i < 0 || w.initial == "" {
		i = len(b.Items)
	}

	b.SetDefault(float64(i))
}

func (w *IDSelector) syncBrowse() {
	b := w.browse
	if b == nil {
		return
	}

	name := w.Value()
	i := slices.Index(b.Items, name)

	// Reset must distinguish an empty field from an unmatched name.
	if name == "" {
		i = len(b.Items)
	} else if i < 0 {
		i = len(b.Items) + 1
	}

	b.SetValueInitial(float64(i))
}

// updateIDSelection writes the name and selection, optionally notifying.
func updateIDSelection(n *IDSelector, name string, notify bool) {
	if n == nil {
		return
	}

	changed := name != n.Value()
	if n.name != nil {
		n.name.SetTextValue(name)
	}

	n.syncBrowse()

	if notify && changed {
		rasm.ChangeEvent{N: &n.Base}.Deliver()
	}
}

func (w *IDSelector) browseChanged() {
	name := idBrowseValue(w.browse)
	w.recordEdit(w.Value(), name)
	w.SetValue(name)
}

func (w *IDSelector) renameSource(name string) string {
	if name == "" || slices.Contains(w.browse.Items, name) {
		return ""
	}

	return idBrowseValue(w.browse)
}

func (w *IDSelector) recordEdit(before, after string) {
	old := w.renameSource(after)
	rasm.RecordUndoAction(w, func(redo bool) {
		value, from, to := before, after, old
		if redo {
			value, from, to = after, old, after
		}

		if old != "" {
			w.rename(from, to)
		}

		w.SetValue(value)
	})
}

func (w *IDSelector) rename(from, to string) {
	items := w.Names()
	if i := slices.Index(items, from); i >= 0 && !slices.Contains(items, to) {
		items[i] = to
		setIDItems(w, items)
	}
}

// idSelectorRenamed renames the selected item in place when the name is unused.
func idSelectorRenamed(n *IDSelector, name string) {
	if old := n.renameSource(name); old != "" {
		n.rename(old, name)
	} else {
		n.syncBrowse()
	}

	rasm.ChangeEvent{N: &n.Base}.Deliver()
}
