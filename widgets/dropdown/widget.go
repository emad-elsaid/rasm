// SPDX-License-Identifier: GPL-3.0-or-later

// Package dropdown provides single-choice dropdown menus.
package dropdown

import (
	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/input"
	"github.com/emad-elsaid/rasm/widgets/label"
	"github.com/emad-elsaid/rasm/widgets/menu"
	"github.com/emad-elsaid/rasm/widgets/tooltip"
)

// Dropdown shows the current choice and opens a menu of alternatives.
type Dropdown struct {
	rasm.Base
	tooltip.Support
	caption label.Label
	menu.Choice
	HTML    bool
	history menu.RecentSearches
}

// New creates an enum menu button; value is the selected item text.
func New(label string, items []string, value string, opt Opt) *Dropdown {
	n := &Dropdown{}
	rasm.InitBase(n, &n.ControlLabel, &n.ChoiceItems, &n.ItemIndex, &n.IconItems)

	n.caption.InitCaption(&n.Base)
	n.SetTooltip(opt.Tooltip)
	n.Configure(label, items, value, menu.ChoiceOpts{Opt: opt.Opt, Icons: opt.Icons, OnChange: opt.OnChange})

	if opt.IconOnly {
		n.SetIconOnly(true)
	}

	return n
}

// WidgetInfo identifies an interactive combo box that owns a popup.
func (*Dropdown) WidgetInfo() rasm.Metadata {
	return rasm.Metadata{
		Name:     "dropdown",
		A11yRole: rasm.RoleComboBox,
		Flags:    rasm.ClsInteractive | rasm.ClsValue,
		Caps:     rasm.CapPopupOwner,
	}
}

// Activate opens the menu if the dropdown has choices and a context.
func (n *Dropdown) Activate() {
	labels := n.Items
	ctx := n.Ctx()

	if ctx == nil || len(labels) == 0 {
		return
	}

	items := make([]rasm.MenuItem, len(labels))
	for i := range items {
		items[i].Text = labels[i]
		items[i].Icon = n.ItemIcon(i)
		items[i].Checked = -1
		items[i].Enabled = 1
		items[i].Data = i // picked index, the menu's fallback sets it
	}

	title := n.Label
	current := n.ItemText(int(n.Value))

	if n.HTML {
		title, current = "", ""
	}

	menu.OpenMenu(ctx, n, items, menu.Opt{Title: title, Current: current, History: &n.history}, 0, 0)
}

// Press toggles the choice menu.
func (n *Dropdown) Press(e *input.Event) int {
	ctx := n.Ctx()
	if menu.OwnsPopup(&n.Base) {
		ctx.Popups.CloseAll()
	} else {
		n.Activate()
	}

	return 1
}

// Measure reserves space for the widest choice unless only icons are shown.
func (n *Dropdown) Measure(rd *rasm.Renderer) (float32, float32) {
	if n.IconOnly {
		return 1.6 * rd.LayoutUnit(), rd.LayoutUnit()
	}

	widest := float32(0)
	for i, title := range n.Items {
		widest = max(widest, label.Width(rd, title, n.ItemIcon(i)))
	}

	lw := float32(0)
	if n.Label != "" {
		lw = label.TextWidth(rd, n.Label) + label.TextWidth(rd, ": ")
	}

	return widest + lw + 2.5*rd.LayoutUnit(), rd.LayoutUnit()
}

// Arrange fits the caption to the control.
func (n *Dropdown) Arrange(rd *rasm.Renderer) {
	n.caption.Fit(rd)
}

// Draw shows the current choice and highlights an open dropdown.
func (n *Dropdown) Draw(rd *rasm.Renderer) {
	r := rasm.Pixels(n.X, n.Y, n.W, n.H)
	st := rasm.StateOf(n)

	if menu.OwnsPopup(&n.Base) {
		st |= rasm.STSelect
	}

	w := rd.WidgetState(&rd.Theme.Menu, st)
	menu.DrawButton(rd, &w, &r, st, n.Corners)

	i := int(n.Value)
	if n.IconOnly {
		n.caption.Clear()
		rd.Icon(
			n.ItemIcon(i),
			float32(n.X)+0.6*float32(rasm.RendererOf(n).Unit()),
			float32(n.Y)+float32(n.H)*0.5,
			nil,
			rasm.AlphaOr(n, 1, 0.5),
			0,
		)

		return
	}

	s := n.ItemText(i)
	if n.Label != "" {
		s = n.Label + ": " + s
	}

	n.caption.Present(r, s, n.ItemIcon(i), w.Text, rasm.AlignLeft)
}

// Key handles the shared value shortcuts.
func (n *Dropdown) Key(e *input.Event) int {
	if rasm.ValueKey(n, e) {
		return 1
	}

	return 0
}

// HTMLMode reports whether this dropdown uses browser selection behavior.
func (n *Dropdown) HTMLMode() bool {
	return n.HTML
}
