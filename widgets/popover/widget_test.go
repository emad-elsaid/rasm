// SPDX-License-Identifier: GPL-3.0-or-later

package popover

import (
	"testing"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/colors"
	"github.com/emad-elsaid/rasm/coretest"
	"github.com/emad-elsaid/rasm/icons"
	"github.com/emad-elsaid/rasm/input"
	"github.com/emad-elsaid/rasm/internal/scalar"
	"github.com/emad-elsaid/rasm/widgets/column"
	"github.com/emad-elsaid/rasm/widgets/menu"
	"github.com/emad-elsaid/rasm/widgets/text"
	"github.com/emad-elsaid/rasm/widgets/textfield"
	"github.com/stretchr/testify/require"
)

func popoverPad() int {
	return 2 * scalar.IRound(0.2*float32(rasm.Unit()))
}

type replacedPopup struct {
	rasm.Base
	destroy func()
}

func (p *replacedPopup) Destroy() {
	p.destroy()
}

func TestPopover_Press(t *testing.T) {
	for _, action := range []string{"close", "detach"} {
		t.Run(action+" while replacing popup", func(t *testing.T) {
			field := text.New("Value", text.Opt{})
			owner := New("Open", Opt{}, field)
			root := column.New(column.Opt{}, owner)
			ctx := rasm.NewContext(root)

			defer ctx.Free()

			old := &replacedPopup{destroy: func() {
				if action == "close" {
					ctx.Free()
					t.Cleanup(rasm.NewContext(root).Free)
				} else {
					root.Remove(owner)
				}
			}}
			ctx.Popups.Open(rasm.InitBase(old), root, nil)
			owner.Press(&input.Event{})
			require.Zero(t, ctx.Popups.Len())
			require.Same(t, &owner.Base, Body(owner).Parent)
			require.Same(t, &Body(owner).Base, field.Parent)
		})
	}

	t.Run("editing in a popover keeps the panel open", func(t *testing.T) {
		field := textfield.New("", "draft", textfield.Opt{})
		panel := New("Edit", Opt{}, field)
		s := coretest.New(column.New(column.Opt{}, panel), 480, 360)

		defer s.Close()

		menu.Bind(s.Ctx)
		s.Frame()
		s.Click(10, 10, 0)
		s.Frame()
		require.Equal(t, 1, s.Ctx.Popups.Len())

		x, y := field.X+5, field.Y+field.H/2
		s.Click(x, y, 0)
		s.Key("", "a", input.Ctrl)

		edit := field.Edit

		require.NotNil(t, edit)
		s.Ctx.ContextMenu(x, y, 0)
		s.Frame()
		require.Equal(t, 2, s.Ctx.Popups.Len())

		m := rasm.As[*menu.Menu](s.Ctx.Popups.At(1))
		r := m.RowRect(4)
		require.Equal(t, "Copy", m.RowText(4))
		s.Ctx.ContextMenu(r.Min.X+5, r.Min.Y+5, 0)
		require.Same(t, edit, field.Edit)

		s.Click(r.Min.X+5, r.Min.Y+5, 0)
		s.Frame()
		require.Equal(t, "draft", s.Clipboard())
		require.Equal(t, 1, s.Ctx.Popups.Len())
		require.Same(t, edit, field.Edit)
	})

	t.Run("PopoverPressOpensAndClosesPanel", func(t *testing.T) {
		rd := rasm.NewRenderer()
		ctx, root := coretest.PickerRig(t, column.New(column.Opt{}))
		p := New("", Opt{})

		p.SetText("Options")
		require.Len(t, p.Kids, 2)
		require.Same(t, p.caption.BaseWidget(), p.Kids[1])

		body := p.Kids[0]
		root.Add(p)
		ctx.Layout()

		w, h := rasm.Natural(p, rd)
		require.InDelta(t, rasm.Unit(), h, 0)
		require.GreaterOrEqual(t, w, float32(2*rasm.Unit()))

		require.Equal(t, 1, p.Press(&input.Event{}))
		require.Equal(t, 1, ctx.Popups.Len())

		pop := ctx.Popups.At(0)
		require.Equal(t, "popover_panel", pop.Meta.Name)
		require.True(t, pop.Meta.Has(rasm.CapBorrowedBody))
		require.Same(t, p.BaseWidget(), ctx.Popups.Owner(0))
		require.Same(t, pop, body.Parent, "the body moves into the panel")
		require.Zero(t, pop.Meta.Flags&rasm.ClsPopup^rasm.ClsPopup)

		// the panel measures around the body with its padding
		pw, _ := rasm.Natural(pop, rd)
		require.GreaterOrEqual(t, pw, float32(10*rasm.Unit()+2*popoverPad()))

		// the panel's hit test finds the body, else itself
		rasm.Arrange(pop, 0, 0, pw, rd.LayoutUnit()+2*float32(popoverPad()), rd)

		tester, ok := pop.Widget.(rasm.HitTester)
		require.True(t, ok)
		require.NotNil(t, tester.Hit(2, 2))

		// a second press closes it and returns the body to its owner
		require.Equal(t, 1, p.Press(&input.Event{}))
		require.Zero(t, ctx.Popups.Len())
		require.Same(t, p.BaseWidget(), body.Parent)

		// the popover draws its text over a menubut backdrop
		r := coretest.Frame(rd, 160, 40)

		p.X, p.Y, p.W, p.H = 10, 5, 90, rasm.Unit()
		p.DrawTree(rd)

		ink := 0

		for y := p.Y; y < p.Y+p.H; y++ {
			for x := p.X; x < p.X+p.W/2; x++ {
				if coretest.Pixel(r, x, y) != 0 {
					ink++
				}
			}
		}

		require.Positive(t, ink)
	})

	t.Run("PopoverPanelDrawsMenuBack", func(t *testing.T) {
		rd := rasm.NewRenderer()
		r := coretest.Frame(rd, 200, 120)
		ctx, root := coretest.PickerRig(t, column.New(column.Opt{}))

		ctx.WinW, ctx.WinH = 200, 120
		_ = root

		pop := New("", Opt{})

		pop.X, pop.Y, pop.W, pop.H = 0, 0, 80, 24

		body := column.New(column.Opt{}).BaseWidget()
		body.Add(text.New("", text.Opt{}))
		pop.Add(body)
		root.Add(pop)
		ctx.Layout()
		require.Equal(t, 1, pop.Press(&input.Event{Inside: true}))
		require.Equal(t, 1, ctx.Popups.Len())

		// The panel paints the popup background.
		pp := ctx.Popups.At(0)

		pp.X, pp.Y, pp.W, pp.H = 10, 10, 100, 40

		drawer, ok := pp.Widget.(rasm.Drawer)
		require.True(t, ok)
		drawer.Draw(rd)

		bg := colors.RGBA(rasm.DefaultTheme().MenuBack.Inner)
		px := coretest.Pixel(r, pp.X+pp.W/2, pp.Y+pp.H/2)
		require.InDelta(t, bg[2], float64(px&0xFF)/255, 0.03)
	})
}

