// SPDX-License-Identifier: GPL-3.0-or-later

// Package label displays static text and images.
package label

import (
	"image"
	"strings"
	"unicode/utf8"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/colors"
	"github.com/emad-elsaid/rasm/gpu"
	"github.com/emad-elsaid/rasm/icons"
	"github.com/emad-elsaid/rasm/internal/scalar"
	"github.com/emad-elsaid/rasm/text"
	"github.com/emad-elsaid/rasm/widgets/textline"
	"github.com/emad-elsaid/rasm/widgets/tooltip"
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

// Label displays text, an icon, or an image.
type Label struct {
	rasm.Base
	tooltip.Support
	textline.Caption
	LeadingIcon
	rasm.ImageData
	TextTint
	Align                   int
	Bold, Muted, DimIcon    bool
	Underline, UnderlineEnd int // Half-open UTF-8 byte range.

	paint                     *runPaint
	ink                       [4]uint8
	box                       image.Rectangle
	pad, state                int
	x, baseline               float32
	caption, positioned, mono bool
}

// New creates static text, optionally with an icon.
func New(text string, o Opt) *Label {
	n := &Label{Muted: o.Muted}
	n.InitCaption(o.CaptionOf)
	o.Apply(n)
	n.SetTooltip(o.Tooltip)
	n.SetText(text)

	if !o.Icon.IsZero() {
		n.SetIcon(o.Icon)
	}

	switch o.Align {
	case rasm.AlignCenter:
		n.SetTextAlign(rasm.AlignCenter)
	case rasm.AlignRight, rasm.AlignStart, rasm.AlignEnd:
		n.SetTextAlign(o.Align)
	}

	if o.Color != nil {
		c := [4]float32(*o.Color)
		n.SetTextColorF(c)
	}

	if o.Bold {
		n.SetBold(true)
	}

	return n
}

// InitCaption initializes a zero-value label, optionally attaching it as a decorative child.
func (w *Label) InitCaption(owner *rasm.Base) {
	rasm.InitBase(w, &w.ImageData, &w.Caption, &w.LeadingIcon, &w.TextTint)

	if owner == nil {
		return
	}

	w.caption = true
	w.Meta.A11yRole = rasm.RoleGeneric
	owner.Add(w)
}

// Recycle fits a bounded set of caption children to the current viewport.
func Recycle(rd *rasm.Renderer, owner *rasm.Base, labels []*Label, count int) []*Label {
	for len(labels) < count {
		labels = append(labels, New("", Opt{CaptionOf: owner}))
	}

	for len(labels) > count {
		i := len(labels) - 1
		labels[i].Free()

		labels[i] = nil
		labels = labels[:i]
	}

	for _, caption := range labels {
		caption.Fit(rd)
	}

	return labels
}

// FontWidth measures a caption using an explicit face and size.
func FontWidth(rd *rasm.Renderer, family string, flags int, size float32, s string) float32 {
	if width, ok := rd.TextResources().MeasureText(family, flags|int(rd.TextMode()), size, s); ok {
		return width
	}

	return float32(utf8.RuneCountInString(s)) * size * 0.55
}

// TextWidth measures an unstyled caption.
func TextWidth(rd *rasm.Renderer, s string) float32 {
	return rd.TextWidth(s, false)
}

// Width measures a single caption without control padding.
func Width(rd *rasm.Renderer, s string, icon icons.Icon) float32 {
	return contentWidth(rd, s, icon, false)
}

// contentWidth measures the label, icon and any gap between them in pixels.
func contentWidth(rd *rasm.Renderer, s string, icon icons.Icon, bold bool) float32 {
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

// Pair aligns a caption and value on opposite sides, centering a lone string.
func Pair(rd *rasm.Renderer, r image.Rectangle, name, value *Label, title, s string, ink [4]uint8) {
	if title == "" || s == "" {
		name.Clear()
		value.Plain(r, title+s, ink, rasm.AlignCenter, rd.Pad())

		return
	}

	left := r

	left.Max.X = int(float32(r.Max.X) - TextWidth(rd, s) - float32(rd.Pad()))
	name.Plain(left, title, ink, rasm.AlignLeft, rd.Pad())
	value.Plain(r, s, ink, rasm.AlignRight, rd.Pad())
}

// WidgetInfo returns the label widget's class metadata.
func (*Label) WidgetInfo() rasm.Metadata {
	return rasm.Metadata{Name: "label", A11yRole: rasm.RoleLabel}
}

// Measure sizes the label to its image or widest line of text.
func (w *Label) Measure(rd *rasm.Renderer) (float32, float32) {
	if iw, ih, ok := w.ImageSize(); ok && w.Text == "" {
		return float32(iw), float32(ih)
	}

	widest, lines := float32(0), 1
	for line := w.Text; ; lines++ {
		end := -1

		for i := range len(line) {
			if line[i] == '\n' {
				end = i

				break
			}
		}

		part := line
		if end >= 0 {
			part = line[:end]
		}

		if width := contentWidth(rd, part, w.Icon, w.Bold); width > widest {
			widest = width
		}

		if end < 0 {
			break
		}

		line = line[end+1:]
	}

	height := rd.LayoutUnit()
	if lines > 1 {
		height = max(rd.LayoutUnit(), float32(lines)*rd.LineHeight()+rd.LayoutPad())
	}

	return widest + 2*rd.LayoutPad(), height
}

// Draw paints the content at reduced opacity when disabled.
func (w *Label) Draw(rd *rasm.Renderer) {
	if w.caption {
		w.drawCaption(rd)

		return
	}

	n := w.BaseWidget()
	color := rd.ThemeSnapshot().Text

	if w.HasColorText {
		color = w.ColorText
	} else if w.Muted {
		color[3] = uint8(float32(color[3]) * 0.75)
	}

	if !n.Enabled() {
		color[3] /= 2
	}

	rect := rasm.NodeRect(n)
	if rasm.NodeHasImage(n) {
		rd.DrawNodeImage(n, rect, rasm.AlphaOr(n, 1, 0.5))

		if w.Text == "" {
			return
		}
	}

	if !w.Icon.IsZero() {
		w.DrawIcon(rd, rect, color, n.Enabled())
	} else {
		w.DrawPadded(rd, rect, w.Text, color, w.Align, w.Bold, int(rd.Px()))
	}
}

// SetTextAlign selects physical, centered or paragraph-relative alignment.
func (v *Label) SetTextAlign(a int) {
	n := &v.Base
	n.Stale()

	v.Align = a

	n.Invalidate()
}

// SetBold toggles bold text and requests layout.
func (v *Label) SetBold(on bool) {
	n := &v.Base
	n.UpdateStyle(&v.Bold, on, true)
}

// PaintRotated draws text a quarter turn clockwise.
func (n *Label) PaintRotated(rd *rasm.Renderer, bx, by float32, s string, color [4]uint8) {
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
		ctx = n.Ctx()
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

	w, h := float32(e.img.W), float32(e.img.H)
	x0 := scalar.FloorF(bx+0.5) + float32(e.ascent) - w
	y0 := scalar.FloorF(by+0.5) - float32(e.ox)
	rd.R.DrawImage(x0, y0, w, h, e.img, nil, float32(color[3])/255, 0)
}

func (c *rotationCache) store(key rotKey, entry *rotEntry) {
	if *c == nil || len(*c) >= 64 {
		*c = make(rotationCache)
	}

	(*c)[key] = entry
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

// Fit covers the parent so control-specific insets can vary with the painted state.
func (w *Label) Fit(rd *rasm.Renderer) {
	n := &w.Base
	if p := n.Parent; p != nil {
		n.FontScale = p.FontScale
		rasm.Arrange(n, float32(p.X), float32(p.Y), float32(p.W), float32(p.H), rd)
	}
}

// Clear removes content when a control displays an image instead.
func (w *Label) Clear() {
	w.Present(image.Rectangle{}, "", icons.Icon{}, [4]uint8{}, 0)
}

// Paint draws a caption inside a custom tree traversal.
func (w *Label) Paint(rd *rasm.Renderer, box image.Rectangle, s string, ink [4]uint8, align, pad int) {
	w.Plain(box, s, ink, align, pad)
	rasm.DrawTree(&w.Base, rd)
}

// PaintAt draws a baseline-aligned caption within the parent's clip.
func (w *Label) PaintAt(rd *rasm.Renderer, x, baseline float32, s string, ink [4]uint8, mono bool) {
	w.Text, w.ink, w.x, w.baseline = s, ink, x, baseline
	w.positioned, w.mono = true, mono
	rasm.DrawTree(&w.Base, rd)
}

// PaintRun paints a positioned run with the caller's font and fractional ink.
func (w *Label) PaintRun(rd *rasm.Renderer, x, y float32, run *text.Run, ink [4]float32) {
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
	rasm.DrawTree(&w.Base, rd)

	w.paint.run = nil
}

// Width measures text in this label's style.
func (w *Label) Width(rd *rasm.Renderer, s string) float32 {
	return rd.TextWidth(s, w.Bold)
}

// Present supplies the current caption for the upcoming child draw.
func (w *Label) Present(box image.Rectangle, s string, icon icons.Icon, ink [4]uint8, align int) {
	w.box, w.Text, w.Icon, w.ink, w.Align = box, s, icon, ink, align
	w.positioned = false
	w.pad, w.state = -1, -1
}

// Plain supplies a text-only caption with explicit horizontal padding.
func (w *Label) Plain(box image.Rectangle, s string, ink [4]uint8, align, pad int) {
	w.Present(box, s, icons.Icon{}, ink, align)

	w.pad = pad
}

// Choice supplies a selectable caption whose icon dims while idle.
func (w *Label) Choice(box image.Rectangle, s string, icon icons.Icon, ink [4]uint8, align, state int) {
	w.Present(box, s, icon, ink, align)

	w.state = state
}

// DrawIcon paints a leading icon and the caption in its measured weight.
func (w *Label) DrawIcon(rd *rasm.Renderer, r image.Rectangle, ink [4]uint8, enabled bool) {
	alpha := float32(1)
	if !enabled {
		alpha = 0.5
	}

	w.textIconAlpha(rd, r, w.Text, w.Icon, ink, w.Align, alpha, w.Bold)
}

// DrawText draws aligned text with an ellipsis if needed and returns the drawn width.
func DrawText(rd *rasm.Renderer, r image.Rectangle, s string, color [4]uint8, align int, bold bool) float32 {
	var line Label

	return line.DrawPadded(rd, r, s, color, align, bold, rd.Pad())
}

// DrawPadded draws aligned text with explicit padding; a negative pad uses the default.
func (w *Label) DrawPadded(
	rd *rasm.Renderer,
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
	case rasm.AlignLeft:
		x = float32(r.Min.X + pad)
	case rasm.AlignRight:
		x = float32(r.Max.X-pad) - tw
	default:
		x = float32(r.Min.X) + (float32(r.Dx())-tw)*0.5
	}

	base := rd.TextBaseline(r)
	rd.ClipPush(r.Min.X, r.Min.Y, r.Dx(), r.Dy())
	rasm.DrawTextAt(rd, x, base, drawn, color, bold)

	if w.Underline >= 0 && w.Underline < w.UnderlineEnd && w.UnderlineEnd <= len(prefix) {
		w.underlineText(rd, x, base, drawn, color, bold)
	}

	rd.ClipPop()

	return tw
}

func textIconLeftCX(rd *rasm.Renderer, r image.Rectangle) float32 {
	return float32(r.Min.X) + 0.2*float32(rd.Unit()) + float32(rd.IconSize())*0.5
}

// TextIconCX returns the icon center along the x-axis, centering unlabeled icons in r.
func TextIconCX(r image.Rectangle, label string) float32 {
	if label != "" {
		return float32(r.Min.X) + 0.2*float32(rasm.Unit()) + float32(rasm.IconSize())*0.5
	}

	return float32(r.Min.X) + float32(r.Dx())*0.5
}

// TextLabelX returns the left edge of the label after the icon and its padding.
func TextLabelX(r image.Rectangle) int {
	return r.Min.X + rasm.IconSize() + 2
}

func (w *Label) drawCaption(rd *rasm.Renderer) {
	switch {
	case w.paint != nil && w.paint.run != nil:
		rd.R.DrawTextRun(w.x, w.baseline, w.paint.run, w.paint.ink)
	case w.positioned && w.mono:
		rd.R.SetFont("monospace", int(rd.TextMode()))
		rd.R.DrawText(w.x, w.baseline, w.Text, rd.FontSize(), colors.RGBA(w.ink))
	case w.positioned:
		rasm.DrawTextAt(rd, w.x, w.baseline, w.Text, w.ink, w.Bold)
	case w.box.Empty() || w.Parent == nil:
		return
	case w.pad >= 0:
		w.DrawPadded(rd, w.box, w.Text, w.ink, w.Align, w.Bold, w.pad)
	case w.state >= 0:
		w.textIconAlpha(rd, w.box, w.Text, w.Icon, w.ink, w.Align, choiceAlpha(w.Icon, w.state), w.Bold)
	default:
		w.DrawIcon(rd, w.box, w.ink, w.Parent.Enabled() && !w.DimIcon)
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

func (w *Label) textIconAlpha(rd *rasm.Renderer,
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

func (w *Label) textLines(
	rd *rasm.Renderer,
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
		lr := rasm.Pixels(r.Min.X, int(y), r.Dx(), int(lh))
		if w := w.DrawPadded(rd, lr, line, color, align, bold, pad); w > widest {
			widest = w
		}

		y += lh
	}

	return widest
}

// fitWithEllipsis reports truncation and returns just an ellipsis if no prefix fits.
func fitWithEllipsis(rd *rasm.Renderer, s string, avail float32, bold bool) (string, bool) {
	if rd.TextWidth(s, bold) <= avail {
		return s, false
	}

	const ellipsis = "…"

	avail -= rd.TextWidth(ellipsis, bold)

	return s[:rd.FitLen(s, avail, bold)] + ellipsis, true
}

func (w *Label) underlineText(rd *rasm.Renderer, x, base float32, s string, color [4]uint8, bold bool) {
	uw := rd.TextWidth("_", bold)
	if rd.R == nil || rd.R.MeasureTextFunc() == nil {
		if line := rd.TextLayout(s, bold); line != nil {
			for l, r := range line.Selection(w.Underline, w.UnderlineEnd) {
				rasm.DrawTextAt(rd, x+(l+r-uw)*0.5, base+rd.Px(), "_", color, bold)
			}

			return
		}
	}

	l, r := rd.TextWidth(s[:w.Underline], bold), rd.TextWidth(s[:w.UnderlineEnd], bold)
	rasm.DrawTextAt(rd, x+(l+r-uw)*0.5, base+rd.Px(), "_", color, bold)
}

// LeadingIcon draws an icon alongside text.
type LeadingIcon struct {
	rasm.Binding
	Icon icons.Icon
}

// SetIcon selects the normal icon for the widget.
func (v *LeadingIcon) SetIcon(id icons.Icon) {
	n := v.OwnerBase()
	n.Stale()

	v.Icon = id

	n.Relayout()
	n.Invalidate()
}

// LabelValue returns the label beside the control.
func (v *ControlLabel) LabelValue() string {
	return v.Label
}

// SetLabel changes the widget label and requests layout.
func (v *ControlLabel) SetLabel(s string) {
	n := v.OwnerBase()
	n.Stale()

	v.Label = s

	n.Relayout()
	n.Invalidate()
}

// ControlLabel supplies a label beside a control's value.
type ControlLabel struct {
	rasm.Binding
	Label string
}

// TextTint overrides the theme's foreground color.
type TextTint struct {
	rasm.Binding
	ColorText    [4]uint8
	HasColorText bool
}

// SetTextColorF overrides the text color with RGBA components.
func (v *TextTint) SetTextColorF(c rasm.Color) {
	n := v.OwnerBase()

	rgba := c.NRGBA()

	v.ColorText = [4]uint8{rgba.R, rgba.G, rgba.B, rgba.A}
	v.HasColorText = true

	n.Invalidate()
}
