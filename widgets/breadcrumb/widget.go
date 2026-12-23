// SPDX-License-Identifier: GPL-3.0-or-later

// Package breadcrumb displays a path with clickable ancestors.
package breadcrumb

import (
	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/icons"
	"github.com/emad-elsaid/rasm/widgets/button"
	"github.com/emad-elsaid/rasm/widgets/label"
)

// Breadcrumb shows the current location after a row of ancestor buttons.
type Breadcrumb struct {
	rasm.Base
	onNavigate func(int)
}

// New takes path labels in root-to-current order.
func New(path []string, o Opt) *Breadcrumb {
	w := &Breadcrumb{onNavigate: o.OnNavigate}
	rasm.InitBase(w)
	o.Apply(w)
	w.SetPath(path)

	return w
}

// WidgetInfo identifies the path as a horizontal layout.
func (*Breadcrumb) WidgetInfo() rasm.Metadata {
	return rasm.Metadata{Name: "breadcrumb", Caps: rasm.CapRow}
}

// SetPath replaces the displayed path without invoking OnNavigate.
func (w *Breadcrumb) SetPath(path []string) {
	for len(w.Kids) > 0 {
		w.Kids[len(w.Kids)-1].Free()
	}

	for i, name := range path {
		if i > 0 {
			w.Add(label.New("", label.Opt{Icon: icons.RightArrow(), Muted: true}))
		}

		if i == len(path)-1 {
			w.Add(label.New(name, label.Opt{Bold: true}))

			break
		}

		w.Add(button.New(name, button.Opt{
			Desc: "Go to " + name, Disabled: !w.Enabled(), Flat: true,
			OnClick: func() {
				if w.Enabled() && w.onNavigate != nil {
					w.onNavigate(i)
				}
			},
		}))
	}
}

// SetEnabled toggles navigation for every ancestor.
func (w *Breadcrumb) SetEnabled(on bool) {
	w.Base.SetEnabled(on)

	for _, child := range w.Kids {
		child.SetEnabled(on)
	}
}

// Measure includes ancestors temporarily hidden by a narrow layout.
func (w *Breadcrumb) Measure(rd *rasm.Renderer) (float32, float32) {
	var width, height float32

	for _, child := range w.Kids {
		cw, ch := rasm.Natural(child, rd)

		width += cw

		height = max(height, ch)
	}

	return width, height
}

// Arrange keeps the deepest complete trail that fits, always showing the current location.
func (w *Breadcrumb) Arrange(rd *rasm.Renderer) {
	r := w.LayoutRect
	start := len(w.Kids) - 1

	if start < 0 {
		return
	}

	width := rasm.NaturalW(w.Kids[start], rd)

	for start >= 2 {
		pair := rasm.NaturalW(w.Kids[start-2], rd) + rasm.NaturalW(w.Kids[start-1], rd)
		if width+pair > r.W() {
			break
		}

		width += pair

		start -= 2
	}

	x := r.Xmin

	for i, child := range w.Kids {
		child.SetLayoutHidden(i < start)

		if i >= start {
			size := min(r.W(), rasm.NaturalW(child, rd))
			rasm.Arrange(child, x, r.Ymin, size, r.H(), rd)

			x += size
		}
	}
}
