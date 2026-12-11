// Theme data: the BKTheme/BKWCol structs.
//
// SPDX-License-Identifier: GPL-3.0-or-later

package theme

// WCol is a widget color set (Blender's uiWidgetColors).
type WCol struct {
	Outline, OutlineSel, Inner, InnerSel, Item, Text, TextSel [4]uint8
	Shaded                                                    uint8
	Shadetop                                                  int16
	Shadedown                                                 int16
	Roundness                                                 float32
	// what BUI adds over Blender's: theme "border.width" and friends
	BorderExtra   float32 // the outline is 1 + this wide; <= -1: no outline
	SquareCorners uint8   // CNR_* corners drawn square whatever the layout asks
	NoEmboss      uint8   // nonzero: no emboss line under the widget
}

// Theme is BKTheme.
type Theme struct {
	Regular, Tool, Toggle, Radio, Option, Textfield, Num, Numslider, Menu,
	Pulldown, MenuBack, MenuItem, ListItem, Box, Scroll, Progress, Tooltip,
	Tab, PieMenu, Curve WCol
	RegionBg, HeaderBg, TabsBg                         [4]uint8
	PanelHeader, PanelBack, PanelSubBack, PanelOutline [4]uint8
	Text, TextHi, Emboss, Cursor, Selection            [4]uint8
	MenuShadowFac                                      float32
	MenuShadowWidth                                    int
	PanelRoundness                                     float32
	FileBack, FileText, FileHeader, FileRowAlternate   [4]uint8
	NodeBack, NodeGrid, NodeWire, NodeBody, NodeOutline,
	NodeSelected, NodeActive [4]uint8
	AreaHeader                                       [4]uint8
	EditorBorder, EditorOutline, EditorOutlineActive [4]uint8
}
