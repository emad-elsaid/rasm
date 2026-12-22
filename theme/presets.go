// SPDX-License-Identifier: GPL-3.0-or-later

package theme

// shared: preset values are built once and copied into each caller's palette.
var presets = [...]Theme{darkPreset(), lightPreset()}

// DarkTheme returns a private copy of the dark preset.
func DarkTheme() Theme {
	return presets[0]
}

// LightTheme returns a private copy of the light preset.
func LightTheme() Theme {
	return presets[1]
}

func darkPreset() Theme {
	t := Theme{
		Motion:              DefaultMotion(),
		RegionBg:            [4]uint8{48, 48, 48, 255},
		HeaderBg:            [4]uint8{24, 24, 24, 255},
		TabsBg:              [4]uint8{24, 24, 24, 255},
		PanelHeader:         [4]uint8{61, 61, 61, 255},
		PanelBack:           [4]uint8{61, 61, 61, 255},
		PanelSubBack:        [4]uint8{0, 0, 0, 31},
		PanelOutline:        [4]uint8{255, 255, 255, 17},
		Text:                [4]uint8{230, 230, 230, 255},
		TextHi:              [4]uint8{255, 255, 255, 255},
		Emboss:              [4]uint8{0, 0, 0, 38},
		Cursor:              [4]uint8{113, 168, 255, 255},
		Selection:           [4]uint8{71, 114, 179, 128},
		MenuShadowFac:       0.2,
		MenuShadowWidth:     6,
		PanelRoundness:      0.4,
		FileBack:            [4]uint8{40, 40, 40, 255},
		FileText:            [4]uint8{230, 230, 230, 255},
		FileHeader:          [4]uint8{48, 48, 48, 179},
		FileRowAlternate:    [4]uint8{255, 255, 255, 4},
		NodeBack:            [4]uint8{26, 26, 26, 255},
		NodeGrid:            [4]uint8{48, 48, 48, 255},
		NodeWire:            [4]uint8{26, 26, 26, 255},
		NodeBody:            [4]uint8{48, 48, 48, 255},
		NodeOutline:         [4]uint8{255, 255, 255, 38},
		NodeSelected:        [4]uint8{237, 87, 0, 255},
		NodeActive:          [4]uint8{255, 255, 255, 255},
		AreaHeader:          [4]uint8{48, 48, 48, 255},
		EditorBorder:        [4]uint8{22, 22, 22, 255},
		EditorOutline:       [4]uint8{255, 255, 255, 21},
		EditorOutlineActive: [4]uint8{255, 255, 255, 42},
	}
	darkButtons(&t)
	darkInputs(&t)
	darkMenus(&t)
	darkPanels(&t)
	darkEditors(&t)

	return t
}

func darkButtons(t *Theme) {
	t.Regular = WCol{
		Outline:    [4]uint8{61, 61, 61, 255},
		OutlineSel: [4]uint8{61, 61, 61, 255},
		Inner:      [4]uint8{84, 84, 84, 255},
		InnerSel:   [4]uint8{71, 114, 179, 255},
		Item:       [4]uint8{29, 29, 29, 128},
		Text:       [4]uint8{230, 230, 230, 255},
		TextSel:    [4]uint8{255, 255, 255, 255},
		Shaded:     0,
		Shadetop:   0,
		Shadedown:  0,
		Roundness:  0.2,
	}

	t.Tool = t.Regular
	t.Tool.Item = [4]uint8{255, 255, 255, 255}

	t.Toggle = t.Regular
	t.Toggle.Item = [4]uint8{37, 37, 37, 255}

	t.Radio = t.Regular
	t.Radio.Item = [4]uint8{37, 37, 37, 255}
}

func darkInputs(t *Theme) {
	t.Option = t.Regular
	t.Option.Item = [4]uint8{255, 255, 255, 255}

	t.Textfield = t.Regular
	t.Textfield.Inner = [4]uint8{29, 29, 29, 255}
	t.Textfield.InnerSel = [4]uint8{24, 24, 24, 255}
	t.Textfield.Item = [4]uint8{255, 255, 255, 51}

	t.Num = t.Regular
	t.Num.InnerSel = [4]uint8{34, 34, 34, 255}
	t.Num.Item = [4]uint8{71, 114, 179, 255}

	t.Numslider = t.Regular
	t.Numslider.InnerSel = [4]uint8{34, 34, 34, 255}
	t.Numslider.Item = [4]uint8{71, 114, 179, 255}
}

