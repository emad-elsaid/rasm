// SPDX-License-Identifier: GPL-3.0-or-later

package theme

// WCol defines widget colors, shading and border styles.
type WCol struct {
	Outline, OutlineSel, Inner, InnerSel, Item, Text, TextSel [4]uint8
	Shaded                                                    uint8
	Shadetop                                                  int16
	Shadedown                                                 int16
	Roundness                                                 float32

	BorderExtra   float32 // the outline is 1 + this wide; <= -1: no outline
	SquareCorners uint8   // Corners that remain square regardless of layout.
	NoEmboss      uint8   // nonzero: no emboss line under the widget
}

// Theme defines widget styles and interface colors.
type Theme struct {
	Regular, Tool, Toggle, Radio, Option, Textfield, Num, Numslider, Menu,
	Pulldown, MenuBack, MenuItem, ListItem, Box, Scroll, Progress, Tooltip,
	Tab, PieMenu, Curve WCol
	RegionBg, HeaderBg, TabsBg                         [4]uint8
	PanelHeader, PanelBack, PanelSubBack, PanelOutline [4]uint8
	Text, TextHi, Emboss, Cursor, Selection            [4]uint8
	NoTextShadow                                       bool
	IconBorder                                         uint8 // Black outline opacity for default icon tints.
	MenuShadowFac                                      float32
	MenuShadowWidth                                    int
	PanelRoundness                                     float32
	FileBack, FileText, FileHeader, FileRowAlternate   [4]uint8
	NodeBack, NodeGrid, NodeWire, NodeBody, NodeOutline,
	NodeSelected, NodeActive [4]uint8
	AreaHeader                                       [4]uint8
	EditorBorder, EditorOutline, EditorOutlineActive [4]uint8
}
