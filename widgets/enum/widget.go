// SPDX-License-Identifier: GPL-3.0-or-later

// Package enum provides segmented choice controls.
package enum

import (
	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/core"
	"github.com/emad-elsaid/rasm/widgets/menu"
)

// Enum lays out mutually exclusive choices as adjoining segments.
type Enum struct {
	rasm.Base
	menu.Choice
	rasm.HoverIndex
	Vertical bool
}

// New creates joined radio buttons.
func New(label string, items []string, value string, opt Opt) *Enum {
	n := &Enum{}
	rasm.InitBase(n, &n.LabelText, &n.ChoiceItems, &n.ItemIndex, &n.IconItems, &n.HoverIndex)
	n.Configure(label, items, value, opt.ChoiceOpts)

	if opt.Vertical {
		n.SetVertical(true)
	}

	if opt.IconOnly {
		n.SetIconOnly(true)
	}

	return n
}

// SetVertical stacks the enum choices vertically.
func (w *Enum) SetVertical(on bool) {
	w.Stale()

	if w.Vertical == on {
		return
	}

	w.Vertical = on
	w.Relayout()
	rasm.Invalidate(w)
}

// WidgetInfo exposes the choices as a radio group.
func (*Enum) WidgetInfo() rasm.Metadata {
	return rasm.Metadata{
		Name:     "enum",
		A11yRole: rasm.RoleRadioGroup,
		Flags:    rasm.ClsInteractive | rasm.ClsValue,
		Caps:     rasm.CapPopupOwner,
	}
}

// Measure sums horizontal segment widths or stacks unit-height rows.
func (n *Enum) Measure(rd *rasm.Renderer) (int, int) {
	labels := n.Items
	if n.Vertical {
		widest := 0
		if n.Label != "" {
			widest = int(rd.TextWidth(n.Label, false))
		}

		for i := range labels {
			widest = max(widest, pickerEnumSegW(rd, n, i))
		}

		return widest, pickerEnumLabelH(n) + len(labels)*rasm.RendererOf(n).Unit()
	}

	w := pickerEnumLabelW(rd, n)
	for i := range labels {
		w += pickerEnumSegW(rd, n, i)
	}

	return w, rasm.RendererOf(n).Unit()
}

// PointerMove updates the hovered segment and invalidates on change.
func (n *Enum) PointerMove(e *rasm.InputEvent) int {
	hot := pickerEnumSegAt(rasm.RendererOf(n), n, e.X, e.Y)
	if hot != n.Hot {
		n.Hot = hot
		rasm.Invalidate(n)

		return 1
	}

	return 0
}

// Press selects the segment under the pointer.
func (n *Enum) Press(e *rasm.InputEvent) int {
	if i := pickerEnumSegAt(rasm.RendererOf(n), n, e.X, e.Y); i >= 0 {
		n.SetValue(float64(i))
	}

	return 1
}

// Activate advances one choice without wrapping.
func (n *Enum) Activate() {
	n.StepBy(-1)
}

// Leave clears the segment highlight.
func (n *Enum) Leave() int {
	n.Hot = -1

	return 1
}

// Draw highlights the selected segment and any other hovered segment.
func (n *Enum) Draw(rd *rasm.Renderer) {
	labels := n.Items
	if n.Label != "" {
		pickerEnumDrawLabel(rd, n)
	}

	vertical := n.Vertical
	firstC := n.Corners & (rasm.CnrTL | rasm.CnrBL)
	lastC := n.Corners & (rasm.CnrTR | rasm.CnrBR)

	if vertical {
		firstC = rasm.CnrTL | rasm.CnrTR
		lastC = rasm.CnrBL | rasm.CnrBR
	}

	last := len(labels) - 1
	for i := range labels {
		s := pickerEnumSegment(rd, n, i)
		corners := 0

		if i == 0 {
			corners |= firstC
		}

		if i == last {
			corners |= lastC
		}

		st := 0
		if !n.Enabled() {
			st |= rasm.STDisabled
		}

		if int(n.Value) == i {
			st |= rasm.STSelect
		} else if n.Hovered() && i == n.Hot {
			st |= rasm.STHover
		}

		if vertical && i != last {
			st |= rasm.STAlignDown
		}

		w := rd.ItemState(i, rasm.WidgetState(&rd.Theme.Radio, st), st)
		rd.WidgetBut(&w, s, st, corners)

		label := labels[i]
		if n.IconOnly {
			label = ""
		}

		align := rasm.AlignCenter
		if vertical {
			align = rasm.AlignLeft
		}

		rd.ChoiceTextIcon(s, label, n.ItemIcon(i), w.Text, align, st)
	}
}

