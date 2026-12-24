// SPDX-License-Identifier: GPL-3.0-or-later

package rasm

import (
	"image"

	"github.com/emad-elsaid/rasm/colors"
	"github.com/emad-elsaid/rasm/gpu"
	"github.com/emad-elsaid/rasm/icons"
)

type runPaint struct {
	run *gpu.TextRun
	ink [4]float32
}

// TextLine is the caption component shared by labels and framework overlays.
type TextLine struct {
	paint *runPaint
	Caption
	LeadingIcon
	Align            int
	Bold             bool
	DimIcon          bool
	ink              [4]uint8
	box              image.Rectangle
	pad              int
	state            int
	x, baseline      float32
	positioned, mono bool
}

// Fit covers the parent so control-specific insets can vary with the painted state.
func (w *TextLine) Fit(rd *Renderer) {
	n := w.Caption.owner
	if p := n.Parent; p != nil {
		n.FontScale = p.FontScale
		Arrange(n, float32(p.X), float32(p.Y), float32(p.W), float32(p.H), rd)
	}
}

// Clear removes content when a control displays an image instead.
func (w *TextLine) Clear() {
	w.Present(image.Rectangle{}, "", icons.Icon{}, [4]uint8{}, 0)
}

// Paint draws a caption inside a custom tree traversal.
func (w *TextLine) Paint(rd *Renderer, box image.Rectangle, s string, ink [4]uint8, align, pad int) {
	w.Plain(box, s, ink, align, pad)
	DrawTree(w.Caption.owner, rd)
}

// PaintAt draws a baseline-aligned caption within the parent's clip.
func (w *TextLine) PaintAt(rd *Renderer, x, baseline float32, s string, ink [4]uint8, mono bool) {
	w.Text, w.ink, w.x, w.baseline = s, ink, x, baseline
	w.positioned, w.mono = true, mono
	DrawTree(w.Caption.owner, rd)
}

// PaintRun paints a positioned run with the caller's font and fractional ink.
func (w *TextLine) PaintRun(rd *Renderer, x, y float32, run *gpu.TextRun, ink [4]float32) {
	if run == nil {
		return
	}

	if w.paint == nil {
		w.paint = new(runPaint)
	}

	w.Clear()

	_, _, _, _, w.Text = run.Source()
	w.x, w.baseline = x, y
	*w.paint = runPaint{run, ink}
	DrawTree(w.Caption.owner, rd)

	w.paint.run = nil
}

// Width measures text in this label's style.
func (w *TextLine) Width(rd *Renderer, s string) float32 {
	return rd.TextWidth(s, w.Bold)
}

// Present supplies the current caption for the upcoming child draw.
func (w *TextLine) Present(box image.Rectangle, s string, icon icons.Icon, ink [4]uint8, align int) {
	w.box, w.Text, w.Icon, w.ink, w.Align = box, s, icon, ink, align
	w.positioned = false
	w.pad, w.state = -1, -1
}

// Plain supplies a text-only caption with explicit horizontal padding.
func (w *TextLine) Plain(box image.Rectangle, s string, ink [4]uint8, align, pad int) {
	w.Present(box, s, icons.Icon{}, ink, align)

	w.pad = pad
}

// Choice supplies a selectable caption whose icon dims while idle.
func (w *TextLine) Choice(box image.Rectangle, s string, icon icons.Icon, ink [4]uint8, align, state int) {
	w.Present(box, s, icon, ink, align)

	w.state = state
}

// Draw paints a positioned run or a fitted caption.
func (w *TextLine) Draw(rd *Renderer) {
	switch {
	case w.paint != nil && w.paint.run != nil:
		rd.R.DrawTextRun(w.x, w.baseline, w.paint.run, w.paint.ink)
	case w.positioned && w.mono:
		rd.R.SetFont("monospace", int(rd.TextMode()))
		rd.R.DrawText(w.x, w.baseline, w.Text, rd.FontSize(), colors.RGBA(w.ink))
	case w.positioned:
		rd.TextOut(w.x, w.baseline, w.Text, w.ink, w.Bold)
	case w.box.Empty() || w.Caption.owner.Parent == nil:
		return
	case w.pad >= 0:
		rd.TextInPad(w.box, w.Text, w.ink, w.Align, w.Bold, w.pad)
	case w.state >= 0:
		rd.textIconAlpha(w.box, w.Text, w.Icon, w.ink, w.Align, choiceAlpha(w.Icon, w.state), w.Bold)
	default:
		w.DrawIcon(rd, w.box, w.ink, w.Caption.owner.Parent.Enabled() && !w.DimIcon)
	}
}

// DrawIcon paints a leading icon and the caption in its measured weight.
func (w *TextLine) DrawIcon(rd *Renderer, r image.Rectangle, ink [4]uint8, enabled bool) {
	alpha := float32(1)
	if !enabled {
		alpha = 0.5
	}

	rd.textIconAlpha(r, w.Text, w.Icon, ink, w.Align, alpha, w.Bold)
}

func (w *TextLine) tooltip(rd *Renderer, r image.Rectangle, s string, ink [4]uint8, pad float32) {
	Arrange(w.Caption.owner, float32(r.Min.X), float32(r.Min.Y), float32(r.Dx()), float32(r.Dy()), rd)
	w.PaintAt(rd, float32(r.Min.X)+0.5*pad, rd.TextBaseline(r), s, ink, false)
}

type overlayLines struct {
	root  Base
	lines []*TextLine
}

func (o *overlayLines) line(i int) *TextLine {
	if o.root.Widget == nil {
		InitBase(&o.root)
	}

	for len(o.lines) <= i {
		w := &struct {
			Base
			TextLine
		}{}
		InitBase(w, &w.Caption, &w.LeadingIcon)

		w.Meta.Name = "label"
		o.root.Add(w)

		o.lines = append(o.lines, &w.TextLine)
	}

	return o.lines[i]
}

func (o *overlayLines) trim(count int) {
	for i := len(o.lines) - 1; i >= count; i-- {
		o.lines[i].Caption.owner.Free()

		o.lines[i] = nil
		o.lines = o.lines[:i]
	}
}
