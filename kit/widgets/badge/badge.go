// SPDX-License-Identifier: GPL-3.0-or-later

package badge

import "github.com/emad-elsaid/bui-go/kit"

// Badge displays a short status label.
type Badge struct {
	kit.Base
	kit.Background
	kit.Caption
	kit.TextTint
}

// Opts is Badge's option set.
type Opts struct {
	kit.Opts
	Color     *kit.Color // nil keeps the theme accent
	TextColor *kit.Color // nil keeps the theme text color
}

// NewBadge creates a compact status pill with centered text.
func NewBadge(text string, options ...Opts) *Badge {
	o := kit.OneOption(options)
	w := &Badge{}
	kit.InitBase(w, &w.Background, &w.Caption, &w.TextTint)
	o.Apply(w)
	w.SetText(text)
	if o.Color != nil {
		w.SetBG([4]float32(*o.Color))
	}
	if o.TextColor != nil {
		w.SetTextColorF(*o.TextColor)
	}

	return w
}

// WidgetInfo exposes the status role to accessibility clients.
func (*Badge) WidgetInfo() kit.Metadata {
	return kit.Metadata{Name: "badge", A11yRole: kit.RoleStatus}
}

// Measure reserves space for the text and both rounded ends.
func (n *Badge) Measure(rd *kit.Renderer) (int, int) {
	h := max(kit.Unit(), int(rd.LineHeight()+0.5))
	pad := kit.Pad()
	w := int(rd.TextWidth(n.Text, false)+0.5) + 2*pad

	return max(w, h), h
}

// Draw paints the pill and its centered text, dimming both when disabled.
func (n *Badge) Draw(rd *kit.Renderer) {
	if n.W <= 0 || n.H <= 0 {
		return
	}
	r := kit.R(n.X, n.Y, n.W, n.H)
	if !rd.ClipVisible(r) {
		return
	}
	bg := kit.RGBA(rd.Theme.Progress.Item)
	if n.HasBG {
		bg = n.BG
	}
	if !n.Enabled() {
		bg[3] *= 0.5
	}
	rad := float32(n.H) * 0.5
	rd.RoundBox(float32(r.Xmin), float32(r.Ymin), float32(r.W()), float32(r.H()), rad, kit.CnrAll, bg)

	tc := rd.Theme.Text
	if n.HasColorText {
		tc = n.ColorText
	}
	if !n.Enabled() {
		tc[3] /= 2
	}
	rd.TextIn(r, n.Text, tc, kit.AlignCenter, false)
}
