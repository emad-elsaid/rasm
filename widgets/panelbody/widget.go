// SPDX-License-Identifier: GPL-3.0-or-later

// Package panelbody lays out the contents of a collapsible panel.
package panelbody

import (
	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/core"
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

	body.Padding = core.IRound(0.4 * float32(rasm.Unit()))

	for _, child := range children {
		body.Add(child)
	}

	return body
}

// Measure includes margins around content blocks but not adjoining subpanels.
func (b *PanelBody) Measure(rd *rasm.Renderer) (int, int) {
	return b.layout(rd, false)
}

// Arrange insets content rows and gives subpanels the full width.
func (b *PanelBody) Arrange(rd *rasm.Renderer) {
	b.layout(rd, true)
}

func (n *PanelBody) layout(rd *rasm.Renderer, place bool) (int, int) {
	p, gap := n.Padding, n.Gap(false)
	if n.Spacing < 0 && !n.Align {
		gap = core.IRound(5 * rd.Scale())
	}

	y, w := 0, 0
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
				rasm.Arrange(c, n.X, n.Y+y, n.W, ch, rd)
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
			rasm.Arrange(c, n.X+p, n.Y+y, n.W-2*p, ch, rd)
		}

		w = max(w, cw+2*p)

		y += ch
	}

	if inContent {
		y += p
	}

	return w, y
}
