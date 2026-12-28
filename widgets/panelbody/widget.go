// SPDX-License-Identifier: GPL-3.0-or-later

// Package panelbody lays out the contents of a collapsible panel.
package panelbody

import (
	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/widgets/flex"
)

// PanelBody stacks rows and full-width subpanels.
type PanelBody struct {
	rasm.Base
	rasm.Container

	Content []rasm.Widget
	layout  flex.Layout
}

// Init binds the panelbody at its final address.
func (w *PanelBody) Init() {
	if w.Widget() != nil {
		return
	}

	w.layout = flex.Layout{Direction: flex.Column, Spacing: flex.NoGap, Resolve: contentMargins}
	w.layout.Bind(w, w.Content, w.Component())

	w.Content = nil
}

// Measure returns the preferred size of the controls.
func (w *PanelBody) Measure(rd *rasm.Renderer) (width, height float32) {
	return w.layout.Measure(rd)
}

// Arrange places the controls in the assigned bounds.
func (w *PanelBody) Arrange(rd *rasm.Renderer) {
	w.layout.Arrange(rd)
}

// Detached clears the removed control's layout rules and cached size.
func (w *PanelBody) Detached(child *rasm.Base) {
	w.layout.Detached(child)
}

// WidgetInfo identifies the panel content layout.
func (*PanelBody) WidgetInfo() rasm.Metadata {
	return rasm.Metadata{Name: "panelbody"}
}

func contentMargins(rd *rasm.Renderer, prev, c, next *rasm.Base, item flex.Item) flex.Item {
	if isSubpanel(c) {
		return item
	}

	p := 0.4 * rd.LayoutUnit()

	item.Margin = flex.Insets{Left: p, Right: p, Top: 5 * rd.Scale()}

	if prev == nil || isSubpanel(prev) {
		item.Margin.Top = p
	}

	if next == nil || isSubpanel(next) {
		item.Margin.Bottom = p
	}

	return item
}

func isSubpanel(n *rasm.Base) bool {
	_, ok := n.Widget().(interface{ PanelBody() *PanelBody })

	return ok
}
