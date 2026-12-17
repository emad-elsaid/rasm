// SPDX-License-Identifier: GPL-3.0-or-later

package text

import (
	"github.com/emad-elsaid/bui-go/kit"
)

// taBarShown is ta_bar_shown.
func taBarShown(n *kit.Node, t *textareaData) bool {
	return taWraps(n) && t.nlines > visibleLines(n)
}

// taBarRects is ta_bar_rects.
func taBarRects(n *kit.Node, t *textareaData) (track, thumb kit.Rect) {
	pad, bw := taBarPad(n), taBarW(n)
	top := n.Y + pad
	h := max(1, n.H-2*pad)
	vis := visibleLines(n)
	track = kit.R(n.X+n.W-pad-bw, top, bw, h)
	f := float32(h) / float32(max(1, t.nlines))
	th := kit.ClampI(int(kit.Ceil(f*float32(vis))), min(h, kit.IRound(hpx(kit.RendererOf(n), 10))), h)
	ty := kit.ClampI(top+int(kit.Ceil(f*float32(t.scroll))), top, top+h-th)
	thumb = kit.R(track.Xmin, ty, bw, th)

	return track, thumb
}

// taBarTo is ta_bar_to: the thumb follows the mouse at y.
func taBarTo(n *kit.Node, t *textareaData, y int) {
	pad := taBarPad(n)
	h := max(1, n.H-2*pad)
	rng := max(0, t.nlines-visibleLines(n))
	k := kit.ClampF(float32(y-n.Y-pad)/float32(h), 0, 1)
	t.scroll = kit.ClampI(int(k*float32(rng)+0.5), 0, rng)
	kit.Invalidate(n)
}
