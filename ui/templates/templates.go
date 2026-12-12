// Templates: Blender's composite property layouts, the Python binding's
// components/templates.py. IDSelector is template_ID; PathField is a path
// with a folder button.
//
// SPDX-License-Identifier: GPL-3.0-or-later

package templates

import (
	"slices"

	. "github.com/emad-elsaid/bui-go/ui/core"
	. "github.com/emad-elsaid/bui-go/ui/widgets"

	"fmt"

	"github.com/emad-elsaid/bui-go/kit"
	"github.com/emad-elsaid/bui-go/kit/widgets/controls"
	"github.com/emad-elsaid/bui-go/kit/widgets/menus"
	"github.com/emad-elsaid/bui-go/kit/widgets/text"
)

// IDSelectorOpts is IDSelector.
type IDSelectorOpts struct {
	StackOpts
	Icon       string // data-block icon; "" keeps Python's "MESH_DATA"
	FakeUser   bool
	StartEmpty bool // Python's value="": no data-block selected
	OnChange   func(name string)
	OnNew      func(name string)
	OnUnlink   func()
}

// IDSelector is a data-block selector: a browse dropdown, an editable
// name, Blender's fake-user toggle, duplicate and unlink.
func IDSelector(items []string, value string, o IDSelectorOpts) *kit.Node {
	items = append([]string(nil), items...)
	icon := o.Icon
	if icon == "" {
		icon = "MESH_DATA"
	}
	if value == "" && !o.StartEmpty && len(items) > 0 {
		value = items[0] // Python's value=None
	}
	icons := make([]string, len(items))
	for i := range icons {
		icons[i] = icon
	}

	browse := Dropdown("", items, value, DropdownOpts{
		ChoiceOpts: ChoiceOpts{Opts: Opts{Fixed: true, Desc: "Browse data-blocks"}, Icons: icons},
		IconOnly:   true,
	})
	name := TextField("", value, TextOpts{Opts: Opts{Weight: 6, Desc: "Data-block name"}})
	fake := Toggle("", o.FakeUser, CheckOpts{
		Opts:   Opts{Fixed: true, Desc: "Save this data-block even if it has no users"},
		Icon:   "FAKE_USER_OFF",
		IconOn: "FAKE_USER_ON",
	})
	dup := IconButton("DUPLICATE", IconButtonOpts{
		Opts: Opts{Fixed: true, Desc: "Duplicate the data-block"}, Emboss: true,
	})
	unlink := IconButton("X", IconButtonOpts{
		Opts: Opts{Fixed: true, Desc: "Unlink the data-block"}, Emboss: true,
	})

	stack := o.StackOpts
	stack.Align = true
	root := Row(stack, browse, name, fake, dup, unlink)

	On(root, Handlers{Change: func(n *kit.Node) {
		if o.OnChange != nil {
			o.OnChange(IDSelectorValue(n))
		}
	}})
	setLeaf(root, &leafState{
		idNew:    o.OnNew,
		idUnlink: o.OnUnlink,
		idIcon:   icon,
	})
	On(browse, Handlers{Change: func(n *kit.Node) {
		setIDSelectorValue(root, idBrowseValue(n), true)
	}})
	On(name, Handlers{Change: func(n *kit.Node) {
		idSelectorRenamed(root, n.Text)
	}})
	On(dup, Handlers{Click: func() { IDSelectorDuplicate(root) }})
	On(unlink, Handlers{Click: func() { IDSelectorUnlink(root) }})
	return root
}

// IDSelectorItems is Python's items.
func IDSelectorItems(n *kit.Node) []string {
	b := idBrowse(n)
	if b == nil {
		return nil
	}
	return append([]string(nil), b.Items.V...)
}

// SetIDSelectorItems replaces the data-block names.
func SetIDSelectorItems(n *kit.Node, items []string) {
	setIDItems(n, append([]string(nil), items...))
}

// IDSelectorValue is Python's value: the name field's text.
func IDSelectorValue(n *kit.Node) string {
	t := idName(n)
	if t == nil {
		return ""
	}
	return t.Text
}

// SetIDSelectorValue sets the name and selection and reports the change.
func SetIDSelectorValue(n *kit.Node, name string) {
	setIDSelectorValue(n, name, true)
}

// SetIDSelectorValueSilent sets the name and selection without notifying.
func SetIDSelectorValueSilent(n *kit.Node, name string) {
	setIDSelectorValue(n, name, false)
}

// IDSelectorFakeUser is the fake-user toggle's state.
func IDSelectorFakeUser(n *kit.Node) bool {
	t := idFake(n)
	return t != nil && t.Value != 0
}

// SetIDSelectorFakeUser presses or releases the fake-user toggle.
func SetIDSelectorFakeUser(n *kit.Node, v bool) {
	if t := idFake(n); t != nil {
		t.SetValueInitial(onOff(v))
	}
}

