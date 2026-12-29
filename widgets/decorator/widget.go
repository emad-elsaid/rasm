// SPDX-License-Identifier: GPL-3.0-or-later

// Package decorator provides keyframe indicators that toggle on press.
package decorator

import (
	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/a11y"
	"github.com/emad-elsaid/rasm/icons"
	"github.com/emad-elsaid/rasm/internal/scalar"
	"github.com/emad-elsaid/rasm/widgets/checkbox"
	"github.com/emad-elsaid/rasm/widgets/tooltip"
)

// Decorator uses a keyframe icon as a boolean checkbox.
type Decorator struct {
	rasm.Base
	tooltip.Support
	checkbox.Boolean
}

// Init binds the decorator at its final address.
func (b *Decorator) Init() {
	if b.Widget() != nil {
		return
	}

	rasm.InitBase(b, &b.Boolean)
	b.Configure()
}

// Layout reserves a one-unit square for the keyframe icon.
func (b *Decorator) Layout(rd *rasm.Renderer, _ rasm.Constraints) (width, height float32) {
	return rd.LayoutUnit(), rd.LayoutUnit()
}

// Draw shows a keyframe for nonzero values and a dim placeholder otherwise.
func (b *Decorator) Draw(rd *rasm.Renderer) {
	on := rd.Tween("keyframe", float32(scalar.Btoi(b.Value != 0)), rd.Theme.Motion.Selection)
	hover := rd.Tween("hover", float32(scalar.Btoi(b.Hovered())), rd.Theme.Motion.Hover)
	alpha := rd.Tween("enabled", rasm.AlphaOr(b, 1, .5), rd.Theme.Motion.Color)
	x, y := float32(rd.Bounds.X)+float32(rd.Bounds.W)*.5, float32(rd.Bounds.Y)+float32(rd.Bounds.H)*.5
	c := rd.Theme.Text

	c.A = uint8(102 + 51*hover)

	if on < 1 {
		rd.Icon(icons.Decorate(), x, y, &c, alpha*(1-on), 0)
	}

	if on > 0 {
		rd.Icon(icons.DecorateKeyframe(), x, y, nil, alpha*on, 0)
	}
}

// ContextItems provides no additional keyframe menu actions.
func (*Decorator) ContextItems() []rasm.MenuItem {
	return nil
}

// Metadata groups the keyframe button with other draggable toggles.
func (*Decorator) Metadata() rasm.Metadata {
	return rasm.Metadata{
		Name:     "decorator",
		A11yRole: a11y.RoleButton,
		Flags:    rasm.ClsInteractive | rasm.ClsValue,
	}
}
