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
	"github.com/emad-elsaid/rasm/widgets/popoverpanel"
	"github.com/emad-elsaid/rasm/widgets/text"
	"github.com/emad-elsaid/rasm/widgets/textfield"
	"github.com/stretchr/testify/require"
)

type replacedPopup struct {
	rasm.Base

	destroy func()
}

func TestPopover_Press(t *testing.T) {
	for _, action := range []string{"close", "detach"} {
		t.Run(action+" while replacing popup", func(t *testing.T) {
			field := &text.Text{String: "Value"}
			owner := &Popover{String: "Open", Content: []rasm.Widget{field}}
			root := &column.Column{Content: []rasm.Widget{owner}}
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
			require.Same(t, &owner.Base, Body(owner).Parent())
			require.Same(t, &Body(owner).Base, field.Parent())
		})
	}

	t.Run("editing in a popover keeps the panel open", func(t *testing.T) {
		field := rasm.Init(&textfield.TextField{Text: "draft"})
		panel := rasm.Init(&Popover{String: "Edit", Content: []rasm.Widget{field}})
		s := coretest.New(rasm.Init(&column.Column{Content: []rasm.Widget{panel}}), 480, 360)

		defer s.Close()

		menu.Bind(s.Ctx)
		s.Frame()
		s.Click(10, 10, 0)
		s.Frame()
		require.Equal(t, 1, s.Ctx.Popups.Len())

		x, y := field.Box().X+5, field.Box().Y+field.Box().H/2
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
		ctx, root := coretest.PickerRig(t, rasm.Init(&column.Column{}))
		p := rasm.Init(&Popover{})

		p.SetText("Options")
		require.Equal(t, 2, p.ChildCount())
		require.Same(t, p.Text.BaseWidget(), p.ChildBase(1))

		body := p.ChildBase(0)
		root.Add(p)
		ctx.Layout()

		w, h := rasm.Layout(p, rd, rasm.Loose(0)).Preferred()
		require.InDelta(t, rasm.Unit(), h, 0)
		require.GreaterOrEqual(t, w, float32(2*rasm.Unit()))

		require.Equal(t, 1, p.Press(&input.Event{}))
		require.Equal(t, 1, ctx.Popups.Len())

		pop := ctx.Popups.At(0)
		require.Equal(t, "popover_panel", pop.Meta.Name)
		require.True(t, pop.Meta.Has(rasm.CapBorrowedBody))
		require.Same(t, p.BaseWidget(), ctx.Popups.Owner(0))
		require.Same(t, pop, body.Parent(), "the body moves into the panel")
		require.Zero(t, pop.Meta.Flags&rasm.ClsPopup^rasm.ClsPopup)

		ctx.Popups.Open(&popoverpanel.PopoverPanel{Owner: &p.Base, Body: &p.Text.Base}, p, nil)
		require.Same(t, &p.Base, p.Text.Parent())
		require.Same(t, pop, ctx.Popups.At(0), "rejecting the caption keeps the body open")

		// the panel measures around the body with its padding
		pw, _ := rasm.Layout(pop, rd, rasm.Loose(0)).Preferred()
		require.GreaterOrEqual(t, pw, float32(10*rasm.Unit()+2*popoverPad()))

		// the panel's hit test finds the body, else itself
		rasm.Layout(pop, rd, rasm.Tight(pw, rd.LayoutUnit()+2*float32(popoverPad()))).At(rd, 0, 0)

		tester, ok := pop.Widget().(rasm.HitTester)
		require.True(t, ok)
		require.NotNil(t, tester.Hit(2, 2))

		// a second press closes it and returns the body to its owner
		require.Equal(t, 1, p.Press(&input.Event{}))
		require.Zero(t, ctx.Popups.Len())
		require.Same(t, p.BaseWidget(), body.Parent())

		// the popover draws its text over a menubut backdrop
		r := coretest.Frame(rd, 160, 40)

		rasm.Layout(p, rd, rasm.Tight(90, float32(rasm.Unit()))).At(rd, 10, 5)

		rd.Bounds = p.Box()
		p.DrawTree(rd)

		ink := 0

		for y := p.Box().Y; y < p.Box().Y+p.Box().H; y++ {
			for x := p.Box().X; x < p.Box().X+p.Box().W/2; x++ {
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
		ctx, root := coretest.PickerRig(t, rasm.Init(&column.Column{}))

		ctx.WinW, ctx.WinH = 200, 120
		_ = root

		pop := rasm.Init(&Popover{})

		rasm.Layout(pop, rd, rasm.Tight(80, 24)).At(rd, 0, 0)

		Body(pop).Add(rasm.Init(&text.Text{}))
		root.Add(pop)
		ctx.Layout()
		require.Equal(t, 1, pop.Press(&input.Event{Inside: true}))
		require.Equal(t, 1, ctx.Popups.Len())

		// The panel paints the popup background.
		pp := ctx.Popups.At(0)

		rasm.Layout(pp, rd, rasm.Tight(100, 40)).At(rd, 10, 10)

		drawer, ok := pp.Widget().(rasm.Drawer)
		require.True(t, ok)

		rd.Bounds = pp.Box()
		drawer.Draw(rd)

		bg := colors.RGBA(rasm.DefaultTheme().MenuBack.Inner)
		px := coretest.Pixel(r, pp.Box().X+pp.Box().W/2, pp.Box().Y+pp.Box().H/2)
		require.InDelta(t, bg[2], float64(px&0xFF)/255, 0.03)
	})
}

func TestBody(t *testing.T) {
	t.Run("PopoverBodySurvivesClose", func(t *testing.T) {
		ctx, root := coretest.PickerRig(t, rasm.Init(&column.Column{}))
		pop := rasm.Init(&Popover{})

		rd := rasm.RendererOf(pop)
		rasm.Layout(pop, rd, rasm.Tight(80, 24)).At(rd, 0, 0)

		body := Body(pop)
		keep := rasm.Init(&text.Text{String: "survives"}).BaseWidget()
		body.Add(keep)
		root.Add(pop)
		ctx.Layout()

		require.Equal(t, 1, pop.Press(&input.Event{Inside: true}))
		require.Equal(t, 1, ctx.Popups.Len())

		ctx.Popups.CloseAll()
		require.Zero(t, ctx.Popups.Len())
		require.Same(t, pop.BaseWidget(), body.Parent())
		require.Same(t, keep, body.ChildBase(0))
	})

	t.Run("PopoverButton", func(t *testing.T) {
		label := rasm.Init(&text.Text{String: "inside"})
		pop := rasm.Init(&Popover{String: "Open", Icon: icons.File(), Content: []rasm.Widget{label}})
		require.Equal(t, "popover", pop.Type())
		require.Equal(t, "Open", pop.TextValue())
		require.Equal(t, icons.File(), pop.Icon)

		body := Body(pop)

		require.NotNil(t, body)
		require.Equal(t, 1, body.ChildCount())
		require.Same(t, label.BaseWidget(), body.ChildBase(0))
		require.Nil(t, Body(nil))
	})
}

func popoverPad() int {
	return 2 * scalar.IRound(0.2*float32(rasm.Unit()))
}

func (p *replacedPopup) Destroy() {
	p.destroy()
}
