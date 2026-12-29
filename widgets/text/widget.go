// SPDX-License-Identifier: GPL-3.0-or-later

// Package text displays static text and images.
package text

import (
	"image"
	"iter"
	"strings"
	"unicode/utf8"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/a11y"
	"github.com/emad-elsaid/rasm/colors"
	"github.com/emad-elsaid/rasm/gpu"
	"github.com/emad-elsaid/rasm/icons"
	"github.com/emad-elsaid/rasm/internal/scalar"
	"github.com/emad-elsaid/rasm/text"
)

type runPaint struct {
	run *text.Run
	ink [4]float32
}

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

// Text displays text, an icon, or an image.
type Text struct {
	rasm.Base

	ImageData               rasm.ImageData
	String                  string
	Icon                    icons.Icon
	Color                   *colors.Color // Nil uses the theme, including for control captions.
	Align, Direction        int
	Bold, Muted, DimIcon    bool
	Underline, UnderlineEnd int // Half-open UTF-8 byte range.
	Inset                   float32
	Wrap                    bool
	ParagraphStyle          func(rd *rasm.Renderer, index int) (ink [4]uint8, gap float32)

	wrapWidth, iconAlpha      float32
	paint                     *runPaint
	choiceIcon                *icons.Icon
	ink                       [4]uint8
	box                       image.Rectangle
	pad                       int
	x, baseline               float32
	caption, positioned, mono bool
}

// Init binds the text and its image data in place.
func (w *Text) Init() {
	rasm.InitBase(w, &w.ImageData)
}

// Decorate makes the owner responsible for this caption's accessible name.
func (w *Text) Decorate() {
	w.caption = true
	w.Meta.A11yRole = a11y.RoleGeneric
}

// IsCaption reports whether the owner presents this text as a decorative child.
func (w *Text) IsCaption() bool {
	return w.caption
}