func darkMenus(t *Theme) {
	t.Menu = t.Regular
	t.Menu.Inner = [4]uint8{40, 40, 40, 255}
	t.Menu.InnerSel = [4]uint8{71, 114, 179, 179}
	t.Menu.Item = [4]uint8{217, 217, 217, 255}

	t.Pulldown = t.Regular
	t.Pulldown.Outline = [4]uint8{61, 61, 61, 0}
	t.Pulldown.OutlineSel = [4]uint8{61, 61, 61, 0}
	t.Pulldown.Inner = [4]uint8{34, 34, 34, 0}
	t.Pulldown.InnerSel = [4]uint8{255, 255, 255, 26}
	t.Pulldown.Item = [4]uint8{255, 255, 255, 143}
	t.Pulldown.Text = [4]uint8{217, 217, 217, 255}

	t.MenuBack = t.Regular
	t.MenuBack.Outline = [4]uint8{36, 36, 36, 255}
	t.MenuBack.OutlineSel = [4]uint8{36, 36, 36, 255}
	t.MenuBack.Inner = [4]uint8{24, 24, 24, 255}
	t.MenuBack.Item = [4]uint8{217, 217, 217, 255}
	t.MenuBack.Text = [4]uint8{153, 153, 153, 255}

	t.MenuItem = t.Regular
	t.MenuItem.Outline = [4]uint8{61, 61, 61, 0}
	t.MenuItem.OutlineSel = [4]uint8{61, 61, 61, 0}
	t.MenuItem.Inner = [4]uint8{24, 24, 24, 0}
	t.MenuItem.Item = [4]uint8{255, 255, 255, 143}
	t.MenuItem.Text = [4]uint8{221, 221, 221, 255}
}

func darkPanels(t *Theme) {
	t.ListItem = t.Regular
	t.ListItem.Outline = [4]uint8{45, 45, 45, 0}
	t.ListItem.OutlineSel = [4]uint8{45, 45, 45, 255}
	t.ListItem.Inner = [4]uint8{255, 255, 255, 0}
	t.ListItem.Item = [4]uint8{255, 255, 255, 51}
	t.ListItem.Text = [4]uint8{204, 204, 204, 255}

	t.Box = t.Regular
	t.Box.Inner = [4]uint8{29, 29, 29, 128}
	t.Box.InnerSel = [4]uint8{84, 84, 84, 255}
	t.Box.Item = [4]uint8{25, 25, 25, 255}

	t.Scroll = t.Regular
	t.Scroll.Inner = [4]uint8{34, 34, 34, 0}
	t.Scroll.InnerSel = [4]uint8{255, 255, 255, 255}
	t.Scroll.Item = [4]uint8{84, 84, 84, 255}
	t.Scroll.Roundness = 0.5

	t.Progress = t.Regular
	t.Progress.Inner = [4]uint8{34, 34, 34, 255}
	t.Progress.Item = [4]uint8{71, 114, 179, 255}
}

func darkEditors(t *Theme) {
	t.Tooltip = t.Regular
	t.Tooltip.Outline = [4]uint8{36, 36, 36, 255}
	t.Tooltip.OutlineSel = [4]uint8{36, 36, 36, 255}
	t.Tooltip.Inner = [4]uint8{29, 29, 29, 255}
	t.Tooltip.Item = [4]uint8{217, 217, 217, 255}
	t.Tooltip.Text = [4]uint8{217, 217, 217, 255}

	t.Tab = t.Regular
	t.Tab.Outline = [4]uint8{29, 29, 29, 255}
	t.Tab.OutlineSel = [4]uint8{29, 29, 29, 255}
	t.Tab.Inner = [4]uint8{29, 29, 29, 255}
	t.Tab.InnerSel = [4]uint8{48, 48, 48, 255}
	t.Tab.Item = [4]uint8{29, 29, 29, 255}
	t.Tab.Text = [4]uint8{152, 152, 152, 255}

	t.PieMenu = t.Regular
	t.PieMenu.Outline = [4]uint8{36, 36, 36, 255}
	t.PieMenu.OutlineSel = [4]uint8{36, 36, 36, 255}
	t.PieMenu.Inner = [4]uint8{24, 24, 24, 255}
	t.PieMenu.Item = [4]uint8{84, 84, 84, 255}
	t.PieMenu.Text = [4]uint8{217, 217, 217, 255}

	t.Curve = t.Regular
	t.Curve.Outline = [4]uint8{114, 114, 114, 255}
	t.Curve.OutlineSel = [4]uint8{154, 154, 154, 255}
	t.Curve.InnerSel = [4]uint8{0, 0, 0, 255}
	t.Curve.Item = [4]uint8{0, 0, 0, 89}
	t.Curve.Text = [4]uint8{8, 8, 8, 0}
	t.Curve.TextSel = [4]uint8{201, 201, 201, 0}
}

