// SPDX-License-Identifier: GPL-3.0-or-later

// Package label displays static text and images.
package label

import (
	"github.com/emad-elsaid/rasm"
)

// Label displays text, an icon, or an image.
type Label struct {
	rasm.Base
	rasm.ImageData
	rasm.Caption
	rasm.LeadingIcon
	rasm.TextTint
	Align int
	Bold  bool
	Muted bool
}

// New creates static text, optionally with an icon.
func New(text string, o Opt) *Label {
	n := &Label{Muted: o.Muted}
	rasm.InitBase(n, &n.ImageData, &n.Caption, &n.LeadingIcon, &n.TextTint)
	o.Apply(n)
	n.SetText(text)

	if !o.Icon.IsZero() {
		n.SetIcon(o.Icon)
	}

	switch o.Align {
	case rasm.AlignCenter:
		n.SetTextAlign(rasm.AlignCenter)
	case rasm.AlignRight:
		n.SetTextAlign(rasm.AlignRight)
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

		if width := rd.ContentWidth(part, w.Icon, w.Bold); width > widest {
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
		rd.TextIcon(rect, w.Text, w.Icon, color, w.Align, n.Enabled())
	} else {
		rd.TextInPad(rect, w.Text, color, w.Align, w.Bold, int(rd.Px()))
	}
}

// SetTextAlign selects AlignLeft, AlignCenter or AlignRight.
func (v *Label) SetTextAlign(a int) {
	n := &v.Base
	n.Stale()

	v.Align = a

	rasm.Invalidate(n)
}

// SetBold toggles bold text and requests layout.
func (v *Label) SetBold(on bool) {
	n := &v.Base
	n.UpdateStyle(&v.Bold, on, true)
}
