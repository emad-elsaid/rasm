// SPDX-License-Identifier: GPL-3.0-or-later

// Package text displays static text.
package text

import (
	"image"
	"image/color"
	"iter"
	"strings"
	"unicode/utf8"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/a11y"
	"github.com/emad-elsaid/rasm/colors"
	"github.com/emad-elsaid/rasm/gpu"
	"github.com/emad-elsaid/rasm/internal/scalar"
	"github.com/emad-elsaid/rasm/text"
)

type rotKey struct {
	text, family string
	flags        int
	size         float32
	rgb          uint32
}

type rotEntry struct {
	gen    *text.Generation
	img    *gpu.Pixmap
	ox     int
	ascent int
}

type rotationCache map[rotKey]*rotEntry

// Text displays static text.
type Text struct {
	rasm.Base

	String                  string
	Color                   *color.NRGBA // Overrides the inherited foreground.
	Align, Direction        int
	Underline, UnderlineEnd int // Half-open UTF-8 byte range.
	ParagraphStyle          func(rd *rasm.Renderer, index int) (ink color.NRGBA, gap float32)
	Padding                 int // Horizontal padding in pixels.
	Inset                   float32
	Bold, Muted, Wrap       bool
}

// Init binds the text at its final address.
func (w *Text) Init() {
	rasm.InitBase(w)
}

// Recycle keeps one text child per visible slot.
func Recycle(labels *rasm.ChildList, count int) {
	for i := labels.ChildCount() - 1; i >= max(0, count); i-- {
		child := labels.ChildBase(i)
		if labels.Remove(child) {
			child.Free()
		}
	}

	for labels.ChildCount() < count {
		label := &Text{}
		if !labels.Add(label) {
			return
		}

		label.Meta.SetDecorative()
	}
}

// FontWidth measures a caption using an explicit face and size.
func FontWidth(rd *rasm.Renderer, family string, flags int, size float32, s string) float32 {
	if width, ok := rd.TextResources().MeasureText(family, flags|int(rd.TextMode()), size, s); ok {
		return width
	}

	return float32(utf8.RuneCountInString(s)) * size * 0.55
}

// PlainWidth measures an unstyled caption.
func PlainWidth(rd *rasm.Renderer, s string) float32 {
	return rd.TextWidth(s, false)
}

// Pair aligns a caption and value on opposite sides, centering a lone string.
func Pair(rd *rasm.Renderer, r image.Rectangle, name, value *Text, s string, ink color.NRGBA) {
	if !name.Visible() || name.String == "" {
		value.Paint(rd, r, s, ink, rasm.AlignCenter, rd.Pad())

		return
	}

	if s == "" {
		value.String = ""
		name.Paint(rd, r, name.String, ink, rasm.AlignCenter, rd.Pad())

		return
	}

	left := r

	width, _ := value.LineSize(rd, s)

	left.Max.X = int(float32(r.Max.X) - width - float32(rd.Pad()))
	name.Paint(rd, left, name.String, ink, rasm.AlignLeft, rd.Pad())
	value.Paint(rd, r, s, ink, rasm.AlignRight, rd.Pad())
}

// Underline marks the visual intervals of a preedit range in its full line.
func Underline(c *text.Composition, rd *rasm.Renderer, line string, at int, x, bottom float32, ink color.NRGBA) {
	layout := rd.TextLayout(line, false)
	if layout == nil {
		return
	}

	for left, right := range layout.Selection(at, at+len(c.Text)) {
		rd.Fill(scalar.FloorF(x+left), bottom-7, right-left, 1, ink)
	}

	if c.SelStart >= 0 && c.SelEnd > c.SelStart && c.SelEnd <= len(c.Text) {
		for left, right := range layout.Selection(at+c.SelStart, at+c.SelEnd) {
			rd.Fill(scalar.FloorF(x+left), bottom-8, right-left, 2, ink)
		}
	}
}

// Metadata identifies static text as an accessible label.
func (*Text) Metadata() rasm.Metadata {
	return rasm.Metadata{Name: "text", A11yRole: a11y.RoleLabel}
}

// Layout returns the unwrapped width and the height at the supplied wrap width.
func (w *Text) Layout(rd *rasm.Renderer, limits rasm.Constraints) (width, height float32) {
	available := limits.MaxWidth

	if limits.MinHeight == limits.MaxHeight && limits.MinWidth == limits.MaxWidth {
		return limits.MinWidth, limits.MinHeight
	}

	inset := w.Inset + 2*float32(w.Padding)

	width, height = w.layoutText(rd, image.Rectangle{}, 0, available-inset, color.NRGBA{},
		w.Align, false, available > 0 && available != rasm.Unbounded)

	return inset + width, height
}

