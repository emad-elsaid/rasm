// SPDX-License-Identifier: GPL-3.0-or-later

package rasm

import (
	"math"
	"strings"

	"github.com/emad-elsaid/rasm/internal/themeregistry"
	"github.com/emad-elsaid/rasm/theme"
)

// -- the key table ----------------------------------------------------

type themeKeyKind uint8

const (
	tkColor themeKeyKind = iota
	tkFloat
	tkInt
	tkShort
	tkFlag
	tkBorder
	tkEmboss
	tkCorner
)

// Widget color sets.
const (
	setRegular = iota
	setTool
	setToggle
	setRadio
	setOption
	setTextfield
	setNumber
	setNumslider
	setMenu
	setPulldown
	setMenuBack
	setMenuItem
	setListItem
	setBox
	setScroll
	setProgress
	setTooltip
	setTab
	setPieMenu
	setCurve
)

// Widget color fields.
const (
	colOutline = iota
	colOutlineSel
	colInner
	colInnerSel
	colItem
	colText
	colTextSel
)

// Numeric widget style fields.
const (
	wfShaded = iota
	wfShadetop
	wfShadedown
	wfRoundness
	wfBorder
	wfEmboss
	wfSquareCorners
)

// Theme-level color slots.
const (
	thRegionBg = iota
	thHeaderBg
	thTabsBg
	thPanelHeader
	thPanelBack
	thPanelSubBack
	thPanelOutline
	thText
	thTextHi
	thEmboss
	thCursor
	thSelection
	thFileBack
	thFileText
	thFileHeader
	thFileRowAlternate
	thNodeBack
	thNodeGrid
	thNodeWire
	thNodeBody
	thNodeOutline
	thNodeSelected
	thNodeActive
	thAreaHeader
	thEditorBorder
	thEditorOutline
	thEditorOutlineActive
)

// Theme-level numeric slots.
const (
	tnMenuShadowFac = iota
	tnMenuShadowWidth
	tnPanelRoundness
)

// themeKey maps a theme setting to its storage location.
type themeKey struct {
	name    string
	blender string
	kind    themeKeyKind
	set     int // WCol set index, -1 for a theme-level value
	field   int // color/number slot within the set, or the theme-level slot
	bit     uint8
}

func wkey(name, blender string, kind themeKeyKind, set, field int) themeKey {
	return themeKey{name: name, blender: blender, kind: kind, set: set, field: field}
}

func wcorner(name string, set int, bit uint8) themeKey {
	return themeKey{name: name, kind: tkCorner, set: set, field: wfSquareCorners, bit: bit}
}

func tkey(name, blender string, kind themeKeyKind, slot int) themeKey {
	return themeKey{name: name, blender: blender, kind: kind, set: -1, field: slot}
}

const (
	widgetFields  = 17
	widgetKeys    = (setCurve + 1) * widgetFields
	themeKeyCount = widgetKeys + 30
)

func themePrefixes(set int) (string, string) {
	switch set {
	case setRegular:
		return "button", "wcol_regular"
	case setTool:
		return "tool_button", "wcol_tool"
	case setToggle:
		return "toggle_button", "wcol_toggle"
	case setRadio:
		return "radio_button", "wcol_radio"
	case setOption:
		return "checkbox", "wcol_option"
	case setTextfield:
		return "text_field", "wcol_text"
	case setNumber:
		return "number_field", "wcol_num"
	case setNumslider:
		return "slider", "wcol_numslider"
	case setMenu:
		return "menu", "wcol_menu"
	case setPulldown:
		return "dropdown", "wcol_pulldown"
	}

	return menuPrefixes(set)
}

func menuPrefixes(set int) (string, string) {
	switch set {
	case setMenuBack:
		return "popup", "wcol_menu_back"
	case setMenuItem:
		return "menu_item", "wcol_menu_item"
	case setListItem:
		return "list_item", "wcol_list_item"
	case setBox:
		return "box", "wcol_box"
	case setScroll:
		return "scrollbar", "wcol_scroll"
	case setProgress:
		return "progress_bar", "wcol_progress"
	case setTooltip:
		return "tooltip", "wcol_tooltip"
	case setTab:
		return "tab", "wcol_tab"
	case setPieMenu:
		return "pie_menu", "wcol_pie_menu"
	case setCurve:
		return "curve", ""
	}

	return "", ""
}

