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
	rasm.Base
	Editor    textfield.TextField
	Directory bool
	OnBrowse  func() string
	browse    button.Button
	layout    flex.Layout
	suspended [2]bool
}

// Init binds the path editor and its browse button in place.
func (w *PathField) Init() {
	if w.Widget() != nil {
		return
	}

	w.browse.Icon = icons.FileFolder()
	w.browse.Tooltip = tooltip.Text("Open the file browser")
	w.browse.OnClick = func() { Browse(w) }

	w.layout = flex.Layout{Align: true, Items: []flex.Item{flex.Portion(1)}}
	w.layout.Bind(w, nil)

	if w.Disabled {
		w.SetEnabled(false)
	}
}

// ChildCount includes the editor and browse button even when hidden.
func (*PathField) ChildCount() int {
	return 2
}

// Child returns a control in display order or nil outside the row.
func (w *PathField) Child(i int) rasm.Widget {
	switch i {
	case 0:
		return &w.Editor
	case 1:
		return &w.browse
	}

	return nil
}

// SetEnabled suspends input without enabling controls disabled individually.
func (w *PathField) SetEnabled(on bool) {
	w.Base.SetEnabled(on)

	for i, child := range w.ChildBases() {
		if !on && child.Enabled() || on && w.suspended[i] {
			w.suspended[i] = !on
			child.SetEnabled(on)
		}
	}
}

// Measure returns the preferred size of the controls.
func (w *PathField) Measure(rd *rasm.Renderer) (width, height float32) {
	return w.layout.Measure(rd)
}

// Arrange places the controls in the assigned bounds.
func (w *PathField) Arrange(rd *rasm.Renderer) {
	w.layout.Arrange(rd)
}

// WidgetInfo identifies the pathfield composite.
func (*PathField) WidgetInfo() rasm.Metadata {
	return rasm.Metadata{Name: "pathfield"}
}

// Value returns the text in the path field.
func Value(n *PathField) string {
	if n != nil {
		return n.Editor.Text
	}

	return ""
}

// SetPathFieldValue sets the path and reports it.
func SetPathFieldValue(n *PathField, path string) {
	if n != nil {
		n.Editor.SetValueString(path)
	}
}

// SetPathFieldValueSilent sets the path without notifying.
func SetPathFieldValueSilent(n *PathField, path string) {
	if n != nil {
		n.Editor.SetTextValue(path)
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
