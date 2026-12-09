// Custom themes: kit_theme.c port. SPDX-License-Identifier: GPL-3.0-or-later
package kit

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"os"
	"strconv"
	"strings"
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

// Widget color sets, in the C table's order.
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

// BKWCol color fields.
const (
	colOutline = iota
	colOutlineSel
	colInner
	colInnerSel
	colItem
	colText
	colTextSel
)

// BKWCol numeric fields.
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

// themeKey is one row of kit_theme_keys.inc.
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

func wcorner(name, blender string, set int, bit uint8) themeKey {
	return themeKey{name: name, blender: blender, kind: tkCorner, set: set, field: wfSquareCorners, bit: bit}
}

func tkey(name, blender string, kind themeKeyKind, slot int) themeKey {
	return themeKey{name: name, blender: blender, kind: kind, set: -1, field: slot}
}

var themeKeys = []themeKey{
	wkey("button.border", "user_interface.wcol_regular.outline", tkColor, setRegular, colOutline),
	wkey("button.border.selected", "user_interface.wcol_regular.outline_sel", tkColor, setRegular, colOutlineSel),
	wkey("button.background", "user_interface.wcol_regular.inner", tkColor, setRegular, colInner),
	wkey("button.background.selected", "user_interface.wcol_regular.inner_sel", tkColor, setRegular, colInnerSel),
	wkey("button.fill", "user_interface.wcol_regular.item", tkColor, setRegular, colItem),
	wkey("button.text", "user_interface.wcol_regular.text", tkColor, setRegular, colText),
	wkey("button.text.selected", "user_interface.wcol_regular.text_sel", tkColor, setRegular, colTextSel),
	wkey("button.gradient.enabled", "user_interface.wcol_regular.show_shaded", tkFlag, setRegular, wfShaded),
	wkey("button.gradient.top", "user_interface.wcol_regular.shadetop", tkShort, setRegular, wfShadetop),
	wkey("button.gradient.bottom", "user_interface.wcol_regular.shadedown", tkShort, setRegular, wfShadedown),
	wkey("button.roundness", "user_interface.wcol_regular.roundness", tkFloat, setRegular, wfRoundness),
	wkey("button.border.width", "", tkBorder, setRegular, wfBorder),
	wkey("button.emboss.enabled", "", tkEmboss, setRegular, wfEmboss),
	wcorner("button.corners.top_left", "", setRegular, CnrTL),
	wcorner("button.corners.top_right", "", setRegular, CnrTR),
	wcorner("button.corners.bottom_right", "", setRegular, CnrBR),
	wcorner("button.corners.bottom_left", "", setRegular, CnrBL),
	wkey("tool_button.border", "user_interface.wcol_tool.outline", tkColor, setTool, colOutline),
	wkey("tool_button.border.selected", "user_interface.wcol_tool.outline_sel", tkColor, setTool, colOutlineSel),
	wkey("tool_button.background", "user_interface.wcol_tool.inner", tkColor, setTool, colInner),
	wkey("tool_button.background.selected", "user_interface.wcol_tool.inner_sel", tkColor, setTool, colInnerSel),
	wkey("tool_button.fill", "user_interface.wcol_tool.item", tkColor, setTool, colItem),
	wkey("tool_button.text", "user_interface.wcol_tool.text", tkColor, setTool, colText),
	wkey("tool_button.text.selected", "user_interface.wcol_tool.text_sel", tkColor, setTool, colTextSel),
	wkey("tool_button.gradient.enabled", "user_interface.wcol_tool.show_shaded", tkFlag, setTool, wfShaded),
	wkey("tool_button.gradient.top", "user_interface.wcol_tool.shadetop", tkShort, setTool, wfShadetop),
	wkey("tool_button.gradient.bottom", "user_interface.wcol_tool.shadedown", tkShort, setTool, wfShadedown),
	wkey("tool_button.roundness", "user_interface.wcol_tool.roundness", tkFloat, setTool, wfRoundness),
	wkey("tool_button.border.width", "", tkBorder, setTool, wfBorder),
	wkey("tool_button.emboss.enabled", "", tkEmboss, setTool, wfEmboss),
	wcorner("tool_button.corners.top_left", "", setTool, CnrTL),
	wcorner("tool_button.corners.top_right", "", setTool, CnrTR),
	wcorner("tool_button.corners.bottom_right", "", setTool, CnrBR),
	wcorner("tool_button.corners.bottom_left", "", setTool, CnrBL),
	wkey("toggle_button.border", "user_interface.wcol_toggle.outline", tkColor, setToggle, colOutline),
	wkey("toggle_button.border.selected", "user_interface.wcol_toggle.outline_sel", tkColor, setToggle, colOutlineSel),
	wkey("toggle_button.background", "user_interface.wcol_toggle.inner", tkColor, setToggle, colInner),
	wkey("toggle_button.background.selected", "user_interface.wcol_toggle.inner_sel", tkColor, setToggle, colInnerSel),
	wkey("toggle_button.fill", "user_interface.wcol_toggle.item", tkColor, setToggle, colItem),
	wkey("toggle_button.text", "user_interface.wcol_toggle.text", tkColor, setToggle, colText),
	wkey("toggle_button.text.selected", "user_interface.wcol_toggle.text_sel", tkColor, setToggle, colTextSel),
	wkey("toggle_button.gradient.enabled", "user_interface.wcol_toggle.show_shaded", tkFlag, setToggle, wfShaded),
	wkey("toggle_button.gradient.top", "user_interface.wcol_toggle.shadetop", tkShort, setToggle, wfShadetop),
	wkey("toggle_button.gradient.bottom", "user_interface.wcol_toggle.shadedown", tkShort, setToggle, wfShadedown),
	wkey("toggle_button.roundness", "user_interface.wcol_toggle.roundness", tkFloat, setToggle, wfRoundness),
	wkey("toggle_button.border.width", "", tkBorder, setToggle, wfBorder),
	wkey("toggle_button.emboss.enabled", "", tkEmboss, setToggle, wfEmboss),
	wcorner("toggle_button.corners.top_left", "", setToggle, CnrTL),
	wcorner("toggle_button.corners.top_right", "", setToggle, CnrTR),
	wcorner("toggle_button.corners.bottom_right", "", setToggle, CnrBR),
	wcorner("toggle_button.corners.bottom_left", "", setToggle, CnrBL),
	wkey("radio_button.border", "user_interface.wcol_radio.outline", tkColor, setRadio, colOutline),
	wkey("radio_button.border.selected", "user_interface.wcol_radio.outline_sel", tkColor, setRadio, colOutlineSel),
	wkey("radio_button.background", "user_interface.wcol_radio.inner", tkColor, setRadio, colInner),
	wkey("radio_button.background.selected", "user_interface.wcol_radio.inner_sel", tkColor, setRadio, colInnerSel),
	wkey("radio_button.fill", "user_interface.wcol_radio.item", tkColor, setRadio, colItem),
	wkey("radio_button.text", "user_interface.wcol_radio.text", tkColor, setRadio, colText),
	wkey("radio_button.text.selected", "user_interface.wcol_radio.text_sel", tkColor, setRadio, colTextSel),
	wkey("radio_button.gradient.enabled", "user_interface.wcol_radio.show_shaded", tkFlag, setRadio, wfShaded),
	wkey("radio_button.gradient.top", "user_interface.wcol_radio.shadetop", tkShort, setRadio, wfShadetop),
	wkey("radio_button.gradient.bottom", "user_interface.wcol_radio.shadedown", tkShort, setRadio, wfShadedown),
	wkey("radio_button.roundness", "user_interface.wcol_radio.roundness", tkFloat, setRadio, wfRoundness),
	wkey("radio_button.border.width", "", tkBorder, setRadio, wfBorder),
	wkey("radio_button.emboss.enabled", "", tkEmboss, setRadio, wfEmboss),
	wcorner("radio_button.corners.top_left", "", setRadio, CnrTL),
	wcorner("radio_button.corners.top_right", "", setRadio, CnrTR),
	wcorner("radio_button.corners.bottom_right", "", setRadio, CnrBR),
	wcorner("radio_button.corners.bottom_left", "", setRadio, CnrBL),
	wkey("checkbox.border", "user_interface.wcol_option.outline", tkColor, setOption, colOutline),
	wkey("checkbox.border.selected", "user_interface.wcol_option.outline_sel", tkColor, setOption, colOutlineSel),
	wkey("checkbox.background", "user_interface.wcol_option.inner", tkColor, setOption, colInner),
	wkey("checkbox.background.selected", "user_interface.wcol_option.inner_sel", tkColor, setOption, colInnerSel),
	wkey("checkbox.fill", "user_interface.wcol_option.item", tkColor, setOption, colItem),
	wkey("checkbox.text", "user_interface.wcol_option.text", tkColor, setOption, colText),
	wkey("checkbox.text.selected", "user_interface.wcol_option.text_sel", tkColor, setOption, colTextSel),
	wkey("checkbox.gradient.enabled", "user_interface.wcol_option.show_shaded", tkFlag, setOption, wfShaded),
	wkey("checkbox.gradient.top", "user_interface.wcol_option.shadetop", tkShort, setOption, wfShadetop),
	wkey("checkbox.gradient.bottom", "user_interface.wcol_option.shadedown", tkShort, setOption, wfShadedown),
	wkey("checkbox.roundness", "user_interface.wcol_option.roundness", tkFloat, setOption, wfRoundness),
	wkey("checkbox.border.width", "", tkBorder, setOption, wfBorder),
	wkey("checkbox.emboss.enabled", "", tkEmboss, setOption, wfEmboss),
	wcorner("checkbox.corners.top_left", "", setOption, CnrTL),
	wcorner("checkbox.corners.top_right", "", setOption, CnrTR),
	wcorner("checkbox.corners.bottom_right", "", setOption, CnrBR),
	wcorner("checkbox.corners.bottom_left", "", setOption, CnrBL),
	wkey("text_field.border", "user_interface.wcol_text.outline", tkColor, setTextfield, colOutline),
	wkey("text_field.border.selected", "user_interface.wcol_text.outline_sel", tkColor, setTextfield, colOutlineSel),
	wkey("text_field.background", "user_interface.wcol_text.inner", tkColor, setTextfield, colInner),
	wkey("text_field.background.selected", "user_interface.wcol_text.inner_sel", tkColor, setTextfield, colInnerSel),
	wkey("text_field.fill", "user_interface.wcol_text.item", tkColor, setTextfield, colItem),
	wkey("text_field.text", "user_interface.wcol_text.text", tkColor, setTextfield, colText),
	wkey("text_field.text.selected", "user_interface.wcol_text.text_sel", tkColor, setTextfield, colTextSel),
	wkey("text_field.gradient.enabled", "user_interface.wcol_text.show_shaded", tkFlag, setTextfield, wfShaded),
	wkey("text_field.gradient.top", "user_interface.wcol_text.shadetop", tkShort, setTextfield, wfShadetop),
	wkey("text_field.gradient.bottom", "user_interface.wcol_text.shadedown", tkShort, setTextfield, wfShadedown),
	wkey("text_field.roundness", "user_interface.wcol_text.roundness", tkFloat, setTextfield, wfRoundness),
	wkey("text_field.border.width", "", tkBorder, setTextfield, wfBorder),
	wkey("text_field.emboss.enabled", "", tkEmboss, setTextfield, wfEmboss),
	wcorner("text_field.corners.top_left", "", setTextfield, CnrTL),
	wcorner("text_field.corners.top_right", "", setTextfield, CnrTR),
	wcorner("text_field.corners.bottom_right", "", setTextfield, CnrBR),
	wcorner("text_field.corners.bottom_left", "", setTextfield, CnrBL),
	wkey("number_field.border", "user_interface.wcol_num.outline", tkColor, setNumber, colOutline),
	wkey("number_field.border.selected", "user_interface.wcol_num.outline_sel", tkColor, setNumber, colOutlineSel),
	wkey("number_field.background", "user_interface.wcol_num.inner", tkColor, setNumber, colInner),
	wkey("number_field.background.selected", "user_interface.wcol_num.inner_sel", tkColor, setNumber, colInnerSel),
	wkey("number_field.fill", "user_interface.wcol_num.item", tkColor, setNumber, colItem),
	wkey("number_field.text", "user_interface.wcol_num.text", tkColor, setNumber, colText),
	wkey("number_field.text.selected", "user_interface.wcol_num.text_sel", tkColor, setNumber, colTextSel),
	wkey("number_field.gradient.enabled", "user_interface.wcol_num.show_shaded", tkFlag, setNumber, wfShaded),
	wkey("number_field.gradient.top", "user_interface.wcol_num.shadetop", tkShort, setNumber, wfShadetop),
	wkey("number_field.gradient.bottom", "user_interface.wcol_num.shadedown", tkShort, setNumber, wfShadedown),
	wkey("number_field.roundness", "user_interface.wcol_num.roundness", tkFloat, setNumber, wfRoundness),
	wkey("number_field.border.width", "", tkBorder, setNumber, wfBorder),
	wkey("number_field.emboss.enabled", "", tkEmboss, setNumber, wfEmboss),
	wcorner("number_field.corners.top_left", "", setNumber, CnrTL),
	wcorner("number_field.corners.top_right", "", setNumber, CnrTR),
	wcorner("number_field.corners.bottom_right", "", setNumber, CnrBR),
	wcorner("number_field.corners.bottom_left", "", setNumber, CnrBL),
	wkey("slider.border", "user_interface.wcol_numslider.outline", tkColor, setNumslider, colOutline),
	wkey("slider.border.selected", "user_interface.wcol_numslider.outline_sel", tkColor, setNumslider, colOutlineSel),
	wkey("slider.background", "user_interface.wcol_numslider.inner", tkColor, setNumslider, colInner),
	wkey("slider.background.selected", "user_interface.wcol_numslider.inner_sel", tkColor, setNumslider, colInnerSel),
	wkey("slider.fill", "user_interface.wcol_numslider.item", tkColor, setNumslider, colItem),
	wkey("slider.text", "user_interface.wcol_numslider.text", tkColor, setNumslider, colText),
	wkey("slider.text.selected", "user_interface.wcol_numslider.text_sel", tkColor, setNumslider, colTextSel),
	wkey("slider.gradient.enabled", "user_interface.wcol_numslider.show_shaded", tkFlag, setNumslider, wfShaded),
	wkey("slider.gradient.top", "user_interface.wcol_numslider.shadetop", tkShort, setNumslider, wfShadetop),
	wkey("slider.gradient.bottom", "user_interface.wcol_numslider.shadedown", tkShort, setNumslider, wfShadedown),
	wkey("slider.roundness", "user_interface.wcol_numslider.roundness", tkFloat, setNumslider, wfRoundness),
	wkey("slider.border.width", "", tkBorder, setNumslider, wfBorder),
	wkey("slider.emboss.enabled", "", tkEmboss, setNumslider, wfEmboss),
	wcorner("slider.corners.top_left", "", setNumslider, CnrTL),
	wcorner("slider.corners.top_right", "", setNumslider, CnrTR),
	wcorner("slider.corners.bottom_right", "", setNumslider, CnrBR),
	wcorner("slider.corners.bottom_left", "", setNumslider, CnrBL),
	wkey("menu.border", "user_interface.wcol_menu.outline", tkColor, setMenu, colOutline),
	wkey("menu.border.selected", "user_interface.wcol_menu.outline_sel", tkColor, setMenu, colOutlineSel),
	wkey("menu.background", "user_interface.wcol_menu.inner", tkColor, setMenu, colInner),
	wkey("menu.background.selected", "user_interface.wcol_menu.inner_sel", tkColor, setMenu, colInnerSel),
	wkey("menu.fill", "user_interface.wcol_menu.item", tkColor, setMenu, colItem),
	wkey("menu.text", "user_interface.wcol_menu.text", tkColor, setMenu, colText),
	wkey("menu.text.selected", "user_interface.wcol_menu.text_sel", tkColor, setMenu, colTextSel),
	wkey("menu.gradient.enabled", "user_interface.wcol_menu.show_shaded", tkFlag, setMenu, wfShaded),
	wkey("menu.gradient.top", "user_interface.wcol_menu.shadetop", tkShort, setMenu, wfShadetop),
	wkey("menu.gradient.bottom", "user_interface.wcol_menu.shadedown", tkShort, setMenu, wfShadedown),
	wkey("menu.roundness", "user_interface.wcol_menu.roundness", tkFloat, setMenu, wfRoundness),
	wkey("menu.border.width", "", tkBorder, setMenu, wfBorder),
	wkey("menu.emboss.enabled", "", tkEmboss, setMenu, wfEmboss),
	wcorner("menu.corners.top_left", "", setMenu, CnrTL),
	wcorner("menu.corners.top_right", "", setMenu, CnrTR),
	wcorner("menu.corners.bottom_right", "", setMenu, CnrBR),
	wcorner("menu.corners.bottom_left", "", setMenu, CnrBL),
	wkey("dropdown.border", "user_interface.wcol_pulldown.outline", tkColor, setPulldown, colOutline),
	wkey("dropdown.border.selected", "user_interface.wcol_pulldown.outline_sel", tkColor, setPulldown, colOutlineSel),
	wkey("dropdown.background", "user_interface.wcol_pulldown.inner", tkColor, setPulldown, colInner),
	wkey("dropdown.background.selected", "user_interface.wcol_pulldown.inner_sel", tkColor, setPulldown, colInnerSel),
	wkey("dropdown.fill", "user_interface.wcol_pulldown.item", tkColor, setPulldown, colItem),
	wkey("dropdown.text", "user_interface.wcol_pulldown.text", tkColor, setPulldown, colText),
	wkey("dropdown.text.selected", "user_interface.wcol_pulldown.text_sel", tkColor, setPulldown, colTextSel),
	wkey("dropdown.gradient.enabled", "user_interface.wcol_pulldown.show_shaded", tkFlag, setPulldown, wfShaded),
	wkey("dropdown.gradient.top", "user_interface.wcol_pulldown.shadetop", tkShort, setPulldown, wfShadetop),
	wkey("dropdown.gradient.bottom", "user_interface.wcol_pulldown.shadedown", tkShort, setPulldown, wfShadedown),
	wkey("dropdown.roundness", "user_interface.wcol_pulldown.roundness", tkFloat, setPulldown, wfRoundness),
	wkey("dropdown.border.width", "", tkBorder, setPulldown, wfBorder),
	wkey("dropdown.emboss.enabled", "", tkEmboss, setPulldown, wfEmboss),
	wcorner("dropdown.corners.top_left", "", setPulldown, CnrTL),
	wcorner("dropdown.corners.top_right", "", setPulldown, CnrTR),
	wcorner("dropdown.corners.bottom_right", "", setPulldown, CnrBR),
	wcorner("dropdown.corners.bottom_left", "", setPulldown, CnrBL),
	wkey("popup.border", "user_interface.wcol_menu_back.outline", tkColor, setMenuBack, colOutline),
	wkey("popup.border.selected", "user_interface.wcol_menu_back.outline_sel", tkColor, setMenuBack, colOutlineSel),
	wkey("popup.background", "user_interface.wcol_menu_back.inner", tkColor, setMenuBack, colInner),
	wkey("popup.background.selected", "user_interface.wcol_menu_back.inner_sel", tkColor, setMenuBack, colInnerSel),
	wkey("popup.fill", "user_interface.wcol_menu_back.item", tkColor, setMenuBack, colItem),
	wkey("popup.text", "user_interface.wcol_menu_back.text", tkColor, setMenuBack, colText),
	wkey("popup.text.selected", "user_interface.wcol_menu_back.text_sel", tkColor, setMenuBack, colTextSel),
	wkey("popup.gradient.enabled", "user_interface.wcol_menu_back.show_shaded", tkFlag, setMenuBack, wfShaded),
	wkey("popup.gradient.top", "user_interface.wcol_menu_back.shadetop", tkShort, setMenuBack, wfShadetop),
	wkey("popup.gradient.bottom", "user_interface.wcol_menu_back.shadedown", tkShort, setMenuBack, wfShadedown),
	wkey("popup.roundness", "user_interface.wcol_menu_back.roundness", tkFloat, setMenuBack, wfRoundness),
	wkey("popup.border.width", "", tkBorder, setMenuBack, wfBorder),
	wkey("popup.emboss.enabled", "", tkEmboss, setMenuBack, wfEmboss),
	wcorner("popup.corners.top_left", "", setMenuBack, CnrTL),
	wcorner("popup.corners.top_right", "", setMenuBack, CnrTR),
	wcorner("popup.corners.bottom_right", "", setMenuBack, CnrBR),
	wcorner("popup.corners.bottom_left", "", setMenuBack, CnrBL),
	wkey("menu_item.border", "user_interface.wcol_menu_item.outline", tkColor, setMenuItem, colOutline),
	wkey("menu_item.border.selected", "user_interface.wcol_menu_item.outline_sel", tkColor, setMenuItem, colOutlineSel),
	wkey("menu_item.background", "user_interface.wcol_menu_item.inner", tkColor, setMenuItem, colInner),
	wkey("menu_item.background.selected", "user_interface.wcol_menu_item.inner_sel", tkColor, setMenuItem, colInnerSel),
	wkey("menu_item.fill", "user_interface.wcol_menu_item.item", tkColor, setMenuItem, colItem),
	wkey("menu_item.text", "user_interface.wcol_menu_item.text", tkColor, setMenuItem, colText),
	wkey("menu_item.text.selected", "user_interface.wcol_menu_item.text_sel", tkColor, setMenuItem, colTextSel),
	wkey("menu_item.gradient.enabled", "user_interface.wcol_menu_item.show_shaded", tkFlag, setMenuItem, wfShaded),
	wkey("menu_item.gradient.top", "user_interface.wcol_menu_item.shadetop", tkShort, setMenuItem, wfShadetop),
	wkey("menu_item.gradient.bottom", "user_interface.wcol_menu_item.shadedown", tkShort, setMenuItem, wfShadedown),
	wkey("menu_item.roundness", "user_interface.wcol_menu_item.roundness", tkFloat, setMenuItem, wfRoundness),
	wkey("menu_item.border.width", "", tkBorder, setMenuItem, wfBorder),
	wkey("menu_item.emboss.enabled", "", tkEmboss, setMenuItem, wfEmboss),
	wcorner("menu_item.corners.top_left", "", setMenuItem, CnrTL),
	wcorner("menu_item.corners.top_right", "", setMenuItem, CnrTR),
	wcorner("menu_item.corners.bottom_right", "", setMenuItem, CnrBR),
	wcorner("menu_item.corners.bottom_left", "", setMenuItem, CnrBL),
	wkey("list_item.border", "user_interface.wcol_list_item.outline", tkColor, setListItem, colOutline),
	wkey("list_item.border.selected", "user_interface.wcol_list_item.outline_sel", tkColor, setListItem, colOutlineSel),
	wkey("list_item.background", "user_interface.wcol_list_item.inner", tkColor, setListItem, colInner),
	wkey("list_item.background.selected", "user_interface.wcol_list_item.inner_sel", tkColor, setListItem, colInnerSel),
	wkey("list_item.fill", "user_interface.wcol_list_item.item", tkColor, setListItem, colItem),
	wkey("list_item.text", "user_interface.wcol_list_item.text", tkColor, setListItem, colText),
	wkey("list_item.text.selected", "user_interface.wcol_list_item.text_sel", tkColor, setListItem, colTextSel),
	wkey("list_item.gradient.enabled", "user_interface.wcol_list_item.show_shaded", tkFlag, setListItem, wfShaded),
	wkey("list_item.gradient.top", "user_interface.wcol_list_item.shadetop", tkShort, setListItem, wfShadetop),
	wkey("list_item.gradient.bottom", "user_interface.wcol_list_item.shadedown", tkShort, setListItem, wfShadedown),
	wkey("list_item.roundness", "user_interface.wcol_list_item.roundness", tkFloat, setListItem, wfRoundness),
	wkey("list_item.border.width", "", tkBorder, setListItem, wfBorder),
	wkey("list_item.emboss.enabled", "", tkEmboss, setListItem, wfEmboss),
	wcorner("list_item.corners.top_left", "", setListItem, CnrTL),
	wcorner("list_item.corners.top_right", "", setListItem, CnrTR),
	wcorner("list_item.corners.bottom_right", "", setListItem, CnrBR),
	wcorner("list_item.corners.bottom_left", "", setListItem, CnrBL),
	wkey("box.border", "user_interface.wcol_box.outline", tkColor, setBox, colOutline),
	wkey("box.border.selected", "user_interface.wcol_box.outline_sel", tkColor, setBox, colOutlineSel),
	wkey("box.background", "user_interface.wcol_box.inner", tkColor, setBox, colInner),
	wkey("box.background.selected", "user_interface.wcol_box.inner_sel", tkColor, setBox, colInnerSel),
	wkey("box.fill", "user_interface.wcol_box.item", tkColor, setBox, colItem),
	wkey("box.text", "user_interface.wcol_box.text", tkColor, setBox, colText),
	wkey("box.text.selected", "user_interface.wcol_box.text_sel", tkColor, setBox, colTextSel),
	wkey("box.gradient.enabled", "user_interface.wcol_box.show_shaded", tkFlag, setBox, wfShaded),
	wkey("box.gradient.top", "user_interface.wcol_box.shadetop", tkShort, setBox, wfShadetop),
	wkey("box.gradient.bottom", "user_interface.wcol_box.shadedown", tkShort, setBox, wfShadedown),
	wkey("box.roundness", "user_interface.wcol_box.roundness", tkFloat, setBox, wfRoundness),
	wkey("box.border.width", "", tkBorder, setBox, wfBorder),
	wkey("box.emboss.enabled", "", tkEmboss, setBox, wfEmboss),
	wcorner("box.corners.top_left", "", setBox, CnrTL),
	wcorner("box.corners.top_right", "", setBox, CnrTR),
	wcorner("box.corners.bottom_right", "", setBox, CnrBR),
	wcorner("box.corners.bottom_left", "", setBox, CnrBL),
	wkey("scrollbar.border", "user_interface.wcol_scroll.outline", tkColor, setScroll, colOutline),
	wkey("scrollbar.border.selected", "user_interface.wcol_scroll.outline_sel", tkColor, setScroll, colOutlineSel),
	wkey("scrollbar.background", "user_interface.wcol_scroll.inner", tkColor, setScroll, colInner),
	wkey("scrollbar.background.selected", "user_interface.wcol_scroll.inner_sel", tkColor, setScroll, colInnerSel),
	wkey("scrollbar.fill", "user_interface.wcol_scroll.item", tkColor, setScroll, colItem),
	wkey("scrollbar.text", "user_interface.wcol_scroll.text", tkColor, setScroll, colText),
	wkey("scrollbar.text.selected", "user_interface.wcol_scroll.text_sel", tkColor, setScroll, colTextSel),
	wkey("scrollbar.gradient.enabled", "user_interface.wcol_scroll.show_shaded", tkFlag, setScroll, wfShaded),
	wkey("scrollbar.gradient.top", "user_interface.wcol_scroll.shadetop", tkShort, setScroll, wfShadetop),
	wkey("scrollbar.gradient.bottom", "user_interface.wcol_scroll.shadedown", tkShort, setScroll, wfShadedown),
	wkey("scrollbar.roundness", "user_interface.wcol_scroll.roundness", tkFloat, setScroll, wfRoundness),
	wkey("scrollbar.border.width", "", tkBorder, setScroll, wfBorder),
	wkey("scrollbar.emboss.enabled", "", tkEmboss, setScroll, wfEmboss),
	wcorner("scrollbar.corners.top_left", "", setScroll, CnrTL),
	wcorner("scrollbar.corners.top_right", "", setScroll, CnrTR),
	wcorner("scrollbar.corners.bottom_right", "", setScroll, CnrBR),
	wcorner("scrollbar.corners.bottom_left", "", setScroll, CnrBL),
	wkey("progress_bar.border", "user_interface.wcol_progress.outline", tkColor, setProgress, colOutline),
	wkey("progress_bar.border.selected", "user_interface.wcol_progress.outline_sel", tkColor, setProgress, colOutlineSel),
	wkey("progress_bar.background", "user_interface.wcol_progress.inner", tkColor, setProgress, colInner),
	wkey("progress_bar.background.selected", "user_interface.wcol_progress.inner_sel", tkColor, setProgress, colInnerSel),
	wkey("progress_bar.fill", "user_interface.wcol_progress.item", tkColor, setProgress, colItem),
	wkey("progress_bar.text", "user_interface.wcol_progress.text", tkColor, setProgress, colText),
	wkey("progress_bar.text.selected", "user_interface.wcol_progress.text_sel", tkColor, setProgress, colTextSel),
	wkey("progress_bar.gradient.enabled", "user_interface.wcol_progress.show_shaded", tkFlag, setProgress, wfShaded),
	wkey("progress_bar.gradient.top", "user_interface.wcol_progress.shadetop", tkShort, setProgress, wfShadetop),
	wkey("progress_bar.gradient.bottom", "user_interface.wcol_progress.shadedown", tkShort, setProgress, wfShadedown),
	wkey("progress_bar.roundness", "user_interface.wcol_progress.roundness", tkFloat, setProgress, wfRoundness),
	wkey("progress_bar.border.width", "", tkBorder, setProgress, wfBorder),
	wkey("progress_bar.emboss.enabled", "", tkEmboss, setProgress, wfEmboss),
	wcorner("progress_bar.corners.top_left", "", setProgress, CnrTL),
	wcorner("progress_bar.corners.top_right", "", setProgress, CnrTR),
	wcorner("progress_bar.corners.bottom_right", "", setProgress, CnrBR),
	wcorner("progress_bar.corners.bottom_left", "", setProgress, CnrBL),
	wkey("tooltip.border", "user_interface.wcol_tooltip.outline", tkColor, setTooltip, colOutline),
	wkey("tooltip.border.selected", "user_interface.wcol_tooltip.outline_sel", tkColor, setTooltip, colOutlineSel),
	wkey("tooltip.background", "user_interface.wcol_tooltip.inner", tkColor, setTooltip, colInner),
	wkey("tooltip.background.selected", "user_interface.wcol_tooltip.inner_sel", tkColor, setTooltip, colInnerSel),
	wkey("tooltip.fill", "user_interface.wcol_tooltip.item", tkColor, setTooltip, colItem),
	wkey("tooltip.text", "user_interface.wcol_tooltip.text", tkColor, setTooltip, colText),
	wkey("tooltip.text.selected", "user_interface.wcol_tooltip.text_sel", tkColor, setTooltip, colTextSel),
	wkey("tooltip.gradient.enabled", "user_interface.wcol_tooltip.show_shaded", tkFlag, setTooltip, wfShaded),
	wkey("tooltip.gradient.top", "user_interface.wcol_tooltip.shadetop", tkShort, setTooltip, wfShadetop),
	wkey("tooltip.gradient.bottom", "user_interface.wcol_tooltip.shadedown", tkShort, setTooltip, wfShadedown),
	wkey("tooltip.roundness", "user_interface.wcol_tooltip.roundness", tkFloat, setTooltip, wfRoundness),
	wkey("tooltip.border.width", "", tkBorder, setTooltip, wfBorder),
	wkey("tooltip.emboss.enabled", "", tkEmboss, setTooltip, wfEmboss),
	wcorner("tooltip.corners.top_left", "", setTooltip, CnrTL),
	wcorner("tooltip.corners.top_right", "", setTooltip, CnrTR),
	wcorner("tooltip.corners.bottom_right", "", setTooltip, CnrBR),
	wcorner("tooltip.corners.bottom_left", "", setTooltip, CnrBL),
	wkey("tab.border", "user_interface.wcol_tab.outline", tkColor, setTab, colOutline),
	wkey("tab.border.selected", "user_interface.wcol_tab.outline_sel", tkColor, setTab, colOutlineSel),
	wkey("tab.background", "user_interface.wcol_tab.inner", tkColor, setTab, colInner),
	wkey("tab.background.selected", "user_interface.wcol_tab.inner_sel", tkColor, setTab, colInnerSel),
	wkey("tab.fill", "user_interface.wcol_tab.item", tkColor, setTab, colItem),
	wkey("tab.text", "user_interface.wcol_tab.text", tkColor, setTab, colText),
	wkey("tab.text.selected", "user_interface.wcol_tab.text_sel", tkColor, setTab, colTextSel),
	wkey("tab.gradient.enabled", "user_interface.wcol_tab.show_shaded", tkFlag, setTab, wfShaded),
	wkey("tab.gradient.top", "user_interface.wcol_tab.shadetop", tkShort, setTab, wfShadetop),
	wkey("tab.gradient.bottom", "user_interface.wcol_tab.shadedown", tkShort, setTab, wfShadedown),
	wkey("tab.roundness", "user_interface.wcol_tab.roundness", tkFloat, setTab, wfRoundness),
	wkey("tab.border.width", "", tkBorder, setTab, wfBorder),
	wkey("tab.emboss.enabled", "", tkEmboss, setTab, wfEmboss),
	wcorner("tab.corners.top_left", "", setTab, CnrTL),
	wcorner("tab.corners.top_right", "", setTab, CnrTR),
	wcorner("tab.corners.bottom_right", "", setTab, CnrBR),
	wcorner("tab.corners.bottom_left", "", setTab, CnrBL),
	wkey("pie_menu.border", "user_interface.wcol_pie_menu.outline", tkColor, setPieMenu, colOutline),
	wkey("pie_menu.border.selected", "user_interface.wcol_pie_menu.outline_sel", tkColor, setPieMenu, colOutlineSel),
	wkey("pie_menu.background", "user_interface.wcol_pie_menu.inner", tkColor, setPieMenu, colInner),
	wkey("pie_menu.background.selected", "user_interface.wcol_pie_menu.inner_sel", tkColor, setPieMenu, colInnerSel),
	wkey("pie_menu.fill", "user_interface.wcol_pie_menu.item", tkColor, setPieMenu, colItem),
	wkey("pie_menu.text", "user_interface.wcol_pie_menu.text", tkColor, setPieMenu, colText),
	wkey("pie_menu.text.selected", "user_interface.wcol_pie_menu.text_sel", tkColor, setPieMenu, colTextSel),
	wkey("pie_menu.gradient.enabled", "user_interface.wcol_pie_menu.show_shaded", tkFlag, setPieMenu, wfShaded),
	wkey("pie_menu.gradient.top", "user_interface.wcol_pie_menu.shadetop", tkShort, setPieMenu, wfShadetop),
	wkey("pie_menu.gradient.bottom", "user_interface.wcol_pie_menu.shadedown", tkShort, setPieMenu, wfShadedown),
	wkey("pie_menu.roundness", "user_interface.wcol_pie_menu.roundness", tkFloat, setPieMenu, wfRoundness),
	wkey("pie_menu.border.width", "", tkBorder, setPieMenu, wfBorder),
	wkey("pie_menu.emboss.enabled", "", tkEmboss, setPieMenu, wfEmboss),
	wcorner("pie_menu.corners.top_left", "", setPieMenu, CnrTL),
	wcorner("pie_menu.corners.top_right", "", setPieMenu, CnrTR),
	wcorner("pie_menu.corners.bottom_right", "", setPieMenu, CnrBR),
	wcorner("pie_menu.corners.bottom_left", "", setPieMenu, CnrBL),
	wkey("curve.border", "", tkColor, setCurve, colOutline),
	wkey("curve.border.selected", "", tkColor, setCurve, colOutlineSel),
	wkey("curve.background", "", tkColor, setCurve, colInner),
	wkey("curve.background.selected", "", tkColor, setCurve, colInnerSel),
	wkey("curve.fill", "", tkColor, setCurve, colItem),
	wkey("curve.text", "", tkColor, setCurve, colText),
	wkey("curve.text.selected", "", tkColor, setCurve, colTextSel),
	wkey("curve.gradient.enabled", "", tkFlag, setCurve, wfShaded),
	wkey("curve.gradient.top", "", tkShort, setCurve, wfShadetop),
	wkey("curve.gradient.bottom", "", tkShort, setCurve, wfShadedown),
	wkey("curve.roundness", "", tkFloat, setCurve, wfRoundness),
	wkey("curve.border.width", "", tkBorder, setCurve, wfBorder),
	wkey("curve.emboss.enabled", "", tkEmboss, setCurve, wfEmboss),
	wcorner("curve.corners.top_left", "", setCurve, CnrTL),
	wcorner("curve.corners.top_right", "", setCurve, CnrTR),
	wcorner("curve.corners.bottom_right", "", setCurve, CnrBR),
	wcorner("curve.corners.bottom_left", "", setCurve, CnrBL),
	tkey("region.background", "", tkColor, thRegionBg),
	tkey("header.background", "", tkColor, thHeaderBg),
	tkey("tab_bar.background", "", tkColor, thTabsBg),
	tkey("panel.header", "user_interface.panel_header", tkColor, thPanelHeader),
	tkey("panel.background", "user_interface.panel_back", tkColor, thPanelBack),
	tkey("panel.sub_background", "user_interface.panel_sub_back", tkColor, thPanelSubBack),
	tkey("panel.border", "user_interface.panel_outline", tkColor, thPanelOutline),
	tkey("text", "", tkColor, thText),
	tkey("text.highlight", "", tkColor, thTextHi),
	tkey("widget.emboss", "user_interface.widget_emboss", tkColor, thEmboss),
	tkey("caret", "user_interface.widget_text_cursor", tkColor, thCursor),
	tkey("selection.background", "", tkColor, thSelection),
	tkey("menu.shadow.strength", "user_interface.menu_shadow_fac", tkFloat, tnMenuShadowFac),
	tkey("menu.shadow.size", "user_interface.menu_shadow_width", tkInt, tnMenuShadowWidth),
	tkey("panel.roundness", "user_interface.panel_roundness", tkFloat, tnPanelRoundness),
	tkey("file_browser.space.background", "file_browser.space.back", tkColor, thFileBack),
	tkey("file_browser.space.text", "file_browser.space.text", tkColor, thFileText),
	tkey("file_browser.space.header", "file_browser.space.header", tkColor, thFileHeader),
	tkey("file_browser.row_alternate", "file_browser.row_alternate", tkColor, thFileRowAlternate),
	tkey("node_editor.space.background", "node_editor.space.back", tkColor, thNodeBack),
	tkey("node_editor.grid", "node_editor.grid", tkColor, thNodeGrid),
	tkey("node_editor.wire", "node_editor.wire", tkColor, thNodeWire),
	tkey("node_editor.node.body", "", tkColor, thNodeBody),
	tkey("node_editor.node_outline", "node_editor.node_outline", tkColor, thNodeOutline),
	tkey("node_editor.node.selected", "node_editor.node_selected", tkColor, thNodeSelected),
	tkey("node_editor.node.active", "node_editor.node_active", tkColor, thNodeActive),
	tkey("area_header.background", "", tkColor, thAreaHeader),
	tkey("editor.border", "user_interface.editor_border", tkColor, thEditorBorder),
	tkey("editor.outline", "user_interface.editor_outline", tkColor, thEditorOutline),
	tkey("editor.outline.active", "user_interface.editor_outline_active", tkColor, thEditorOutlineActive),
}

