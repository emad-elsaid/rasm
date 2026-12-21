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

	t.Tool = WCol{
		Outline:    [4]uint8{61, 61, 61, 255},
		OutlineSel: [4]uint8{61, 61, 61, 255},
		Inner:      [4]uint8{84, 84, 84, 255},
		InnerSel:   [4]uint8{71, 114, 179, 255},
		Item:       [4]uint8{255, 255, 255, 255},
		Text:       [4]uint8{230, 230, 230, 255},
		TextSel:    [4]uint8{255, 255, 255, 255},
		Shaded:     0,
		Shadetop:   0,
		Shadedown:  0,
		Roundness:  0.2,
	}

	t.Toggle = WCol{
		Outline:    [4]uint8{61, 61, 61, 255},
		OutlineSel: [4]uint8{61, 61, 61, 255},
		Inner:      [4]uint8{84, 84, 84, 255},
		InnerSel:   [4]uint8{71, 114, 179, 255},
		Item:       [4]uint8{37, 37, 37, 255},
		Text:       [4]uint8{230, 230, 230, 255},
		TextSel:    [4]uint8{255, 255, 255, 255},
		Shaded:     0,
		Shadetop:   0,
		Shadedown:  0,
		Roundness:  0.2,
	}

	t.Radio = WCol{
		Outline:    [4]uint8{61, 61, 61, 255},
		OutlineSel: [4]uint8{61, 61, 61, 255},
		Inner:      [4]uint8{84, 84, 84, 255},
		InnerSel:   [4]uint8{71, 114, 179, 255},
		Item:       [4]uint8{37, 37, 37, 255},
		Text:       [4]uint8{230, 230, 230, 255},
		TextSel:    [4]uint8{255, 255, 255, 255},
		Shaded:     0,
		Shadetop:   0,
		Shadedown:  0,
		Roundness:  0.2,
	}
}

func darkInputs(t *Theme) {
	t.Option = WCol{
		Outline:    [4]uint8{61, 61, 61, 255},
		OutlineSel: [4]uint8{61, 61, 61, 255},
		Inner:      [4]uint8{84, 84, 84, 255},
		InnerSel:   [4]uint8{71, 114, 179, 255},
		Item:       [4]uint8{255, 255, 255, 255},
		Text:       [4]uint8{230, 230, 230, 255},
		TextSel:    [4]uint8{255, 255, 255, 255},
		Shaded:     0,
		Shadetop:   0,
		Shadedown:  0,
		Roundness:  0.2,
	}

	t.Textfield = WCol{
		Outline:    [4]uint8{61, 61, 61, 255},
		OutlineSel: [4]uint8{61, 61, 61, 255},
		Inner:      [4]uint8{29, 29, 29, 255},
		InnerSel:   [4]uint8{24, 24, 24, 255},
		Item:       [4]uint8{255, 255, 255, 51},
		Text:       [4]uint8{230, 230, 230, 255},
		TextSel:    [4]uint8{255, 255, 255, 255},
		Shaded:     0,
		Shadetop:   0,
		Shadedown:  0,
		Roundness:  0.2,
	}

	t.Num = WCol{
		Outline:    [4]uint8{61, 61, 61, 255},
		OutlineSel: [4]uint8{61, 61, 61, 255},
		Inner:      [4]uint8{84, 84, 84, 255},
		InnerSel:   [4]uint8{34, 34, 34, 255},
		Item:       [4]uint8{71, 114, 179, 255},
		Text:       [4]uint8{230, 230, 230, 255},
		TextSel:    [4]uint8{255, 255, 255, 255},
		Shaded:     0,
		Shadetop:   0,
		Shadedown:  0,
		Roundness:  0.2,
	}

	t.Numslider = WCol{
		Outline:    [4]uint8{61, 61, 61, 255},
		OutlineSel: [4]uint8{61, 61, 61, 255},
		Inner:      [4]uint8{84, 84, 84, 255},
		InnerSel:   [4]uint8{34, 34, 34, 255},
		Item:       [4]uint8{71, 114, 179, 255},
		Text:       [4]uint8{230, 230, 230, 255},
		TextSel:    [4]uint8{255, 255, 255, 255},
		Shaded:     0,
		Shadetop:   0,
		Shadedown:  0,
		Roundness:  0.2,
	}
}