// Draw paints the content at reduced opacity when disabled.
func (w *Text) Draw(rd *rasm.Renderer) {
	ink := rd.Foreground
	if !w.Enabled() {
		colors.ScaleAlpha(0.5, &ink)
	}

	w.drawPadded(rd, rasm.NodeRect(w), ink, w.Align, w.Padding)
}

// TextValue returns the visible caption.
func (w *Text) TextValue() string {
	return w.String
}

// SetText replaces the displayed text and requests layout.
func (w *Text) SetText(s string) {
	w.String = s
	w.Relayout()
	w.Invalidate()
}

// SetColor overrides the inherited foreground.
func (w *Text) SetColor(c color.NRGBA) {
	w.Color = &c
	w.Invalidate()
}

// SetTextAlign selects physical, centered or paragraph-relative alignment.
func (w *Text) SetTextAlign(a int) {
	w.Align = a
	w.Invalidate()
}

// PaintRotated draws text a quarter turn clockwise.
func (w *Text) PaintRotated(rd *rasm.Renderer, bx, by float32, s string, ink color.NRGBA) {
	key := rotKey{
		text:   s,
		family: rd.FontFamily(),
		size:   rd.FontSize(),
		flags:  int(rd.TextMode() &^ gpu.TextLCD),
		rgb:    colors.PackARGB(ink) & 0xffffff,
	}
	gen := rd.TextResources().TextGeneration()

	ctx := rd.Ctx
	if ctx == nil {
		ctx = w.Ctx()
	}

	cache := rasm.Cache[rotationCache](ctx)
	e := (*cache)[key]

	if e == nil || e.gen != gen {
		run, _ := rd.TextResources().PrepareText(key.family, key.flags, key.size, key.text)
		mask, mw, mh, ox, ascent, ok := run.Mask()

		if !ok {
			return
		}

		img := &gpu.Pixmap{
			W: mh, H: mw, Format: gpu.PixmapARGB,
			PX: make([]uint32, mh*mw),
		}
		rgb := key.rgb
		pixels := run.ColorPixels(rgb)

		for my := range mh {
			for mx := range mw {
				if pixels != nil {
					img.PX[mx*mh+(mh-1-my)] = pixels[my*mw+mx]

					continue
				}

				m := uint32(mask[my*mw+mx])

				img.PX[mx*mh+(mh-1-my)] = m<<24 | ((rgb>>16)*m/255)<<16 |
					(((rgb >> 8) & 0xFF) * m / 255 << 8) | ((rgb & 0xFF) * m / 255)
			}
		}

		e = &rotEntry{gen: gen, img: img, ox: ox, ascent: ascent}

		if ctx != nil {
			cache.store(key, e)
		}
	}

	width, height := float32(e.img.W), float32(e.img.H)
	x0 := scalar.FloorF(bx+0.5) + float32(e.ascent) - width
	y0 := scalar.FloorF(by+0.5) - float32(e.ox)
	rd.R.DrawImage(x0, y0, width, height, e.img, nil, float32(ink.A)/255, 0)
}

func (c *rotationCache) store(key rotKey, entry *rotEntry) {
	if *c == nil || len(*c) >= 64 {
		*c = make(rotationCache)
	}

	(*c)[key] = entry
}

// Paint updates a recycled caption and draws it in the supplied box.
func (w *Text) Paint(rd *rasm.Renderer, box image.Rectangle, s string, ink color.NRGBA, align, pad int) {
	w.String, w.Align = s, align
	w.DrawIn(rd, box, ink, align, pad)
}

// DrawIn paints the current caption without changing its alignment or padding.
func (w *Text) DrawIn(rd *rasm.Renderer, box image.Rectangle, ink color.NRGBA, align, pad int) {
	defer w.UseScale(rd)()

	rasm.DrawFragment(w, rd, func() {
		if !rd.ClipVisible(w.paintBounds(rd, box)) {
			return
		}

		w.drawPadded(rd, box, ink, align, pad)
	})
}

// PaintAt draws a baseline-aligned fragment in the caller's clip.
func (w *Text) PaintAt(rd *rasm.Renderer, x, baseline float32, s string, ink color.NRGBA, mono bool) {
	w.String = s
	rasm.DrawFragment(w, rd, func() {
		ink = w.foreground(ink)

		if mono {
			rd.R.SetFont("monospace", int(rd.TextMode()))
			rd.R.DrawText(x, baseline, s, rd.FontSize(), colors.RGBA(ink))

			return
		}

		rasm.DrawTextAt(rd, x, baseline, s, ink, w.Bold)
	})
}

