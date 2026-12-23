// SPDX-License-Identifier: GPL-3.0-or-later

package themeregistry

import (
	"math"
	"strings"

	"github.com/emad-elsaid/rasm/theme"
)

// Color resolves a short, canonical or custom color key against the active palette.
func Color(t *theme.Theme, d *Definition, key string) ([4]uint8, bool) {
	var zero [4]uint8

	if key == "" {
		return zero, false
	}

	if slot, ok := shortThemeColorSlot(key); ok {
		return *themeColorPtr(t, slot), true
	}

	if before, after, ok := strings.Cut(key, "."); ok {
		if set, ok := shortThemeSet(before); ok {
			if field, ok := shortWColColor(after); ok {
				return *wcolColor(themeWCol(t, set), field), true
			}
		}
	}

	if i := findThemeKey(key); i >= 0 && themeKeyAt(i).kind == tkColor {
		return *themeKeyColor(t, themeKeyAt(i)), true
	}

	if e := themeCustomFind(d, key); e != nil && e.isColor {
		return e.color, true
	}

	return zero, false
}

// Num looks up a numeric setting, including custom keys, in the active theme.
func Num(t *theme.Theme, d *Definition, key string) (float64, bool) {
	if i := findThemeKey(key); i >= 0 {
		return themeKeyGetNum(t, themeKeyAt(i))
	}

	if e := themeCustomFind(d, key); e != nil && !e.isColor {
		return e.num, true
	}

	return 0, false
}

// SetColor updates a canonical or legacy color key.
func SetColor(t *theme.Theme, key string, c [4]uint8) bool {
	i := findThemeKey(key)

	return i >= 0 && themeKeySetColor(t, themeKeyAt(i), c)
}

// SetNum updates a canonical or legacy numeric key.
func SetNum(t *theme.Theme, key string, v float64) bool {
	i := findThemeKey(key)

	return i >= 0 && themeKeySetNum(t, themeKeyAt(i), v)
}

func clamp[T float32 | float64](v, lo, hi T) T {
	if v < lo {
		return lo
	}

	if v > hi {
		return hi
	}

	return v
}

func themeWCol(t *theme.Theme, set int) *theme.WCol {
	switch set {
	case setRegular:
		return &t.Regular
	case setTool:
		return &t.Tool
	case setToggle:
		return &t.Toggle
	case setRadio:
		return &t.Radio
	case setOption:
		return &t.Option
	case setTextfield:
		return &t.Textfield
	case setNumber:
		return &t.Num
	case setNumslider:
		return &t.Numslider
	case setListItem:
		return &t.ListItem
	case setBox:
		return &t.Box
	case setScroll:
		return &t.Scroll
	case setProgress:
		return &t.Progress
	case setTooltip:
		return &t.Tooltip
	case setCurve:
		return &t.Curve
	case setTab:
		return &t.Tab
	}

	return menuWCol(t, set)
}

func menuWCol(t *theme.Theme, set int) *theme.WCol {
	switch set {
	case setMenu:
		return &t.Menu
	case setPulldown:
		return &t.Pulldown
	case setMenuBack:
		return &t.MenuBack
	case setMenuItem:
		return &t.MenuItem
	case setPieMenu:
		return &t.PieMenu
	}

	return nil
}

func wcolColor(w *theme.WCol, field int) *[4]uint8 {
	switch field {
	case colOutline:
		return &w.Outline
	case colOutlineSel:
		return &w.OutlineSel
	case colInner:
		return &w.Inner
	case colInnerSel:
		return &w.InnerSel
	case colItem:
		return &w.Item
	case colText:
		return &w.Text
	case colTextSel:
		return &w.TextSel
	}

	return nil
}

func themeColorPtr(t *theme.Theme, slot int) *[4]uint8 {
	switch slot {
	case thRegionBg:
		return &t.RegionBg
	case thHeaderBg:
		return &t.HeaderBg
	case thTabsBg:
		return &t.TabsBg
	case thPanelHeader:
		return &t.PanelHeader
	case thPanelBack:
		return &t.PanelBack
	case thPanelSubBack:
		return &t.PanelSubBack
	case thPanelOutline:
		return &t.PanelOutline

	case thText:
		return &t.Text
	case thTextHi:
		return &t.TextHi
	case thEmboss:
		return &t.Emboss
	case thCursor:
		return &t.Cursor
	case thSelection:
		return &t.Selection
	}

	return editorColorPtr(t, slot)
}

