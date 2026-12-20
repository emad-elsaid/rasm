// SPDX-License-Identifier: GPL-3.0-or-later

// Package decorator provides keyframe indicators that toggle on press.
package decorator

import (
	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/icons"
	"github.com/emad-elsaid/rasm/widgets/internal/control"
)

// Decorator uses a keyframe icon as a boolean control.
type Decorator struct{ control.Boolean }

// New creates a keyframe dot.
func New(value bool, o Opt) *Decorator {
	n := &Decorator{}
	rasm.InitBase(n, &n.Scalar)
	control.Configure(&n.Boolean, value, control.CheckOpts(o))

	return n
}

// Measure reserves a one-unit square for the keyframe icon.
func (b *Decorator) Measure(rd *rasm.Renderer) (int, int) {
	return rd.Unit(), rd.Unit()
}

// Draw shows a keyframe for nonzero values and a dim placeholder otherwise.
func (b *Decorator) Draw(rd *rasm.Renderer) {
	name := icons.Decorate
	if b.Value != 0 {
		name = icons.DecorateKeyframe
	}
	c := rd.Theme.Text
	if b.Hovered() {
		c[3] = uint8(255 * 0.6)
	} else {
		c[3] = uint8(255 * 0.4)
	}
	if b.Value != 0 {
		rd.Icon(name, float32(b.X)+float32(b.W)*0.5, float32(b.Y)+float32(b.H)*0.5, nil,
			rasm.AlphaOr(b, 1, 0.5), 0)
	} else {
		rd.Icon(name, float32(b.X)+float32(b.W)*0.5, float32(b.Y)+float32(b.H)*0.5, &c,
			rasm.AlphaOr(b, 1, 0.5), 0)
	}
}

// ContextItems provides no additional keyframe menu actions.
func (*Decorator) ContextItems() []rasm.MenuItem {
	return nil
}

// WidgetInfo groups the keyframe button with other draggable toggles.
func (*Decorator) WidgetInfo() rasm.Metadata {
	return rasm.Metadata{
		Name:      "decorator",
		A11yRole:  rasm.RoleButton,
		Flags:     rasm.ClsInteractive | rasm.ClsValue,
		DragGroup: rasm.DragGroupToggle,
	}
}
