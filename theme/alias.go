// SPDX-License-Identifier: GPL-3.0-or-later

package theme

// FindAlias returns caller-owned targets for an exact alias name.
func FindAlias(key string) []string {
	switch key {
	case "background":
		return []string{"region.background"}
	case "foreground":
		return foregroundTargets()
	case "border":
		return borderTargets()
	case "primary.background":
		return primaryBackgroundTargets()
	case "primary.foreground":
		return primaryForegroundTargets()
	case "secondary.background":
		return secondaryBackgroundTargets()
	case "secondary.foreground":
		return secondaryForegroundTargets()
	case "accent.background":
		return []string{
			"menu_item.background.selected",
			"dropdown.background.selected",
			"list_item.background.selected",
		}
	case "accent.foreground":
		return []string{"menu_item.text.selected", "dropdown.text.selected", "list_item.text.selected"}
	case "popover.background":
		return []string{"popup.background", "tooltip.background"}
	case "popover.foreground":
		return []string{"popup.text", "tooltip.text"}
	case "input.border":
		return []string{"text_field.border"}
	case "muted.background":
		return []string{"panel.sub_background"}
	case "tab.background":
		return []string{"tab.background"}
	case "tab.foreground":
		return []string{"tab.text"}
	case "tab.active.background":
		return []string{"tab.background.selected"}
	case "tab.active.foreground":
		return []string{"tab.text.selected"}
	case "scrollbar.background":
		return []string{"scrollbar.background"}
	case "scrollbar.thumb.background":
		return []string{"scrollbar.fill"}
	}

	return nil
}

func foregroundTargets() []string {
	return []string{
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
	}
}

func borderTargets() []string {
	return []string{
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
	}
}

func primaryBackgroundTargets() []string {
	return []string{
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
	}
}

func primaryForegroundTargets() []string {
	return []string{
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
	}
}

func secondaryBackgroundTargets() []string {
	return []string{
		"button.background",
		"tool_button.background",
		"toggle_button.background",
		"radio_button.background",
		"checkbox.background",
		"number_field.background",
		"slider.background",
	}
}

func secondaryForegroundTargets() []string {
	return []string{
		"button.text",
		"tool_button.text",
		"toggle_button.text",
		"radio_button.text",
		"checkbox.text",
		"number_field.text",
		"slider.text",
	}
}
