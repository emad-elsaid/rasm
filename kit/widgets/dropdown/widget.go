// SPDX-License-Identifier: GPL-3.0-or-later

// Package dropdown provides single-choice dropdown menus.
package dropdown

import (
	"github.com/emad-elsaid/bui-go/kit"
	"github.com/emad-elsaid/bui-go/kit/widgets/internal/picker"
)

// Dropdown shows the current choice and opens a menu of alternatives.
type Dropdown struct {
	picker.Choice
	HTML bool
}

// New creates an enum menu button; value is the selected item text.
func New(label string, items []string, value string, opt Opt) *Dropdown {
	n := &Dropdown{}
	kit.InitBase(n, &n.LabelText, &n.ChoiceItems, &n.ItemIndex, &n.IconItems)
	picker.Configure(&n.Choice, label, items, value, opt.ChoiceOpts)
	if opt.IconOnly {
		n.SetIconOnly(true)
	}

	return n
}

// WidgetInfo identifies an interactive combo box that owns a popup.
func (*Dropdown) WidgetInfo() kit.Metadata {
	return kit.Metadata{
		Name:     "dropdown",
		A11yRole: kit.RoleComboBox,
		Flags:    kit.ClsInteractive | kit.ClsValue,
		Caps:     kit.CapPopupOwner,
	}
}

// Activate opens the menu if the dropdown has choices and a context.
func (n *Dropdown) Activate() {
	labels := n.Items
	ctx := n.Ctx()
	if ctx == nil || len(labels) == 0 {
		return
	}

	items := make([]kit.MenuItem, len(labels))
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
	picker.OpenMenu(ctx, &n.Base, items, title, current, 0, 0)
}

// Press toggles the choice menu.
func (n *Dropdown) Press(e *kit.InputEvent) int {
	ctx := n.Ctx()
	if picker.OwnsPopup(&n.Base) {
		ctx.ClosePopups()
	} else {
		n.Activate()
	}

	return 1
}

// Measure reserves space for the widest choice unless only icons are shown.
func (n *Dropdown) Measure(rd *kit.Renderer) (int, int) {
	if n.IconOnly {
		return int(1.6 * float32(kit.RendererOf(n).Unit())), kit.RendererOf(n).Unit()
	}

	widest := float32(0)
	for i, label := range n.Items {
		widest = max(widest, rd.ContentWidth(label, n.ItemIcon(i), false))
	}
	lw := float32(0)
	if n.Label != "" {
		lw = rd.TextWidth(n.Label, false) + rd.TextWidth(": ", false)
	}

	return int(widest + lw + 2.5*float32(kit.RendererOf(n).Unit())), kit.RendererOf(n).Unit()
}

// Draw shows the current choice and highlights an open dropdown.
func (n *Dropdown) Draw(rd *kit.Renderer) {
	r := kit.R(n.X, n.Y, n.W, n.H)
	st := kit.StateOf(n)
	if picker.OwnsPopup(&n.Base) {
		st |= kit.STSelect
	}
	w := kit.WidgetState(&rd.Theme.Menu, st)
	rd.WidgetMenubut(&w, &r, st, n.Corners)
	i := int(n.Value)
	if n.IconOnly {
		rd.Icon(
			n.ItemIcon(i),
			float32(n.X)+0.6*float32(kit.RendererOf(n).Unit()),
			float32(n.Y)+float32(n.H)*0.5,
			nil,
			kit.AlphaOr(n, 1, 0.5),
			0,
		)

		return
	}
	s := n.ItemText(i)
	if n.Label != "" {
		s = n.Label + ": " + s
	}
	rd.TextIcon(r, s, n.ItemIcon(i), w.Text, kit.AlignLeft, n.Enabled())
}

// Key handles the shared value shortcuts.
func (n *Dropdown) Key(e *kit.InputEvent) int {
	// NF_HTML: the browser select's arrow/Home/End keys deferred.
	if kit.ValueKey(n, e) {
		return 1
	}

	return 0
}

// HTMLMode reports whether this dropdown uses browser selection behavior.
func (n *Dropdown) HTMLMode() bool {
	return n.HTML
}
