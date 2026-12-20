// SPDX-License-Identifier: GPL-3.0-or-later

// Package breadcrumb displays a path with clickable ancestors.
package breadcrumb

import (
	"github.com/emad-elsaid/bui-go/kit"
	"github.com/emad-elsaid/bui-go/kit/widgets/button"
	"github.com/emad-elsaid/bui-go/kit/widgets/label"
)

// Breadcrumb shows the current location after a row of ancestor buttons.
type Breadcrumb struct {
	kit.Base
	onNavigate func(int)
}

// New takes path labels in root-to-current order.
func New(path []string, o Opt) *Breadcrumb {
	w := &Breadcrumb{onNavigate: o.OnNavigate}
	kit.InitBase(w)
	o.Apply(w)
	w.SetPath(path)

	return w
}

// WidgetInfo identifies the path as a horizontal layout.
func (*Breadcrumb) WidgetInfo() kit.Metadata {
	return kit.Metadata{Name: "breadcrumb", Caps: kit.CapRow}
}

// SetPath replaces the displayed path without invoking OnNavigate.
func (w *Breadcrumb) SetPath(path []string) {
	for len(w.Kids) > 0 {
		w.Kids[len(w.Kids)-1].Free()
	}

	for i, name := range path {
		if i > 0 {
			w.Add(label.New("", label.Opt{Icon: "RIGHTARROW", Muted: true}))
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
func (w *Breadcrumb) Measure(rd *kit.Renderer) (int, int) {
	width, height := 0, 0

	for _, child := range w.Kids {
		cw, ch := kit.Natural(child, rd)
		width += cw
		height = max(height, ch)
	}

	return width, height
}

// Arrange keeps the deepest complete trail that fits, always showing the current location.
func (w *Breadcrumb) Arrange(rd *kit.Renderer) {
	start := len(w.Kids) - 1
	if start < 0 {
		return
	}
	width := kit.NaturalW(w.Kids[start], rd)

	for start >= 2 {
		pair := kit.NaturalW(w.Kids[start-2], rd) + kit.NaturalW(w.Kids[start-1], rd)
		if width+pair > w.W {
			break
		}
		width += pair
		start -= 2
	}

	x := w.X
	for i, child := range w.Kids {
		child.SetLayoutHidden(i < start)
		if i >= start {
			size := min(w.W, kit.NaturalW(child, rd))
			kit.Arrange(child, x, w.Y, size, w.H, rd)
			x += size
		}
	}
}