type themeAlias struct {
	name    string
	targets []string
}

var themeAliases = []themeAlias{
	{name: "background", targets: []string{"region.background"}},
	{name: "foreground", targets: []string{"text", "button.text", "tool_button.text", "toggle_button.text", "radio_button.text", "checkbox.text", "number_field.text", "slider.text", "text_field.text", "menu.text", "dropdown.text", "menu_item.text", "list_item.text", "box.text", "progress_bar.text", "tab.text"}},
	{name: "border", targets: []string{"box.border", "button.border", "checkbox.border", "dropdown.border", "list_item.border", "menu.border", "menu_item.border", "number_field.border", "pie_menu.border", "popup.border", "progress_bar.border", "radio_button.border", "scrollbar.border", "slider.border", "tab.border", "text_field.border", "toggle_button.border", "tool_button.border", "tooltip.border", "panel.border"}},
	{name: "primary.background", targets: []string{"box.background.selected", "button.background.selected", "checkbox.background.selected", "dropdown.background.selected", "list_item.background.selected", "menu.background.selected", "menu_item.background.selected", "number_field.background.selected", "pie_menu.background.selected", "popup.background.selected", "progress_bar.background.selected", "radio_button.background.selected", "scrollbar.background.selected", "slider.background.selected", "tab.background.selected", "text_field.background.selected", "toggle_button.background.selected", "tool_button.background.selected", "tooltip.background.selected", "number_field.fill", "slider.fill", "progress_bar.fill"}},
	{name: "primary.foreground", targets: []string{"box.text.selected", "button.text.selected", "checkbox.text.selected", "dropdown.text.selected", "list_item.text.selected", "menu.text.selected", "menu_item.text.selected", "number_field.text.selected", "pie_menu.text.selected", "popup.text.selected", "progress_bar.text.selected", "radio_button.text.selected", "scrollbar.text.selected", "slider.text.selected", "tab.text.selected", "text_field.text.selected", "toggle_button.text.selected", "tool_button.text.selected", "tooltip.text.selected"}},
	{name: "secondary.background", targets: []string{"button.background", "tool_button.background", "toggle_button.background", "radio_button.background", "checkbox.background", "number_field.background", "slider.background"}},
	{name: "secondary.foreground", targets: []string{"button.text", "tool_button.text", "toggle_button.text", "radio_button.text", "checkbox.text", "number_field.text", "slider.text"}},
	{name: "accent.background", targets: []string{"menu_item.background.selected", "dropdown.background.selected", "list_item.background.selected"}},
	{name: "accent.foreground", targets: []string{"menu_item.text.selected", "dropdown.text.selected", "list_item.text.selected"}},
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

func findThemeKey(key string) *themeKey {
	if key == "" {
		return nil
	}
	for i := range themeKeys {
		k := &themeKeys[i]
		if key == k.name || (k.blender != "" && key == k.blender) {
			return k
		}
	}
	return nil
}

func findThemeAlias(key string) []string {
	for i := range themeAliases {
		if key == themeAliases[i].name {
			return themeAliases[i].targets
		}
	}
	return nil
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
	case setMenu:
		return &t.Menu
	case setPulldown:
		return &t.Pulldown
	case setMenuBack:
		return &t.MenuBack
	case setMenuItem:
		return &t.MenuItem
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
	case setTab:
		return &t.Tab
	case setPieMenu:
		return &t.PieMenu
	case setCurve:
		return &t.Curve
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

func themeKeyColor(t *Theme, k *themeKey) *[4]uint8 {
	if k.set >= 0 {
		return wcolColor(themeWCol(t, k.set), k.field)
	}
	return themeColorPtr(t, k.field)
}

func themeKeySetColor(t *Theme, k *themeKey, c [4]uint8) bool {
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

// key_is_fraction: widget roundness and menu shadow strength stay in 0..1.
func themeKeyIsFraction(k *themeKey) bool {
	return k.name == "menu.shadow.strength" || strings.HasSuffix(k.name, ".roundness")
}

func themeKeyGetNum(t *Theme, k *themeKey) (float64, bool) {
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
		}
		return 0, false
	}
	switch k.kind {
	case tkFloat:
		if k.field == tnMenuShadowFac {
			return float64(t.MenuShadowFac), true
		}
		return float64(t.PanelRoundness), true
	case tkInt:
		return float64(t.MenuShadowWidth), true
	}
	return 0, false
}

func themeBoolNum(b bool) float64 {
	if b {
		return 1
	}
	return 0
}

func clamp64(v, lo, hi float64) float64 {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}

func themeKeySetNum(t *Theme, k *themeKey, v float64) bool {
	if math.IsInf(v, 0) || math.IsNaN(v) {
		return false
	}
	if k.set >= 0 {
		w := themeWCol(t, k.set)
		switch k.kind {
		case tkFloat:
			f := clamp64(v, -1e9, 1e9)
			if themeKeyIsFraction(k) {
				f = clamp64(v, 0, 1)
			}
			w.Roundness = float32(f)
			return true
		case tkShort:
			s := int16(math.Round(clamp64(v, -32768, 32767)))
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
			w.BorderExtra = float32(clamp64(v, 0, 16) - 1)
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
		}
		return false
	}
	switch k.kind {
	case tkFloat:
		f := clamp64(v, -1e9, 1e9)
		if themeKeyIsFraction(k) {
			f = clamp64(v, 0, 1)
		}
		if k.field == tnMenuShadowFac {
			t.MenuShadowFac = float32(f)
		} else {
			t.PanelRoundness = float32(f)
		}
		return true
	case tkInt:
		if k.name == "menu.shadow.size" {
			v = clamp64(v, 0, 200)
		}
		t.MenuShadowWidth = int(math.Round(clamp64(v, -1e9, 1e9)))
		return true
	}
	return false
}

// -- reading and setting single keys ----------------------------------

// ThemeColor is BK_theme_color: an active theme color by any key, as RGBA 0..1.
func ThemeColor(key string) ([4]float32, bool) {
	themeEnvInit()
	var zero [4]float32
	if key == "" {
		return zero, false
	}
	if slot, ok := shortThemeColorSlot(key); ok {
		return RGBA(*themeColorPtr(&activeTheme, slot)), true
	}
	if dot := strings.IndexByte(key, '.'); dot >= 0 {
		if set, ok := shortThemeSet(key[:dot]); ok {
			if field, ok := shortWColColor(key[dot+1:]); ok {
				return RGBA(*wcolColor(themeWCol(&activeTheme, set), field)), true
			}
		}
	}
	if k := findThemeKey(key); k != nil && k.kind == tkColor {
		return RGBA(*themeKeyColor(&activeTheme, k)), true
	}
	if e := themeCustomFind(activeDef, key); e != nil && e.isColor {
		return RGBA(e.color), true
	}
	return zero, false
}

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
	case "area_header":
		return thAreaHeader, true
	}
	return 0, false
}

