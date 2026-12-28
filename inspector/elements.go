// SPDX-License-Identifier: GPL-3.0-or-later

package inspector

import (
	"fmt"
	"slices"

	"github.com/emad-elsaid/rasm/widgets/tooltip"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/a11y"
	"github.com/emad-elsaid/rasm/icons"
	"github.com/emad-elsaid/rasm/widgets/breadcrumb"
	"github.com/emad-elsaid/rasm/widgets/button"
	"github.com/emad-elsaid/rasm/widgets/checkbox"
	"github.com/emad-elsaid/rasm/widgets/column"
	"github.com/emad-elsaid/rasm/widgets/flex"
	"github.com/emad-elsaid/rasm/widgets/number"
	"github.com/emad-elsaid/rasm/widgets/row"
	"github.com/emad-elsaid/rasm/widgets/text"
	"github.com/emad-elsaid/rasm/widgets/textfield"
	"github.com/emad-elsaid/rasm/widgets/tree"
)

type treeSnapshot struct {
	name      string
	parent    *rasm.Base
	desc      string
	collapsed bool
	hidden    bool
	label     string
}

type propertyEdit struct {
	target  *rasm.Base
	gesture uint
	changes []propertyChange
}

type propertyChange struct {
	field      *rasm.Base
	before     any
	undo, redo func()
}

type elements struct {
	nodes                                                           []*rasm.Base
	snapshots                                                       map[*rasm.Base]treeSnapshot
	items                                                           map[*rasm.Base]*tree.Node
	tree                                                            *tree.Tree
	search                                                          *textfield.TextField
	query                                                           string
	rebuild, filtered                                               bool
	count, info, geometry, natural, state, clip, value, description *text.Text
	path                                                            []string
	trail                                                           *breadcrumb.Breadcrumb
	enabled, shrink                                                 *checkbox.Checkbox
	grow, padding, spacing, height                                  *number.Number
	undo, redo                                                      []propertyEdit
	pending                                                         propertyEdit
	empty, detailsPane                                              *column.Column
	undoButton                                                      *button.Button
	stackFields                                                     *row.Row
}

func toolButton(icon icons.Icon, desc string, click func()) *button.Button {
	return rasm.Init(
		&button.Button{Caption: text.Text{Icon: icon}, Tooltip: tooltip.Text(desc), Flat: true, OnClick: click},
	)
}

func shortcut(title, key string) rasm.Widget {
	return rasm.Init(&row.Row{
		Content: []rasm.Widget{
			rasm.Init(&text.Text{Text: title, Muted: true}),
			rasm.Init(&text.Text{Text: key, Align: rasm.AlignRight}),
		},
	})
}

func change[T comparable](i *Inspector, n, field *rasm.Base, before, after T, set func(T)) {
	if before == after {
		return
	}

	var gesture uint

	if c := i.Panel.Ctx(); c != nil && c.Grab != nil {
		gesture = c.PressInteraction
	}

	if i.pending.gesture != gesture || i.pending.target != n {
		i.commitEdit()

		i.pending = propertyEdit{target: n, gesture: gesture}
	}

	changes := i.pending.changes
	j := slices.IndexFunc(changes, func(c propertyChange) bool { return c.field == field })
	redo := func() { set(after) }

	if j >= 0 {
		if changes[j].before == any(after) {
			i.pending.changes = slices.Delete(changes, j, j+1)
		} else {
			changes[j].redo = redo
		}
	} else {
		i.pending.changes = append(i.pending.changes, propertyChange{field, before, func() { set(before) }, redo})
	}

	if gesture == 0 {
		i.commitEdit()
	}

	set(after)

	i.dirty = true
	i.repaint()
}

func nodeIcon(n *rasm.Base) icons.Icon {
	switch {
	case !n.Visible():
		return icons.HideOn()
	case n.ChildCount() > 0:
		return icons.Group()
	case n.Meta.A11yRole == a11y.RoleLabel:
		return icons.Text()
	case n.Meta.A11yRole == a11y.RoleCheckbox:
		return icons.Checkmark()
	default:
		return icons.Dot()
	}
}

type itemLayout interface {
	Item(child rasm.Widget) flex.Item
	SetItem(child rasm.Widget, item flex.Item)
}

func parentLayout(n *rasm.Base) itemLayout {
	if n == nil || n.Parent() == nil {
		return nil
	}

	p, _ := n.ParentWidget().(itemLayout)

	return p
}

type guttersOwner interface{ ContainerGutters() *flex.Gutters }

func guttersOf(n *rasm.Base) *flex.Gutters {
	if n != nil {
		if s, ok := n.Widget().(guttersOwner); ok {
			return s.ContainerGutters()
		}
	}

	return nil
}

func nodeLabel(n *rasm.Base) string {
	title := ""
	if l, ok := n.Widget().(interface{ LabelValue() string }); ok {
		title = l.LabelValue()
	}

	if title == "" && (n.Meta.A11yRole == a11y.RoleLabel || n.Meta.A11yRole == a11y.RoleButton) {
		if c, ok := n.Widget().(interface{ DisplayText() string }); ok {
			title = c.DisplayText()
		}
	}

	return title
}

func caption(n *rasm.Base) string {
	title := nodeLabel(n)
	if title == "" {
		return name(n)
	}

	return fmt.Sprintf("%s   %.52q", name(n), title)
}