func darkMenus(t *Theme) {
	t.Menu = WCol{
		Outline:    [4]uint8{61, 61, 61, 255},
		OutlineSel: [4]uint8{61, 61, 61, 255},
		Inner:      [4]uint8{40, 40, 40, 255},
		InnerSel:   [4]uint8{71, 114, 179, 179},
		Item:       [4]uint8{217, 217, 217, 255},
		Text:       [4]uint8{230, 230, 230, 255},
		TextSel:    [4]uint8{255, 255, 255, 255},
		Shaded:     0,
		Shadetop:   0,
		Shadedown:  0,
		Roundness:  0.2,
	}

	t.Pulldown = WCol{
		Outline:    [4]uint8{61, 61, 61, 0},
		OutlineSel: [4]uint8{61, 61, 61, 0},
		Inner:      [4]uint8{34, 34, 34, 0},
		InnerSel:   [4]uint8{255, 255, 255, 26},
		Item:       [4]uint8{255, 255, 255, 143},
		Text:       [4]uint8{217, 217, 217, 255},
		TextSel:    [4]uint8{255, 255, 255, 255},
		Shaded:     0,
		Shadetop:   0,
		Shadedown:  0,
		Roundness:  0.2,
	}

	t.MenuBack = WCol{
		Outline:    [4]uint8{36, 36, 36, 255},
		OutlineSel: [4]uint8{36, 36, 36, 255},
		Inner:      [4]uint8{24, 24, 24, 255},
		InnerSel:   [4]uint8{71, 114, 179, 255},
		Item:       [4]uint8{217, 217, 217, 255},
		Text:       [4]uint8{153, 153, 153, 255},
		TextSel:    [4]uint8{255, 255, 255, 255},
		Shaded:     0,
		Shadetop:   0,
		Shadedown:  0,
		Roundness:  0.2,
	}

	t.MenuItem = WCol{
		Outline:    [4]uint8{61, 61, 61, 0},
		OutlineSel: [4]uint8{61, 61, 61, 0},
		Inner:      [4]uint8{24, 24, 24, 0},
		InnerSel:   [4]uint8{71, 114, 179, 255},
		Item:       [4]uint8{255, 255, 255, 143},
		Text:       [4]uint8{221, 221, 221, 255},
		TextSel:    [4]uint8{255, 255, 255, 255},
		Shaded:     0,
		Shadetop:   0,
		Shadedown:  0,
		Roundness:  0.2,
	}
}

func darkPanels(t *Theme) {
	t.ListItem = WCol{
		Outline:    [4]uint8{45, 45, 45, 0},
		OutlineSel: [4]uint8{45, 45, 45, 255},
		Inner:      [4]uint8{255, 255, 255, 0},
		InnerSel:   [4]uint8{71, 114, 179, 255},
		Item:       [4]uint8{255, 255, 255, 51},
		Text:       [4]uint8{204, 204, 204, 255},
		TextSel:    [4]uint8{255, 255, 255, 255},
		Shaded:     0,
		Shadetop:   0,
		Shadedown:  0,
		Roundness:  0.2,
	}

	t.Box = WCol{
		Outline:    [4]uint8{61, 61, 61, 255},
		OutlineSel: [4]uint8{61, 61, 61, 255},
		Inner:      [4]uint8{29, 29, 29, 128},
		InnerSel:   [4]uint8{84, 84, 84, 255},
		Item:       [4]uint8{25, 25, 25, 255},
		Text:       [4]uint8{230, 230, 230, 255},
		TextSel:    [4]uint8{255, 255, 255, 255},
		Shaded:     0,
		Shadetop:   0,
		Shadedown:  0,
		Roundness:  0.2,
	}

	t.Scroll = WCol{
		Outline:    [4]uint8{61, 61, 61, 255},
		OutlineSel: [4]uint8{61, 61, 61, 255},
		Inner:      [4]uint8{34, 34, 34, 0},
		InnerSel:   [4]uint8{255, 255, 255, 255},
		Item:       [4]uint8{84, 84, 84, 255},
		Text:       [4]uint8{230, 230, 230, 255},
		TextSel:    [4]uint8{255, 255, 255, 255},
		Shaded:     0,
		Shadetop:   0,
		Shadedown:  0,
		Roundness:  0.5,
	}

	t.Progress = WCol{
		Outline:    [4]uint8{61, 61, 61, 255},
		OutlineSel: [4]uint8{61, 61, 61, 255},
		Inner:      [4]uint8{34, 34, 34, 255},
		InnerSel:   [4]uint8{71, 114, 179, 255},
		Item:       [4]uint8{71, 114, 179, 255},
		Text:       [4]uint8{230, 230, 230, 255},
		TextSel:    [4]uint8{255, 255, 255, 255},
		Shaded:     0,
		Shadetop:   0,
		Shadedown:  0,
		Roundness:  0.2,
	}
}