func shortThemeSet(name string) (int, bool) {
	switch name {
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

// ThemeNum is BK_theme_num: an active theme number or custom key number.
func ThemeNum(key string) (float64, bool) {
	themeEnvInit()
	if k := findThemeKey(key); k != nil {
		return themeKeyGetNum(&activeTheme, k)
	}
	if e := themeCustomFind(activeDef, key); e != nil && !e.isColor {
		return e.num, true
	}
	return 0, false
}

// ThemeSetColor is BK_theme_set_color: set one active theme color.
func ThemeSetColor(key string, c [4]float32) bool {
	themeMarked = true
	k := findThemeKey(key)
	if k == nil {
		return false
	}
	b := [4]uint8{toByte(c[0]), toByte(c[1]), toByte(c[2]), toByte(c[3])}
	if !themeKeySetColor(&activeTheme, k, b) {
		return false
	}
	themeChanged()
	return true
}

// toByte is kit_theme.c's to_byte.
func toByte(v float32) uint8 {
	return uint8(clampf(v, 0, 1)*255 + 0.5)
}

// ThemeSetNum is BK_theme_set_num: set one active theme number.
func ThemeSetNum(key string, v float64) bool {
	themeMarked = true
	k := findThemeKey(key)
	if k == nil || math.IsInf(v, 0) || math.IsNaN(v) {
		return false
	}
	if !themeKeySetNum(&activeTheme, k, v) {
		return false
	}
	themeChanged()
	return true
}

// -- theme files ------------------------------------------------------

const (
	maxThemes  = 64
	maxEntries = 4096
	maxJSON    = 16 * 1024 * 1024
)

type themeEntry struct {
	key          *themeKey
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
	fontSet    bool
	fontSize   float32
	shadow     int // -1: not set
	radius     float32
	entries    []themeEntry
	custom     []themeEntry
	theme      Theme
}

var (
	registeredThemes []*themeDef
	activeDef        *themeDef
	themeError       string
	themeIgnored     int
	themeAdded       int
	appliedText      struct {
		font, size, shadow bool
	}
)

// ThemeError is BK_theme_error: the last load's message ("" when it worked).
func ThemeError() string { return themeError }

// ThemeIgnored is BK_theme_ignored: keys of the last load BUI has no use for.
func ThemeIgnored() int { return themeIgnored }

// ThemeAdded is BK_theme_load_json's count of added themes.
func ThemeAdded() int { return themeAdded }

// ThemeCount is BK_theme_count.
func ThemeCount() int { return len(registeredThemes) }

// ThemeAt is a registered theme materialized over its preset, nil past the end.
func ThemeAt(i int) *Theme {
	if i < 0 || i >= len(registeredThemes) {
		return nil
	}
	return &registeredThemes[i].theme
}

// ThemeNameAt is a registered theme's name, "" past the end.
func ThemeNameAt(i int) string {
	if i < 0 || i >= len(registeredThemes) {
		return ""
	}
	return registeredThemes[i].name
}

// ThemeMode is BK_theme_mode: the preset the active theme is based on.
func ThemeMode() string {
	themeEnvInit()
	if themeLight {
		return "light"
	}
	return "dark"
}

func setThemeError(msg string) {
	if len(msg) > 255 {
		msg = msg[:255]
	}
	themeError = msg
}

func setRegisteredTheme(name string) bool {
	for _, d := range registeredThemes {
		if strings.EqualFold(d.name, name) {
			applyThemeDef(d)
			return true
		}
	}
	return false
}

func themeLoadPreset(light bool) {
	themeLight = light
	if light {
		activeTheme = LightTheme
	} else {
		activeTheme = DarkTheme
	}
}

func resetAppliedText() {
	if appliedText.font {
		SetFont("")
	}
	if appliedText.size {
		SetFontSize(11)
	}
	if appliedText.shadow {
		SetTextShadow(true)
	}
	appliedText = struct{ font, size, shadow bool }{}
}

func themeChanged() {
	themeGen++
	MeasureReset()
	for _, ctx := range snapshotContexts() {
		if !ctx.ThemePinned {
			t := activeTheme
			ctx.Theme = &t
		}
		ctx.LayoutDirty = true
		ctx.FullDirty = true
		ctx.request()
	}
}

func applyThemeEntry(t *Theme, e *themeEntry) {
	if e.key != nil {
		if e.isColor {
			themeKeySetColor(t, e.key, e.color)
		} else {
			themeKeySetNum(t, e.key, e.num)
		}
		return
	}
	if !e.isColor {
		return
	}
	for _, target := range e.aliasTargets {
		if k := findThemeKey(target); k != nil {
			themeKeySetColor(t, k, e.color)
		}
	}
}

// applyThemeValues is apply_def's radius, short names, then exact keys.
func applyThemeValues(t *Theme, d *themeDef) {
	if d.radius >= 0 {
		for i := range themeKeys {
			k := &themeKeys[i]
			if k.kind == tkFloat && strings.Contains(k.name, ".roundness") &&
				!strings.HasPrefix(k.name, "panel.") {
				themeKeySetNum(t, k, float64(d.radius))
			}
		}
	}
	for i := range d.entries {
		if d.entries[i].key == nil {
			applyThemeEntry(t, &d.entries[i])
		}
	}
	for i := range d.entries {
		if d.entries[i].key != nil {
			applyThemeEntry(t, &d.entries[i])
		}
	}
}

func applyThemeDef(d *themeDef) {
	themeLoadPreset(d.light)
	resetAppliedText()
	appliedText.font = d.fontSet
	appliedText.size = d.fontSize > 0
	appliedText.shadow = d.shadow >= 0
	if d.fontSet {
		SetFont(d.fontFamily)
	}
	if d.fontSize > 0 {
		SetFontSize(d.fontSize)
	}
	if d.shadow >= 0 {
		SetTextShadow(d.shadow != 0)
	}
	applyThemeValues(&activeTheme, d)
	activeDef = d
	themeName = d.name
	themeChanged()
}

func materializeTheme(d *themeDef) Theme {
	var t Theme
	if d.light {
		t = LightTheme
	} else {
		t = DarkTheme
	}
	applyThemeValues(&t, d)
	return t
}

func themeCustomFind(d *themeDef, key string) *themeEntry {
	if d == nil || key == "" {
		return nil
	}
	for i := range d.custom {
		if strings.EqualFold(d.custom[i].name, key) {
			return &d.custom[i]
		}
	}
	return nil
}

// parseThemeColor is parse_color: #rgb, #rgba, #rrggbb or #rrggbbaa.
func parseThemeColor(s string) ([4]uint8, bool) {
	var out [4]uint8
	if len(s) < 2 || s[0] != '#' {
		return out, false
	}
	body := s[1:]
	n := len(body)
	if n != 3 && n != 4 && n != 6 && n != 8 {
		return out, false
	}
	var v [8]uint8
	for i := 0; i < n; i++ {
		d, ok := hexDigit(body[i])
		if !ok {
			return out, false
		}
		v[i] = d
	}
	if n <= 4 {
		for i := 0; i < n; i++ {
			out[i] = v[i] * 17
		}
		if n != 4 {
			out[3] = 255
		}
	} else {
		for i := 0; i < n/2; i++ {
			out[i] = v[2*i]*16 + v[2*i+1]
		}
		if n != 8 {
			out[3] = 255
		}
	}
	return out, true
}

func hexDigit(c byte) (uint8, bool) {
	switch {
	case c >= '0' && c <= '9':
		return c - '0', true
	case c >= 'a' && c <= 'f':
		return c - 'a' + 10, true
	case c >= 'A' && c <= 'F':
		return c - 'A' + 10, true
	}
	return 0, false
}

// -- ordered JSON preserves the C's apply-order of names and keys --

type jsonKind uint8

const (
	jsonNull jsonKind = iota
	jsonBool
	jsonNumber
	jsonString
	jsonArray
	jsonObject
)

type jsonMember struct {
	key string
	val jsonValue
}

type jsonValue struct {
	kind jsonKind
	str  string
	num  float64
	b    bool
	arr  []jsonValue
	obj  []jsonMember
}

func (v *jsonValue) get(key string) *jsonValue {
	if v == nil || v.kind != jsonObject {
		return nil
	}
	for i := range v.obj {
		if v.obj[i].key == key {
			return &v.obj[i].val
		}
	}
	return nil
}

func parseThemeJSON(data []byte) (*jsonValue, error) {
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.UseNumber()
	v, err := parseJSONValue(dec, 0)
	if err != nil {
		return nil, err
	}
	if _, err := dec.Token(); err != io.EOF {
		if err == nil {
			err = errors.New("unexpected text after the value")
		}
		return nil, err
	}
	return v, nil
}

func parseJSONValue(dec *json.Decoder, depth int) (*jsonValue, error) {
	tok, err := dec.Token()
	if err != nil {
		return nil, err
	}
	switch t := tok.(type) {
	case json.Delim:
		switch t {
		case '{':
			if depth >= 32 {
				return nil, errors.New("nested too deeply")
			}
			v := &jsonValue{kind: jsonObject}
			for dec.More() {
				kt, err := dec.Token()
				if err != nil {
					return nil, err
				}
				key, _ := kt.(string)
				val, err := parseJSONValue(dec, depth+1)
				if err != nil {
					return nil, err
				}
				v.obj = append(v.obj, jsonMember{key: key, val: *val})
			}
			if _, err := dec.Token(); err != nil {
				return nil, err
			}
			return v, nil
		case '[':
			if depth >= 32 {
				return nil, errors.New("nested too deeply")
			}
			v := &jsonValue{kind: jsonArray}
			for dec.More() {
				val, err := parseJSONValue(dec, depth+1)
				if err != nil {
					return nil, err
				}
				v.arr = append(v.arr, *val)
			}
			if _, err := dec.Token(); err != nil {
				return nil, err
			}
			return v, nil
		}
		return nil, errors.New("unexpected delimiter")
	case string:
		return &jsonValue{kind: jsonString, str: t}, nil
	case json.Number:
		f, err := strconv.ParseFloat(string(t), 64)
		if err != nil {
			f = math.Inf(1) // a number can overflow to infinity, as in the C
		}
		return &jsonValue{kind: jsonNumber, num: f}, nil
	case bool:
		return &jsonValue{kind: jsonBool, b: t}, nil
	case nil:
		return &jsonValue{kind: jsonNull}, nil
	}
	return nil, errors.New("unexpected JSON value")
}

// -- theme definitions from JSON --------------------------------------

func addThemeCustom(d *themeDef, key string, v *jsonValue) error {
	var e themeEntry
	switch v.kind {
	case jsonString:
		c, ok := parseThemeColor(v.str)
		if !ok {
			return nil
		}
		e.isColor = true
		e.color = c
	case jsonNumber:
		e.num = v.num
	case jsonBool:
		e.num = themeBoolNum(v.b)
	default:
		return nil
	}
	for i := range d.custom { // the later one wins
		if strings.EqualFold(d.custom[i].name, key) {
			e.name = d.custom[i].name
			d.custom[i] = e
			return nil
		}
	}
	if len(d.custom) >= maxEntries {
		return fmt.Errorf("theme \"%s\" has too many keys", d.name)
	}
	e.name = key
	d.custom = append(d.custom, e)
	return nil
}

func addThemeEntry(d *themeDef, key string, v *jsonValue) error {
	if v.kind == jsonNull {
		return nil
	}
	k := findThemeKey(key)
	var alias []string
	if k == nil {
		alias = findThemeAlias(key)
	}
	if k == nil && alias == nil {
		themeIgnored++
		return addThemeCustom(d, key, v)
	}
	e := themeEntry{key: k, aliasTargets: alias, name: key}
	switch v.kind {
	case jsonString:
		c, ok := parseThemeColor(v.str)
		if !ok || (k != nil && k.kind != tkColor) {
			themeIgnored++
			return nil
		}
		e.isColor = true
		e.color = c
	case jsonNumber, jsonBool:
		if alias != nil || (k != nil && k.kind == tkColor) {
			themeIgnored++
			return nil
		}
		if v.kind == jsonNumber {
			e.num = v.num
		} else {
			e.num = themeBoolNum(v.b)
		}
	default:
		themeIgnored++
		return nil
	}
	if len(d.entries) >= maxEntries {
		return fmt.Errorf("theme \"%s\" has too many keys", d.name)
	}
	d.entries = append(d.entries, e)
	return nil
}

func themeDefFromJSON(v *jsonValue, index int) (*themeDef, error) {
	var name string
	if v.kind == jsonObject {
		if n := v.get("name"); n != nil && n.kind == jsonString {
			name = n.str
		}
	}
	if name == "" {
		return nil, fmt.Errorf("themes[%d]: a theme needs a \"name\"", index)
	}
	d := &themeDef{name: name, shadow: -1, radius: -1}
	if mode := v.get("mode"); mode != nil && mode.kind == jsonString {
		if strings.EqualFold(mode.str, "light") {
			d.light = true
		} else if !strings.EqualFold(mode.str, "dark") {
			return nil, fmt.Errorf("theme \"%s\": mode must be \"light\" or \"dark\"", name)
		}
	}
	if fam := v.get("font.family"); fam != nil && fam.kind == jsonString {
		d.fontFamily = fam.str
		d.fontSet = true
	}
	if size := v.get("font.size"); size != nil && size.kind == jsonNumber && size.num > 0 {
		d.fontSize = float32(size.num)
	}
	if shadow := v.get("shadow"); shadow != nil && shadow.kind == jsonBool {
		d.shadow = int(themeBoolNum(shadow.b))
	}
	if radius := v.get("radius"); radius != nil && radius.kind == jsonNumber {
		d.radius = float32(clamp64(radius.num, 0, 1))
	}
	if colors := v.get("colors"); colors != nil && colors.kind == jsonObject {
		for i := range colors.obj {
			m := &colors.obj[i]
			if err := addThemeEntry(d, m.key, &m.val); err != nil {
				return nil, err
			}
		}
	}
	return d, nil
}

// ThemeLoadJSON is BK_theme_load_json; nothing is added on error.
func ThemeLoadJSON(data []byte) error {
	themeError = ""
	themeIgnored = 0
	themeAdded = 0
	if data == nil {
		setThemeError("no theme text")
		return errors.New("no theme text")
	}
	if len(data) > maxJSON {
		msg := fmt.Sprintf("theme file: input missing or larger than %d bytes", maxJSON)
		setThemeError(msg)
		return errors.New(msg)
	}
	text := data
	if len(text) >= 3 && text[0] == 0xEF && text[1] == 0xBB && text[2] == 0xBF {
		text = text[3:]
	}
	root, err := parseThemeJSON(text)
	if err != nil {
		msg := "theme file: " + err.Error()
		setThemeError(msg)
		return errors.New(msg)
	}
	if root.kind != jsonObject {
		msg := "theme file: expected an object with a \"themes\" array"
		setThemeError(msg)
		return errors.New(msg)
	}
	themes := root.get("themes")
	if themes == nil || themes.kind != jsonArray {
		msg := "theme file: expected an object with a \"themes\" array"
		setThemeError(msg)
		return errors.New(msg)
	}
	parsed := make([]*themeDef, 0, len(themes.arr))
	for i := range themes.arr {
		if len(parsed) >= maxThemes {
			msg := "theme file: too many themes"
			setThemeError(msg)
			return errors.New(msg)
		}
		d, err := themeDefFromJSON(&themes.arr[i], i)
		if err != nil {
			setThemeError(err.Error())
			return err
		}
		parsed = append(parsed, d)
	}
	for _, d := range parsed {
		slot := -1
		for j := range registeredThemes {
			if strings.EqualFold(registeredThemes[j].name, d.name) {
				slot = j
				break
			}
		}
		if slot < 0 && len(registeredThemes) < maxThemes {
			registeredThemes = append(registeredThemes, d)
			slot = len(registeredThemes) - 1
		}
		if slot < 0 {
			continue
		}
		registeredThemes[slot] = d
		d.theme = materializeTheme(d)
		themeAdded++
		if activeDef != nil && strings.EqualFold(activeDef.name, d.name) {
			applyThemeDef(d)
		}
	}
	return nil
}

// ThemeLoadFile is BK_theme_load_file.
func ThemeLoadFile(path string) error {
	themeError = ""
	st, err := os.Stat(path)
	if err != nil {
		msg := fmt.Sprintf("cannot open %q", path)
		setThemeError(msg)
		return errors.New(msg)
	}
	if st.Size() > maxJSON {
		msg := fmt.Sprintf("%q is not a theme file (too large)", path)
		setThemeError(msg)
		return errors.New(msg)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		msg := fmt.Sprintf("cannot open %q", path)
		setThemeError(msg)
		return errors.New(msg)
	}
	return ThemeLoadJSON(data)
}