func pickerEnumDrawLabel(rd *rasm.Renderer, n *Enum) {
	var lr rasm.Rect

	if n.Vertical {
		lr = rasm.R(n.X, n.Y, n.W, rasm.RendererOf(n).Unit())
	} else {
		lr = rasm.R(n.X, n.Y, pickerEnumLabelW(rd, n), n.H)
	}

	c := rd.Theme.Text
	if !n.Enabled() {
		c[3] /= 2
	}

	rd.TextIn(lr, n.Label, c, rasm.AlignLeft, false)
}

// A11yItem exposes a segment as a radio button with its screen bounds.
func (n *Enum) A11yItem(i int, r *rasm.A11yNode) bool {
	labels := n.Items
	if i >= len(labels) {
		return false
	}

	s := pickerEnumSegment(rasm.RendererOf(n), n, i)

	r.Role = rasm.RoleRadio
	r.Name = labels[i]
	r.Flags = rasm.A11yCheckable | rasm.A11yClickable

	if int(n.Value) == i {
		r.Flags |= rasm.A11yChecked
	}

	r.X, r.Y, r.W, r.H = float32(s.Xmin), float32(s.Ymin), float32(s.W()), float32(s.H())

	return true
}

// A11yDo selects the segment on an accessibility click.
func (n *Enum) A11yDo(item, action int) int {
	if item < 0 || action != rasm.A11yClick {
		return 0
	}

	n.SetValue(float64(item))

	return 1
}

func pickerEnumLabelW(rd *rasm.Renderer, n *Enum) int {
	if n.Label != "" && !n.Vertical {
		return int(rd.TextWidth(n.Label, false)) + 2*rasm.RendererOf(n).Pad()
	}

	return 0
}

func pickerEnumLabelH(n *Enum) int {
	if n.Label != "" && n.Vertical {
		return rasm.RendererOf(n).Unit()
	}

	return 0
}

func pickerEnumSegW(rd *rasm.Renderer, n *Enum, i int) int {
	if n.IconOnly {
		return rasm.RendererOf(n).Unit()
	}

	return int(rd.ContentWidth(n.Items[i], n.ItemIcon(i), false)) + 2*rasm.RendererOf(n).Pad()
}

func pickerEnumSegment(rd *rasm.Renderer, n *Enum, i int) rasm.Rect {
	if n.Vertical {
		return rasm.R(n.X, n.Y+pickerEnumLabelH(n)+i*rasm.RendererOf(n).Unit(), n.W, rasm.RendererOf(n).Unit())
	}

	x0 := n.X + pickerEnumLabelW(rd, n)
	sw := float32(n.X+n.W-x0) / float32(max(1, len(n.Items)))
	a := core.IRound(float32(x0) + float32(i)*sw)
	b := core.IRound(float32(x0) + float32(i+1)*sw)

	return rasm.R(a, n.Y, b-a, n.H)
}

func pickerEnumSegAt(rd *rasm.Renderer, n *Enum, x, y int) int {
	for i := range n.Items {
		if pickerEnumSegment(rd, n, i).Inside(x, y) {
			return i
		}
	}

	return -1
}