func darkEditors(t *Theme) {
	t.Tooltip = WCol{
		Outline:    [4]uint8{36, 36, 36, 255},
		OutlineSel: [4]uint8{36, 36, 36, 255},
		Inner:      [4]uint8{29, 29, 29, 255},
		InnerSel:   [4]uint8{71, 114, 179, 255},
		Item:       [4]uint8{217, 217, 217, 255},
		Text:       [4]uint8{217, 217, 217, 255},
		TextSel:    [4]uint8{255, 255, 255, 255},
		Shaded:     0,
		Shadetop:   0,
		Shadedown:  0,
		Roundness:  0.2,
	}

	t.Tab = WCol{
		Outline:    [4]uint8{29, 29, 29, 255},
		OutlineSel: [4]uint8{29, 29, 29, 255},
		Inner:      [4]uint8{29, 29, 29, 255},
		InnerSel:   [4]uint8{48, 48, 48, 255},
		Item:       [4]uint8{29, 29, 29, 255},
		Text:       [4]uint8{152, 152, 152, 255},
		TextSel:    [4]uint8{255, 255, 255, 255},
		Shaded:     0,
		Shadetop:   0,
		Shadedown:  0,
		Roundness:  0.2,
	}

	t.PieMenu = WCol{
		Outline:    [4]uint8{36, 36, 36, 255},
		OutlineSel: [4]uint8{36, 36, 36, 255},
		Inner:      [4]uint8{24, 24, 24, 255},
		InnerSel:   [4]uint8{71, 114, 179, 255},
		Item:       [4]uint8{84, 84, 84, 255},
		Text:       [4]uint8{217, 217, 217, 255},
		TextSel:    [4]uint8{255, 255, 255, 255},
		Shaded:     0,
		Shadetop:   0,
		Shadedown:  0,
		Roundness:  0.2,
	}

	t.Curve = WCol{
		Outline:    [4]uint8{114, 114, 114, 255},
		OutlineSel: [4]uint8{154, 154, 154, 255},
		Inner:      [4]uint8{84, 84, 84, 255},
		InnerSel:   [4]uint8{0, 0, 0, 255},
		Item:       [4]uint8{0, 0, 0, 89},
		Text:       [4]uint8{8, 8, 8, 0},
		TextSel:    [4]uint8{201, 201, 201, 0},
		Shaded:     0,
		Shadetop:   0,
		Shadedown:  0,
		Roundness:  0.2,
	}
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

	t.Tool = WCol{
		Outline:    [4]uint8{77, 77, 77, 255},
		OutlineSel: [4]uint8{61, 61, 61, 255},
		Inner:      [4]uint8{219, 219, 219, 255},
		InnerSel:   [4]uint8{86, 128, 194, 255},
		Item:       [4]uint8{25, 25, 25, 255},
		Text:       [4]uint8{0, 0, 0, 255},
		TextSel:    [4]uint8{255, 255, 255, 255},
		Shaded:     0,
		Shadetop:   0,
		Shadedown:  -5,
		Roundness:  0.2,
	}

	t.Toggle = WCol{
		Outline:    [4]uint8{77, 77, 77, 255},
		OutlineSel: [4]uint8{61, 61, 61, 255},
		Inner:      [4]uint8{219, 219, 219, 255},
		InnerSel:   [4]uint8{86, 128, 194, 255},
		Item:       [4]uint8{25, 25, 25, 255},
		Text:       [4]uint8{0, 0, 0, 255},
		TextSel:    [4]uint8{255, 255, 255, 255},
		Shaded:     0,
		Shadetop:   0,
		Shadedown:  0,
		Roundness:  0.2,
	}

	t.Radio = WCol{
		Outline:    [4]uint8{77, 77, 77, 255},
		OutlineSel: [4]uint8{61, 61, 61, 255},
		Inner:      [4]uint8{59, 59, 59, 255},
		InnerSel:   [4]uint8{86, 128, 194, 230},
		Item:       [4]uint8{255, 255, 255, 255},
		Text:       [4]uint8{217, 217, 217, 255},
		TextSel:    [4]uint8{255, 255, 255, 255},
		Shaded:     0,
		Shadetop:   5,
		Shadedown:  -5,
		Roundness:  0.2,
	}
}

