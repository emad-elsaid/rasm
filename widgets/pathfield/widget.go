// SPDX-License-Identifier: GPL-3.0-or-later

// Package pathfield pairs a path editor with a file or directory picker.
package pathfield

import (
	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/icons"
	"github.com/emad-elsaid/rasm/widgets/button"
	"github.com/emad-elsaid/rasm/widgets/filebrowser"
	"github.com/emad-elsaid/rasm/widgets/flex"
	"github.com/emad-elsaid/rasm/widgets/textfield"
	"github.com/emad-elsaid/rasm/widgets/tooltip"
)

// PathField pairs an editable path with a file or directory picker.
type PathField struct {
	Label, Initial string
	OnChange       func(string)
	rasm.Base
	layout    flex.Layout
	field     *textfield.TextField
	Directory bool
	OnBrowse  func() string
}

// Init binds the pathfield at its final address.
func (root *PathField) Init() {
	if root.Widget != nil {
		return
	}

	field := rasm.Init(&textfield.TextField{Label: root.Label, Text: root.Initial, OnChange: func(value string) {
		if root.OnChange != nil {
			root.OnChange(value)
		}
	}})
	browse := button.New("", button.Opt{
		Icon: icons.FileFolder(), Tooltip: tooltip.Text("Open the file browser"),
	})
	root.field = field

	options := flex.Layout{Align: true, Items: []flex.Item{flex.Portion(1)}}
	root.layout = options
	root.layout.Bind(root, []rasm.Widget{field, browse})

	rasm.On(browse, rasm.Handlers{Click: func() { Browse(root) }})
}

// Measure returns the preferred size of the controls.
func (w *PathField) Measure(rd *rasm.Renderer) (width, height float32) {
	return w.layout.Measure(rd)
}

// Arrange places the controls in the assigned bounds.
func (w *PathField) Arrange(rd *rasm.Renderer) {
	w.layout.Arrange(rd)
}

// Detached clears the removed control's layout rules and cached size.
func (w *PathField) Detached(child *rasm.Base) {
	w.layout.Detached(child)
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
	return n != nil && n.Directory
}

// Browse activates the field's folder button.
func Browse(n *PathField) {
	if n == nil {
		return
	}

	var path string

	if n.OnBrowse != nil {
		path = n.OnBrowse()
	} else {
		path = n.pickPath()
	}

	if path != "" {
		SetPathFieldValue(n, path)
	}
}

func (w *PathField) pickPath() string {
	mode := filebrowser.FBModeOpen
	if w.Directory {
		mode = filebrowser.FBModeDirectory
	}

	ctx := w.Ctx()
	if ctx == nil {
		return ""
	}

	paths, count, err := filebrowser.FileDialog(ctx.NewWindow, "", mode, "", "", nil, false)
	if err == nil && count > 0 && len(paths) > 0 {
		return paths[0]
	}

	return ""
}
