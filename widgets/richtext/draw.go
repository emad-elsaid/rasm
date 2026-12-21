// SPDX-License-Identifier: GPL-3.0-or-later

package richtext

import "github.com/emad-elsaid/rasm"

// Draw paints visible lines with aligned baselines and selection under the glyphs.
func (w *Richtext) Draw(rd *rasm.Renderer) {
	p := w.wrap(rd, w.W)
	rd.ClipPush(w.X, w.Y, w.W, w.H)

	defer rd.ClipPop()

	start, end := w.start, w.end
	if start >= 0 && !w.hasSelectionFocus() {
		start, end = -1, -1
	}

	for _, row := range p.lines[p.lineAt(rd.Clip[1]-w.Y):] {
		y := w.Y + row.top
		if y >= rd.Clip[3] {
			break
		}

		for _, f := range row.parts {
			w.drawPart(rd, row, f, start, end)
		}

		if row.end >= start && row.end < end && w.text[row.end] == '\n' {
			rd.R.FillRect(
				float32(w.X)+row.width,
				float32(y),
				p.size*.4,
				float32(row.height),
				rasm.RGBA(rd.Theme.Selection),
			)
		}
	}
}

func (w *Richtext) drawPart(rd *rasm.Renderer, row line, f fragment, start, end int) {
	run := w.runs[f.run]
	x, y := float32(w.X)+f.x, float32(w.Y+row.top)
	h := float32(row.height)
	base := y + h*.5 + row.size*.36
	color := rasm.RGBA(rd.Theme.Text)

	if !w.Enabled() {
		color[3] *= .5
	}

	if run.Code {
		bg := color

		bg[3] *= .12
		rd.R.FillRect(x, y, f.width, h, bg)
	}

	if start < end && start < f.end && end > f.start {
		a := f.measure(rd, w.text, max(start, f.start))
		b := f.measure(rd, w.text, min(end, f.end))
		rd.R.FillRect(x+a, y, b-a, h, rasm.RGBA(rd.Theme.Selection))
	}

	if run.Link != "" {
		rd.R.FillRect(x, base+rd.Px(), f.width, rd.Px(), color)
	}

	rd.R.SetFont(f.family, f.flags)
	rd.R.DrawText(x, base, f.display(w.text, f.end), f.size, color)
}
