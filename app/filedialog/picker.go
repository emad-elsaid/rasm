// SPDX-License-Identifier: GPL-3.0-or-later

// Package filedialog composes file browsers into application-owned windows.
package filedialog

import (
	"github.com/emad-elsaid/rasm/app"
	"github.com/emad-elsaid/rasm/widgets/filebrowser"
	"github.com/emad-elsaid/rasm/widgets/pathfield"
)

// Picker opens one file browser at a time for its parent window.
type Picker struct {
	parent *app.Window
	active *app.Window
}

// New binds a reusable picker to the parent window's lifetime.
func New(parent *app.Window) *Picker {
	if parent == nil || parent.Ctx == nil || parent.App() == nil {
		return &Picker{}
	}

	p := &Picker{parent: parent}
	parent.Ctx.OnFree(func() {
		p.parent = nil
		p.active.Close()
	})

	return p
}

// Open queues a detached browser on the app loop and reports the result through OnSubmit at close.
func (p *Picker) Open(title string, browser *filebrowser.Filebrowser) *app.Window {
	if p == nil || p.parent == nil || p.parent.Ctx == nil || p.active != nil {
		return nil
	}

	win := p.parent.App().NewWindowWith(title, [2]int{}, app.Opts{
		DisableVSync: p.parent.Opts.DisableVSync,
		A11yHooks:    p.parent.Opts.A11yHooks,
	}, browser)
	if win == nil {
		return nil
	}

	win.Ctx.InheritResources(p.parent.Ctx)

	win.Size[0], win.Size[1] = browser.DialogSize()

	if title == "" {
		win.Title = [...]string{"Open", "Save As", "Select Folder"}[browser.Mode()]
	}

	p.active = win

	var (
		result    []string
		submitted bool
	)

	original := browser.OnSubmit

	browser.OnSubmit = func(paths []string) {
		if submitted {
			return
		}

		result, submitted = paths, true

		win.Close()
	}

	win.Ctx.OnFree(func() {
		browser.OnSubmit = original
		p.active = nil

		if original != nil {
			original(result)
		}
	})

	return win
}

// Browse opens a picker for a field attached to the parent window.
func (p *Picker) Browse(field *pathfield.PathField) {
	if p == nil || p.parent == nil || p.parent.Ctx == nil || field == nil {
		return
	}

	if field.Ctx() != p.parent.Ctx {
		return
	}

	ctx := p.parent.Ctx
	value := field.Value()
	mode := filebrowser.FBModeOpen

	if field.Directory {
		mode = filebrowser.FBModeDirectory
	}

	p.Open("", &filebrowser.Filebrowser{
		InitialMode: mode,
		OnSubmit: func(paths []string) {
			if p.parent == nil || field.Ctx() != ctx || len(paths) == 0 || field.Value() != value {
				return
			}

			if edit := field.Editor.ActiveEdit(); edit != nil && (edit.Text != value || edit.Ime.Composing) {
				return
			}

			field.SetValue(paths[0])
		},
	})
}
