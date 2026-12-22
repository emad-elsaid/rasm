// SPDX-License-Identifier: GPL-3.0-or-later

package inspector

import (
	"fmt"
	"slices"
	"strings"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/icons"
	"github.com/emad-elsaid/rasm/widgets/box"
	"github.com/emad-elsaid/rasm/widgets/breadcrumb"
	"github.com/emad-elsaid/rasm/widgets/button"
	"github.com/emad-elsaid/rasm/widgets/checkbox"
	"github.com/emad-elsaid/rasm/widgets/column"
	"github.com/emad-elsaid/rasm/widgets/label"
	"github.com/emad-elsaid/rasm/widgets/number"
	"github.com/emad-elsaid/rasm/widgets/panel"
	"github.com/emad-elsaid/rasm/widgets/row"
	"github.com/emad-elsaid/rasm/widgets/scroll"
	"github.com/emad-elsaid/rasm/widgets/text"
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
	search                                                          *text.Text
	query                                                           string
	rebuild, filtered                                               bool
	count, info, geometry, natural, state, clip, value, description *label.Label
	path                                                            []string
	trail                                                           *breadcrumb.Breadcrumb
	enabled, fill                                                   *checkbox.Checkbox
	weight, padding, spacing, height                                *number.Number
	undo, redo                                                      []propertyEdit
	pending                                                         propertyEdit
	empty, detailsPane                                              *column.Column
	undoButton                                                      *button.Button
	stackFields                                                     *row.Row
}

func (i *Inspector) elementsPage() rasm.Widget {
	i.tree = tree.New(nil, tree.Opt{Rows: 5, Fill: true, OnChange: func(item *tree.Node) {
		if item != nil {
			n, _ := item.Data.(*rasm.Base)
			i.selectNode(n)
		}
	}})
	i.tree.NoRename = true
	i.search = text.New(
		"",
		"",
		text.Opt{Live: true, Placeholder: "Find by type, label or description    Ctrl+F", OnChange: i.filter},
	)
	i.count = label.New("", label.Opt{Muted: true, Align: rasm.AlignRight})

	left := column.New(
		column.Opt{Padding: 6, Spacing: new(7)},
		row.New(row.Opt{}, label.New("Widget tree", label.Opt{Bold: true, Icon: icons.Outliner()}), i.count),
		row.New(row.Opt{}, i.search, toolButton(icons.X(), "Clear search", func() {
			i.search.SetTextValue("")
			i.filter("")
		}), toolButton(icons.Add(), "Expand all", func() { i.expand(true) }), toolButton(icons.Remove(), "Collapse all", func() { i.expand(false) })),
		i.tree,
	)

	return panes(left, i.properties())
}

func toolButton(icon icons.Icon, desc string, click func()) *button.Button {
	return button.New("", button.Opt{Icon: icon, Desc: desc, Flat: true, Fixed: true, OnClick: click})
}

func (i *Inspector) properties() rasm.Widget {
	i.trail = breadcrumb.New(nil, breadcrumb.Opt{OnNavigate: i.navigate})
	i.info = label.New("", label.Opt{Bold: true})
	i.geometry = label.New("", label.Opt{})
	i.natural = label.New("", label.Opt{})
	i.state = label.New("", label.Opt{})
	i.clip = label.New("", label.Opt{})
	i.value = label.New("", label.Opt{})
	i.description = label.New("", label.Opt{Muted: true})

	i.enabled = checkbox.New("Enabled", false, checkbox.Opt{OnChange: func(on bool) {
		if n := i.current(); n != nil {
			change(i, n, &i.enabled.Base, n.Enabled(), on, n.SetEnabled)
		}
	}})
	i.fill = checkbox.New("Fill height", false, checkbox.Opt{OnChange: func(on bool) {
		if n := i.current(); n != nil {
			change(i, n, &i.fill.Base, n.Fill != 0, on, n.SetFill)
		}
	}})
	i.weight = i.field(
		"Weight",
		false,
		func(n *rasm.Base, v float64) { change(i, n, &i.weight.Base, n.Weight, float32(v), n.SetWeight) },
	)
	i.height = i.field(
		"Height (units)",
		false,
		func(n *rasm.Base, v float64) { change(i, n, &i.height.Base, n.HeightUnits, float32(v), n.SetHeight) },
	)
	i.padding = i.field("Padding (px)", true, func(n *rasm.Base, v float64) {
		if s := stackOf(n); s != nil {
			change(i, n, &i.padding.Base, s.Padding, int(v), s.SetPadding)
		}
	})
	i.spacing = i.field("Gap (px)", true, func(n *rasm.Base, v float64) {
		if s := stackOf(n); s != nil {
			change(i, n, &i.spacing.Base, s.Spacing, int(v), s.SetSpacing)
		}
	})

	for _, s := range []*rasm.Scalar{&i.enabled.Scalar, &i.fill.Scalar, &i.weight.Scalar, &i.height.Scalar, &i.padding.Scalar, &i.spacing.Scalar} {
		s.NoUndo = true
	}

	return i.propertyPane()
}

