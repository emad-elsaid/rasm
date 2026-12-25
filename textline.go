// SPDX-License-Identifier: GPL-3.0-or-later

package rasm

import (
	"image"
	"strings"

	"github.com/emad-elsaid/rasm/internal/scalar"
	"github.com/emad-elsaid/rasm/text"

	"github.com/emad-elsaid/rasm/colors"
	"github.com/emad-elsaid/rasm/gpu"
	"github.com/emad-elsaid/rasm/icons"
)

type runPaint struct {
	run *text.Run
	ink [4]float32
}

// TextLine is the caption component shared by labels and framework overlays.
type TextLine struct {
	paint *runPaint
	Caption
	LeadingIcon
	Align                   int
	Bold                    bool
	DimIcon                 bool
	Underline, UnderlineEnd int // Half-open UTF-8 byte range.
	ink                     [4]uint8
	box                     image.Rectangle
	pad                     int
	state                   int
	x, baseline             float32
	positioned, mono        bool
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
func (w *TextLine) PaintRun(rd *Renderer, x, y float32, run *text.Run, ink [4]float32) {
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
		DrawTextAt(rd, w.x, w.baseline, w.Text, w.ink, w.Bold)
	case w.box.Empty() || w.Caption.owner.Parent == nil:
		return
	case w.pad >= 0:
		w.DrawPadded(rd, w.box, w.Text, w.ink, w.Align, w.Bold, w.pad)
	case w.state >= 0:
		w.textIconAlpha(rd, w.box, w.Text, w.Icon, w.ink, w.Align, choiceAlpha(w.Icon, w.state), w.Bold)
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

	w.textIconAlpha(rd, r, w.Text, w.Icon, ink, w.Align, alpha, w.Bold)
}

// DrawText draws aligned text with an ellipsis if needed and returns the drawn width.
func DrawText(rd *Renderer, r image.Rectangle, s string, color [4]uint8, align int, bold bool) float32 {
	var line TextLine

	return line.DrawPadded(rd, r, s, color, align, bold, rd.Pad())
}

// DrawPadded draws aligned text with explicit padding; a negative pad uses the default.
func (w *TextLine) DrawPadded(
	rd *Renderer,
	r image.Rectangle,
	s string,
	color [4]uint8,
	align int,
	bold bool,
	pad int,
) float32 {
	if s == "" {
		return 0
	}

	if pad < 0 {
		pad = rd.Pad()
	}

	if strings.Contains(s, "\n") {
		return w.textLines(rd, r, s, color, align, bold, pad)
	}

	avail := float32(r.Dx() - 2*pad)

	drawn, ell := fitWithEllipsis(rd, s, avail, bold)
	prefix := drawn

	if ell {
		prefix = drawn[:len(drawn)-len("…")]
	}

	tw := rd.TextWidth(drawn, bold)

	var x float32

	switch lineAlignment(rd, s, bold, align) {
	case AlignLeft:
		x = float32(r.Min.X + pad)
	case AlignRight:
		x = float32(r.Max.X-pad) - tw
	default:
		x = float32(r.Min.X) + (float32(r.Dx())-tw)*0.5
	}

	base := rd.TextBaseline(r)
	rd.ClipPush(r.Min.X, r.Min.Y, r.Dx(), r.Dy())
	DrawTextAt(rd, x, base, drawn, color, bold)

	if w.Underline >= 0 && w.Underline < w.UnderlineEnd && w.UnderlineEnd <= len(prefix) {
		w.underlineText(rd, x, base, drawn, color, bold)
	}

	rd.ClipPop()

	return tw
}

func lineAlignment(rd *Renderer, s string, bold bool, align int) int {
	if align != AlignStart && align != AlignEnd {
		return align
	}

	layout := rd.TextLayout(s, bold)
	rtl := layout != nil && layout.Direction() == gpu.FontRTL

	if (align == AlignStart) == rtl {
		return AlignRight
	}

	return AlignLeft
}

// DrawTextAt draws the shadow and text at whole-pixel coordinates without fitting to a box.
func DrawTextAt(rd *Renderer, x, baseline float32, s string, color [4]uint8, bold bool) {
	family, flags := rd.FontFamily(), rd.textFlags(bold)
	px := scalar.FloorF(x + 0.5)
	py := scalar.FloorF(baseline + 0.5)
	c := colors.RGBA(color)
	// Both shadow styles use filtering.
	if rd.TextShadow() && (rd.Shadow == 1 || rd.Shadow == 3) {
		rd.R.SetFont(family, flags|gpu.FontShadow)

		sc := [4]float32{0, 0, 0, 0.5 * c[3]}
		rd.R.DrawText(px, py+1, s, rd.FontSize(), sc)
	}

	rd.R.SetFont(family, flags)
	rd.R.DrawText(px, py, s, rd.FontSize(), c)
}

func choiceAlpha(icon icons.Icon, state int) float32 {
	alpha := float32(1)
	if state&STDisabled != 0 {
		alpha = 0.5
	}

	if state&(STSelect|STHover) == 0 {
		alpha *= 0.75
		if icon.Tint() != nil {
			alpha *= 0.8
		}
	}

	return alpha
}

func (w *TextLine) textIconAlpha(rd *Renderer,
	r image.Rectangle,
	s string,
	icon icons.Icon,
	color [4]uint8,
	align int,
	alpha float32,
	bold bool,
) {
	if icon.IsZero() {
		w.DrawPadded(rd, r, s, color, align, bold, rd.Pad())

		return
	}

	var tint *[4]uint8

	if icon.Tint() == nil {
		tint = &[4]uint8{color[0], color[1], color[2], 255}
	}

	if s == "" {
		rd.Icon(icon, TextIconCX(r, s), float32(r.Min.Y)+float32(r.Dy())*0.5, tint, alpha, 0)

		return
	}

	// Reserve space on the left before aligning the label.
	rd.Icon(icon, textIconLeftCX(rd, r), float32(r.Min.Y)+float32(r.Dy())*0.5, tint, alpha, 0)

	r.Min.X += rd.IconSize() + scalar.IRound(2*rd.Scale())
	w.DrawPadded(rd, r, s, color, align, bold, rd.Pad())
}

func (w *TextLine) textLines(
	rd *Renderer,
	r image.Rectangle,
	s string,
	color [4]uint8,
	align int,
	bold bool,
	pad int,
) float32 {
	lines := 1 + strings.Count(s, "\n")
	lh := rd.LineHeight()
	y := float32(r.Min.Y) + (float32(r.Dy())-float32(lines)*lh)*0.5
	widest := float32(0)

	for line := range strings.SplitSeq(s, "\n") {
		lr := Pixels(r.Min.X, int(y), r.Dx(), int(lh))
		if w := w.DrawPadded(rd, lr, line, color, align, bold, pad); w > widest {
			widest = w
		}

		y += lh
	}

	return widest
}

// fitWithEllipsis reports truncation and returns just an ellipsis if no prefix fits.
func fitWithEllipsis(rd *Renderer, s string, avail float32, bold bool) (string, bool) {
	if rd.TextWidth(s, bold) <= avail {
		return s, false
	}

	const ellipsis = "…"

	avail -= rd.TextWidth(ellipsis, bold)
	if line := rd.TextLayout(s, bold); line != nil && rd.measureText == nil {
		return s[:line.Fit(avail)] + ellipsis, true
	}

	end, _ := fitMeasured(rd, s, avail, bold)

	return s[:end] + ellipsis, true
}

func fitMeasured(rd *Renderer, s string, width float32, bold bool) (end, brk int) {
	for end < len(s) {
		if s[end] == ' ' {
			brk = end
		}

		next, ok := text.StrCursorStepNextUTF8(s, end)
		if !ok || rd.TextWidth(s[:next], bold) > width {
			break
		}

		end = next
	}

	return end, brk
}

func (w *TextLine) underlineText(rd *Renderer, x, base float32, s string, color [4]uint8, bold bool) {
	uw := rd.TextWidth("_", bold)
	if rd.measureText == nil {
		if line := rd.TextLayout(s, bold); line != nil {
			for l, r := range line.Selection(w.Underline, w.UnderlineEnd) {
				DrawTextAt(rd, x+(l+r-uw)*0.5, base+rd.Px(), "_", color, bold)
			}

			return
		}
	}

	l, r := rd.TextWidth(s[:w.Underline], bold), rd.TextWidth(s[:w.UnderlineEnd], bold)
	DrawTextAt(rd, x+(l+r-uw)*0.5, base+rd.Px(), "_", color, bold)
}

func (w *TextLine) tooltip(rd *Renderer, r image.Rectangle, s string, ink [4]uint8, pad float32) {
	Arrange(w.Caption.owner, float32(r.Min.X), float32(r.Min.Y), float32(r.Dx()), float32(r.Dy()), rd)

	w.Text, w.ink = s, ink
	w.x, w.baseline = float32(r.Min.X)+0.5*pad, rd.TextBaseline(r)
	w.positioned = true
	drawTreeWith(w.Caption.owner, rd, w)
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
		line := new(TextLine)
		w := InitBase(new(Base), &line.Caption, &line.LeadingIcon)

		w.Meta.Name = "label"
		o.root.Add(w)

		o.lines = append(o.lines, line)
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
