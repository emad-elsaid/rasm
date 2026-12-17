// SPDX-License-Identifier: GPL-3.0-or-later

// Package idselector combines data-block selection and renaming controls.
package idselector

import (
	"fmt"
	"slices"

	"github.com/emad-elsaid/bui-go/kit"
	"github.com/emad-elsaid/bui-go/kit/widgets/button"
	"github.com/emad-elsaid/bui-go/kit/widgets/dropdown"
	"github.com/emad-elsaid/bui-go/kit/widgets/row"
	"github.com/emad-elsaid/bui-go/kit/widgets/text"
	"github.com/emad-elsaid/bui-go/kit/widgets/toggle"
)

// IDSelector combines a data-block name, a browser and a fake-user toggle.
type IDSelector struct {
	row.Row
	browse   *dropdown.Dropdown
	name     *text.Text
	fake     *toggle.Toggle
	icon     string
	onNew    func(string)
	onUnlink func()
}

// New combines browsing, renaming, fake-user, duplicate and unlink controls.
func New(items []string, value string, o Opt) *IDSelector {
	items = append([]string(nil), items...)
	icon := o.Icon

	icons := make([]string, len(items))
	for i := range icons {
		icons[i] = icon
	}

	browse := dropdown.New("", items, value, dropdown.Opt{
		Fixed: true, Desc: "Browse data-blocks", Icons: icons,
		IconOnly: true,
	})
	name := text.New("", value, text.Opt{Weight: 6, Desc: "Data-block name"})
	fake := toggle.New("", o.FakeUser, toggle.Opt{
		Fixed: true, Desc: "Save this data-block even if it has no users",
		Icon:   "FAKE_USER_OFF",
		IconOn: "FAKE_USER_ON",
	})
	dup := button.New("", button.Opt{
		Icon: "DUPLICATE", Fixed: true, Desc: "Duplicate the data-block",
	})
	unlink := button.New("", button.Opt{
		Icon: "X", Fixed: true, Desc: "Unlink the data-block",
	})

	root := &IDSelector{
		browse: browse, name: name, fake: fake,
		icon: icon, onNew: o.OnNew, onUnlink: o.OnUnlink,
	}
	o.Align = true
	kit.InitStack(root, o.StackOpt, []kit.Widget{browse, name, fake, dup, unlink})

	kit.On(root, kit.Handlers{Change: func(kit.Widget) {
		if o.OnChange != nil {
			o.OnChange(name.Text)
		}
	}})
	kit.On(browse, kit.Handlers{Change: func(kit.Widget) {
		updateIDSelection(root, idBrowseValue(browse), true)
	}})
	kit.On(name, kit.Handlers{Change: func(kit.Widget) {
		idSelectorRenamed(root, name.Text)
	}})
	kit.On(dup, kit.Handlers{Click: func() { IDSelectorDuplicate(root) }})
	kit.On(unlink, kit.Handlers{Click: func() { IDSelectorUnlink(root) }})

	return root
}

// IDSelectorItems is upstream's items.
func IDSelectorItems(n *IDSelector) []string {
	if n == nil || n.browse == nil {
		return nil
	}

	return append([]string(nil), n.browse.Items...)
}

// SetIDSelectorItems replaces the data-block names.
func SetIDSelectorItems(n *IDSelector, items []string) {
	setIDItems(n, append([]string(nil), items...))
}

// IDSelectorValue is upstream's value: the name field's text.
func IDSelectorValue(n *IDSelector) string {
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

// IDSelectorFakeUser is the fake-user toggle's state.
func IDSelectorFakeUser(n *IDSelector) bool {
	return n != nil && n.fake != nil && n.fake.Value != 0
}

// SetIDSelectorFakeUser presses or releases the fake-user toggle.
func SetIDSelectorFakeUser(n *IDSelector, v bool) {
	if n != nil && n.fake != nil {
		n.fake.SetValueInitial(kit.OnOff(v))
	}
}

// IDSelectorDuplicate adds "base.%03d" and selects it, as upstream does.
func IDSelectorDuplicate(n *IDSelector) {
	if n == nil {
		return
	}
	base := IDSelectorValue(n)
	if base == "" {
		base = "Data" // templates.py:78: `self.value or "Data"`
	}
	items := IDSelectorItems(n)

	name := ""
	for i := 1; ; i++ {
		name = fmt.Sprintf("%s.%03d", base, i)
		if !slices.Contains(items, name) {
			break
		}
	}
	setIDItems(n, append(items, name))
	SetIDSelectorValue(n, name)
	if n.onNew != nil {
		n.onNew(name)
	}
}

// IDSelectorUnlink clears the name and calls OnUnlink.
func IDSelectorUnlink(n *IDSelector) {
	if n == nil {
		return
	}
	if t := n.name; t != nil {
		t.SetTextValue("")
	}
	if n.onUnlink != nil {
		n.onUnlink()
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

	icons := make([]string, len(items))
	for i := range icons {
		icons[i] = n.icon
	}
	n.browse.SetItems(items)
	n.browse.SetIconNames(icons)
}

// updateIDSelection writes the name and selection, optionally notifying.
func updateIDSelection(n *IDSelector, name string, notify bool) {
	if n == nil {
		return
	}
	if t := n.name; t != nil {
		t.SetTextValue(name)
	}
	if b := n.browse; b != nil {
		if i := slices.Index(b.Items, name); i >= 0 {
			b.SetValueInitial(float64(i))
		}
	}
	if notify {
		if h := kit.Callbacks(n); h.Change != nil {
			h.Change(n)
		}
	}
}

// idSelectorRenamed renames the selected item in place when the name is unused.
func idSelectorRenamed(n *IDSelector, name string) {
	items := IDSelectorItems(n)
	old := idBrowseValue(n.browse)
	oldIndex := slices.Index(items, old)
	if oldIndex >= 0 && name != "" && slices.Index(items, name) < 0 {
		items[oldIndex] = name
		setIDItems(n, items)
		updateIDSelection(n, name, false)
	}
	if h := kit.Callbacks(n); h.Change != nil {
		h.Change(n)
	}
}
