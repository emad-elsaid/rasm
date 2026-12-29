// SPDX-License-Identifier: GPL-3.0-or-later

// Package breadcrumb displays a path with clickable ancestors.
package breadcrumb

import (
	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/icons"
	"github.com/emad-elsaid/rasm/widgets/button"
	"github.com/emad-elsaid/rasm/widgets/flex"
	"github.com/emad-elsaid/rasm/widgets/image"
	"github.com/emad-elsaid/rasm/widgets/text"
	"github.com/emad-elsaid/rasm/widgets/tooltip"
)

// Breadcrumb shows the current location after a row of ancestor buttons.
type Breadcrumb struct {
	rasm.Base

	Path       []string
	trail      rasm.ChildList
	OnNavigate func(int)
}

// Init binds the breadcrumb at its final address.
func (w *Breadcrumb) Init() {
	if w.Widget() != nil {
		return
	}

	rasm.InitBase(w, &w.trail)
	w.InvalidateContent()
}

// Metadata identifies the path as a horizontal layout.
func (*Breadcrumb) Metadata() rasm.Metadata {
	return rasm.Metadata{Name: "breadcrumb"}
}

// SetPath replaces the displayed path without invoking OnNavigate.
func (w *Breadcrumb) SetPath(path []string) {
	w.Path = path
	w.InvalidateContent()
}

// InvalidateContent keeps the mounted trail while its labels match the current path.
func (w *Breadcrumb) InvalidateContent() {
	if w.matchesPath() {
		return
	}

	for w.ChildCount() > 0 {
		last := w.ChildBase(w.ChildCount() - 1)
		if !w.trail.Remove(last) {
			return
		}

		last.Free()
	}

	for i, name := range w.Path {
		if i > 0 {
			arrow := rasm.Init(&image.Image{Icon: icons.RightArrow()})
			arrow.Meta.SetDecorative()
			w.trail.Add(arrow)
		}

		if i == len(w.Path)-1 {
			w.trail.Add(&text.Text{String: name, Bold: true})

			break
		}

		w.trail.Add(&button.Button{
			String:  name,
			Tooltip: tooltip.Text("Go to " + name),
			Flat:    true,
			OnClick: func() {
				if w.Enabled() && w.OnNavigate != nil {
					w.OnNavigate(i)
				}
			},
		})
	}
}

// Layout includes ancestors temporarily hidden by a narrow layout.
func (w *Breadcrumb) Layout(rd *rasm.Renderer, c rasm.Constraints) (width, height float32) {
	for child := range w.Children() {
		cw, ch := rasm.Layout(child, rd, rasm.Loose(0)).Preferred()

		width += cw

		height = max(height, ch)
	}

	if c.MinWidth == c.MaxWidth {
		cw, ch := c.Clamp(width, height)

		var trail []*rasm.Base

		for i := w.first(rd, cw); i < w.ChildCount(); i++ {
			trail = append(trail, w.ChildBase(i))
		}

		l := flex.Layouter{Spacing: flex.NoGap, DefaultItem: flex.Item{Shrink: 1}}
		l.Layout(rd, rasm.Tight(cw, ch), trail...)
	}

	return width, height
}

// Placed keeps the deepest complete trail that fits, always showing the current location.
func (w *Breadcrumb) Placed(rd *rasm.Renderer) {
	start := w.first(rd, w.Box().LayoutRect.W())
	for i, child := range w.ChildBases() {
		child.SetLayoutHidden(i < start)
	}
}

func (w *Breadcrumb) first(rd *rasm.Renderer, available float32) int {
	start := w.ChildCount() - 1

	if start < 0 {
		return 0
	}

	width := rasm.Layout(w.ChildBase(start), rd, rasm.Loose(0)).PreferredWidth

	for start >= 2 {
		pair := rasm.Layout(
			w.ChildBase(start-2),
			rd,
			rasm.Loose(0),
		).PreferredWidth + rasm.Layout(
			w.ChildBase(start-1),
			rd,
			rasm.Loose(0),
		).PreferredWidth
		if width+pair > available {
			break
		}

		width += pair

		start -= 2
	}

	return start
}

func (w *Breadcrumb) matchesPath() bool {
	if w.ChildCount() != max(0, 2*len(w.Path)-1) {
		return false
	}

	for i, name := range w.Path {
		label, ok := w.Child(i * 2).(interface{ TextValue() string })
		if !ok || label.TextValue() != name {
			return false
		}
	}

	return true
}
