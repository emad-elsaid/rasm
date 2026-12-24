// SPDX-License-Identifier: GPL-3.0-or-later

// Package panelbody lays out the contents of a collapsible panel.
package panelbody

import (
	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/widgets/flex"
)

// PanelBody stacks rows and full-width subpanels.
type PanelBody struct {
	flex.Flex
}

// New surrounds ordinary rows with margins and leaves nested panels flush.
func New(children ...rasm.Widget) *PanelBody {
	body := &PanelBody{}
	body.Init(body, flex.Opt{Direction: flex.Column, Gap: new(0), Resolve: contentMargins}, children)

	return body
}

// WidgetInfo identifies the panel content layout.
func (*PanelBody) WidgetInfo() rasm.Metadata {
	return rasm.Metadata{Name: "panelbody"}
}

func contentMargins(rd *rasm.Renderer, prev, c, next *rasm.Base, item flex.Item) flex.Item {
	if c.Meta.DragGroup == rasm.DragGroupPanel {
		return item
	}

	p := 0.4 * rd.LayoutUnit()

	item.Margin = flex.Insets{Left: p, Right: p, Top: 5 * rd.Scale()}

	if prev == nil || prev.Meta.DragGroup == rasm.DragGroupPanel {
		item.Margin.Top = p
	}

	if next == nil || next.Meta.DragGroup == rasm.DragGroupPanel {
		item.Margin.Bottom = p
	}

	return item
}