func widgetKey(set, field int) themeKey {
	switch field {
	case 0:
		return wkey("border", "outline", tkColor, set, colOutline)
	case 1:
		return wkey("border.selected", "outline_sel", tkColor, set, colOutlineSel)
	case 2:
		return wkey("background", "inner", tkColor, set, colInner)
	case 3:
		return wkey("background.selected", "inner_sel", tkColor, set, colInnerSel)
	case 4:
		return wkey("fill", "item", tkColor, set, colItem)
	case 5:
		return wkey("text", "text", tkColor, set, colText)
	case 6:
		return wkey("text.selected", "text_sel", tkColor, set, colTextSel)
	case 7:
		return wkey("gradient.enabled", "show_shaded", tkFlag, set, wfShaded)
	case 8:
		return wkey("gradient.top", "shadetop", tkShort, set, wfShadetop)
	case 9:
		return wkey("gradient.bottom", "shadedown", tkShort, set, wfShadedown)
	case 10:
		return wkey("roundness", "roundness", tkFloat, set, wfRoundness)
	case 11:
		return wkey("border.width", "", tkBorder, set, wfBorder)
	case 12:
		return wkey("emboss.enabled", "", tkEmboss, set, wfEmboss)
	case 13:
		return wcorner("corners.top_left", set, CnrTL)
	case 14:
		return wcorner("corners.top_right", set, CnrTR)
	case 15:
		return wcorner("corners.bottom_right", set, CnrBR)
	case 16:
		return wcorner("corners.bottom_left", set, CnrBL)
	}

	return themeKey{}
}

func themeKeyAt(i int) themeKey {
	if i < widgetKeys {
		return widgetKey(i/widgetFields, i%widgetFields)
	}

	switch i - widgetKeys {
	case 0:
		return tkey("region.background", "", tkColor, thRegionBg)
	case 1:
		return tkey("header.background", "", tkColor, thHeaderBg)
	case 2:
		return tkey("tab_bar.background", "", tkColor, thTabsBg)
	case 3:
		return tkey("panel.header", "user_interface.panel_header", tkColor, thPanelHeader)
	case 4:
		return tkey("panel.background", "user_interface.panel_back", tkColor, thPanelBack)
	case 5:
		return tkey("panel.sub_background", "user_interface.panel_sub_back", tkColor, thPanelSubBack)
	case 6:
		return tkey("panel.border", "user_interface.panel_outline", tkColor, thPanelOutline)
	case 7:
		return tkey("text", "", tkColor, thText)
	case 8:
		return tkey("text.highlight", "", tkColor, thTextHi)
	case 9:
		return tkey("widget.emboss", "user_interface.widget_emboss", tkColor, thEmboss)
	case 10:
		return tkey("caret", "user_interface.widget_text_cursor", tkColor, thCursor)
	case 11:
		return tkey("selection.background", "", tkColor, thSelection)
	case 12:
		return tkey("menu.shadow.strength", "user_interface.menu_shadow_fac", tkFloat, tnMenuShadowFac)
	case 13:
		return tkey("menu.shadow.size", "user_interface.menu_shadow_width", tkInt, tnMenuShadowWidth)
	case 14:
		return tkey("panel.roundness", "user_interface.panel_roundness", tkFloat, tnPanelRoundness)
	}

	return editorKey(i - widgetKeys)
}

func editorKey(i int) themeKey {
	switch i {
	case 15:
		return tkey("file_browser.space.background", "file_browser.space.back", tkColor, thFileBack)
	case 16:
		return tkey("file_browser.space.text", "file_browser.space.text", tkColor, thFileText)
	case 17:
		return tkey("file_browser.space.header", "file_browser.space.header", tkColor, thFileHeader)
	case 18:
		return tkey("file_browser.row_alternate", "file_browser.row_alternate", tkColor, thFileRowAlternate)
	case 19:
		return tkey("node_editor.space.background", "node_editor.space.back", tkColor, thNodeBack)
	case 20:
		return tkey("node_editor.grid", "node_editor.grid", tkColor, thNodeGrid)
	case 21:
		return tkey("node_editor.wire", "node_editor.wire", tkColor, thNodeWire)
	case 22:
		return tkey("node_editor.node.body", "", tkColor, thNodeBody)
	case 23:
		return tkey("node_editor.node_outline", "node_editor.node_outline", tkColor, thNodeOutline)
	case 24:
		return tkey("node_editor.node.selected", "node_editor.node_selected", tkColor, thNodeSelected)
	case 25:
		return tkey("node_editor.node.active", "node_editor.node_active", tkColor, thNodeActive)
	case 26:
		return tkey("area_header.background", "", tkColor, thAreaHeader)
	case 27:
		return tkey("editor.border", "user_interface.editor_border", tkColor, thEditorBorder)
	case 28:
		return tkey("editor.outline", "user_interface.editor_outline", tkColor, thEditorOutline)
	case 29:
		return tkey("editor.outline.active", "user_interface.editor_outline_active", tkColor, thEditorOutlineActive)
	}

	return themeKey{}
}

