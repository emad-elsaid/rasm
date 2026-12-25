// SPDX-License-Identifier: GPL-3.0-or-later

// Package label displays static text and images.
package label

import (
	"image"
	"unicode/utf8"

	"github.com/emad-elsaid/rasm/widgets/tooltip"

	"github.com/emad-elsaid/rasm/text"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/gpu"
	"github.com/emad-elsaid/rasm/icons"
	"github.com/emad-elsaid/rasm/internal/scalar"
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

// Label displays text, an icon, or an image.
type Label struct {
	rasm.Base
	tooltip.Support
	rasm.TextLine
	rasm.ImageData
	rasm.TextTint
	Muted   bool
	caption bool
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
		w.TextLine.Draw(rd)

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
