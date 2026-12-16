// SPDX-License-Identifier: GPL-3.0-or-later
package kit

import (
	"testing"

	"github.com/stretchr/testify/require"
)

type placedPopupWidget struct {
	Column
	pl PopupPlacement
}

func (p *placedPopupWidget) Placement() *PopupPlacement { return &p.pl }

func placedPopup(pl PopupPlacement) (*Node, int, int) {
	owner := NewColumn().BaseWidget()
	p := InitBase(&placedPopupWidget{Column: Column{Base: Base{Meta: Metadata{Name: "column"}}}, pl: pl})
	p.Add(labelNode("some popup text"))
	owner.Add(p)
	w, h := Natural(p, testRD)
	return p, w, h
}

func TestPopupPlaceAtPoint(t *testing.T) {
	var base PopupPlacement
	base.Reset()
	_, w, h := placedPopup(base)
	for _, tc := range []struct {
		name       string
		x, y       int
		winW, winH int
		wantX      int
		wantY      int
	}{
		{"negative point", -50, -30, 1000, 1000, 0, -30}, // upstream keeps a negative y that fits
		{"fits", 10, 20, 1000, 1000, 10, 20},
		{"flips above", 10, 500, 1000, 510, 10, 500 - h},
		{"oversized flips to zero", 10, 5, 1000, h - 1, 10, 0},
		{"narrow window clamps x", 100, 20, w - 5, 1000, 0, 20},
	} {
		t.Run(tc.name, func(t *testing.T) {
			pl := base
			pl.AtX, pl.AtY = tc.x, tc.y
			p, _, _ := placedPopup(pl)
			PopupPlace(p, tc.winW, tc.winH)
			require.Equal(t, tc.wantX, p.X)
			require.Equal(t, tc.wantY, p.Y)
		})
	}
}

func TestPopupPlaceSideAndBelow(t *testing.T) {
	var base PopupPlacement
	base.Reset()
	_, w, h := placedPopup(base)

	pl := base
	pl.SideX, pl.SideY, pl.SideXL = 900, -10, 880
	p, _, _ := placedPopup(pl)
	PopupPlace(p, 910, h-1) // no room right, taller than the window
	require.Equal(t, max(0, 880-w), p.X)
	require.Equal(t, 0, p.Y)

	p, _, _ = placedPopup(base)
	p.Parent.X, p.Parent.Y, p.Parent.H = 5, 3, 10
	PopupPlace(p, 1000, h+5) // below does not fit, above does not either: stays below
	require.Equal(t, 13, p.Y)
}