func lightPreset() Theme {
	t := Theme{
		Motion:              DefaultMotion(),
		RegionBg:            [4]uint8{179, 179, 179, 255},
		HeaderBg:            [4]uint8{153, 153, 153, 255},
		TabsBg:              [4]uint8{179, 179, 179, 255},
		PanelHeader:         [4]uint8{204, 204, 204, 255},
		PanelBack:           [4]uint8{204, 204, 204, 255},
		PanelSubBack:        [4]uint8{0, 0, 0, 31},
		PanelOutline:        [4]uint8{255, 255, 255, 34},
		Text:                [4]uint8{0, 0, 0, 255},
		TextHi:              [4]uint8{255, 255, 255, 255},
		Emboss:              [4]uint8{0, 0, 0, 38},
		Cursor:              [4]uint8{51, 153, 230, 255},
		Selection:           [4]uint8{102, 140, 204, 128},
		NoTextShadow:        true,
		IconBorder:          142,
		MenuShadowFac:       0.3,
		MenuShadowWidth:     4,
		PanelRoundness:      0.4,
		FileBack:            [4]uint8{153, 153, 153, 255},
		FileText:            [4]uint8{0, 0, 0, 255},
		FileHeader:          [4]uint8{173, 173, 173, 255},
		FileRowAlternate:    [4]uint8{255, 255, 255, 15},
		NodeBack:            [4]uint8{29, 29, 29, 255},
		NodeGrid:            [4]uint8{40, 40, 40, 255},
		NodeWire:            [4]uint8{26, 26, 26, 255},
		NodeBody:            [4]uint8{102, 102, 102, 255},
		NodeOutline:         [4]uint8{0, 0, 0, 38},
		NodeSelected:        [4]uint8{237, 87, 0, 255},
		NodeActive:          [4]uint8{255, 255, 255, 255},
		AreaHeader:          [4]uint8{179, 179, 179, 255},
		EditorBorder:        [4]uint8{153, 153, 153, 255},
		EditorOutline:       [4]uint8{179, 179, 179, 255},
		EditorOutlineActive: [4]uint8{204, 204, 204, 255},
	}
	lightButtons(&t)
	lightInputs(&t)
	lightMenus(&t)
	lightPanels(&t)
	lightEditors(&t)

	return t
}

func lightButtons(t *Theme) {
	t.Regular = WCol{
		Outline:    [4]uint8{77, 77, 77, 255},
		OutlineSel: [4]uint8{61, 61, 61, 255},
		Inner:      [4]uint8{219, 219, 219, 255},
		InnerSel:   [4]uint8{102, 140, 204, 255},
		Item:       [4]uint8{25, 25, 25, 255},
		Text:       [4]uint8{26, 26, 26, 255},
		TextSel:    [4]uint8{255, 255, 255, 255},
		Shaded:     0,
		Shadetop:   0,
		Shadedown:  -5,
		Roundness:  0.2,
	}

	t.Tool = t.Regular
	t.Tool.InnerSel = [4]uint8{86, 128, 194, 255}
	t.Tool.Text = [4]uint8{0, 0, 0, 255}

	t.Toggle = t.Regular
	t.Toggle.InnerSel = [4]uint8{86, 128, 194, 255}
	t.Toggle.Text = [4]uint8{0, 0, 0, 255}
	t.Toggle.Shadedown = 0

	t.Radio = t.Regular
	t.Radio.Inner = [4]uint8{59, 59, 59, 255}
	t.Radio.InnerSel = [4]uint8{86, 128, 194, 230}
	t.Radio.Item = [4]uint8{255, 255, 255, 255}
	t.Radio.Text = [4]uint8{217, 217, 217, 255}
	t.Radio.Shadetop = 5
}

