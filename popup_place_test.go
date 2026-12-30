// SPDX-License-Identifier: GPL-3.0-or-later
package rasm_test

import (
	"testing"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/widgets/column"
	"github.com/emad-elsaid/rasm/widgets/text"

	"github.com/stretchr/testify/require"
)

type placedPopupWidget struct {
	column.Column

	pl rasm.PopupPlacement
}

func (p *placedPopupWidget) Init() {
	p.InitFor(p)
}

func (p *placedPopupWidget) Placement() *rasm.PopupPlacement {
	return &p.pl
}

func TestPopupPlace(t *testing.T) {
	t.Run("automatic popup before root follows moved anchor", func(t *testing.T) {
		root := rasm.Init(&column.Column{})
		ctx := rasm.NewContext(root)

		defer ctx.Free()

		popup := &placedPopupWidget{}
		popup.Init()
		popup.pl.Reset()
		popup.Add(rasm.Init(&text.Text{String: "popup"}))

		require.True(t, ctx.Layers.SetBounds(root, rasm.R(4, 0, 60, 16)))
		require.True(t, ctx.Layers.AddAt(popup, rasm.LayerPopup, rasm.PopupRole, root))
		require.True(t, ctx.Layers.SetPosition(popup, rasm.BeforeRoot))
		ctx.Configure(500, 500)
		ctx.Layout()
		require.Equal(t, 4, popup.X)

		require.True(t, ctx.Layers.SetBounds(root, rasm.R(100, 0, 60, 16)))
		ctx.Layout()
		require.Equal(t, 100, popup.X)
		require.False(t, ctx.LayoutDirty)
	})

	t.Run("registered bounds override", func(t *testing.T) {
		root := rasm.Init(&column.Column{})
		ctx := rasm.NewContext(root)

		defer ctx.Free()

		var pl rasm.PopupPlacement

		pl.Reset()

		pl.AtX, pl.AtY = 10, 20

		popup := &placedPopupWidget{pl: pl}
		popup.Init()
		popup.Add(rasm.Init(&text.Text{String: "popup"}))

		require.True(t, ctx.Layers.AddAt(popup, rasm.LayerPopup, rasm.PopupRole, root))
		require.True(t, ctx.Layers.SetBounds(popup, rasm.R(40, 50, 80, 60)))
		rasm.PopupPlace(popup, 500, 500)
		require.Equal(t, [4]int{40, 50, 80, 60}, [4]int{popup.X, popup.Y, popup.W, popup.H})

		require.True(t, ctx.Layers.SetBounds(popup, rasm.Rect{}))
		rasm.PopupPlace(popup, 500, 500)
		require.Equal(t, 10, popup.X)
		require.Equal(t, 20, popup.Y)
	})

	t.Run("PopupPlaceAtPoint", func(t *testing.T) {
		var base rasm.PopupPlacement

		base.Reset()

		_, w, h := placedPopup(base)
		for _, tc := range []struct {
			name       string
			x, y       int
			winW, winH int
			wantX      int
			wantY      int
		}{
			{"negative point", -50, -30, 1000, 1000, 0, -30}, // A negative y is preserved if the popup fits.
			{"fits", 10, 20, 1000, 1000, 10, 20},
			{"flips above", 10, 500, 1000, 510, 10, 500 - h},
			{"oversized flips to zero", 10, 5, 1000, h - 1, 10, 0},
			{"narrow window clamps x", 100, 20, w - 5, 1000, 0, 20},
		} {
			t.Run(tc.name, func(t *testing.T) {
				pl := base

				pl.AtX, pl.AtY = tc.x, tc.y

				p, _, _ := placedPopup(pl)
				rasm.PopupPlace(p, tc.winW, tc.winH)
				require.Equal(t, tc.wantX, p.X)
				require.Equal(t, tc.wantY, p.Y)
			})
		}
	})

	t.Run("PopupPlaceSideAndBelow", func(t *testing.T) {
		var base rasm.PopupPlacement

		base.Reset()

		_, w, h := placedPopup(base)

		pl := base

		pl.SideX, pl.SideY, pl.SideXL = 900, -10, 880

		p, _, _ := placedPopup(pl)
		rasm.PopupPlace(p, 910, h-1) // no room right, taller than the window
		require.Equal(t, max(0, 880-w), p.X)
		require.Equal(t, 0, p.Y)

		p, _, _ = placedPopup(base)
		p.Parent().X, p.Parent().Y, p.Parent().H = 5, 3, 10
		rasm.PopupPlace(p, 1000, h+5) // below does not fit, above does not either: stays below
		require.Equal(t, 13, p.Y)
	})
}

func placedPopup(pl rasm.PopupPlacement) (node *rasm.Base, width, height int) {
	owner := rasm.Init(&column.Column{})
	popup := &placedPopupWidget{pl: pl}
	popup.Init()

	popup.Add(rasm.Init(&text.Text{String: "some popup text"}))
	owner.Add(popup)

	w, h := rasm.Natural(popup, rasm.NewRenderer())

	bounds := rasm.R(0, 0, w, h).Snap()

	return &popup.Base, bounds.Dx(), bounds.Dy()
}