func TestBody(t *testing.T) {
	t.Run("PopoverBodySurvivesClose", func(t *testing.T) {
		ctx, root := coretest.PickerRig(t, column.New(column.Opt{}))
		pop := New("", Opt{})

		pop.X, pop.Y, pop.W, pop.H = 0, 0, 80, 24

		body := column.New(column.Opt{}).BaseWidget()
		keep := text.New("survives", text.Opt{}).BaseWidget()
		body.Add(keep)
		pop.Add(body)
		root.Add(pop)
		ctx.Layout()

		require.Equal(t, 1, pop.Press(&input.Event{Inside: true}))
		require.Equal(t, 1, ctx.Popups.Len())

		ctx.Popups.CloseAll()
		require.Zero(t, ctx.Popups.Len())
		require.Same(t, pop.BaseWidget(), body.Parent)
		require.Contains(t, body.Kids, keep)
	})

	t.Run("PopoverButton", func(t *testing.T) {
		label := text.New("inside", text.Opt{})
		pop := New("Open", Opt{Icon: icons.File()}, label)
		require.Equal(t, "popover", pop.Type())
		require.Equal(t, "Open", pop.DisplayText())
		require.Equal(t, icons.File(), pop.Icon)

		body := Body(pop)

		require.NotNil(t, body)
		require.Len(t, body.Kids, 1)
		require.Same(t, label.BaseWidget(), body.Kids[0])
		require.Nil(t, Body(nil))
	})
}
