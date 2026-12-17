// SPDX-License-Identifier: GPL-3.0-or-later

// Package panelbody lays out the contents of a collapsible panel.
package panelbody

import "github.com/emad-elsaid/bui-go/kit"

// PanelBody stacks rows and full-width subpanels.
type PanelBody struct {
	kit.Base
	kit.StackLayout
}

// New surrounds ordinary rows with margins and leaves nested panels flush.
func New(children ...kit.Widget) *PanelBody {
	body := &PanelBody{}
	kit.InitBase(body, &body.StackLayout)
	body.Padding = kit.IRound(0.4 * float32(kit.Unit()))

	for _, child := range children {
		body.Add(child)
	}

	return body
}

// Measure includes margins around content blocks but not adjoining subpanels.
func (b *PanelBody) Measure(rd *kit.Renderer) (int, int) {
	return b.layout(rd, false)
}

// Arrange insets content rows and gives subpanels the full width.
func (b *PanelBody) Arrange(rd *kit.Renderer) {
	b.layout(rd, true)
}

func (n *PanelBody) layout(rd *kit.Renderer, place bool) (int, int) {
	p, gap := n.Padding, n.Gap(false)
	if n.Spacing < 0 && !n.Align {
		gap = kit.IRound(5 * rd.Scale()) // Blender's panel root uses templatespace.
	}
	y, w := 0, 0
	inContent := false

	for _, c := range n.Kids {
		if !c.Visible() {
			continue
		}
		cw, ch := kit.Natural(c, rd)
		if c.Meta.DragGroup == kit.DragGroupPanel {
			if inContent {
				y += p // the content's bottom margin
				inContent = false
			}
			if place {
				kit.Arrange(c, n.X, n.Y+y, n.W, ch, rd)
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
			kit.Arrange(c, n.X+p, n.Y+y, n.W-2*p, ch, rd)
		}
		w = max(w, cw+2*p)
		y += ch
	}
	if inContent {
		y += p
	}

	return w, y
}