// IDSelectorDuplicate adds "base.%03d" and selects it, as Python does.
func IDSelectorDuplicate(n *kit.Node) {
	base := IDSelectorValue(n)
	if base == "" {
		base = "Data"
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
	if s := leafOf(n); s != nil && s.idNew != nil {
		s.idNew(name)
	}
}

// IDSelectorUnlink clears the name and calls OnUnlink.
func IDSelectorUnlink(n *kit.Node) {
	if t := idName(n); t != nil {
		t.SetTextValue("")
	}
	if s := leafOf(n); s != nil && s.idUnlink != nil {
		s.idUnlink()
	}
}

// idBrowse, idName and idFake find the row's controls.
func idBrowse(n *kit.Node) *kit.Node { return findClass(n, menus.DropdownClass()) }
func idName(n *kit.Node) *kit.Node   { return findClass(n, text.TextClass()) }
func idFake(n *kit.Node) *kit.Node   { return findClass(n, controls.ToggleClass()) }

// idBrowseValue is the selected item's text, or "".
func idBrowseValue(b *kit.Node) string {
	if b == nil {
		return ""
	}
	i := int(b.Value)
	if i >= 0 && i < len(b.Items.V) {
		return b.Items.V[i]
	}
	return ""
}

// setIDItems writes the names and the data-block icons.
func setIDItems(n *kit.Node, items []string) {
	b := idBrowse(n)
	if b == nil {
		return
	}
	icon := "MESH_DATA"
	if s := leafOf(n); s != nil && s.idIcon != "" {
		icon = s.idIcon
	}
	icons := make([]string, len(items))
	for i := range icons {
		icons[i] = icon
	}
	b.SetItems(items)
	b.SetIconNames(icons)
}

// setIDSelectorValue writes the name and selection, optionally notifying.
func setIDSelectorValue(n *kit.Node, name string, notify bool) {
	if t := idName(n); t != nil {
		t.SetTextValue(name)
	}
	if b := idBrowse(n); b != nil {
		for i, it := range b.Items.V {
			if it == name {
				b.SetValueInitial(float64(i))
				break
			}
		}
	}
	if notify {
		if h := Callbacks(n); h.Change != nil {
			h.Change(n)
		}
	}
}

// idSelectorRenamed is Python's _renamed: an edited name renames the
// selected item in place when the new name is unused.
func idSelectorRenamed(n *kit.Node, name string) {
	items := IDSelectorItems(n)
	old := idBrowseValue(idBrowse(n))
	oldIndex := slices.Index(items, old)
	if oldIndex >= 0 && name != "" && slices.Index(items, name) < 0 {
		items[oldIndex] = name
		setIDItems(n, items)
		setIDSelectorValue(n, name, false)
	}
	if h := Callbacks(n); h.Change != nil {
		h.Change(n)
	}
}

// PathFieldOpts is PathField.
type PathFieldOpts struct {
	StackOpts
	Directory bool
	OnBrowse  func() string // "" means the user picked nothing
	OnChange  func(path string)
}

// PathField is a path with a folder button. OnBrowse opens the host's own
// picker; without it the kit's FileDialog runs (folder mode when
// Directory), and a headless build with no window does nothing.
func PathField(label, value string, o PathFieldOpts) *kit.Node {
	field := TextField(label, value, TextOpts{
		Opts: Opts{Weight: 8}, OnChange: o.OnChange,
	})
	button := IconButton("FILE_FOLDER", IconButtonOpts{
		Opts: Opts{Fixed: true, Desc: "Open the file browser"}, Emboss: true,
	})
	stack := o.StackOpts
	stack.Align = true
	root := Row(stack, field, button)
	setLeaf(root, &leafState{
		pathDir:    o.Directory,
		pathBrowse: o.OnBrowse,
	})
	On(button, Handlers{Click: func() { PathFieldBrowse(root) }})
	return root
}

// PathFieldValue is Python's value.
func PathFieldValue(n *kit.Node) string {
	if f := pathFieldText(n); f != nil {
		return f.Text
	}
	return ""
}

// SetPathFieldValue sets the path and reports it.
func SetPathFieldValue(n *kit.Node, path string) {
	setPathFieldValue(n, path, true)
}

// SetPathFieldValueSilent sets the path without notifying.
func SetPathFieldValueSilent(n *kit.Node, path string) {
	setPathFieldValue(n, path, false)
}

// PathFieldDirectory reports whether the picker chooses folders.
func PathFieldDirectory(n *kit.Node) bool {
	s := leafOf(n)
	return s != nil && s.pathDir
}

// PathFieldBrowse runs the folder button, Python's PathField.browse.
func PathFieldBrowse(n *kit.Node) {
	if n == nil {
		return
	}
	s := leafOf(n)
	path := ""
	if s != nil && s.pathBrowse != nil {
		path = s.pathBrowse()
	} else {
		mode := kit.FBModeOpen
		if s != nil && s.pathDir {
			mode = kit.FBModeDirectory
		}
		picker := kit.Picker
		if ctx := n.Ctx(); ctx != nil && ctx.Picker != nil {
			picker = ctx.Picker
		}
		if picker == nil {
			return
		}
		paths, count, err := picker.Pick("", mode, "", "", nil, false)
		if err == nil && count > 0 && len(paths) > 0 {
			path = paths[0]
		}
	}
	if path != "" {
		SetPathFieldValue(n, path)
	}
}

// pathFieldText finds the path text field.
func pathFieldText(n *kit.Node) *kit.Node { return findClass(n, text.TextClass()) }

func setPathFieldValue(n *kit.Node, path string, notify bool) {
	f := pathFieldText(n)
	if f == nil {
		return
	}
	if notify {
		// the text field's change event reports it (and records undo)
		f.SetValueString(path)
	} else {
		f.SetTextValue(path)
	}
}
