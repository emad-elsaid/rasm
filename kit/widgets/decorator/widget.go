// SPDX-License-Identifier: GPL-3.0-or-later

// Package decorator provides keyframe indicators that toggle on press.
package decorator

import (
	"github.com/emad-elsaid/bui-go/kit"
	"github.com/emad-elsaid/bui-go/kit/widgets/internal/control"
)

// Decorator uses a keyframe icon as a boolean control.
type Decorator struct{ control.Boolean }

// New creates a keyframe dot.
func New(value bool, o Opt) *Decorator {
	n := &Decorator{}
	kit.InitBase(n, &n.Scalar)
	control.Configure(&n.Boolean, value, control.CheckOpts(o))

	return n
}

// Measure reserves a one-unit square for the keyframe icon.
func (b *Decorator) Measure(rd *kit.Renderer) (int, int) {
	return rd.Unit(), rd.Unit()
}

// Draw shows a keyframe for nonzero values and a dim placeholder otherwise.
func (b *Decorator) Draw(rd *kit.Renderer) {
	name := "DECORATE"
	if b.Value != 0 {
		name = "DECORATE_KEYFRAME"
	}
	c := rd.Theme.Text
	if b.Hovered() {
		c[3] = uint8(255 * 0.6)
	} else {
		c[3] = uint8(255 * 0.4)
	}
	if b.Value != 0 {
		rd.Icon(kit.IconsLookup(name), float32(b.X)+float32(b.W)*0.5, float32(b.Y)+float32(b.H)*0.5, nil,
			kit.AlphaOr(b, 1, 0.5), 0)
	} else {
		rd.Icon(kit.IconsLookup(name), float32(b.X)+float32(b.W)*0.5, float32(b.Y)+float32(b.H)*0.5, &c,
			kit.AlphaOr(b, 1, 0.5), 0)
	}
}

// ContextItems provides no additional keyframe menu actions.
func (*Decorator) ContextItems() []kit.MenuItem {
	return nil
}

// WidgetInfo groups the keyframe button with other draggable toggles.
func (*Decorator) WidgetInfo() kit.Metadata {
	return kit.Metadata{
		Name:      "decorator",
		A11yRole:  kit.RoleButton,
		Flags:     kit.ClsInteractive | kit.ClsValue,
		DragGroup: kit.DragGroupToggle,
	}
}
