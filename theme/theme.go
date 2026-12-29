// SPDX-License-Identifier: GPL-3.0-or-later

package theme

import (
	"image/color"
	"time"
)

//go:generate go run ../scripts/presets.go

// Theme defines widget styles and interface colors.
type Theme struct {
	Motion Motion
	Regular, Tool, Toggle, Radio, Option, Textfield, Num, Numslider, Menu,
	Pulldown, MenuBack, MenuItem, ListItem, Box, Scroll, Progress, Tooltip,
	Tab, PieMenu, Curve WCol
	RegionBg, HeaderBg, TabsBg                         color.NRGBA
	PanelHeader, PanelBack, PanelSubBack, PanelOutline color.NRGBA
	Text, TextHi, Emboss, Cursor, Selection            color.NRGBA
	NoTextShadow                                       bool
	IconBorder                                         uint8 // Black outline opacity for default icon tints.
	MenuShadowFac                                      float32
	MenuShadowWidth                                    int
	PanelRoundness                                     float32
	FileBack, FileText, FileHeader, FileRowAlternate   color.NRGBA
	NodeBack, NodeGrid, NodeWire, NodeBody, NodeOutline,
	NodeSelected, NodeActive color.NRGBA
	AreaHeader                                       color.NRGBA
	EditorBorder, EditorOutline, EditorOutlineActive color.NRGBA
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
