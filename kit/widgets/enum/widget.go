// SPDX-License-Identifier: GPL-3.0-or-later

// Package enum provides segmented choice controls.
package enum

import (
	"github.com/emad-elsaid/bui-go/kit"
	"github.com/emad-elsaid/bui-go/kit/widgets/internal/picker"
)

// Enum lays out mutually exclusive choices as adjoining segments.
type Enum struct {
	picker.Choice
	kit.HoverIndex
	Vertical bool
}

// New creates joined radio buttons.
func New(label string, items []string, value string, opt Opt) *Enum {
	n := &Enum{}
	kit.InitBase(n, &n.LabelText, &n.ChoiceItems, &n.ItemIndex, &n.IconItems, &n.HoverIndex)
	picker.Configure(&n.Choice, label, items, value, opt.ChoiceOpts)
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
	kit.Invalidate(w)
}

// WidgetInfo exposes the choices as a radio group.
func (*Enum) WidgetInfo() kit.Metadata {
	return kit.Metadata{
		Name:     "enum",
		A11yRole: kit.RoleRadioGroup,
		Flags:    kit.ClsInteractive | kit.ClsValue,
		Caps:     kit.CapPopupOwner,
	}
}

// Measure sums horizontal segment widths or stacks unit-height rows.
func (n *Enum) Measure(rd *kit.Renderer) (int, int) {
	labels := n.Items
	if n.Vertical {
		widest := 0
		if n.Label != "" {
			widest = int(rd.TextWidth(n.Label, false))
		}

		for i := range labels {
			widest = max(widest, pickerEnumSegW(rd, n, i))
		}

		return widest, pickerEnumLabelH(n) + len(labels)*kit.RendererOf(n).Unit()
	}

	w := pickerEnumLabelW(rd, n)
	for i := range labels {
		w += pickerEnumSegW(rd, n, i)
	}

	return w, kit.RendererOf(n).Unit()
}

// PointerMove updates the hovered segment and invalidates on change.
func (n *Enum) PointerMove(e *kit.InputEvent) int {
	hot := pickerEnumSegAt(kit.RendererOf(n), n, e.X, e.Y)
	if hot != n.Hot {
		n.Hot = hot
		kit.Invalidate(n)

		return 1
	}

	return 0
}

// Press selects the segment under the pointer.
func (n *Enum) Press(e *kit.InputEvent) int {
	if i := pickerEnumSegAt(kit.RendererOf(n), n, e.X, e.Y); i >= 0 {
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
func (n *Enum) Draw(rd *kit.Renderer) {
	labels := n.Items
	if n.Label != "" {
		var lr kit.Rect
		if n.Vertical {
			lr = kit.R(n.X, n.Y, n.W, kit.RendererOf(n).Unit())
		} else {
			lr = kit.R(n.X, n.Y, pickerEnumLabelW(rd, n), n.H)
		}
		c := rd.Theme.Text
		if !n.Enabled() {
			c[3] /= 2
		}
		rd.TextIn(lr, n.Label, c, kit.AlignLeft, false)
	}
	vertical := n.Vertical
	firstC := n.Corners & (kit.CnrTL | kit.CnrBL)
	lastC := n.Corners & (kit.CnrTR | kit.CnrBR)
	if vertical {
		firstC = kit.CnrTL | kit.CnrTR
		lastC = kit.CnrBL | kit.CnrBR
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
			st |= kit.STDisabled
		}
		if int(n.Value) == i {
			st |= kit.STSelect
		} else if n.Hovered() && i == n.Hot {
			st |= kit.STHover
		}
		if vertical && i != last {
			st |= kit.STAlignDown
		}
		w := kit.WidgetState(&rd.Theme.Radio, st)
		rd.WidgetBut(&w, s, st, corners) // widget_radiobut
		label := labels[i]
		if n.IconOnly {
			label = ""
		}
		align := kit.AlignCenter
		if vertical {
			align = kit.AlignLeft
		}
		rd.ChoiceTextIcon(s, label, n.ItemIcon(i), w.Text, align, st)
	}
}

// A11yItem exposes a segment as a radio button with its screen bounds.
func (n *Enum) A11yItem(i int, r *kit.A11yNode) bool {
	labels := n.Items
	if i >= len(labels) {
		return false
	}
	s := pickerEnumSegment(kit.RendererOf(n), n, i)
	r.Role = kit.RoleRadio
	r.Name = labels[i]
	r.Flags = kit.A11yCheckable | kit.A11yClickable
	if int(n.Value) == i {
		r.Flags |= kit.A11yChecked
	}
	r.X, r.Y, r.W, r.H = float32(s.Xmin), float32(s.Ymin), float32(s.W()), float32(s.H())

	return true
}

// A11yDo selects the segment on an accessibility click.
func (n *Enum) A11yDo(item, action int) int {
	if item < 0 || action != kit.A11yClick {
		return 0
	}
	n.SetValue(float64(item))

	return 1
}

func pickerEnumLabelW(rd *kit.Renderer, n *Enum) int {
	if n.Label != "" && !n.Vertical {
		return int(rd.TextWidth(n.Label, false)) + 2*kit.RendererOf(n).Pad()
	}

	return 0
}

func pickerEnumLabelH(n *Enum) int {
	if n.Label != "" && n.Vertical {
		return kit.RendererOf(n).Unit()
	}

	return 0
}

func pickerEnumSegW(rd *kit.Renderer, n *Enum, i int) int {
	if n.IconOnly {
		return kit.RendererOf(n).Unit()
	}

	return int(rd.ContentWidth(n.Items[i], n.ItemIcon(i), false)) + 2*kit.RendererOf(n).Pad()
}

func pickerEnumSegment(rd *kit.Renderer, n *Enum, i int) kit.Rect {
	if n.Vertical {
		return kit.R(n.X, n.Y+pickerEnumLabelH(n)+i*kit.RendererOf(n).Unit(), n.W, kit.RendererOf(n).Unit())
	}
	x0 := n.X + pickerEnumLabelW(rd, n)
	sw := float32(n.X+n.W-x0) / float32(max(1, len(n.Items)))
	a := kit.IRound(float32(x0) + float32(i)*sw)
	b := kit.IRound(float32(x0) + float32(i+1)*sw)

	return kit.R(a, n.Y, b-a, n.H)
}

func pickerEnumSegAt(rd *kit.Renderer, n *Enum, x, y int) int {
	for i := range n.Items {
		if pickerEnumSegment(rd, n, i).Inside(x, y) {
			return i
		}
	}

	return -1
}
