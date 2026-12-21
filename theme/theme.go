// SPDX-License-Identifier: GPL-3.0-or-later

package theme

import "time"

// Transition eases out unless Smooth requests ease-in-out; nonpositive durations snap.
type Transition struct {
	Duration time.Duration
	Smooth   bool
}

// Motion groups the interaction timings of a theme.
type Motion struct {
	Press, Hover, Color, Switch, Selection, Expansion, Reorder Transition
}

// DefaultMotion returns the shared control timings for both presets.
func DefaultMotion() Motion {
	return Motion{
		Press:     Transition{Duration: 60 * time.Millisecond},
		Hover:     Transition{Duration: 100 * time.Millisecond},
		Color:     Transition{Duration: 120 * time.Millisecond},
		Switch:    Transition{Duration: 160 * time.Millisecond, Smooth: true},
		Selection: Transition{Duration: 180 * time.Millisecond},
		Expansion: Transition{Duration: 200 * time.Millisecond},
		Reorder:   Transition{Duration: 220 * time.Millisecond},
	}
}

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
	Motion Motion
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

// DarkTheme returns a private copy of the dark preset.
func DarkTheme() Theme {
	return darkTheme
}

// LightTheme returns a private copy of the light preset.
func LightTheme() Theme {
	return lightTheme
}