func lightInputs(t *Theme) {
	t.Option = WCol{
		Outline:    [4]uint8{77, 77, 77, 255},
		OutlineSel: [4]uint8{61, 61, 61, 255},
		Inner:      [4]uint8{60, 60, 60, 255},
		InnerSel:   [4]uint8{86, 128, 194, 255},
		Item:       [4]uint8{255, 255, 255, 255},
		Text:       [4]uint8{26, 26, 26, 255},
		TextSel:    [4]uint8{0, 0, 0, 255},
		Shaded:     1,
		Shadetop:   -5,
		Shadedown:  0,
		Roundness:  0.2,
	}

	t.Textfield = WCol{
		Outline:    [4]uint8{77, 77, 77, 255},
		OutlineSel: [4]uint8{61, 61, 61, 255},
		Inner:      [4]uint8{40, 40, 40, 255},
		InnerSel:   [4]uint8{51, 51, 51, 255},
		Item:       [4]uint8{255, 255, 255, 51},
		Text:       [4]uint8{221, 221, 221, 255},
		TextSel:    [4]uint8{255, 255, 255, 255},
		Shaded:     1,
		Shadetop:   -8,
		Shadedown:  0,
		Roundness:  0.2,
	}

	t.Num = WCol{
		Outline:    [4]uint8{77, 77, 77, 255},
		OutlineSel: [4]uint8{61, 61, 61, 255},
		Inner:      [4]uint8{211, 211, 211, 255},
		InnerSel:   [4]uint8{86, 128, 194, 255},
		Item:       [4]uint8{128, 177, 255, 255},
		Text:       [4]uint8{26, 26, 26, 255},
		TextSel:    [4]uint8{255, 255, 255, 255},
		Shaded:     1,
		Shadetop:   3,
		Shadedown:  0,
		Roundness:  0.2,
	}

	t.Numslider = WCol{
		Outline:    [4]uint8{77, 77, 77, 255},
		OutlineSel: [4]uint8{61, 61, 61, 255},
		Inner:      [4]uint8{153, 153, 153, 255},
		InnerSel:   [4]uint8{176, 176, 176, 255},
		Item:       [4]uint8{230, 230, 230, 255},
		Text:       [4]uint8{26, 26, 26, 255},
		TextSel:    [4]uint8{0, 0, 0, 255},
		Shaded:     1,
		Shadetop:   -3,
		Shadedown:  0,
		Roundness:  0.2,
	}
}

func lightMenus(t *Theme) {
	t.Menu = WCol{
		Outline:    [4]uint8{61, 61, 61, 255},
		OutlineSel: [4]uint8{61, 61, 61, 255},
		Inner:      [4]uint8{59, 59, 59, 255},
		InnerSel:   [4]uint8{118, 118, 118, 255},
		Item:       [4]uint8{128, 128, 128, 255},
		Text:       [4]uint8{217, 217, 217, 255},
		TextSel:    [4]uint8{255, 255, 255, 255},
		Shaded:     0,
		Shadetop:   10,
		Shadedown:  -10,
		Roundness:  0.2,
	}

	t.Pulldown = WCol{
		Outline:    [4]uint8{77, 77, 77, 255},
		OutlineSel: [4]uint8{61, 61, 61, 0},
		Inner:      [4]uint8{179, 179, 179, 204},
		InnerSel:   [4]uint8{86, 128, 194, 230},
		Item:       [4]uint8{114, 114, 114, 255},
		Text:       [4]uint8{26, 26, 26, 255},
		TextSel:    [4]uint8{255, 255, 255, 255},
		Shaded:     0,
		Shadetop:   25,
		Shadedown:  -20,
		Roundness:  0.2,
	}

	t.MenuBack = WCol{
		Outline:    [4]uint8{166, 166, 166, 255},
		OutlineSel: [4]uint8{36, 36, 36, 255},
		Inner:      [4]uint8{192, 192, 192, 255},
		InnerSel:   [4]uint8{205, 205, 205, 255},
		Item:       [4]uint8{114, 114, 114, 255},
		Text:       [4]uint8{77, 77, 77, 255},
		TextSel:    [4]uint8{26, 26, 26, 255},
		Shaded:     0,
		Shadetop:   25,
		Shadedown:  -20,
		Roundness:  0.2,
	}

	t.MenuItem = WCol{
		Outline:    [4]uint8{0, 0, 0, 0},
		OutlineSel: [4]uint8{61, 61, 61, 0},
		Inner:      [4]uint8{0, 0, 0, 0},
		InnerSel:   [4]uint8{86, 128, 194, 230},
		Item:       [4]uint8{255, 255, 255, 143},
		Text:       [4]uint8{26, 26, 26, 255},
		TextSel:    [4]uint8{255, 255, 255, 255},
		Shaded:     0,
		Shadetop:   38,
		Shadedown:  0,
		Roundness:  0.2,
	}
}

