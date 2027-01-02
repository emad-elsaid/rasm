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
	"github.com/emad-elsaid/rasm/widgets/image"
	"github.com/emad-elsaid/rasm/widgets/panel"
	"github.com/emad-elsaid/rasm/widgets/row"
	"github.com/emad-elsaid/rasm/widgets/scroll"
	"github.com/emad-elsaid/rasm/widgets/text"
	"github.com/emad-elsaid/rasm/widgets/toggle"
)

func page(intro string, content ...rasm.Widget) rasm.Widget {
	col := rasm.Init(
		&column.Column{Spacing: 10, Content: []rasm.Widget{rasm.Init(&text.Text{String: intro, Muted: true})}},
	)
	col.SetItem(col.Child(0), flex.Item{Margin: flex.Insets{Top: 8}})

	for _, c := range content {
		col.Add(c)
	}

	return rasm.Init(&scroll.Scroll{Content: col})
}

func section(title, blurb string, content ...rasm.Widget) rasm.Widget {
	body := make([]rasm.Widget, 0, len(content)+1)
	if blurb != "" {
		body = append(body, rasm.Init(&text.Text{String: blurb, Muted: true}))
	}

	body = append(body, content...)

	return rasm.Init(&panel.Panel{Title: text.Text{String: title}, Content: body})
}

func fixedRow(children ...rasm.Widget) rasm.Widget {
	group := rasm.Init(&row.Row{Spacing: 8, AlignItems: flex.Start, Content: children})
	for _, c := range children {
		if c != nil && c.BaseWidget().Type() != "separator" {
			group.SetItem(c, flex.Item{})
		}
	}

	return group
}

func drow(children ...rasm.Widget) rasm.Widget {
	return rasm.Init(&row.Row{Spacing: 8, Content: children})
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
		cells = append(cells, image.IconLabel(icons.Checkmark(), &text.Text{String: t, Muted: true}))
	}

	chips := section("What the demo exercises", "Twenty of the capabilities that show up across the tabs.",
		rasm.Init(&grid.Grid{Spacing: 4, Columns: 4, Content: cells}))

	return chips
}

func booleanInputs() rasm.Widget {
	return section("Booleans", "Checkbox, Toggle and Decorator share CheckOpts; Toggle can carry an on/off icon.",
		fixedRow(
			rasm.Init(&checkbox.Checkbox{Label: text.Text{String: "Checkbox"}, Value: 1}),
			rasm.Init(&checkbox.Checkbox{Label: text.Text{String: "Off"}}),
			rasm.Init(&checkbox.Checkbox{Label: text.Text{String: "Disabled"}, Value: 1, Disabled: true}),
		),
		fixedRow(
			rasm.Init(&toggle.Toggle{Label: text.Text{String: "Toggle"}, Value: 1}),
			rasm.Init(&toggle.Toggle{Label: text.Text{String: "Icon"}, Icon: icons.Locked(), IconOn: icons.Unlocked()}),
			rasm.Init(&toggle.Toggle{Label: text.Text{String: "Flat"}, Value: 1, Flat: true}),
			rasm.Init(&decorator.Decorator{Value: 1}),
			rasm.Init(&decorator.Decorator{}),
		),
	)
}