func lightInputs(t *Theme) {
	t.Option = t.Regular
	t.Option.Inner = [4]uint8{60, 60, 60, 255}
	t.Option.InnerSel = [4]uint8{86, 128, 194, 255}
	t.Option.Item = [4]uint8{255, 255, 255, 255}
	t.Option.TextSel = [4]uint8{0, 0, 0, 255}
	t.Option.Shaded = 1
	t.Option.Shadetop = -5
	t.Option.Shadedown = 0

	t.Textfield = t.Regular
	t.Textfield.Inner = [4]uint8{40, 40, 40, 255}
	t.Textfield.InnerSel = [4]uint8{51, 51, 51, 255}
	t.Textfield.Item = [4]uint8{255, 255, 255, 51}
	t.Textfield.Text = [4]uint8{221, 221, 221, 255}
	t.Textfield.Shaded = 1
	t.Textfield.Shadetop = -8
	t.Textfield.Shadedown = 0

	t.Num = t.Regular
	t.Num.Inner = [4]uint8{211, 211, 211, 255}
	t.Num.InnerSel = [4]uint8{86, 128, 194, 255}
	t.Num.Item = [4]uint8{128, 177, 255, 255}
	t.Num.Shaded = 1
	t.Num.Shadetop = 3
	t.Num.Shadedown = 0

	t.Numslider = t.Regular
	t.Numslider.Inner = [4]uint8{153, 153, 153, 255}
	t.Numslider.InnerSel = [4]uint8{176, 176, 176, 255}
	t.Numslider.Item = [4]uint8{230, 230, 230, 255}
	t.Numslider.TextSel = [4]uint8{0, 0, 0, 255}
	t.Numslider.Shaded = 1
	t.Numslider.Shadetop = -3
	t.Numslider.Shadedown = 0
}

func lightMenus(t *Theme) {
	t.Menu = t.Regular
	t.Menu.Outline = [4]uint8{61, 61, 61, 255}
	t.Menu.Inner = [4]uint8{59, 59, 59, 255}
	t.Menu.InnerSel = [4]uint8{118, 118, 118, 255}
	t.Menu.Item = [4]uint8{128, 128, 128, 255}
	t.Menu.Text = [4]uint8{217, 217, 217, 255}
	t.Menu.Shadetop = 10
	t.Menu.Shadedown = -10

	t.Pulldown = t.Regular
	t.Pulldown.OutlineSel = [4]uint8{61, 61, 61, 0}
	t.Pulldown.Inner = [4]uint8{179, 179, 179, 204}
	t.Pulldown.InnerSel = [4]uint8{86, 128, 194, 230}
	t.Pulldown.Item = [4]uint8{114, 114, 114, 255}
	t.Pulldown.Shadetop = 25
	t.Pulldown.Shadedown = -20

	t.MenuBack = t.Regular
	t.MenuBack.Outline = [4]uint8{166, 166, 166, 255}
	t.MenuBack.OutlineSel = [4]uint8{36, 36, 36, 255}
	t.MenuBack.Inner = [4]uint8{192, 192, 192, 255}
	t.MenuBack.InnerSel = [4]uint8{205, 205, 205, 255}
	t.MenuBack.Item = [4]uint8{114, 114, 114, 255}
	t.MenuBack.Text = [4]uint8{77, 77, 77, 255}
	t.MenuBack.TextSel = [4]uint8{26, 26, 26, 255}

	t.MenuBack.Shadetop = 25
	t.MenuBack.Shadedown = -20

	t.MenuItem = t.Regular
	t.MenuItem.Outline = [4]uint8{0, 0, 0, 0}
	t.MenuItem.OutlineSel = [4]uint8{61, 61, 61, 0}
	t.MenuItem.Inner = [4]uint8{0, 0, 0, 0}
	t.MenuItem.InnerSel = [4]uint8{86, 128, 194, 230}
	t.MenuItem.Item = [4]uint8{255, 255, 255, 143}
	t.MenuItem.Shadetop = 38
	t.MenuItem.Shadedown = 0
}

