// SPDX-License-Identifier: GPL-3.0-or-later

// Package vertical lays out the children of columns and boxes.
package vertical

import "github.com/emad-elsaid/rasm"

// Measure sizes a padded vertical stack.
func Measure(rd *rasm.Renderer, n *rasm.Base, layout *rasm.StackLayout) (int, int) {
	gap, p := layout.Gap(false), layout.Padding
	w, h, count := 0, 0, 0

	for _, c := range n.Kids {
		if !c.Visible() {
			continue
		}

		cw, ch := rasm.Natural(c, rd)

		w = max(w, cw)

		h += ch

		if count > 0 {
			h += gap
		}

		count++
	}

	return w + 2*p, h + 2*p
}

// Arrange shares spare vertical space between filling children.
func Arrange(rd *rasm.Renderer, n *rasm.Base, layout *rasm.StackLayout) {
	gap, p := layout.Gap(false), layout.Padding
	// spare height goes to the children marked `fill`
	count, used, fills := 0, 0, 0

	for _, c := range n.Kids {
		if c.Visible() {
			_, ch := rasm.Natural(c, rd)
			count++

			used += ch

			if c.Fill != 0 {
				fills++
			}
		}
	}

	spare := 0
	if fills > 0 {
		spare = max(0, n.H-2*p-used-gap*max(0, count-1))
	}

	y := n.Y + p
	k := 0

	for _, c := range n.Kids {
		if !c.Visible() {
			continue
		}

		c.Corners = layout.JoinCorners(k, count, rasm.CnrTL|rasm.CnrTR, rasm.CnrBL|rasm.CnrBR)

		_, ch := rasm.Natural(c, rd)

		if c.Fill != 0 && fills > 0 {
			extra := spare / fills

			ch += extra

			spare -= extra
			fills--
		}

		rasm.Arrange(c, n.X+p, y, n.W-2*p, ch, rd)

		y += ch + gap
		k++
	}
}
