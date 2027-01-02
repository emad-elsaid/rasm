// SPDX-License-Identifier: GPL-3.0-or-later

// Package vectorscope plots Rec. 709 chroma density.
package vectorscope

import (
	"image"
	"image/color"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/a11y"
	"github.com/emad-elsaid/rasm/colors"
	"github.com/emad-elsaid/rasm/internal/scalar"
	"github.com/emad-elsaid/rasm/internal/scope"
	"github.com/emad-elsaid/rasm/widgets/text"
)

// Vectorscope plots Cb to the right and Cr upward about a neutral center.
type Vectorscope struct {
	rasm.Base

	Input        image.Image // Init samples and releases this frame.
	SkinToneLine bool

	caption text.Text
	trace   scope.Trace
}

// Init binds the vectorscope at its final address.
func (w *Vectorscope) Init() {
	if w.Widget() != nil {
		return
	}

	rasm.InitBase(w)
	w.caption.Meta.SetDecorative()
	w.SetImage(w.Input)

	w.Input = nil
}

// ChildCount reports the number of inline controls.
func (*Vectorscope) ChildCount() int {
	return 1
}

// Child returns the inline control at index i.
func (w *Vectorscope) Child(i int) rasm.Widget {
	if i == 0 {
		return &w.caption
	}

	return nil
}

// Metadata exposes the plot as a read-only image.
func (*Vectorscope) Metadata() rasm.Metadata {
	return rasm.Metadata{Name: "vectorscope", A11yRole: a11y.RoleImage}
}

// SetImage computes the density immediately without retaining the frame.
func (w *Vectorscope) SetImage(frame image.Image) {
	w.trace.Reset()
	scope.Scan(frame, func(_, r, g, b float64) {
		w.trace.Add(chroma(r, g, b))
	})
	w.Invalidate()
}

// Layout reserves a square of twelve layout units.
func (w *Vectorscope) Layout(rd *rasm.Renderer, _ rasm.Constraints) (width, height float32) {
	return 12 * rd.LayoutUnit(), 12 * rd.LayoutUnit()
}

// DrawTree centers the trace over rings, axes and 75 percent color bar targets.
func (w *Vectorscope) DrawTree(rd *rasm.Renderer) {
	d := min(w.W, w.H)
	if d <= 0 {
		return
	}

	rd.ClipPush(w.X, w.Y, w.W, w.H)

	defer rd.ClipPop()

	rd.Fill(float32(w.X), float32(w.Y), float32(w.W), float32(w.H), color.NRGBA{13, 20, 28, 255})

	left, top := w.X+(w.W-d)/2, w.Y+(w.H-d)/2
	r := float32(d) / 2
	x, y := float32(left)+r, float32(top)+r

	grid := [4]float32{0.26, 0.35, 0.4, 0.65}
	for i := 1; i <= 4; i++ {
		rd.R.Circle(x, y, r*0.24*float32(i), 1, grid)
	}

	rd.R.Line(x-r, y, x+r, y, 1, grid)
	rd.R.Line(x, y-r, x, y+r, 1, grid)

	if w.SkinToneLine {
		rd.R.Line(x, y, x-0.47*r, y-0.84*r, 1, [4]float32{1, 0.72, 0.49, 0.7})
	}

	w.targets(rd, x, y, r)
	w.trace.Draw(rd, rasm.Pixels(left, top, d, d), [3]uint8{133, 255, 211})
}

func (w *Vectorscope) targets(rd *rasm.Renderer, x, y, r float32) {
	u := rd.Unit()

	for i, name := range []string{"R", "Yl", "G", "Cy", "B", "Mg"} {
		rgb := [6][3]uint8{{1, 0, 0}, {1, 1, 0}, {0, 1, 0}, {0, 1, 1}, {0, 0, 1}, {1, 0, 1}}[i]
		a, b, c := rgb[0], rgb[1], rgb[2]
		col := color.NRGBA{85 + 170*a, 85 + 170*b, 85 + 170*c, 255}
		cx, cy := chroma(float64(a), float64(b), float64(c))
		dx, dy := float32(float32(2*cx-1)*r), float32(float32(2*cy-1)*r)
		rd.R.Circle(x+0.75*dx, y+0.75*dy, max(2, r*0.035), 1, colors.RGBA(col))

		if r < float32(4*u) {
			continue
		}

		lineWidth, lineHeight := w.caption.LineSize(rd, name)
		width := int(scalar.Ceil(lineWidth))
		height := max(u, int(scalar.Ceil(lineHeight)))

		if float32(max(width, height)+1) > 0.4*r {
			continue
		}

		width = max(width, 2*u)

		rect := rasm.Pixels(int(x+dx)-width/2, int(y+dy)-height/2, width, height)
		w.caption.Paint(rd, rect, name, col, rasm.AlignCenter, 0)
	}
}

func chroma(r, g, b float64) (cx, cy float64) {
	y := colors.Luma(r, g, b)

	return 0.5 + 0.8*(b-y)/1.8556, 0.5 - 0.8*(r-y)/1.5748
}