func lightPanels(t *Theme) {
	t.ListItem = t.Regular
	t.ListItem.Outline = [4]uint8{230, 230, 230, 0}
	t.ListItem.OutlineSel = [4]uint8{45, 45, 45, 255}
	t.ListItem.Inner = [4]uint8{26, 26, 26, 0}
	t.ListItem.Item = [4]uint8{255, 255, 255, 51}
	t.ListItem.Shadedown = 0

	t.Box = t.Regular
	t.Box.Inner = [4]uint8{128, 128, 128, 128}
	t.Box.InnerSel = [4]uint8{86, 128, 194, 255}
	t.Box.Text = [4]uint8{51, 51, 51, 255}
	t.Box.Shadedown = 0

	t.Scroll = t.Regular
	t.Scroll.Outline = [4]uint8{153, 153, 153, 255}
	t.Scroll.Inner = [4]uint8{80, 80, 80, 0}
	t.Scroll.InnerSel = [4]uint8{100, 100, 100, 179}
	t.Scroll.Item = [4]uint8{48, 48, 48, 255}
	t.Scroll.Text = [4]uint8{0, 0, 0, 255}
	t.Scroll.Shadetop = 5
	t.Scroll.Roundness = 0.5

	t.Progress = t.Regular
	t.Progress.Outline = [4]uint8{179, 179, 179, 255}
	t.Progress.Inner = [4]uint8{204, 204, 204, 255}
	t.Progress.InnerSel = [4]uint8{100, 100, 100, 180}
	t.Progress.Item = [4]uint8{80, 148, 255, 255}
	t.Progress.Text = [4]uint8{0, 0, 0, 255}
	t.Progress.Shadedown = 0
}

func lightEditors(t *Theme) {
	t.Tooltip = t.Regular
	t.Tooltip.Outline = [4]uint8{25, 25, 26, 255}
	t.Tooltip.OutlineSel = [4]uint8{36, 36, 36, 255}
	t.Tooltip.Inner = [4]uint8{25, 25, 26, 239}
	t.Tooltip.InnerSel = [4]uint8{25, 25, 26, 239}
	t.Tooltip.Item = [4]uint8{25, 25, 26, 239}
	t.Tooltip.Text = [4]uint8{230, 230, 230, 255}
	t.Tooltip.Shadetop = 25
	t.Tooltip.Shadedown = -20

	t.Tab = t.Regular
	t.Tab.Outline = [4]uint8{51, 51, 51, 0}
	t.Tab.OutlineSel = [4]uint8{29, 29, 29, 255}
	t.Tab.Inner = [4]uint8{128, 128, 128, 204}
	t.Tab.InnerSel = [4]uint8{179, 179, 179, 255}
	t.Tab.Item = [4]uint8{40, 41, 45, 255}
	t.Tab.TextSel = [4]uint8{0, 0, 0, 255}
	t.Tab.Shadedown = 0

	t.PieMenu = t.Regular
	t.PieMenu.Outline = [4]uint8{51, 51, 51, 255}
	t.PieMenu.OutlineSel = [4]uint8{36, 36, 36, 255}
	t.PieMenu.Inner = [4]uint8{33, 33, 33, 239}
	t.PieMenu.InnerSel = [4]uint8{86, 128, 194, 230}
	t.PieMenu.Item = [4]uint8{88, 88, 88, 255}
	t.PieMenu.Text = [4]uint8{217, 217, 217, 255}
	t.PieMenu.Shadetop = 10
	t.PieMenu.Shadedown = -10

	t.Curve = t.Regular
	t.Curve.Outline = [4]uint8{114, 114, 114, 255}
	t.Curve.OutlineSel = [4]uint8{154, 154, 154, 255}
	t.Curve.Inner = [4]uint8{84, 84, 84, 255}
	t.Curve.InnerSel = [4]uint8{0, 0, 0, 255}
	t.Curve.Item = [4]uint8{0, 0, 0, 89}
	t.Curve.Text = [4]uint8{8, 8, 8, 0}
	t.Curve.TextSel = [4]uint8{201, 201, 201, 0}
	t.Curve.Shadedown = 0
}
