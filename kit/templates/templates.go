// SPDX-License-Identifier: GPL-3.0-or-later

package templates

import (
	"fmt"
	"slices"

	"github.com/emad-elsaid/bui-go/kit"
	"github.com/emad-elsaid/bui-go/kit/widgets/controls"
	"github.com/emad-elsaid/bui-go/kit/widgets/menus"
	"github.com/emad-elsaid/bui-go/kit/widgets/text"
)

type stack interface {
	kit.Widget
	StackState() *kit.StackLayout
}

func initStack(w stack, o kit.StackOpts, children ...kit.Widget) {
	n := kit.InitBase(w, w.StackState())
	o.Apply(n)
	layout := w.StackState()
	if o.Align {
		layout.SetAlign(true)
	}
	if o.Spacing != nil {
		layout.SetSpacing(*o.Spacing)
	}
	if o.Padding != 0 {
		layout.SetPadding(o.Padding)
	}

	for _, child := range children {
		n.Add(child)
	}
}

// IDSelector combines a data-block name, a browser and a fake-user toggle.
type IDSelector struct {
	kit.Row
	browse   *menus.Dropdown
	name     *text.Text
	fake     *controls.Toggle
	icon     string
	onNew    func(string)
	onUnlink func()
}

// IDSelectorOpts configures NewIDSelector.
type IDSelectorOpts struct {
	kit.StackOpts
	Icon     string // data-block icon; empty keeps no icon
	FakeUser bool
	OnChange func(name string)
	OnNew    func(name string)
	OnUnlink func()
}

// NewIDSelector combines browsing, renaming, fake-user, duplicate and unlink controls.
func NewIDSelector(items []string, value string, o IDSelectorOpts) *IDSelector {
	items = append([]string(nil), items...)
	icon := o.Icon

	icons := make([]string, len(items))
	for i := range icons {
		icons[i] = icon
	}

	browse := menus.NewDropdown("", items, value, menus.DropdownOpts{
		Fixed: true, Desc: "Browse data-blocks", Icons: icons,
		IconOnly: true,
	})
	name := text.NewTextField("", value, text.TextOpts{Weight: 6, Desc: "Data-block name"})
	fake := controls.NewToggle("", o.FakeUser, controls.CheckOpts{
		Fixed: true, Desc: "Save this data-block even if it has no users",
		Icon:   "FAKE_USER_OFF",
		IconOn: "FAKE_USER_ON",
	})
	dup := controls.NewIconButton("DUPLICATE", controls.IconButtonOpts{
		Fixed: true, Desc: "Duplicate the data-block", Emboss: true,
	})
	unlink := controls.NewIconButton("X", controls.IconButtonOpts{
		Fixed: true, Desc: "Unlink the data-block", Emboss: true,
	})

	root := &IDSelector{
		browse: browse, name: name, fake: fake,
		icon: icon, onNew: o.OnNew, onUnlink: o.OnUnlink,
	}
	o.Align = true
	initStack(root, o.StackOpts, browse, name, fake, dup, unlink)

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
func idBrowseValue(b *menus.Dropdown) string {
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

// PathField pairs an editable path with a file or directory picker.
type PathField struct {
	kit.Row
	field     *text.Text
	directory bool
	onBrowse  func() string
}

// PathFieldOpts configures NewPathField.
type PathFieldOpts struct {
	kit.StackOpts
	Directory bool
	OnBrowse  func() string // "" means the user picked nothing
	OnChange  func(path string)
}

// NewPathField opens the host picker through OnBrowse or falls back to the context picker.
func NewPathField(label, value string, o PathFieldOpts) *PathField {
	field := text.NewTextField(label, value, text.TextOpts{
		Weight: 8, OnChange: o.OnChange,
	})
	button := controls.NewIconButton("FILE_FOLDER", controls.IconButtonOpts{
		Fixed: true, Desc: "Open the file browser", Emboss: true,
	})
	root := &PathField{field: field, directory: o.Directory, onBrowse: o.OnBrowse}
	o.Align = true
	initStack(root, o.StackOpts, field, button)
	kit.On(button, kit.Handlers{Click: func() { PathFieldBrowse(root) }})

	return root
}

// PathFieldValue is upstream's value.
func PathFieldValue(n *PathField) string {
	if n != nil && n.field != nil {
		return n.field.Text
	}

	return ""
}

// SetPathFieldValue sets the path and reports it.
func SetPathFieldValue(n *PathField, path string) {
	if n != nil && n.field != nil {
		n.field.SetValueString(path)
	}
}

// SetPathFieldValueSilent sets the path without notifying.
func SetPathFieldValueSilent(n *PathField, path string) {
	if n != nil && n.field != nil {
		n.field.SetTextValue(path)
	}
}

// PathFieldDirectory reports whether the picker chooses folders.
func PathFieldDirectory(n *PathField) bool {
	return n != nil && n.directory
}

// PathFieldBrowse runs the folder button, upstream's PathField.browse.
func PathFieldBrowse(n *PathField) {
	if n == nil {
		return
	}
	path := ""
	if n.onBrowse != nil {
		path = n.onBrowse()
	} else {
		path = n.pickPath()
	}
	if path != "" {
		SetPathFieldValue(n, path)
	}
}

func (n *PathField) pickPath() string {
	mode := kit.FBModeOpen
	if n.directory {
		mode = kit.FBModeDirectory
	}
	ctx := n.Ctx()
	if ctx == nil || ctx.Picker == nil {
		return ""
	}
	paths, count, err := ctx.Picker.Pick("", mode, "", "", nil, false)
	if err == nil && count > 0 && len(paths) > 0 {
		return paths[0]
	}

	return ""
}
