// SPDX-License-Identifier: GPL-3.0-or-later

// Package breadcrumb displays a path with clickable ancestors.
package breadcrumb

import (
	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/icons"
	"github.com/emad-elsaid/rasm/widgets/button"
	"github.com/emad-elsaid/rasm/widgets/flex"
	"github.com/emad-elsaid/rasm/widgets/text"
	"github.com/emad-elsaid/rasm/widgets/tooltip"
)

// Breadcrumb shows the current location after a row of ancestor buttons.
type Breadcrumb struct {
	rasm.Base

	Path       []string
	layout     flex.Layout
	trail      rasm.ChildList
	OnNavigate func(int)
}

// Init binds the breadcrumb at its final address.
func (w *Breadcrumb) Init() {
	if w.Widget() != nil {
		return
	}

	w.layout = flex.Layout{Spacing: flex.NoGap, DefaultItem: flex.Item{Shrink: 1}}
	w.layout.Bind(w, nil, &w.trail)
	w.InvalidateContent()
}

// Detached clears the removed control's layout rules and cached size.
func (w *Breadcrumb) Detached(child *rasm.Base) {
	w.layout.Detached(child)
}

// WidgetInfo identifies the path as a horizontal layout.
func (*Breadcrumb) WidgetInfo() rasm.Metadata {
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
		w.syncButtons()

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
			w.trail.Add(&text.Text{Icon: icons.RightArrow(), Muted: true})
		}

		if i == len(w.Path)-1 {
			w.trail.Add(&text.Text{String: name, Bold: true})

			break
		}

		w.trail.Add(&button.Button{
			String:   name,
			Tooltip:  tooltip.Text("Go to " + name),
			Disabled: !w.Enabled(),
			Flat:     true,
			OnClick: func() {
				if w.Enabled() && w.OnNavigate != nil {
					w.OnNavigate(i)
				}
			},
		})
	}
}

// SetEnabled toggles navigation for every ancestor.
func (w *Breadcrumb) SetEnabled(on bool) {
	w.Base.SetEnabled(on)
	w.syncButtons()
}

// LayoutWidget includes ancestors temporarily hidden by a narrow layout.
func (w *Breadcrumb) LayoutWidget(rd *rasm.Renderer, phase rasm.Phase, _ float32) (width, height float32) {
	if phase == rasm.PhaseArrange {
		w.arrange(rd)

		return 0, 0
	}

	for child := range w.Children() {
		cw, ch := rasm.Natural(child, rd)

		width += cw

		height = max(height, ch)
	}

	return width, height
}

// arrange keeps the deepest complete trail that fits, always showing the current location.
func (w *Breadcrumb) arrange(rd *rasm.Renderer) {
	r := w.LayoutRect
	start := w.ChildCount() - 1

	if start < 0 {
		return
	}

	width := rasm.NaturalW(w.ChildBase(start), rd)

	for start >= 2 {
		pair := rasm.NaturalW(w.ChildBase(start-2), rd) + rasm.NaturalW(w.ChildBase(start-1), rd)
		if width+pair > r.W() {
			break
		}

		width += pair

		start -= 2
	}

	for i, child := range w.ChildBases() {
		child.SetLayoutHidden(i < start)
	}

	w.layout.Arrange(rd)
}

func (w *Breadcrumb) matchesPath() bool {
	if w.ChildCount() != max(0, 2*len(w.Path)-1) {
		return false
	}

	for i, name := range w.Path {
		label, ok := w.Child(i * 2).(interface{ DisplayText() string })
		if !ok || label.DisplayText() != name {
			return false
		}
	}

	return true
}

func (w *Breadcrumb) syncButtons() {
	for i := 0; i+1 < w.ChildCount(); i += 2 {
		if b := w.ChildBase(i); b.Disabled != w.Disabled {
			b.SetEnabled(w.Enabled())
		}
	}
}