func (i *Inspector) propertyPane() rasm.Widget {
	i.empty = column.New(
		column.Opt{Padding: 8, Spacing: new(10)},
		label.New("No widget selected", label.Opt{Bold: true}),
		label.New("Select a tree row or pick a widget in the app.", label.Opt{Muted: true}),
		button.New(
			"Pick widget    Ctrl+Shift+C",
			button.Opt{Icon: icons.Eyedropper(), OnClick: func() { i.pick(true) }},
		),
		panel.New("Shortcuts", panel.Opt{},
			shortcut("Find widgets", "Ctrl+F"), shortcut("Cancel picker", "Esc"),
			shortcut("Reset panes", "Double-click divider")),
	)
	i.stackFields = row.New(row.Opt{}, i.padding, i.spacing)
	i.undoButton = button.New("Undo edit", button.Opt{Icon: icons.LoopBack(), Fixed: true, OnClick: i.undoEdit})
	i.detailsPane = column.New(column.Opt{Spacing: new(8)},
		box.New(box.Opt{Padding: 8, Spacing: new(5)},
			row.New(row.Opt{}, i.info, toolButton(icons.TriaUp(), "Select parent", i.parentNode),
				toolButton(icons.Copydown(), "Copy widget path", func() { i.copyText(i.pathText()) }),
				toolButton(icons.X(), "Deselect", func() { i.selectNode(nil) })),
			i.trail, i.description),
		panel.New("Layout", panel.Opt{}, i.geometry, i.natural, i.clip),
		panel.New("State", panel.Opt{}, i.value, i.state),
		panel.New("Live properties", panel.Opt{Icon: icons.Preferences()},
			row.New(row.Opt{}, i.enabled, i.fill), row.New(row.Opt{}, i.weight, i.height), i.stackFields),
		row.New(row.Opt{}, i.undoButton, action("Copy details", func() { i.copyText(i.details()) })))

	content := column.New(column.Opt{Spacing: new(0)}, i.empty, i.detailsPane)

	return column.New(column.Opt{Padding: 6, Spacing: new(7)},
		row.New(
			row.Opt{},
			label.New("Properties", label.Opt{Bold: true, Icon: icons.Properties()}),
			button.New(
				"Inspect focus",
				button.Opt{Fixed: true, Flat: true, OnClick: func() { i.reveal(i.ctx.Focus) }},
			),
		),
		scroll.New(content, scroll.Opt{Fill: true, Rows: new(5.0)}))
}

func shortcut(title, key string) rasm.Widget {
	return row.New(
		row.Opt{},
		label.New(title, label.Opt{Muted: true}),
		label.New(key, label.Opt{Align: rasm.AlignRight}),
	)
}