func editorColorPtr(t *theme.Theme, slot int) *[4]uint8 {
	switch slot {
	case thFileBack:
		return &t.FileBack
	case thFileText:
		return &t.FileText
	case thFileHeader:
		return &t.FileHeader
	case thFileRowAlternate:
		return &t.FileRowAlternate

	case thNodeBack:
		return &t.NodeBack
	case thNodeGrid:
		return &t.NodeGrid
	case thNodeWire:
		return &t.NodeWire
	case thNodeBody:
		return &t.NodeBody
	case thNodeOutline:
		return &t.NodeOutline
	case thNodeSelected:
		return &t.NodeSelected
	case thNodeActive:
		return &t.NodeActive

	case thAreaHeader:
		return &t.AreaHeader
	case thEditorBorder:
		return &t.EditorBorder
	case thEditorOutline:
		return &t.EditorOutline
	case thEditorOutlineActive:
		return &t.EditorOutlineActive
	}

	return nil
}

func themeKeyColor(t *theme.Theme, k themeKey) *[4]uint8 {
	if k.set >= 0 {
		return wcolColor(themeWCol(t, k.set), k.field)
	}

	return themeColorPtr(t, k.field)
}

func themeKeySetColor(t *theme.Theme, k themeKey, c [4]uint8) bool {
	if k.kind != tkColor {
		return false
	}

	p := themeKeyColor(t, k)
	if p == nil {
		return false
	}

	*p = c

	return true
}

func themeKeyGetNum(t *theme.Theme, k themeKey) (float64, bool) {
	if k.set >= 0 {
		w := themeWCol(t, k.set)
		switch k.kind {
		case tkFloat:
			return float64(w.Roundness), true
		case tkShort:
			if k.field == wfShadetop {
				return float64(w.Shadetop), true
			}

			return float64(w.Shadedown), true
		case tkFlag:
			return themeBoolNum(w.Shaded != 0), true
		case tkBorder:
			return float64(w.BorderExtra) + 1.0, true
		case tkEmboss:
			return themeBoolNum(w.NoEmboss == 0), true
		case tkCorner:
			return themeBoolNum(w.SquareCorners&k.bit == 0), true
		default:
			return 0, false
		}
	}

	switch k.kind {
	case tkFloat:
		if k.field == tnMenuShadowFac {
			return float64(t.MenuShadowFac), true
		}

		return float64(t.PanelRoundness), true
	case tkInt:
		return float64(t.MenuShadowWidth), true
	default:
		return 0, false
	}
}

func themeBoolNum(b bool) float64 {
	if b {
		return 1
	}

	return 0
}

func themeKeySetNum(t *theme.Theme, k themeKey, v float64) bool {
	if math.IsInf(v, 0) || math.IsNaN(v) {
		return false
	}

	if k.set >= 0 {
		return setWColNum(themeWCol(t, k.set), k, v)
	}

	switch k.kind {
	case tkFloat:
		f := clamp(v, 0, 1)

		if k.field == tnMenuShadowFac {
			t.MenuShadowFac = float32(f)
		} else {
			t.PanelRoundness = float32(f)
		}

		return true
	case tkInt:
		t.MenuShadowWidth = int(math.Round(clamp(v, 0, 200)))

		return true
	default:
		return false
	}
}

func setWColNum(w *theme.WCol, k themeKey, v float64) bool {
	switch k.kind {
	case tkFloat:
		w.Roundness = float32(clamp(v, 0, 1))

		return true
	case tkShort:
		s := int16(math.Round(clamp(v, -32768, 32767)))
		if k.field == wfShadetop {
			w.Shadetop = s
		} else {
			w.Shadedown = s
		}

		return true
	case tkFlag:
		w.Shaded = uint8(themeBoolNum(v != 0))

		return true
	case tkBorder:
		w.BorderExtra = float32(clamp(v, 0, 16) - 1)

		return true
	case tkEmboss:
		w.NoEmboss = uint8(themeBoolNum(v == 0))

		return true
	case tkCorner:
		if v != 0 {
			w.SquareCorners &^= k.bit
		} else {
			w.SquareCorners |= k.bit
		}

		return true
	default:
		return false
	}
}
