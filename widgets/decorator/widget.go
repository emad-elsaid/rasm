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

// New creates a keyframe dot.
func New(value bool, o Opt) *Decorator {
	n := &Decorator{}
	rasm.InitBase(n, &n.Boolean)
	n.SetTooltip(o.Tooltip)
	n.Configure(value, checkbox.Opt{Opt: o.Opt, Default: o.Default, OnChange: o.OnChange})

	return n
}

// Measure reserves a one-unit square for the keyframe icon.
func (b *Decorator) Measure(rd *rasm.Renderer) (width, height float32) {
	return rd.LayoutUnit(), rd.LayoutUnit()
}

// Draw shows a keyframe for nonzero values and a dim placeholder otherwise.
func (b *Decorator) Draw(rd *rasm.Renderer) {
	on := rd.Tween("keyframe", float32(scalar.Btoi(b.Value != 0)), rd.Theme.Motion.Selection)
	hover := rd.Tween("hover", float32(scalar.Btoi(b.Hovered())), rd.Theme.Motion.Hover)
	alpha := rd.Tween("enabled", rasm.AlphaOr(b, 1, .5), rd.Theme.Motion.Color)
	x, y := float32(b.X)+float32(b.W)*.5, float32(b.Y)+float32(b.H)*.5
	c := rd.Theme.Text

	c[3] = uint8(102 + 51*hover)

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

// WidgetInfo groups the keyframe button with other draggable toggles.
func (*Decorator) WidgetInfo() rasm.Metadata {
	return rasm.Metadata{
		Name:     "decorator",
		A11yRole: a11y.RoleButton,
		Flags:    rasm.ClsInteractive | rasm.ClsValue,
	}
}