func (i *Inspector) field(title string, integer bool, apply func(*rasm.Base, float64)) *number.Number {
	var units map[string]float64

	if integer {
		units = map[string]float64{"px": 1}
	}

	return number.New(
		title,
		0,
		number.Opt{Integer: integer, Units: units, Min: new(0.0), Max: new(4096.0), OnChange: func(v float64) {
			if n := i.current(); n != nil {
				apply(n, v)
			}
		}},
	)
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

func (i *Inspector) commitEdit() {
	if len(i.pending.changes) > 0 {
		i.undo = appendBounded(i.undo, i.pending, 50)
		i.redo = nil
	}

	i.pending = propertyEdit{}
}

func (i *Inspector) undoEdit() {
	i.replay(false)
}

func (i *Inspector) replay(redo bool) {
	i.commitEdit()

	from, to := &i.undo, &i.redo
	if redo {
		from, to = to, from
	}

	for len(*from) > 0 {
		j := len(*from) - 1
		edit := (*from)[j]

		*from = slices.Delete(*from, j, j+1)

		if edit.target.Ctx() != i.ctx {
			continue
		}

		for _, change := range edit.changes {
			if redo {
				change.redo()
			} else {
				change.undo()
			}
		}

		*to = append(*to, edit)

		i.updateProperties()

		i.dirty = true
		i.repaint()

		break
	}
}

func (i *Inspector) panelKey(_ rasm.Widget, _ string, key string, mods int) {
	c := i.Panel.Ctx()
	if rasm.ComboMatches("ctrl+shift+c", mods, key) && c.Focus == nil {
		c.KeyTaken()
		i.pick(i.trace.Pick == nil)

		return
	}

	if c.Focus != nil || i.tabs.Current != elementsTab || c.Grab != nil {
		return
	}

	redo := rasm.ComboMatches("ctrl+y", mods, key) || rasm.ComboMatches("ctrl+shift+z", mods, key)
	if redo || rasm.ComboMatches("ctrl+z", mods, key) {
		c.KeyTaken()
		i.replay(redo)
	}
}

func (i *Inspector) current() *rasm.Base {
	if i.Selected != nil && i.Selected.Ctx() == i.ctx {
		return i.Selected
	}

	return nil
}

func (i *Inspector) parentNode() {
	if n := i.current(); n != nil && n.Parent != nil {
		i.reveal(n.Parent)
	}
}

func (i *Inspector) filter(s string) {
	i.query = strings.ToLower(strings.TrimSpace(s))
	i.rebuild = true
	i.syncTree()
}

func (i *Inspector) expand(open bool) {
	for _, item := range i.items {
		item.SetExpanded(open)
	}

	i.tree.Invalidate()
}

func (i *Inspector) syncTree() {
	roots := make([]*rasm.Base, 2, 2+len(i.ctx.Popups))

	roots[0], roots[1] = i.ctx.Header(), i.ctx.Root

	roots = append(roots, i.ctx.Popups...)

	count := 0

	var scan func(*rasm.Base)

	scan = func(n *rasm.Base) {
		if n == nil {
			return
		}

		if count >= len(i.nodes) || i.nodes[count] != n {
			i.rebuild = true
		}

		count++

		if !i.rebuild {
			i.syncItem(n)
		}

		for _, child := range n.Kids {
			scan(child)
		}
	}
	for _, n := range roots {
		scan(n)
	}

	if i.items == nil || count != len(i.nodes) || i.rebuild {
		i.buildTree(roots)
	}
}

func (i *Inspector) syncItem(n *rasm.Base) {
	item := i.items[n]
	prev := i.snapshots[n]
	label := nodeLabel(n)
	filterChanged := i.query != "" && (prev.desc != n.Desc || prev.label != label)

	if item == nil || prev.parent != n.Parent || filterChanged {
		i.rebuild = true

		return
	}

	if icon := nodeIcon(n); item.Icon != icon {
		item.Icon = icon

		i.tree.Invalidate()
	}

	if prev.label == label && prev.name == name(n) {
		return
	}

	prev.label, prev.name = label, name(n)
	i.snapshots[n] = prev

	if title := caption(n); title != item.Label() {
		item.SetLabel(title)
		i.tree.Invalidate()

		i.rebuild = i.query != ""
	}
}

func (i *Inspector) buildTree(roots []*rasm.Base) {
	old, prev := i.items, i.snapshots

	i.items = make(map[*rasm.Base]*tree.Node, len(i.nodes))
	i.snapshots = make(map[*rasm.Base]treeSnapshot, len(i.nodes))
	clear(i.nodes)

	i.nodes = i.nodes[:0]

	rows, matches := i.buildTreeRows(roots, old, prev)
	tree.SetTreeViewRoots(i.tree, rows)
	setLabel(i.count, fmt.Sprintf("%d of %d widgets", matches, len(i.nodes)))
	i.reconcileSelection()

	i.rebuild = false
	i.filtered = i.query != ""
}

func (i *Inspector) buildTreeRows(
	roots []*rasm.Base, old map[*rasm.Base]*tree.Node, prev map[*rasm.Base]treeSnapshot,
) (rows []*tree.Node, matches int) {
	var build func(*rasm.Base) *tree.Node

	build = func(n *rasm.Base) *tree.Node {
		if n == nil {
			return nil
		}

		i.nodes = append(i.nodes, n)

		collapsed := prev[n].collapsed

		if old[n] != nil && !i.filtered {
			collapsed = !old[n].Expanded
		}

		open := i.query != "" || !collapsed
		item := tree.Item(caption(n), tree.NodeOpts{Expanded: &open, Data: n, Icon: nodeIcon(n)})

		i.items[n] = item

		snapshot := treeSnapshot{
			parent:    n.Parent,
			desc:      n.Desc,
			collapsed: collapsed,
			label:     nodeLabel(n),
			name:      name(n),
		}

		for _, child := range n.Kids {
			if k := build(child); k != nil {
				item.Add(k)
			}
		}

		if i.query == "" || strings.Contains(strings.ToLower(name(n)+" "+snapshot.label+" "+n.Desc), i.query) {
			matches++
		} else if item.ChildCount() == 0 {
			snapshot.hidden = true
			i.snapshots[n] = snapshot

			return nil
		}

		i.snapshots[n] = snapshot

		return item
	}

	for _, n := range roots {
		if item := build(n); item != nil {
			rows = append(rows, item)
		}
	}

	return rows, matches
}

func (i *Inspector) reconcileSelection() {
	detached := func(e propertyEdit) bool { return i.items[e.target] == nil }
	if detached(i.pending) {
		i.pending = propertyEdit{}
	}

	i.undo = slices.DeleteFunc(i.undo, detached)
	i.redo = slices.DeleteFunc(i.redo, detached)

	if i.items[i.Selected] == nil || i.snapshots[i.Selected].hidden {
		i.Selected = nil
	}

	tree.Select(i.tree, i.items[i.Selected])
}

func (i *Inspector) selectNode(n *rasm.Base) {
	if n != nil && n.Ctx() != i.ctx {
		n = nil
	}

	if n != nil && i.items[n] == nil {
		i.syncTree()
	}

	i.Selected = n

	item := i.items[n]

	if item != nil {
		for a := item.Parent(); a != nil; a = a.Parent() {
			a.SetExpanded(true)
		}
	}

	tree.Select(i.tree, item)
	i.tree.ScrollIntoView()
	i.updateProperties()
	i.syncHighlight()

	i.dirty = true
}

func (i *Inspector) reveal(n *rasm.Base) {
	if n == nil || n.Ctx() != i.ctx {
		return
	}

	i.search.SetTextValue("")
	i.filter("")
	i.tabs.Select(elementsTab)
	i.selectNode(n)
}

func (i *Inspector) selectionText() string {
	if i.trace.Pick != nil {
		return "Click in the app to select   ·   Esc cancels"
	}

	if n := i.current(); n != nil {
		return fmt.Sprintf("%s    %d × %d", caption(n), n.W, n.H)
	}

	return "No selection"
}

func nodeIcon(n *rasm.Base) icons.Icon {
	switch {
	case !n.Visible():
		return icons.HideOn()
	case len(n.Kids) > 0:
		return icons.Group()
	case n.Meta.A11yRole == rasm.RoleLabel:
		return icons.Text()
	case n.Meta.A11yRole == rasm.RoleCheckbox:
		return icons.Checkmark()
	default:
		return icons.Dot()
	}
}

func (i *Inspector) updateProperties() {
	n := i.current()
	i.empty.SetVisible(n == nil)
	i.detailsPane.SetVisible(n != nil)
	i.undoButton.SetEnabled(len(i.undo) > 0 || len(i.pending.changes) > 0)
	i.description.SetVisible(n != nil && n.Desc != "")

	for _, b := range []*rasm.Base{&i.enabled.Base, &i.fill.Base, &i.weight.Base, &i.height.Base} {
		b.SetEnabled(n != nil)
	}

	s := stackOf(n)
	i.stackFields.SetVisible(s != nil)
	i.padding.SetEnabled(s != nil)
	i.spacing.SetEnabled(s != nil)

	if n == nil {
		i.setPath(nil)

		for _, l := range []*label.Label{i.info, i.geometry, i.natural, i.state, i.value, i.clip, i.description} {
			setLabel(l, "")
		}

		setLabel(i.info, "Select a widget to inspect its properties")
		i.updateFields(&rasm.Base{}, nil)

		return
	}

	i.setPath(n)
	setLabel(i.info, fmt.Sprintf("%T", n.Widget))
	setLabel(i.description, n.Desc)
	setLabel(i.geometry, fmt.Sprintf("Position    %d, %d px     Size    %d × %d px", n.X, n.Y, n.W, n.H))
	setLabel(i.natural, fmt.Sprintf("Natural    %d × %d px     Children    %d", n.NatW, n.NatH, len(n.Kids)))
	setLabel(i.state, i.widgetState(n))

	value := caption(n)
	if v, ok := n.Widget.(interface{ ScalarValue() float64 }); ok {
		value = fmt.Sprintf("Value    %g", v.ScalarValue())
	}

	setLabel(i.value, value)

	if clip, ok := i.clips[n]; ok {
		setLabel(i.clip, fmt.Sprintf("Draw clip    %v", clip))
	} else {
		setLabel(i.clip, "Not drawn in the last frame")
	}

	i.updateFields(n, s)
}

func (i *Inspector) widgetState(n *rasm.Base) string {
	states := []string{"Visible"}
	if i.visibleBounds(n).IsEmpty() {
		states[0] = "Hidden or clipped"
	}

	if !n.Enabled() {
		states = append(states, "Disabled")
	}

	if n == i.ctx.Focus {
		states = append(states, "Focused")
	}

	if n == i.ctx.Hover {
		states = append(states, "Hovered")
	}

	if n == i.ctx.Grab {
		states = append(states, "Grabbed")
	}

	return strings.Join(states, "    ·    ")
}

func (i *Inspector) updateFields(n *rasm.Base, s *rasm.StackLayout) {
	i.enabled.SetValueSilent(rasm.OnOff(n.Enabled()))
	i.fill.SetValueSilent(float64(n.Fill))
	i.weight.SetValueSilent(float64(n.Weight))
	i.height.SetValueSilent(float64(n.HeightUnits))

	if s == nil {
		s = &rasm.StackLayout{}
	}

	i.padding.SetValueSilent(float64(s.Padding))
	i.spacing.SetValueSilent(float64(s.Spacing))
}

func (i *Inspector) details() string {
	return strings.Join(
		[]string{
			i.pathText(),
			i.info.Text,
			i.description.Text,
			i.geometry.Text,
			i.natural.Text,
			i.state.Text,
			i.value.Text,
			i.clip.Text,
		},
		"\n",
	)
}

func stackOf(n *rasm.Base) *rasm.StackLayout {
	if n != nil {
		if s, ok := n.Widget.(interface{ StackState() *rasm.StackLayout }); ok {
			return s.StackState()
		}
	}

	return nil
}

func nodeLabel(n *rasm.Base) string {
	title := ""
	if l, ok := n.Widget.(interface{ LabelValue() string }); ok {
		title = l.LabelValue()
	}

	if title == "" && (n.Meta.A11yRole == rasm.RoleLabel || n.Meta.A11yRole == rasm.RoleButton) {
		if c, ok := n.Widget.(interface{ DisplayText() string }); ok {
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

func (i *Inspector) pathText() string {
	return strings.Join(i.path, " › ")
}

func (i *Inspector) navigate(index int) {
	n := i.current()
	for depth := len(i.path) - 1; depth > index && n != nil; depth-- {
		n = n.Parent
	}

	i.reveal(n)
}

func (i *Inspector) setPath(n *rasm.Base) {
	var parts []string

	for a := range n.Lineage() {
		part := name(a)
		if c := a.Ctx(); c != nil && c.PopupIndex(a) >= 0 {
			parts = append(parts, fmt.Sprintf("Popup[%d] %s", c.PopupIndex(a), part))

			break
		}

		if a.Parent != nil {
			part += fmt.Sprintf("[%d]", slices.Index(a.Parent.Kids, a))
		}

		parts = append(parts, part)
	}

	slices.Reverse(parts)

	if !slices.Equal(parts, i.path) {
		i.path = parts
		i.trail.SetPath(parts)
	}
}

func (i *Inspector) copyText(s string) {
	if c := i.Panel.Ctx(); c != nil {
		c.Host.ClipSet(s)
	}
}