func findThemeKey(key string) int {
	if key == "" {
		return -1
	}

	path, legacy := strings.CutPrefix(key, "user_interface.")
	if prefix, field, ok := strings.Cut(path, "."); ok && prefix != "" && field != "" {
		for set := setRegular; set <= setCurve; set++ {
			name, blender := themePrefixes(set)
			if legacy && prefix != blender || !legacy && prefix != name {
				continue
			}

			for j := range widgetFields {
				k := widgetKey(set, j)
				if legacy && k.blender == field || !legacy && k.name == field {
					return set*widgetFields + j
				}
			}

			break
		}
	}

	for i := widgetKeys; i < themeKeyCount; i++ {
		k := themeKeyAt(i)
		if key == k.name || key == k.blender {
			return i
		}
	}

	return -1
}

func themeWCol(t *Theme, set int) *WCol {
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

func menuWCol(t *Theme, set int) *WCol {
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

func wcolColor(w *WCol, field int) *[4]uint8 {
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

func themeColorPtr(t *Theme, slot int) *[4]uint8 {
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

func editorColorPtr(t *Theme, slot int) *[4]uint8 {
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

func themeKeyColor(t *Theme, k themeKey) *[4]uint8 {
	if k.set >= 0 {
		return wcolColor(themeWCol(t, k.set), k.field)
	}

	return themeColorPtr(t, k.field)
}

func themeKeySetColor(t *Theme, k themeKey, c [4]uint8) bool {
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

func themeKeyGetNum(t *Theme, k themeKey) (float64, bool) {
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

func themeKeySetNum(t *Theme, k themeKey, v float64) bool {
	if math.IsInf(v, 0) || math.IsNaN(v) {
		return false
	}

	if k.set >= 0 {
		return setWColNum(themeWCol(t, k.set), k, v)
	}

	switch k.kind {
	case tkFloat:
		f := ClampD(v, 0, 1)

		if k.field == tnMenuShadowFac {
			t.MenuShadowFac = float32(f)
		} else {
			t.PanelRoundness = float32(f)
		}

		return true
	case tkInt:
		t.MenuShadowWidth = int(math.Round(ClampD(v, 0, 200)))

		return true
	default:
		return false
	}
}

func setWColNum(w *WCol, k themeKey, v float64) bool {
	switch k.kind {
	case tkFloat:
		w.Roundness = float32(ClampD(v, 0, 1))

		return true
	case tkShort:
		s := int16(math.Round(ClampD(v, -32768, 32767)))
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
		w.BorderExtra = float32(ClampD(v, 0, 16) - 1)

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

// -- reading and setting single keys ----------------------------------

func shortThemeColorSlot(key string) (int, bool) {
	switch key {
	case "region_bg":
		return thRegionBg, true
	case "header_bg":
		return thHeaderBg, true
	case "tabs_bg":
		return thTabsBg, true
	case "panel_header":
		return thPanelHeader, true
	case "panel_back":
		return thPanelBack, true
	case "panel_sub_back":
		return thPanelSubBack, true
	case "panel_outline":
		return thPanelOutline, true
	case "text":
		return thText, true
	case "text_hi":
		return thTextHi, true
	case "emboss":
		return thEmboss, true
	case "cursor":
		return thCursor, true
	case "selection":
		return thSelection, true
	case "area_header":
		return thAreaHeader, true
	}

	return shortEditorColorSlot(key)
}

func shortEditorColorSlot(key string) (int, bool) {
	switch key {
	case "file_back":
		return thFileBack, true
	case "file_text":
		return thFileText, true
	case "file_header":
		return thFileHeader, true
	case "file_row_alternate":
		return thFileRowAlternate, true
	case "node_back":
		return thNodeBack, true
	case "node_grid":
		return thNodeGrid, true
	case "node_wire":
		return thNodeWire, true
	case "node_body":
		return thNodeBody, true
	case "node_outline":
		return thNodeOutline, true
	case "node_selected":
		return thNodeSelected, true
	case "node_active":
		return thNodeActive, true
	}

	return 0, false
}

func shortThemeSet(key string) (int, bool) {
	switch key {
	case "regular":
		return setRegular, true
	case "tool":
		return setTool, true
	case "toggle":
		return setToggle, true
	case "radio":
		return setRadio, true
	case "option":
		return setOption, true
	case "textfield":
		return setTextfield, true
	case "num":
		return setNumber, true
	case "numslider":
		return setNumslider, true
	}

	return shortContainerSet(key)
}

func shortContainerSet(key string) (int, bool) {
	switch key {
	case "menu":
		return setMenu, true
	case "pulldown":
		return setPulldown, true
	case "menu_back":
		return setMenuBack, true
	case "menu_item":
		return setMenuItem, true
	case "list_item":
		return setListItem, true
	case "box":
		return setBox, true
	case "scroll":
		return setScroll, true
	case "progress":
		return setProgress, true
	case "tooltip":
		return setTooltip, true
	case "tab":
		return setTab, true
	case "pie_menu":
		return setPieMenu, true
	case "curve":
		return setCurve, true
	}

	return 0, false
}

func shortWColColor(field string) (int, bool) {
	switch field {
	case "outline":
		return colOutline, true
	case "outline_sel":
		return colOutlineSel, true
	case "inner":
		return colInner, true
	case "inner_sel":
		return colInnerSel, true
	case "item":
		return colItem, true
	case "text":
		return colText, true
	case "text_sel":
		return colTextSel, true
	}

	return 0, false
}

func toByte(v float32) uint8 {
	return uint8(ClampF(v, 0, 1)*255 + 0.5)
}

// ErrBadTheme is returned for a theme file that cannot be read or parsed.
const ErrBadTheme sentinel = "bad theme"

// -- theme files ------------------------------------------------------

const maxJSON = 16 * 1024 * 1024

type themeEntry struct {
	key          int
	aliasTargets []string
	name         string
	isColor      bool
	color        [4]uint8
	num          float64
}

type themeDef struct {
	name       string
	light      bool
	fontFamily string
	fontSize   float32
	shadow     int // -1: not set
	radius     float32
	entries    []themeEntry
	custom     map[string]*themeEntry
	theme      Theme
}

// Name returns the spelling supplied by the theme file.
func (d *themeDef) Name() string {
	return d.name
}

func applyThemeEntry(t *Theme, e *themeEntry) {
	if e.key >= 0 {
		if e.isColor {
			themeKeySetColor(t, themeKeyAt(e.key), e.color)
		} else {
			themeKeySetNum(t, themeKeyAt(e.key), e.num)
		}

		return
	}

	if !e.isColor {
		return
	}

	for _, target := range e.aliasTargets {
		if i := findThemeKey(target); i >= 0 {
			themeKeySetColor(t, themeKeyAt(i), e.color)
		}
	}
}

// applyThemeValues applies the radius first, then short names, then exact keys.
func applyThemeValues(t *Theme, d *themeDef) {
	if d.shadow >= 0 {
		t.NoTextShadow = d.shadow == 0
	}

	if d.radius >= 0 {
		for set := setRegular; set <= setCurve; set++ {
			themeWCol(t, set).Roundness = float32(ClampD(float64(d.radius), 0, 1))
		}
	}

	for i := range d.entries {
		if d.entries[i].key < 0 {
			applyThemeEntry(t, &d.entries[i])
		}
	}

	for i := range d.entries {
		if d.entries[i].key >= 0 {
			applyThemeEntry(t, &d.entries[i])
		}
	}
}

func materializeTheme(d *themeDef) Theme {
	var t Theme

	if d.light {
		t = theme.LightTheme()
	} else {
		t = theme.DarkTheme()
	}

	applyThemeValues(&t, d)

	return t
}

func themeCustomFind(d *themeDef, key string) *themeEntry {
	if d == nil || key == "" {
		return nil
	}

	return d.custom[themeregistry.Fold(key)]
}