func lightPanels(t *Theme) {
	t.ListItem = WCol{
		Outline:    [4]uint8{230, 230, 230, 0},
		OutlineSel: [4]uint8{45, 45, 45, 255},
		Inner:      [4]uint8{26, 26, 26, 0},
		InnerSel:   [4]uint8{102, 140, 204, 255},
		Item:       [4]uint8{255, 255, 255, 51},
		Text:       [4]uint8{26, 26, 26, 255},
		TextSel:    [4]uint8{255, 255, 255, 255},
		Shaded:     0,
		Shadetop:   0,
		Shadedown:  0,
		Roundness:  0.2,
	}

	t.Box = WCol{
		Outline:    [4]uint8{77, 77, 77, 255},
		OutlineSel: [4]uint8{61, 61, 61, 255},
		Inner:      [4]uint8{128, 128, 128, 128},
		InnerSel:   [4]uint8{86, 128, 194, 255},
		Item:       [4]uint8{25, 25, 25, 255},
		Text:       [4]uint8{51, 51, 51, 255},
		TextSel:    [4]uint8{255, 255, 255, 255},
		Shaded:     0,
		Shadetop:   0,
		Shadedown:  0,
		Roundness:  0.2,
	}

	t.Scroll = WCol{
		Outline:    [4]uint8{153, 153, 153, 255},
		OutlineSel: [4]uint8{61, 61, 61, 255},
		Inner:      [4]uint8{80, 80, 80, 0},
		InnerSel:   [4]uint8{100, 100, 100, 179},
		Item:       [4]uint8{48, 48, 48, 255},
		Text:       [4]uint8{0, 0, 0, 255},
		TextSel:    [4]uint8{255, 255, 255, 255},
		Shaded:     0,
		Shadetop:   5,
		Shadedown:  -5,
		Roundness:  0.5,
	}

	t.Progress = WCol{
		Outline:    [4]uint8{179, 179, 179, 255},
		OutlineSel: [4]uint8{61, 61, 61, 255},
		Inner:      [4]uint8{204, 204, 204, 255},
		InnerSel:   [4]uint8{100, 100, 100, 180},
		Item:       [4]uint8{80, 148, 255, 255},
		Text:       [4]uint8{0, 0, 0, 255},
		TextSel:    [4]uint8{255, 255, 255, 255},
		Shaded:     0,
		Shadetop:   0,
		Shadedown:  0,
		Roundness:  0.2,
	}
}

func lightEditors(t *Theme) {
	t.Tooltip = WCol{
		Outline:    [4]uint8{25, 25, 26, 255},
		OutlineSel: [4]uint8{36, 36, 36, 255},
		Inner:      [4]uint8{25, 25, 26, 239},
		InnerSel:   [4]uint8{25, 25, 26, 239},
		Item:       [4]uint8{25, 25, 26, 239},
		Text:       [4]uint8{230, 230, 230, 255},
		TextSel:    [4]uint8{255, 255, 255, 255},
		Shaded:     0,
		Shadetop:   25,
		Shadedown:  -20,
		Roundness:  0.2,
	}

	t.Tab = WCol{
		Outline:    [4]uint8{51, 51, 51, 0},
		OutlineSel: [4]uint8{29, 29, 29, 255},
		Inner:      [4]uint8{128, 128, 128, 204},
		InnerSel:   [4]uint8{179, 179, 179, 255},
		Item:       [4]uint8{40, 41, 45, 255},
		Text:       [4]uint8{26, 26, 26, 255},
		TextSel:    [4]uint8{0, 0, 0, 255},
		Shaded:     0,
		Shadetop:   0,
		Shadedown:  0,
		Roundness:  0.2,
	}

	t.PieMenu = WCol{
		Outline:    [4]uint8{51, 51, 51, 255},
		OutlineSel: [4]uint8{36, 36, 36, 255},
		Inner:      [4]uint8{33, 33, 33, 239},
		InnerSel:   [4]uint8{86, 128, 194, 230},
		Item:       [4]uint8{88, 88, 88, 255},
		Text:       [4]uint8{217, 217, 217, 255},
		TextSel:    [4]uint8{255, 255, 255, 255},
		Shaded:     0,
		Shadetop:   10,
		Shadedown:  -10,
		Roundness:  0.2,
	}

	t.Curve = WCol{
		Outline:    [4]uint8{114, 114, 114, 255},
		OutlineSel: [4]uint8{154, 154, 154, 255},
		Inner:      [4]uint8{84, 84, 84, 255},
		InnerSel:   [4]uint8{0, 0, 0, 255},
		Item:       [4]uint8{0, 0, 0, 89},
		Text:       [4]uint8{8, 8, 8, 0},
		TextSel:    [4]uint8{201, 201, 201, 0},
		Shaded:     0,
		Shadetop:   0,
		Shadedown:  0,
		Roundness:  0.2,
	}
}
