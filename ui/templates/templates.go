// Templates: Blender's composite property layouts from the upstream
// components. IDSelector is template_ID; PathField is a path with a folder
// button.
//
// SPDX-License-Identifier: GPL-3.0-or-later

package templates

import (
	"slices"

	core "github.com/emad-elsaid/bui-go/ui/core"
	widgets "github.com/emad-elsaid/bui-go/ui/widgets"

	"fmt"

	"github.com/emad-elsaid/bui-go/kit"
	"github.com/emad-elsaid/bui-go/kit/widgets/controls"
	"github.com/emad-elsaid/bui-go/kit/widgets/menus"
	"github.com/emad-elsaid/bui-go/kit/widgets/text"
)

// IDSelectorOpts is IDSelector.
type IDSelectorOpts struct {
	core.StackOpts
	Icon     string // data-block icon; empty keeps no icon
	FakeUser bool
	OnChange func(name string)
	OnNew    func(name string)
	OnUnlink func()
}

// IDSelector is a data-block selector: a browse dropdown, an editable
// name, Blender's fake-user toggle, duplicate and unlink.
func IDSelector(items []string, value string, o IDSelectorOpts) *kit.Node {
	items = append([]string(nil), items...)
	icon := o.Icon
	icons := make([]string, len(items))
	for i := range icons {
		icons[i] = icon
	}

	browse := widgets.Dropdown("", items, value, widgets.DropdownOpts{
		ChoiceOpts: widgets.ChoiceOpts{Opts: core.Opts{Fixed: true, Desc: "Browse data-blocks"}, Icons: icons},
		IconOnly:   true,
	})
	name := widgets.TextField("", value, widgets.TextOpts{Opts: core.Opts{Weight: 6, Desc: "Data-block name"}})
	fake := widgets.Toggle("", o.FakeUser, widgets.CheckOpts{
		Opts:   core.Opts{Fixed: true, Desc: "Save this data-block even if it has no users"},
		Icon:   "FAKE_USER_OFF",
		IconOn: "FAKE_USER_ON",
	})
	dup := widgets.IconButton("DUPLICATE", widgets.IconButtonOpts{
		Opts: core.Opts{Fixed: true, Desc: "Duplicate the data-block"}, Emboss: true,
	})
	unlink := widgets.IconButton("X", widgets.IconButtonOpts{
		Opts: core.Opts{Fixed: true, Desc: "Unlink the data-block"}, Emboss: true,
	})

	stack := o.StackOpts
	stack.Align = true
	root := core.RowWith(stack, browse, name, fake, dup, unlink)

	core.On(root, core.Handlers{Change: func(n *kit.Node) {
		if o.OnChange != nil {
			o.OnChange(IDSelectorValue(n))
		}
	}})
	setLeaf(root, &leafState{
		idNew:    o.OnNew,
		idUnlink: o.OnUnlink,
		idIcon:   icon,
	})
	core.On(browse, core.Handlers{Change: func(n *kit.Node) {
		setIDSelectorValue(root, idBrowseValue(n), true)
	}})
	core.On(name, core.Handlers{Change: func(n *kit.Node) {
		idSelectorRenamed(root, n.Text)
	}})
	core.On(dup, core.Handlers{Click: func() { IDSelectorDuplicate(root) }})
	core.On(unlink, core.Handlers{Click: func() { IDSelectorUnlink(root) }})
	return root
}

// IDSelectorItems is upstream's items.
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

// IDSelectorValue is upstream's value: the name field's text.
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
		t.SetValueInitial(core.OnOff(v))
	}
}

// IDSelectorDuplicate adds "base.%03d" and selects it, as upstream does.
func IDSelectorDuplicate(n *kit.Node) {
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
func idBrowse(n *kit.Node) *kit.Node {
	return core.FindWidget(n, func(n *kit.Node) bool { return kit.Is[*menus.Dropdown](n) })
}
func idName(n *kit.Node) *kit.Node {
	return core.FindWidget(n, func(n *kit.Node) bool { return kit.Is[*text.Text](n) })
}
func idFake(n *kit.Node) *kit.Node {
	return core.FindWidget(n, func(n *kit.Node) bool { return kit.Is[*controls.Toggle](n) })
}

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
	icon := ""
	if s := leafOf(n); s != nil {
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
		if h := core.Callbacks(n); h.Change != nil {
			h.Change(n)
		}
	}
}

// idSelectorRenamed renames the selected item in place when the name is unused.
func idSelectorRenamed(n *kit.Node, name string) {
	items := IDSelectorItems(n)
	old := idBrowseValue(idBrowse(n))
	oldIndex := slices.Index(items, old)
	if oldIndex >= 0 && name != "" && slices.Index(items, name) < 0 {
		items[oldIndex] = name
		setIDItems(n, items)
		setIDSelectorValue(n, name, false)
	}
	if h := core.Callbacks(n); h.Change != nil {
		h.Change(n)
	}
}

// PathFieldOpts is PathField.
type PathFieldOpts struct {
	core.StackOpts
	Directory bool
	OnBrowse  func() string // "" means the user picked nothing
	OnChange  func(path string)
}

// PathField is a path with a folder button. OnBrowse opens the host's own
// picker; without it the kit's FileDialog runs (folder mode when
// Directory), and a headless build with no window does nothing.
func PathField(label, value string, o PathFieldOpts) *kit.Node {
	field := widgets.TextField(label, value, widgets.TextOpts{
		Opts: core.Opts{Weight: 8}, OnChange: o.OnChange,
	})
	button := widgets.IconButton("FILE_FOLDER", widgets.IconButtonOpts{
		Opts: core.Opts{Fixed: true, Desc: "Open the file browser"}, Emboss: true,
	})
	stack := o.StackOpts
	stack.Align = true
	root := core.RowWith(stack, field, button)
	setLeaf(root, &leafState{
		pathDir:    o.Directory,
		pathBrowse: o.OnBrowse,
	})
	core.On(button, core.Handlers{Click: func() { PathFieldBrowse(root) }})
	return root
}

// PathFieldValue is upstream's value.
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

// PathFieldBrowse runs the folder button, upstream's PathField.browse.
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
		ctx := n.Ctx()
		if ctx == nil || ctx.Picker == nil {
			return
		}
		paths, count, err := ctx.Picker.Pick("", mode, "", "", nil, false)
		if err == nil && count > 0 && len(paths) > 0 {
			path = paths[0]
		}
	}
	if path != "" {
		SetPathFieldValue(n, path)
	}
}

// pathFieldText finds the path text field.
func pathFieldText(n *kit.Node) *kit.Node {
	return core.FindWidget(n, func(n *kit.Node) bool { return kit.Is[*text.Text](n) })
}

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
