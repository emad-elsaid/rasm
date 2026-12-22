// SPDX-License-Identifier: GPL-3.0-or-later

package inspector

import (
	"fmt"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/widgets/label"
	"github.com/emad-elsaid/rasm/widgets/list"
)

type accessibility struct {
	rows            *list.List
	summary, detail *label.Label
	filter          string
	issues          bool
	entries         []rasm.A11yNode
}

func (a *accessibility) updateSummary(shown, total, missing int) {
	setLabel(
		a.summary,
		fmt.Sprintf(
			"Accessibility tree    %d of %d nodes    ·    %d interactive nodes without a name",
			shown,
			total,
			missing,
		),
	)
}

func role(id uint16) string {
	names := [rasm.RoleCount]string{
		"generic", "window", "document", "group", "pane",
		"label", "paragraph", "heading", "link",
		"button", "checkbox", "radio", "switch",
		"text input", "multiline input", "search input", "password", "spin button",
		"slider", "combo box", "list box", "option",
		"list", "list item", "tree", "tree item",
		"table", "row", "cell", "column header", "row header",
		"menu", "menu bar", "menu item", "menu checkbox", "menu radio",
		"tab list", "tab", "tab panel",
		"progress", "meter", "image", "color well",
		"scroll bar", "scroll view", "toolbar",
		"dialog", "alert dialog", "alert", "status", "log",
		"navigation", "main", "banner", "content info", "complementary", "region",
		"form", "search", "article", "figure",
		"details", "summary", "canvas", "video",
		"radio group", "tooltip", "code", "quote",
		"caption", "legend", "term", "definition", "description list",
		"time",
	}
	if int(id) >= len(names) {
		return "unknown"
	}

	return names[id]
}
