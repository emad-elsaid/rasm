// SPDX-License-Identifier: GPL-3.0-or-later

// Package pathfield pairs a path editor with a file or directory picker.
package pathfield

import (
	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/icons"
	"github.com/emad-elsaid/rasm/widgets/button"
	"github.com/emad-elsaid/rasm/widgets/filebrowser"
	"github.com/emad-elsaid/rasm/widgets/flex"
	"github.com/emad-elsaid/rasm/widgets/row"
	"github.com/emad-elsaid/rasm/widgets/text"
)

// PathField pairs an editable path with a file or directory picker.
type PathField struct {
	row.Row
	field     *text.Text
	directory bool
	onBrowse  func() string
}

// New uses OnBrowse when provided and otherwise opens a file browser.
func New(label, value string, o Opt) *PathField {
	field := text.New(label, value, text.Opt{
		OnChange: o.OnChange,
	})
	button := button.New("", button.Opt{
		Icon: icons.FileFolder(), Desc: "Open the file browser",
	})
	root := &PathField{field: field, directory: o.Directory, onBrowse: o.OnBrowse}

	o.Align = true

	layout := flex.Opt{Opt: o.Opt, Join: o.Align, Gap: o.Spacing}

	layout.Items = []flex.Item{flex.Portion(8), {}}
	root.Init(root, layout, []rasm.Widget{field, button})

	root.Padding = o.Padding

	rasm.On(button, rasm.Handlers{Click: func() { Browse(root) }})

	return root
}

// WidgetInfo identifies the pathfield composite.
func (*PathField) WidgetInfo() rasm.Metadata {
	return rasm.Metadata{Name: "pathfield"}
}

// Value returns the text in the path field.
func Value(n *PathField) string {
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

// Directory reports whether the picker chooses folders.
func Directory(n *PathField) bool {
	return n != nil && n.directory
}

// Browse activates the field's folder button.
func Browse(n *PathField) {
	if n == nil {
		return
	}

	var path string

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
	mode := filebrowser.FBModeOpen
	if n.directory {
		mode = filebrowser.FBModeDirectory
	}

	ctx := n.Ctx()
	if ctx == nil {
		return ""
	}

	paths, count, err := filebrowser.FileDialog(ctx.NewWindow, "", mode, "", "", nil, false)
	if err == nil && count > 0 && len(paths) > 0 {
		return paths[0]
	}

	return ""
}
