// SPDX-License-Identifier: GPL-3.0-or-later

package popover

import (
	"testing"

	"github.com/emad-elsaid/bui-go/kit"
	"github.com/emad-elsaid/bui-go/kit/widgets/column"
	"github.com/emad-elsaid/bui-go/kit/widgets/internal/menutest"
	"github.com/emad-elsaid/bui-go/kit/widgets/label"
	"github.com/stretchr/testify/require"
)

var testRD = kit.NewRenderer()

func popoverPad() int {
	return 2 * kit.IRound(0.2*float32(kit.Unit()))
}

func TestPopover_Press(t *testing.T) {
	t.Run("PopoverPressOpensAndClosesPanel", func(t *testing.T) {
		ctx, root := menutest.PickerRig(t)
		p := New("", Opt{})
		p.Text = "Options"
		require.Len(t, p.Kids, 1, "init adds the body column")
		body := p.Kids[0]
		root.Add(p)
		ctx.Layout()

		w, h := kit.Natural(p, testRD)
		require.Equal(t, kit.Unit(), h)
		require.GreaterOrEqual(t, w, 2*kit.Unit())

		require.Equal(t, 1, p.Press(&kit.InputEvent{}))
		require.Equal(t, 1, ctx.PopupCount())
		pop := ctx.Popup(0)
		require.Equal(t, "popover_panel", pop.Meta.Name)
		require.True(t, pop.Meta.Has(kit.CapBorrowedBody))
		require.Same(t, p.BaseWidget(), ctx.PopupOwner(0))
		require.Same(t, pop, body.Parent, "the body moves into the panel")
		require.Zero(t, pop.Meta.Flags&kit.ClsPopup^kit.ClsPopup)

		// the panel measures around the body with its padding
		pw, _ := kit.Natural(pop, testRD)
		require.GreaterOrEqual(t, pw, 10*kit.Unit()+2*popoverPad())

		// the panel's hit test finds the body, else itself
		kit.Arrange(pop, 0, 0, pw, kit.Unit()+2*popoverPad(), testRD)
		require.NotNil(t, pop.Widget.(kit.HitTester).Hit(2, 2))

		// a second press closes it and returns the body to its owner
		require.Equal(t, 1, p.Press(&kit.InputEvent{}))
		require.Zero(t, ctx.PopupCount())
		require.Same(t, p.BaseWidget(), body.Parent)

		// the popover draws its text over a menubut backdrop
		r := menutest.DrawRig(testRD, 160, 40)
		p.X, p.Y, p.W, p.H = 10, 5, 90, kit.Unit()
		p.DrawTree(testRD)
		ink := 0

		for y := p.Y; y < p.Y+p.H; y++ {
			for x := p.X; x < p.X+p.W/2; x++ {
				if menutest.Pixel(r, x, y) != 0 {
					ink++
				}
			}
		}
		require.Greater(t, ink, 0)
	})

	t.Run("PopoverPanelDrawsMenuBack", func(t *testing.T) {
		r := menutest.DrawRig(testRD, 200, 120)
		ctx, root := menutest.PickerRig(t)
		ctx.WinW, ctx.WinH = 200, 120
		_ = root
		pop := New("", Opt{})
		pop.X, pop.Y, pop.W, pop.H = 0, 0, 80, 24
		body := column.New(column.Opt{}).BaseWidget()
		body.Add(label.New("", label.Opt{}))
		pop.Add(body)
		root.Add(pop)
		ctx.Layout()
		require.Equal(t, 1, pop.Press(&kit.InputEvent{Inside: true}))
		require.Equal(t, 1, ctx.PopupCount())
		// the panel paints the popup background (its placement is the deferred part)
		pp := ctx.Popups[0]
		pp.X, pp.Y, pp.W, pp.H = 10, 10, 100, 40
		pp.Widget.(kit.Drawer).Draw(testRD)
		bg := kit.RGBA(kit.ActiveTheme().MenuBack.Inner)
		px := menutest.Pixel(r, pp.X+pp.W/2, pp.Y+pp.H/2)
		require.InDelta(t, bg[2], float64(px&0xFF)/255, 0.03)
	})
}

func TestPopoverBody(t *testing.T) {
	t.Run("PopoverBodySurvivesClose", func(t *testing.T) {
		ctx, root := menutest.PickerRig(t)
		pop := New("", Opt{})
		pop.X, pop.Y, pop.W, pop.H = 0, 0, 80, 24
		body := column.New(column.Opt{}).BaseWidget()
		keep := label.New("survives", label.Opt{}).BaseWidget()
		body.Add(keep)
		pop.Add(body)
		root.Add(pop)
		ctx.Layout()
		require.Equal(t, 1, pop.Press(&kit.InputEvent{Inside: true}))
		require.Equal(t, 1, ctx.PopupCount())

		ctx.ClosePopups()
		require.Zero(t, ctx.PopupCount())
		require.Same(t, pop.BaseWidget(), body.Parent)
		require.Contains(t, body.Kids, keep)
	})

	t.Run("PopoverButton", func(t *testing.T) {
		label := label.New("inside", label.Opt{})
		pop := New("Open", Opt{Icon: "FILE"}, label)
		require.Equal(t, "popover", pop.Type())
		require.Equal(t, "Open", pop.Text)
		require.Equal(t, kit.IconsLookup("FILE"), pop.Icon)
		body := PopoverBody(pop)
		require.NotNil(t, body)
		require.Len(t, body.Kids, 1)
		require.Same(t, label.BaseWidget(), body.Kids[0])
		require.Nil(t, PopoverBody(nil))
	})
}
