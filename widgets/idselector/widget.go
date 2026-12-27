// SPDX-License-Identifier: GPL-3.0-or-later

// Package idselector combines data-block selection and renaming controls.
package idselector

import (
	"fmt"
	"slices"

	"github.com/emad-elsaid/rasm/widgets/checkbox"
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
	InitialItems    []string
	Initial         string
	InitialFakeUser bool
	OnChange        func(string)
	rasm.Base
	layout   flex.Layout
	browse   *dropdown.Dropdown
	name     *textfield.TextField
	fake     *toggle.Toggle
	Icon     icons.Icon
	OnNew    func(string)
	OnUnlink func()
}

// Init binds the idselector at its final address.
func (root *IDSelector) Init() {
	if root.Widget != nil {
		return
	}

	items, value := root.InitialItems, root.Initial
	root.InitialItems = nil
	items = append([]string(nil), items...)

	icon := root.Icon

	marks := make([]icons.Icon, len(items))
	for i := range marks {
		marks[i] = icon
	}

	browse := rasm.Init(&dropdown.Dropdown{
		Items:     items,
		Initial:   value,
		Tooltip:   tooltip.Text("Browse data-blocks"),
		ItemIcons: marks,
		IconOnly:  true,
	})
	name := rasm.Init(&textfield.TextField{Text: value, Tooltip: tooltip.Text("Data-block name")})
	fake := rasm.Init(&toggle.Toggle{
		Value:   checkbox.State(root.InitialFakeUser),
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

	root.browse, root.name, root.fake = browse, name, fake

	options := flex.Layout{Align: true, Items: []flex.Item{{}, flex.Portion(1)}}
	root.layout = options
	root.layout.Bind(root, []rasm.Widget{browse, name, fake, dup, unlink})

	rasm.On(root, rasm.Handlers{Change: func(rasm.Widget) {
		if root.OnChange != nil {
			root.OnChange(name.Text)
		}
	}})
	rasm.On(browse, rasm.Handlers{Change: func(rasm.Widget) {
		updateIDSelection(root, idBrowseValue(browse), true)
	}})
	rasm.On(name, rasm.Handlers{Change: func(rasm.Widget) {
		idSelectorRenamed(root, name.Text)
	}})
	rasm.On(dup, rasm.Handlers{Click: func() { Duplicate(root) }})
	rasm.On(unlink, rasm.Handlers{Click: func() { Unlink(root) }})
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

// Items returns the available names.
func Items(n *IDSelector) []string {
	if n == nil || n.browse == nil {
		return nil
	}

	return append([]string(nil), n.browse.Items...)
}

// SetIDSelectorItems replaces the data-block names.
func SetIDSelectorItems(n *IDSelector, items []string) {
	setIDItems(n, append([]string(nil), items...))
}

// Value returns the text in the name field.
func Value(n *IDSelector) string {
	if n == nil || n.name == nil {
		return ""
	}

	return n.name.Text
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
	return n != nil && n.fake != nil && n.fake.Value != 0
}

// SetIDSelectorFakeUser presses or releases the fake-user toggle.
func SetIDSelectorFakeUser(n *IDSelector, v bool) {
	if n != nil && n.fake != nil {
		n.fake.SetValueInitial(scalar.Btof(v))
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

	items := Items(n)

	var name string

	for i := 1; ; i++ {
		name = fmt.Sprintf("%s.%03d", base, i)
		if !slices.Contains(items, name) {
			break
		}
	}

	setIDItems(n, append(items, name))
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

	if t := n.name; t != nil {
		t.SetTextValue("")
	}

	if n.OnUnlink != nil {
		n.OnUnlink()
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
		marks[i] = n.Icon
	}

	n.browse.SetItems(items)
	n.browse.SetIcons(marks)
}

// updateIDSelection writes the name and selection, optionally notifying.
func updateIDSelection(n *IDSelector, name string, notify bool) {
	if n == nil {
		return
	}

	changed := name != Value(n)
	if n.name != nil {
		n.name.SetTextValue(name)
	}

	if b := n.browse; b != nil {
		if i := slices.Index(b.Items, name); i >= 0 {
			b.SetValueInitial(float64(i))
		}
	}

	if notify && changed {
		rasm.ChangeEvent{N: &n.Base}.Deliver()
	}
}

// idSelectorRenamed renames the selected item in place when the name is unused.
func idSelectorRenamed(n *IDSelector, name string) {
	items := Items(n)
	old := idBrowseValue(n.browse)
	oldIndex := slices.Index(items, old)

	if oldIndex >= 0 && name != "" && slices.Index(items, name) < 0 {
		items[oldIndex] = name
		setIDItems(n, items)
		updateIDSelection(n, name, false)
	}

	rasm.ChangeEvent{N: &n.Base}.Deliver()
}
