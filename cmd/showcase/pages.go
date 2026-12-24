// SPDX-License-Identifier: GPL-3.0-or-later

// The showcase pages: one tab per component family, with variants.

package main

import (
	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/icons"
	"github.com/emad-elsaid/rasm/widgets/checkbox"
	"github.com/emad-elsaid/rasm/widgets/column"
	"github.com/emad-elsaid/rasm/widgets/decorator"
	"github.com/emad-elsaid/rasm/widgets/flex"
	"github.com/emad-elsaid/rasm/widgets/grid"
	"github.com/emad-elsaid/rasm/widgets/label"
	"github.com/emad-elsaid/rasm/widgets/panel"
	"github.com/emad-elsaid/rasm/widgets/row"
	"github.com/emad-elsaid/rasm/widgets/scroll"
	"github.com/emad-elsaid/rasm/widgets/toggle"
)

func page(intro string, content ...rasm.Widget) rasm.Widget {
	col := column.New(column.Opt{Spacing: new(10)},
		label.New(intro, label.Opt{Muted: true}))
	for _, c := range content {
		col.Add(c)
	}

	return scroll.New(col, scroll.Opt{
		Rows: new(30.0),
	})
}

func section(title, blurb string, content ...rasm.Widget) rasm.Widget {
	body := make([]rasm.Widget, 0, len(content)+1)
	if blurb != "" {
		body = append(body, label.New(blurb, label.Opt{Muted: true}))
	}

	body = append(body, content...)

	return panel.New(title, panel.Opt{}, body...)
}

func fixedRow(children ...rasm.Widget) rasm.Widget {
	group := row.New(row.Opt{Spacing: new(8)}, children...)
	for _, c := range children {
		if c != nil && c.BaseWidget().Type() != "separator" {
			group.SetItem(c, flex.Item{})
		}
	}

	return group
}

func drow(children ...rasm.Widget) rasm.Widget {
	return row.New(row.Opt{Spacing: new(8)}, children...)
}

func featureChips() rasm.Widget {
	traits := []string{
		"Typed events", "Typed properties", "Per-context theme", "X11 window",
		"Retained tree", "Layout weights", "Collapsible panels", "Scroll views",
		"Split panes", "Node editor", "Color ramp", "Curve mapping",
		"Data views", "Menus & pies", "Popovers", "Tooltips",
		"Accessibility", "Animation", "Custom nodes", "Display-list canvas",
	}

	cells := make([]rasm.Widget, 0, len(traits))
	for _, t := range traits {
		cells = append(cells, label.New(t, label.Opt{
			Icon:  icons.Checkmark(),
			Muted: true,
		}))
	}

	chips := section("What the demo exercises", "Twenty of the capabilities that show up across the tabs.",
		grid.New(grid.Opt{Spacing: new(4), Columns: new(4)}, cells...))

	return chips
}

func booleanInputs() rasm.Widget {
	return section("Booleans", "Checkbox, Toggle and Decorator share CheckOpts; Toggle can carry an on/off icon.",
		fixedRow(
			checkbox.New("Checkbox", true, checkbox.Opt{}),
			checkbox.New("Off", false, checkbox.Opt{}),
			checkbox.New("Disabled", true, checkbox.Opt{Disabled: true}),
		),
		fixedRow(
			toggle.New("Toggle", true, toggle.Opt{}),
			toggle.New("Icon", false, toggle.Opt{Icon: icons.Locked(), IconOn: icons.Unlocked()}),
			toggle.New("Flat", true, toggle.Opt{Flat: true}),
			decorator.New(true, decorator.Opt{}),
			decorator.New(false, decorator.Opt{}),
		),
	)
}
