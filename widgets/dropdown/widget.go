// SPDX-License-Identifier: GPL-3.0-or-later

// Package dropdown provides single-choice dropdown menus.
package dropdown

import (
	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/a11y"
	"github.com/emad-elsaid/rasm/icons"
	"github.com/emad-elsaid/rasm/input"
	"github.com/emad-elsaid/rasm/internal/scalar"
	"github.com/emad-elsaid/rasm/widgets/image"
	"github.com/emad-elsaid/rasm/widgets/menu"
	"github.com/emad-elsaid/rasm/widgets/text"
	"github.com/emad-elsaid/rasm/widgets/tooltip"
)

// Dropdown shows the current choice and opens a menu of alternatives.
type Dropdown struct {
	rasm.Base
	tooltip.Support
	menu.Choice

	caption      text.Text
	FallbackIcon icons.Icon // Shown on an icon-only button without a selection.
	HTML         bool
	history      menu.RecentSearches
}

// Init binds the dropdown at its final address.
func (n *Dropdown) Init() {
	if n.Widget() != nil {
		return
	}

	rasm.InitBase(n, &n.Choice)
	n.caption.Meta.SetDecorative()
	n.Configure()
}

// ChildCount reports the number of inline controls.
func (*Dropdown) ChildCount() int {
	return 1
}

// Child returns the inline control at index i.
func (n *Dropdown) Child(i int) rasm.Widget {
	if i == 0 {
		return &n.caption
	}

	return nil
}

// Metadata identifies an interactive combo box that owns a popup.
func (*Dropdown) Metadata() rasm.Metadata {
	return rasm.Metadata{
		Name:     "dropdown",
		A11yRole: a11y.RoleComboBox,
		Flags:    rasm.FlagInteractive | rasm.FlagPopupOwner,
	}
}

// Activate opens the menu if the dropdown has choices and a context.
func (n *Dropdown) Activate() {
	title := n.Label
	current := n.ItemText(int(n.Value))

	if n.HTML {
		title, current = "", ""
	}

	n.OpenChoices(&menu.Menu{Title: title, Current: current, History: &n.history})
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

// Layout reserves space for the widest choice unless only icons are shown.
func (n *Dropdown) Layout(rd *rasm.Renderer, _ rasm.Constraints) (width, height float32) {
	if n.IconOnly {
		return 2 * rd.LayoutUnit(), rd.LayoutUnit()
	}

	widest := float32(0)

	height = rd.LayoutUnit()

	for i := range max(1, len(n.Items)) {
		icon := n.ItemIcon(i)
		title := n.choiceCaption(i)
		captionWidth, captionHeight := n.caption.LineSize(rd, title)

		widest = max(widest, captionWidth+image.IconWidth(rd, icon, title))
		height = max(height, captionHeight)
	}

	return scalar.Ceil(widest + float32(2*rd.Pad()+rd.Unit())), height
}

// DrawTree shows the current choice and highlights an open dropdown.
func (n *Dropdown) DrawTree(rd *rasm.Renderer) {
	r := rasm.Pixels(n.X, n.Y, n.W, n.H)
	st := rasm.StateOf(n)

	if menu.OwnsPopup(&n.Base) {
		st |= rasm.STSelect
	}

	w := rd.WidgetState(&rd.Theme.Menu, st)
	menu.DrawButton(rd, &w, &r, st, n.Corners)
	rd.ClipPush(r.Min.X, r.Min.Y, r.Dx(), r.Dy())

	defer rd.ClipPop()

	i := int(n.Value)
	if n.IconOnly {
		icon := n.ItemIcon(i)
		if i < 0 || i >= len(n.Items) {
			icon = n.FallbackIcon
		}

		rd.Icon(
			icon,
			float32(r.Min.X+r.Max.X)*0.5,
			float32(n.Y)+float32(n.H)*0.5,
			nil,
			rasm.AlphaOr(n, 1, 0.5),
			0,
		)

		return
	}

	s := n.choiceCaption(i)

	r = image.DrawIcon(rd, r, n.ItemIcon(i), s, w.Text, rasm.AlphaOr(n, 1, 0.5))
	n.caption.Paint(rd, r, s, w.Text, rasm.AlignLeft, rd.Pad())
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

func (n *Dropdown) choiceCaption(i int) string {
	s := n.ItemText(i)
	if n.Label != "" {
		return n.Label + ": " + s
	}

	return s
}
