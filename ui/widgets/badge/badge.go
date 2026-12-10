// Package badge adds a status badge widget to an ordinary ui tree without
// changing kit or ui. Importing the package registers the "badge" class.
//
// App composition:
//
//	app := ui.NewApp("status", [2]int{480, 120}, ui.AppOpts{},
//		ui.Row(ui.StackOpts{},
//			ui.Label("build", ui.LabelOpts{}),
//			badge.Badge("ready", badge.Opts{
//				Opts: ui.Opts{Desc: "last build"},
//				Color: &ui.Color{0.18, 0.55, 0.32, 1},
//			}),
//		),
//	)
//
// The badge always draws a pill-shaped, rounded background with centered
// text. A nil Color uses the theme accent; a nil TextColor uses the
// theme's text color. Initial, Animate and Transition are ignored until
// ui exports a motion mount; the other ui.Opts fields are applied.
//
// SPDX-License-Identifier: GPL-3.0-or-later
package badge

import (
	"github.com/emad-elsaid/bui-go/kit"
	"github.com/emad-elsaid/bui-go/ui"
)

// Opts is Badge's option set.
type Opts struct {
	ui.Opts
	Color     *ui.Color // nil keeps the theme accent
	TextColor *ui.Color // nil keeps the theme text color
}

// Badge is a compact status pill. Its text is the visible label.
func Badge(text string, o Opts) *kit.Node {
	n := kit.NewNodeOfClass(badgeClass)
	applyOpts(n, o.Opts)
	n.SetText(text)
	if o.Color != nil {
		n.SetBG([4]float32(*o.Color))
	}
	if o.TextColor != nil {
		n.SetTextColorF(*o.TextColor)
	}
	return n
}

// applyOpts mirrors ui.Opts' public fields; ui's own apply is unexported.
func applyOpts(n *kit.Node, o ui.Opts) {
	if o.Desc != "" {
		n.SetDescription(o.Desc)
	}
	if o.Fixed {
		n.SetWeight(0)
	} else if o.Weight != 0 {
		n.SetWeight(float32(o.Weight))
	}
	if o.Fill {
		n.SetFill(true)
	}
	if o.Disabled {
		n.SetEnabled(false)
	}
	if o.Hidden {
		n.SetVisible(false)
	}
	if o.Events {
		n.SetEvents(true)
	}
	if o.ViewEvents {
		n.SetViewEvents(true)
	}
}

type badgeBehaviour struct{}

func (badgeBehaviour) ClassName() string { return "badge" }

func (badgeBehaviour) Measure(rd *kit.Renderer, n *kit.Node) (int, int) {
	h := max(kit.Unit(), int(rd.LineHeight()+0.5))
	pad := kit.Pad()
	w := int(rd.TextWidth(n.Text, false)+0.5) + 2*pad
	return max(w, h), h
}

func (badgeBehaviour) Draw(rd *kit.Renderer, n *kit.Node) {
	if n.W <= 0 || n.H <= 0 {
		return
	}
	r := kit.R(n.X, n.Y, n.W, n.H)
	if !rd.ClipVisible(r) {
		return
	}
	bg := kit.RGBA(rd.Theme.Progress.Item)
	if n.Flags&kit.NFHasBG != 0 {
		bg = n.Color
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

var badgeClass = kit.NewClass(badgeBehaviour{}, kit.ClassMeta{Name: "badge", A11yRole: kit.RoleStatus})

func init() {
	kit.RegisterClass(badgeClass)
}