// PaintRun paints a positioned run with the caller's font and fractional ink.
func (w *Text) PaintRun(rd *rasm.Renderer, x, y float32, run *text.Run, ink [4]float32) {
	if run == nil {
		return
	}

	_, _, _, _, w.String = run.Source()
	rasm.DrawFragment(w, rd, func() { rd.R.DrawTextRun(x, y, run, ink) })
}

// UseScale applies the caption's explicit scale until the returned function is called.
func (w *Text) UseScale(rd *rasm.Renderer) func() {
	if w.FontScale <= 0 {
		return func() {}
	}

	scale := rd.TextScale

	rd.TextScale = w.FontScale

	return func() { rd.TextScale = scale }
}

// CaptionSize measures a visible, nonempty line at the caption's font scale without padding.
func (w *Text) CaptionSize(rd *rasm.Renderer) (width, height float32) {
	return w.LineSize(rd, w.String)
}

// LineSize measures a visible, nonempty line in the caption's style without padding.
func (w *Text) LineSize(rd *rasm.Renderer, s string) (width, height float32) {
	if !w.Visible() || s == "" {
		return 0, 0
	}

	defer w.UseScale(rd)()

	width, height = w.Width(rd, s), rd.LineHeight()

	return width, height
}

// Width measures text in this label's style.
func (w *Text) Width(rd *rasm.Renderer, s string) float32 {
	if !w.Visible() {
		return 0
	}

	return rd.TextWidth(s, w.Bold)
}

func (w *Text) foreground(ink color.NRGBA) color.NRGBA {
	if w.Color != nil {
		ink = *w.Color
		if !w.Enabled() {
			colors.ScaleAlpha(0.5, &ink)
		}
	} else if w.Muted {
		colors.ScaleAlpha(0.75, &ink)
	}

	return ink
}

func (w *Text) drawPadded(rd *rasm.Renderer, r image.Rectangle, ink color.NRGBA, align, pad int) float32 {
	if r.Empty() || w.String == "" {
		return 0
	}

	ink = w.foreground(ink)

	if w.Wrap || w.ParagraphStyle != nil || strings.Contains(w.String, "\n") {
		rd.ClipPush(r.Min.X, r.Min.Y, r.Dx(), r.Dy())
		defer rd.ClipPop()
	}

	x, avail := float32(r.Min.X), float32(r.Dx())
	if r == rasm.NodeRect(w) {
		x, avail = w.LayoutRect.Xmin, w.LayoutRect.W()
	}

	width, _ := w.layoutText(rd, r, x+float32(pad)+w.Inset, avail-2*float32(pad)-w.Inset, ink, align, true, true)

	return width
}

func (w *Text) layoutText(
	rd *rasm.Renderer, r image.Rectangle, x, avail float32, ink color.NRGBA, align int, paint, constrained bool,
) (naturalWidth, naturalHeight float32) {
	original := rd.TextDirection
	defer func() { rd.TextDirection = original }()

	direction := w.Direction
	if direction == 0 {
		direction = original
	}

	width, height := float32(0), float32(0)
	index, offset := 0, 0
	line := w.firstLine(rd, r)
	h := rd.LineHeight()

	for p := range strings.SplitSeq(w.String, "\n") {
		paragraph := w.paragraph(rd, p, direction)
		lineInk, gap := ink, float32(0)

		if w.ParagraphStyle != nil {
			lineInk, gap = w.ParagraphStyle(rd, index)
			if !w.Enabled() {
				colors.ScaleAlpha(0.5, &lineInk)
			}
		}

		if !paint {
			width = max(width, rd.TextWidth(p, w.Bold))
		}

		height += gap
		index++

		for start, end := range w.lines(rd, p, paragraph, avail, constrained) {
			if paint {
				row := line
				row.Translate(0, height)

				var run *text.Run

				if paragraph != nil && (start > 0 || end < len(p)) {
					run = paragraph.Line(start, end)
				}

				drawn := w.drawLine(rd, row.Snap(), x, avail, p[start:end], lineInk, align, offset+start, run)

				width = max(width, drawn)
			}

			height += h
		}

		offset += len(p) + 1
	}

	return width, height
}

func (w *Text) paragraph(rd *rasm.Renderer, p string, direction int) *text.Run {
	rd.TextDirection = direction

	if !w.Wrap {
		return nil
	}

	run := rd.TextLayout(p, w.Bold)
	if run != nil {
		rd.TextDirection = run.Direction()
		if rd.UsesBackendMetrics() {
			return nil
		}
	}

	return run
}

