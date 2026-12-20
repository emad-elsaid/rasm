// SPDX-License-Identifier: GPL-3.0-or-later

package inspector

import (
	"fmt"
	"strings"

	"github.com/emad-elsaid/bui-go/kit"
	"github.com/emad-elsaid/bui-go/kit/a11y"
	"github.com/emad-elsaid/bui-go/kit/widgets/checkbox"
	"github.com/emad-elsaid/bui-go/kit/widgets/column"
	"github.com/emad-elsaid/bui-go/kit/widgets/label"
	"github.com/emad-elsaid/bui-go/kit/widgets/list"
	"github.com/emad-elsaid/bui-go/kit/widgets/row"
	"github.com/emad-elsaid/bui-go/kit/widgets/text"
)

type accessibility struct {
	rows            *list.List
	summary, detail *label.Label
	filter          string
	issues          bool
	entries         []kit.A11yNode
}

func (i *Inspector) accessibilityPage() kit.Widget {
	a := &i.accessibility
	a.summary = label.New("", label.Opt{Bold: true})
	a.detail = label.New("Select a row to inspect its accessible state", label.Opt{})
	a.rows = list.New(nil, -1, list.Opt{Rows: 5, Fill: true, OnChange: i.describeAccessible})
	a.rows.NoRename = true
	a.rows.NoUndo = true
	filter := text.New(
		"",
		"",
		text.Opt{Live: true, Placeholder: "Filter by role or accessible name", OnChange: func(s string) {
			a.filter = strings.ToLower(s)
			i.updateAccessibility()
		}},
	)

	return column.New(column.Opt{Padding: 8, Spacing: new(8)},
		row.New(
			row.Opt{},
			filter,
			checkbox.New(
				"Missing names",
				false,
				checkbox.Opt{Fixed: true, OnChange: func(on bool) {
					a.issues = on
					i.updateAccessibility()
				}},
			),
			action("Copy tree", func() { i.copyText(strings.Join(a.rows.Items, "\n")) }),
		),
		a.summary, a.rows, a.detail)
}

func (i *Inspector) updateAccessibility() {
	a := &i.accessibility
	nodes, focus := a11y.Tree(i.ctx, "Application")
	depth := make([]int, len(nodes))
	var lines []string
	var selected uint64
	if j := int(a.rows.Value); j >= 0 && j < len(a.entries) {
		selected = a.entries[j].ID
	}
	index := -1
	clear(a.entries)
	a.entries = a.entries[:0]
	missing := 0

	for j, n := range nodes {
		if n.Parent >= 0 && int(n.Parent) < j {
			depth[j] = depth[n.Parent] + 1
		}
		desc := role(n.Role) + "    " + n.Name
		if n.Name == "" && n.Flags&(kit.A11yFocusable|kit.A11yClickable|kit.A11yEditable) != 0 {
			missing++
			desc += "    ⚠ Missing name"
		} else if a.issues {
			continue
		}
		if a.filter != "" && !strings.Contains(strings.ToLower(desc), a.filter) {
			continue
		}
		if n.ID == focus && focus != 0 {
			desc += "    [focused]"
		}
		if n.Flags&kit.A11yDisabled != 0 {
			desc += "    [disabled]"
		}
		lines = append(lines, strings.Repeat("   ", min(depth[j], 32))+desc)
		if n.ID == selected {
			index = len(a.entries)
		}
		n.Widget = nil
		a.entries = append(a.entries, n)
	}
	setLabel(
		a.summary,
		fmt.Sprintf(
			"Accessibility tree    %d of %d nodes    ·    %d interactive nodes without a name",
			len(lines),
			len(nodes),
			missing,
		),
	)
	setSelection(a.rows, lines, index)
	i.describeAccessible(int(a.rows.Value))
}

func (i *Inspector) describeAccessible(index int) {
	a := &i.accessibility
	if index < 0 || index >= len(a.entries) {
		setLabel(a.detail, "Select a row to inspect its accessible state")

		return
	}
	n := a.entries[index]
	setLabel(
		a.detail,
		fmt.Sprintf(
			"%s    ID %d    %.0f × %.0f    Focusable: %t    Editable: %t    Checked: %t    Selected: %t",
			role(
				n.Role,
			),
			n.ID,
			n.W,
			n.H,
			n.Flags&kit.A11yFocusable != 0,
			n.Flags&kit.A11yEditable != 0,
			n.Flags&kit.A11yChecked != 0,
			n.Flags&kit.A11ySelected != 0,
		),
	)
}

func role(id uint16) string {
	names := [kit.RoleCount]string{
		"generic",
		"window",
		"document",
		"group",
		"pane",
		"label",
		"paragraph",
		"heading",
		"link",
		"button",
		"checkbox",
		"radio",
		"switch",
		"text input",
		"multiline input",
		"search input",
		"password",
		"spin button",
		"slider",
		"combo box",
		"list box",
		"option",
		"list",
		"list item",
		"tree",
		"tree item",
		"table",
		"row",
		"cell",
		"column header",
		"row header",
		"menu",
		"menu bar",
		"menu item",
		"menu checkbox",
		"menu radio",
		"tab list",
		"tab",
		"tab panel",
		"progress",
		"meter",
		"image",
		"color well",
		"scroll bar",
		"scroll view",
		"toolbar",
		"dialog",
		"alert dialog",
		"alert",
		"status",
		"log",
		"navigation",
		"main",
		"banner",
		"content info",
		"complementary",
		"region",
		"form",
		"search",
		"article",
		"figure",
		"details",
		"summary",
		"canvas",
		"video",
		"radio group",
		"tooltip",
		"code",
		"quote",
		"caption",
		"legend",
		"term",
		"definition",
		"description list",
		"time",
	}
	if int(id) >= len(names) {
		return "unknown"
	}

	return names[id]
}