// Recycle fits a bounded set of caption children to the current viewport.
func Recycle(rd *rasm.Renderer, labels *rasm.ChildList, count int) {
	for i := labels.ChildCount() - 1; i >= max(0, count); i-- {
		child := labels.ChildBase(i)
		if labels.Remove(child) {
			child.Free()
		}
	}

	for i := range count {
		label := rasm.As[*Text](labels.Child(i))
		if label == nil {
			label = &Text{}
			if !labels.Add(label) {
				return
			}

			label.Decorate()
		}

		label.Fit(rd)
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

// Width measures a single caption without control padding.
func Width(rd *rasm.Renderer, s string, icon icons.Icon) float32 {
	return captionWidth(rd, s, icon, false)
}

// CaptionWidth includes the leading icon and the caption's current font weight.
func (w *Text) CaptionWidth(rd *rasm.Renderer) float32 {
	if !w.Visible() {
		return 0
	}

	return captionWidth(rd, w.String, w.Icon, w.Bold)
}

// Pair aligns a caption and value on opposite sides, centering a lone string.
func Pair(rd *rasm.Renderer, r image.Rectangle, name, value *Text, s string, ink [4]uint8) {
	if !name.Visible() || name.String == "" {
		name.HideCaption()
		value.Plain(r, s, ink, rasm.AlignCenter, rd.Pad())

		return
	}

	if s == "" {
		value.Clear()
		name.PresentPadded(r, ink, rasm.AlignCenter, rd.Pad())

		return
	}

	left := r

	left.Max.X = int(float32(r.Max.X) - PlainWidth(rd, s) - float32(rd.Pad()))
	name.PresentPadded(left, ink, rasm.AlignLeft, rd.Pad())
	value.Plain(r, s, ink, rasm.AlignRight, rd.Pad())
}

// Underline marks the visual intervals of a preedit range in its full line.
func Underline(c *text.Composition, rd *rasm.Renderer, line string, at int, x, bottom float32, color [4]uint8) {
	layout := rd.TextLayout(line, false)
	if layout == nil {
		return
	}

	for left, right := range layout.Selection(at, at+len(c.Text)) {
		rd.Fill(scalar.FloorF(x+left), bottom-7, right-left, 1, color)
	}

	if c.SelStart >= 0 && c.SelEnd > c.SelStart && c.SelEnd <= len(c.Text) {
		for left, right := range layout.Selection(at+c.SelStart, at+c.SelEnd) {
			rd.Fill(scalar.FloorF(x+left), bottom-8, right-left, 2, color)
		}
	}
}

// IconCX returns the icon center along the x-axis, centering unlabeled icons in r.
func IconCX(rd *rasm.Renderer, r image.Rectangle, label string) float32 {
	if label != "" {
		return float32(r.Min.X) + 0.2*float32(rd.Unit()) + float32(rd.IconSize())*0.5
	}

	return float32(r.Min.X) + float32(r.Dx())*0.5
}

// LabelX returns the left edge of the label after the icon and its padding.
func LabelX(rd *rasm.Renderer, r image.Rectangle) int {
	return r.Min.X + rd.IconSize() + scalar.IRound(2*rd.Scale())
}

func captionWidth(rd *rasm.Renderer, s string, icon icons.Icon, bold bool) float32 {
	w := float32(0)
	if s != "" {
		w = rd.TextWidth(s, bold)
	}

	if !icon.IsZero() {
		w += 16 * rd.Scale()
		if s != "" {
			w += 0.25 * rd.LayoutUnit()
		}
	}

	return w
}

// WidgetInfo identifies static text as an accessible label.
func (*Text) WidgetInfo() rasm.Metadata {
	return rasm.Metadata{Name: "text", A11yRole: a11y.RoleLabel}
}

// LayoutWidget returns the unwrapped width and the height at the supplied wrap width.
func (w *Text) LayoutWidget(rd *rasm.Renderer, phase rasm.Phase, available float32) (width, height float32) {
	if phase == rasm.PhaseArrange {
		w.arrange(rd)

		return 0, 0
	}

	if iw, ih, ok := w.ImageData.ImageSize(); ok && w.String == "" {
		return float32(iw), float32(ih)
	}

	inset := w.inset(rd)

	width, height = w.layout(rd, image.Rectangle{}, 0, available-inset, [4]uint8{}, false, available > 0)

	if !w.Icon.IsZero() {
		height = max(height, 16*rd.Scale())
	}

	// Natural scales the height again for enlarged fonts.
	return inset + width, height / max(1, w.FontScale)
}

// Draw paints the content at reduced opacity when disabled.
func (w *Text) Draw(rd *rasm.Renderer) {
	if w.caption {
		w.drawCaption(rd)

		return
	}

	rect := rasm.NodeRect(w)
	if w.ImageData.HasImage() {
		rd.DrawNodeImage(&w.ImageData, rect, rasm.AlphaOr(w, 1, 0.5))

		if w.String == "" {
			return
		}
	}

	rd.ClipPush(w.X, w.Y, w.W, w.H)

	ink := rd.ThemeSnapshot().Text
	if w.Color != nil {
		ink = w.Color.Bytes()
	} else if w.Muted {
		ink[3] = uint8(float32(ink[3]) * 0.75)
	}

	if !w.Icon.IsZero() {
		x := float32(w.X) + w.Inset + float32(rd.IconSize())*0.5
		if w.String == "" {
			x = IconCX(rd, rect, "")
		}

		paintIcon(rd, w.Icon, rect, x, ink, rasm.AlphaOr(w, 1, 0.5))
	}

	if !w.Enabled() {
		ink[3] /= 2
	}

	inset := w.inset(rd)
	w.layout(rd, rect, w.LayoutRect.Xmin+inset, w.LayoutRect.W()-inset, ink, true, w.W != 0)
	rd.ClipPop()
}

// DisplayText returns the visible caption.
func (w *Text) DisplayText() string {
	return w.String
}

// SetText replaces the displayed text and requests layout.
func (w *Text) SetText(s string) {
	w.String = s
	w.Relayout()
	w.Invalidate()
}

// SetColor overrides the theme's text color.
func (w *Text) SetColor(c colors.Color) {
	w.Color = &c
	w.Invalidate()
}

// SetTextAlign selects physical, centered or paragraph-relative alignment.
func (w *Text) SetTextAlign(a int) {
	w.Align = a
	w.Invalidate()
}

// PaintRotated draws text a quarter turn clockwise.
func (w *Text) PaintRotated(rd *rasm.Renderer, bx, by float32, s string, color [4]uint8) {
	key := rotKey{
		text:   s,
		family: rd.FontFamily(),
		size:   rd.FontSize(),
		flags:  int(rd.TextMode() &^ gpu.TextLCD),
		rgb:    uint32(color[0])<<16 | uint32(color[1])<<8 | uint32(color[2]),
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
	rd.R.DrawImage(x0, y0, width, height, e.img, nil, float32(color[3])/255, 0)
}

func (c *rotationCache) store(key rotKey, entry *rotEntry) {
	if *c == nil || len(*c) >= 64 {
		*c = make(rotationCache)
	}

	(*c)[key] = entry
}

// Fit covers the parent so control-specific insets can vary with the painted state.
func (w *Text) Fit(rd *rasm.Renderer) {
	n := &w.Base
	if p := n.Parent(); p != nil && !n.Borrowed() {
		n.FontScale = p.FontScale
		rasm.Arrange(n, float32(p.X), float32(p.Y), float32(p.W), float32(p.H), rd)
	}
}

// Clear removes content when a control displays an image instead.
func (w *Text) Clear() {
	w.String, w.Icon = "", icons.Icon{}
	w.HideCaption()
}

// HideCaption skips painting without discarding the label during editing.
func (w *Text) HideCaption() {
	w.box, w.positioned = image.Rectangle{}, false
}

// Paint draws a caption inside a custom tree traversal.
func (w *Text) Paint(rd *rasm.Renderer, box image.Rectangle, s string, ink [4]uint8, align, pad int) {
	w.Plain(box, s, ink, align, pad)
	rasm.DrawTree(&w.Base, rd)
}

// PaintAt draws a baseline-aligned caption within the parent's clip.
func (w *Text) PaintAt(rd *rasm.Renderer, x, baseline float32, s string, ink [4]uint8, mono bool) {
	w.String, w.ink, w.x, w.baseline = s, ink, x, baseline
	w.positioned, w.mono = true, mono
	rasm.DrawTree(&w.Base, rd)
}

// PaintRun paints a positioned run with the caller's font and fractional ink.
func (w *Text) PaintRun(rd *rasm.Renderer, x, y float32, run *text.Run, ink [4]float32) {
	if run == nil {
		return
	}

	if w.paint == nil {
		w.paint = new(runPaint)
	}

	w.Clear()

	_, _, _, _, w.String = run.Source()
	w.x, w.baseline = x, y
	*w.paint = runPaint{run, ink}
	rasm.DrawTree(&w.Base, rd)

	w.paint.run = nil
}

// Width measures text in this label's style.
func (w *Text) Width(rd *rasm.Renderer, s string) float32 {
	if !w.Visible() {
		return 0
	}

	return rd.TextWidth(s, w.Bold)
}

// Present positions the caption and its leading icon for the upcoming child draw.
func (w *Text) Present(box image.Rectangle, ink [4]uint8, align int) {
	w.PresentPadded(box, ink, align, -1)
}

// PresentPadded positions the current text with explicit horizontal padding.
func (w *Text) PresentPadded(box image.Rectangle, ink [4]uint8, align, pad int) {
	w.box, w.ink, w.Align = box, ink, align
	w.positioned = false
	w.pad, w.choiceIcon = pad, nil
}

// Plain supplies a text-only caption with explicit horizontal padding.
func (w *Text) Plain(box image.Rectangle, s string, ink [4]uint8, align, pad int) {
	w.String = s
	w.PresentPadded(box, ink, align, pad)
}

// Choice dims the caption icon or its override while idle.
func (w *Text) Choice(box image.Rectangle, icon *icons.Icon, ink [4]uint8, align, state int) {
	w.Present(box, ink, align)

	if icon == nil {
		icon = &w.Icon
	}

	w.choiceIcon, w.iconAlpha = icon, choiceAlpha(*icon, state)
}

// DrawIcon paints a leading icon and the caption in its measured weight.
func (w *Text) DrawIcon(rd *rasm.Renderer, r image.Rectangle, ink [4]uint8, enabled bool) {
	alpha := float32(1)
	if !enabled {
		alpha = 0.5
	}

	w.textIconAlpha(rd, r, w.Icon, ink, alpha)
}

// arrange requests a new natural height when the wrap width changes.
func (w *Text) arrange(*rasm.Renderer) {
	width := w.LayoutRect.W()
	if !w.caption && w.Wrap && w.wrapWidth != width && !w.MeasuredForPlacement() {
		w.Reflow()
	}

	w.wrapWidth = width

	if w.ChildCount() == 0 {
		rasm.AllowScrollTranslation(w)
	}
}

func (w *Text) inset(rd *rasm.Renderer) float32 {
	if !w.Icon.IsZero() {
		return w.Inset + 16*rd.Scale()
	}

	return w.Inset
}

func (w *Text) drawPadded(rd *rasm.Renderer, r image.Rectangle, ink [4]uint8, pad int) float32 {
	if w.caption && (w.Wrap || w.ParagraphStyle != nil || strings.Contains(w.String, "\n")) {
		rd.ClipPush(r.Min.X, r.Min.Y, r.Dx(), r.Dy())
		defer rd.ClipPop()
	}

	width, _ := w.layout(rd, r, float32(r.Min.X+pad), float32(r.Dx()-2*pad), ink, true, w.W != 0)

	return width
}

func (w *Text) layout(
	rd *rasm.Renderer, r image.Rectangle, x, avail float32, ink [4]uint8, paint, constrained bool,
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
		color, gap := ink, float32(0)

		if w.ParagraphStyle != nil {
			color, gap = w.ParagraphStyle(rd, index)
			if !w.Enabled() {
				color[3] /= 2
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

				width = max(width, w.drawLine(rd, row.Snap(), x, avail, p[start:end], color, offset+start, run))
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
		if w.caption {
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

func (w *Text) drawLine(
	rd *rasm.Renderer, r image.Rectangle, x, avail float32, s string, color [4]uint8, start int, run *text.Run,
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

	switch lineAlignment(rd, s, w.Bold, w.Align) {
	case rasm.AlignRight:
		x += avail - tw
	case rasm.AlignCenter:
		x += (avail - tw) * 0.5
	}

	base := rd.TextBaseline(r)
	rd.ClipPush(r.Min.X, r.Min.Y, r.Dx(), r.Dy())

	if run.Contextual() {
		px, py := scalar.FloorF(x+0.5), scalar.FloorF(base+0.5)
		ink := colors.RGBA(color)

		if rd.TextShadow() && (rd.Shadow == 1 || rd.Shadow == 3) {
			rd.R.DrawTextRun(px, py+1, run.Shadow(), [4]float32{0, 0, 0, 0.5 * ink[3]})
		}

		rd.R.DrawTextRun(px, py, run, ink)
	} else {
		rasm.DrawTextAt(rd, x, base, drawn, color, w.Bold)
	}

	if w.Underline >= start && w.Underline < w.UnderlineEnd && w.UnderlineEnd <= start+prefix {
		w.underlineText(rd, x, base, drawn, color, start, run)
	}

	rd.ClipPop()

	return tw
}

func (w *Text) drawCaption(rd *rasm.Renderer) {
	ink := w.ink
	if w.Color != nil {
		ink = w.Color.Bytes()
		if p := w.Parent(); p != nil && !p.Enabled() {
			ink[3] /= 2
		}
	} else if w.Muted {
		ink[3] = uint8(float32(ink[3]) * 0.75)
	}

	switch {
	case w.paint != nil && w.paint.run != nil:
		rd.R.DrawTextRun(w.x, w.baseline, w.paint.run, w.paint.ink)
	case w.positioned && w.mono:
		rd.R.SetFont("monospace", int(rd.TextMode()))
		rd.R.DrawText(w.x, w.baseline, w.String, rd.FontSize(), colors.RGBA(ink))
	case w.positioned:
		rasm.DrawTextAt(rd, w.x, w.baseline, w.String, ink, w.Bold)
	case w.box.Empty() || w.Parent() == nil:
		return
	case w.pad >= 0:
		w.drawPadded(rd, w.box, ink, w.pad)
	case w.choiceIcon != nil:
		w.textIconAlpha(rd, w.box, *w.choiceIcon, ink, w.iconAlpha)
	default:
		w.DrawIcon(rd, w.box, ink, w.Parent().Enabled() && !w.DimIcon)
	}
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

func choiceAlpha(icon icons.Icon, state int) float32 {
	alpha := float32(1)
	if state&rasm.STDisabled != 0 {
		alpha = 0.5
	}

	if state&(rasm.STSelect|rasm.STHover) == 0 {
		alpha *= 0.75
		if icon.Tint() != nil {
			alpha *= 0.8
		}
	}

	return alpha
}

func (w *Text) textIconAlpha(rd *rasm.Renderer, r image.Rectangle, icon icons.Icon, color [4]uint8, alpha float32) {
	if !icon.IsZero() {
		paintIcon(rd, icon, r, IconCX(rd, r, w.String), color, alpha)

		if w.String == "" {
			return
		}

		r.Min.X = LabelX(rd, r)
	}

	w.drawPadded(rd, r, color, rd.Pad())
}

func paintIcon(rd *rasm.Renderer, icon icons.Icon, r image.Rectangle, x float32, color [4]uint8, alpha float32) {
	var tint *[4]uint8

	if icon.Tint() == nil {
		tint = &[4]uint8{color[0], color[1], color[2], 255}
	}

	rd.Icon(icon, x, float32(r.Min.Y)+float32(r.Dy())*0.5, tint, alpha, 0)
}

func (w *Text) underlineText(rd *rasm.Renderer, x, base float32, s string, color [4]uint8, start int, line *text.Run) {
	first, last := w.Underline-start, w.UnderlineEnd-start
	uw := rd.TextWidth("_", w.Bold)

	if line == nil && !rd.UsesBackendMetrics() {
		line = rd.TextLayout(s, w.Bold)
	}

	if line != nil {
		for l, r := range line.Selection(first, last) {
			rasm.DrawTextAt(rd, x+(l+r-uw)*0.5, base+rd.Px(), "_", color, w.Bold)
		}

		return
	}

	l, r := rd.TextWidth(s[:first], w.Bold), rd.TextWidth(s[:last], w.Bold)
	rasm.DrawTextAt(rd, x+(l+r-uw)*0.5, base+rd.Px(), "_", color, w.Bold)
}
