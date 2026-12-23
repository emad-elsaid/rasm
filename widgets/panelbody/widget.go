// SPDX-License-Identifier: GPL-3.0-or-later

// Package panelbody lays out the contents of a collapsible panel.
package panelbody

import (
	"github.com/emad-elsaid/rasm"
)

// PanelBody stacks rows and full-width subpanels.
type PanelBody struct {
	rasm.Base
	rasm.StackLayout
}

// New surrounds ordinary rows with margins and leaves nested panels flush.
func New(children ...rasm.Widget) *PanelBody {
	body := &PanelBody{}
	rasm.InitBase(body, &body.StackLayout)

	body.SetPaddingUnits(0.4)

	for _, child := range children {
		body.Add(child)
	}

	return body
}

// WidgetInfo identifies the panel content layout.
func (*PanelBody) WidgetInfo() rasm.Metadata {
	return rasm.Metadata{Name: "panelbody"}
}

// Measure includes margins around content blocks but not adjoining subpanels.
func (b *PanelBody) Measure(rd *rasm.Renderer) (float32, float32) {
	return b.layout(rd, false)
}

// Arrange insets content rows and gives subpanels the full width.
func (b *PanelBody) Arrange(rd *rasm.Renderer) {
	b.layout(rd, true)
}

func (n *PanelBody) layout(rd *rasm.Renderer, place bool) (float32, float32) {
	r := n.LayoutRect
	p, gap := n.Inset(rd), n.Gap(rd, 5*rd.Scale())

	var y, w float32

	inContent := false

	for _, c := range n.Kids {
		if !c.Visible() {
			continue
		}

		cw, ch := rasm.Natural(c, rd)
		if c.Meta.DragGroup == rasm.DragGroupPanel {
			if inContent {
				y += p // the content's bottom margin

				inContent = false
			}

			if place {
				rasm.Arrange(c, r.Xmin, r.Ymin+y, r.W(), ch, rd)
			}

			w = max(w, cw)

			y += ch

			continue
		}

		if inContent {
			y += gap // the gap between rows
		} else {
			y += p // the top margin
		}

		inContent = true

		if place {
			rasm.Arrange(c, r.Xmin+p, r.Ymin+y, r.W()-2*p, ch, rd)
		}

		w = max(w, cw+2*p)

		y += ch
	}

	if inContent {
		y += p
	}

	return w, y
}
