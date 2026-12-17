// SPDX-License-Identifier: GPL-3.0-or-later

// Package area hosts an editor and its surrounding regions.
package area

import (
	"github.com/emad-elsaid/bui-go/kit"
	"github.com/emad-elsaid/bui-go/kit/widgets/areaheader"
	"github.com/emad-elsaid/bui-go/kit/widgets/internal/screenmodel"
)

// Area hosts one main view and auxiliary editor regions.
type Area struct {
	screenmodel.Area
}

// New builds an editor with an optional header, main body and named regions.
func New(editor string, body kit.Widget, o Opt, regions ...kit.Widget) *Area {
	n := &Area{}
	kit.InitBase(n)
	screenmodel.InitArea(&n.Area, editor)
	o.Apply(n)
	if !o.Fixed { // Fill the available space by default.
		n.SetFill(true)
	}
	if o.Header != nil {
		n.Add(areaheader.New(areaheader.Opt{}, o.Header...))
	}
	if body != nil {
		n.Add(body)
	}

	for _, r := range regions {
		if r != nil {
			n.Add(r)
		}
	}

	return n
}

// Editor returns the editor name or an empty string for a nil area.
func (w *Area) Editor() string {
	return screenmodel.AreaOf(w).Editor()
}

// SetEditor changes the editor name when the area exists.
func (w *Area) SetEditor(editor string) {
	screenmodel.AreaOf(w).SetEditor(editor)
}

// SetFullMode switches an attached area between normal, maximized and full views.
func (w *Area) SetFullMode(state int) bool {
	return screenmodel.AreaOf(w).SetFullMode(state)
}
