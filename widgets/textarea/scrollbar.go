// SPDX-License-Identifier: GPL-3.0-or-later

package textarea

import (
	"github.com/emad-elsaid/rasm"
)

func taBarShown(n *Textarea) bool {
	return taWraps(n) && n.nlines > visibleLines(n)
}

func taBarRects(n *Textarea) (track, thumb rasm.Rect) {
	pad, bw := taBarPad(n), taBarW(n)
	top := n.Y + pad
	h := max(1, n.H-2*pad)
	vis := visibleLines(n)

	track = rasm.R(n.X+n.W-pad-bw, top, bw, h)

	f := float32(h) / float32(max(1, n.nlines))
	th := rasm.ClampI(int(rasm.Ceil(f*float32(vis))), min(h, rasm.IRound(hpx(rasm.RendererOf(n), 10))), h)
	ty := rasm.ClampI(top+int(rasm.Ceil(f*float32(n.scroll))), top, top+h-th)

	thumb = rasm.R(track.Xmin, ty, bw, th)

	return track, thumb
}

// taBarTo moves the thumb to follow the pointer at y.
func taBarTo(n *Textarea, y int) {
	pad := taBarPad(n)
	h := max(1, n.H-2*pad)
	rng := max(0, n.nlines-visibleLines(n))
	k := rasm.ClampF(float32(y-n.Y-pad)/float32(h), 0, 1)

	n.scroll = rasm.ClampI(int(k*float32(rng)+0.5), 0, rng)
	n.Invalidate()
}
