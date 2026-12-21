// SPDX-License-Identifier: GPL-3.0-or-later

package theme

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestFindAlias(t *testing.T) {
	expected := []themeAlias{
		{name: "background", targets: []string{"region.background"}},
		{
			name: "foreground",
			targets: []string{
				"text",
				"button.text",
				"tool_button.text",
				"toggle_button.text",
				"radio_button.text",
				"checkbox.text",
				"number_field.text",
				"slider.text",
				"text_field.text",
				"menu.text",
				"dropdown.text",
				"menu_item.text",
				"list_item.text",
				"box.text",
				"progress_bar.text",
				"tab.text",
			},
		},
		{
			name: "border",
			targets: []string{
				"box.border",
				"button.border",
				"checkbox.border",
				"dropdown.border",
				"list_item.border",
				"menu.border",
				"menu_item.border",
				"number_field.border",
				"pie_menu.border",
				"popup.border",
				"progress_bar.border",
				"radio_button.border",
				"scrollbar.border",
				"slider.border",
				"tab.border",
				"text_field.border",
				"toggle_button.border",
				"tool_button.border",
				"tooltip.border",
				"panel.border",
			},
		},
		{
			name: "primary.background",
			targets: []string{
				"box.background.selected",
				"button.background.selected",
				"checkbox.background.selected",
				"dropdown.background.selected",
				"list_item.background.selected",
				"menu.background.selected",
				"menu_item.background.selected",
				"number_field.background.selected",
				"pie_menu.background.selected",
				"popup.background.selected",
				"progress_bar.background.selected",
				"radio_button.background.selected",
				"scrollbar.background.selected",
				"slider.background.selected",
				"tab.background.selected",
				"text_field.background.selected",
				"toggle_button.background.selected",
				"tool_button.background.selected",
				"tooltip.background.selected",
				"number_field.fill",
				"slider.fill",
				"progress_bar.fill",
			},
		},
		{
			name: "primary.foreground",
			targets: []string{
				"box.text.selected",
				"button.text.selected",
				"checkbox.text.selected",
				"dropdown.text.selected",
				"list_item.text.selected",
				"menu.text.selected",
				"menu_item.text.selected",
				"number_field.text.selected",
				"pie_menu.text.selected",
				"popup.text.selected",
				"progress_bar.text.selected",
				"radio_button.text.selected",
				"scrollbar.text.selected",
				"slider.text.selected",
				"tab.text.selected",
				"text_field.text.selected",
				"toggle_button.text.selected",
				"tool_button.text.selected",
				"tooltip.text.selected",
			},
		},
		{
			name: "secondary.background",
			targets: []string{
				"button.background",
				"tool_button.background",
				"toggle_button.background",
				"radio_button.background",
				"checkbox.background",
				"number_field.background",
				"slider.background",
			},
		},
		{
			name: "secondary.foreground",
			targets: []string{
				"button.text",
				"tool_button.text",
				"toggle_button.text",
				"radio_button.text",
				"checkbox.text",
				"number_field.text",
				"slider.text",
			},
		},
		{
			name: "accent.background",
			targets: []string{
				"menu_item.background.selected",
				"dropdown.background.selected",
				"list_item.background.selected",
			},
		},
		{
			name:    "accent.foreground",
			targets: []string{"menu_item.text.selected", "dropdown.text.selected", "list_item.text.selected"},
		},
		{name: "popover.background", targets: []string{"popup.background", "tooltip.background"}},
		{name: "popover.foreground", targets: []string{"popup.text", "tooltip.text"}},
		{name: "input.border", targets: []string{"text_field.border"}},
		{name: "muted.background", targets: []string{"panel.sub_background"}},
		{name: "tab.background", targets: []string{"tab.background"}},
		{name: "tab.foreground", targets: []string{"tab.text"}},
		{name: "tab.active.background", targets: []string{"tab.background.selected"}},
		{name: "tab.active.foreground", targets: []string{"tab.text.selected"}},
		{name: "scrollbar.background", targets: []string{"scrollbar.background"}},
		{name: "scrollbar.thumb.background", targets: []string{"scrollbar.fill"}},
	}

	require.Len(t, themeAliases, 19)
	require.Len(t, expected, 19)

	seen := make(map[string]bool)

	for _, tt := range expected {
		t.Run(tt.name, func(t *testing.T) {
			require.False(t, seen[tt.name])

			seen[tt.name] = true

			got := FindAlias(tt.name)
			require.Equal(t, tt.targets, got)
			require.Nil(t, FindAlias(strings.ToUpper(tt.name)))

			got[0] = "modified"

			require.Equal(t, tt.targets, FindAlias(tt.name))
		})
	}

	require.Nil(t, FindAlias(""))
	require.Nil(t, FindAlias("unknown"))
	require.Nil(t, FindAlias(" background"))
}
