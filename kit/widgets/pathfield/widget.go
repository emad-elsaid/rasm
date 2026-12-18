// SPDX-License-Identifier: GPL-3.0-or-later

// Package pathfield pairs a path editor with a file or directory picker.
package pathfield

import (
	"github.com/emad-elsaid/bui-go/kit"
	"github.com/emad-elsaid/bui-go/kit/widgets/button"
	"github.com/emad-elsaid/bui-go/kit/widgets/filebrowser"
	"github.com/emad-elsaid/bui-go/kit/widgets/row"
	"github.com/emad-elsaid/bui-go/kit/widgets/text"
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
		Weight: 8, OnChange: o.OnChange,
	})
	button := button.New("", button.Opt{
		Icon: "FILE_FOLDER", Fixed: true, Desc: "Open the file browser",
	})
	root := &PathField{field: field, directory: o.Directory, onBrowse: o.OnBrowse}
	o.Align = true
	kit.InitStack(root, o.StackOpt, []kit.Widget{field, button})
	kit.On(button, kit.Handlers{Click: func() { PathFieldBrowse(root) }})

	return root
}

// PathFieldValue returns the text in the path field.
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

// PathFieldBrowse activates the field's folder button.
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