func (w *Text) firstLine(rd *rasm.Renderer, r image.Rectangle) rasm.Rect {
	h := rd.LineHeight()

	if w.Wrap || w.ParagraphStyle != nil {
		if r != rasm.NodeRect(w) {
			return rasm.R(float32(r.Min.X), float32(r.Min.Y), float32(r.Dx()), h)
		}

		return rasm.R(w.LayoutRect.Xmin, w.LayoutRect.Ymin, w.LayoutRect.W(), h)
	}

	y := r.Min.Y
	if lines := 1 + strings.Count(w.String, "\n"); lines > 1 {
		y = int(float32(y) + (float32(r.Dy())-float32(lines)*h)*0.5)
	} else {
		h = float32(r.Dy())
	}

	return rasm.R(float32(r.Min.X), float32(y), float32(r.Dx()), h)
}

func (w *Text) lines(
	rd *rasm.Renderer, s string, paragraph *text.Run, avail float32, constrained bool,
) iter.Seq2[int, int] {
	return func(yield func(int, int) bool) {
		if !w.Wrap || s == "" || !constrained {
			yield(0, len(s))

			return
		}

		start, width := 0, max(0, avail+0.5)
		for start < len(s) {
			var end int

			if paragraph == nil {
				end = start + rd.WrapLen(s[start:], width, w.Bold)
			} else {
				end = paragraph.WrapEnd(start, width)
			}

			if !yield(start, end) {
				return
			}

			start = len(s) - len(strings.TrimLeft(s[end:], " "))
		}
	}
}

func (w *Text) paintBounds(rd *rasm.Renderer, r image.Rectangle) image.Rectangle {
	if w.Meta.Overhang > 0 {
		return r.Inset(-int(scalar.Ceil(w.Meta.Overhang * rd.LayoutUnit())))
	}

	return r
}

func (w *Text) drawLine(
	rd *rasm.Renderer, r image.Rectangle, x, avail float32, s string, fg color.NRGBA, align, start int, run *text.Run,
) float32 {
	if s == "" {
		return 0
	}

	drawn, prefix := s, len(s)
	tw := w.Width(rd, s)

	if run.Contextual() {
		tw = run.Width()
	}

	if !w.Wrap && tw > avail+0.001 {
		prefix = rd.FitLen(s, avail-w.Width(rd, "…"), w.Bold)
		drawn = s[:prefix] + "…"
		tw = w.Width(rd, drawn)
	}

	switch lineAlignment(rd, s, w.Bold, align) {
	case rasm.AlignRight:
		x += avail - tw
	case rasm.AlignCenter:
		x += (avail - tw) * 0.5
	}

	base := rd.TextBaseline(r)

	r = w.paintBounds(rd, r)

	rd.ClipPush(r.Min.X, r.Min.Y, r.Dx(), r.Dy())

	if run.Contextual() {
		px, py := scalar.FloorF(x+0.5), scalar.FloorF(base+0.5)
		ink := colors.RGBA(fg)

		if rd.TextShadow() && (rd.Shadow == 1 || rd.Shadow == 3) {
			rd.R.DrawTextRun(px, py+1, run.Shadow(), [4]float32{0, 0, 0, 0.5 * ink[3]})
		}

		rd.R.DrawTextRun(px, py, run, ink)
	} else {
		rasm.DrawTextAt(rd, x, base, drawn, fg, w.Bold)
	}

	if w.Underline >= start && w.Underline < w.UnderlineEnd && w.UnderlineEnd <= start+prefix {
		w.underlineText(rd, x, base, drawn, fg, start, run)
	}

	rd.ClipPop()

	return tw
}

func lineAlignment(rd *rasm.Renderer, s string, bold bool, align int) int {
	if align != rasm.AlignStart && align != rasm.AlignEnd {
		return align
	}

	layout := rd.TextLayout(s, bold)
	rtl := layout != nil && layout.Direction() == gpu.FontRTL

	if (align == rasm.AlignStart) == rtl {
		return rasm.AlignRight
	}

	return rasm.AlignLeft
}

func (w *Text) underlineText(rd *rasm.Renderer, x, base float32, s string, ink color.NRGBA, start int, line *text.Run) {
	first, last := w.Underline-start, w.UnderlineEnd-start
	uw := rd.TextWidth("_", w.Bold)

	if line == nil && !rd.UsesBackendMetrics() {
		line = rd.TextLayout(s, w.Bold)
	}

	if line != nil {
		for l, r := range line.Selection(first, last) {
			rasm.DrawTextAt(rd, x+(l+r-uw)*0.5, base+rd.Px(), "_", ink, w.Bold)
		}

		return
	}

	l, r := rd.TextWidth(s[:first], w.Bold), rd.TextWidth(s[:last], w.Bold)
	rasm.DrawTextAt(rd, x+(l+r-uw)*0.5, base+rd.Px(), "_", ink, w.Bold)
}
