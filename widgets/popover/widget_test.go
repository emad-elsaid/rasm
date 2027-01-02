// SPDX-License-Identifier: GPL-3.0-or-later

package popover

import (
	"fmt"
	"testing"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/colors"
	"github.com/emad-elsaid/rasm/coretest"
	"github.com/emad-elsaid/rasm/icons"
	"github.com/emad-elsaid/rasm/input"
	"github.com/emad-elsaid/rasm/internal/scalar"
	"github.com/emad-elsaid/rasm/widgets/column"
	"github.com/emad-elsaid/rasm/widgets/image"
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

func TestPopover_Layout(t *testing.T) {
	for _, tc := range [][2]float32{{1.25, 1}, {1.25, 1.15}, {1.3, 1.15}} {
		t.Run(fmt.Sprint(tc), func(t *testing.T) {
			rd := rasm.NewRenderer()

			rd.ViewScale, rd.TextScale = tc[0], tc[1]

			p := rasm.Init(&Popover{String: "A wide caption", Icon: icons.Checkmark()})

			w, h := rasm.Natural(p, rd)
			required := p.Width(rd, p.String) + float32(image.LabelInset(rd)+rd.Unit()+2*rd.Pad())
			require.GreaterOrEqual(t, w, scalar.Ceil(required))
			require.InDelta(t, rd.LayoutUnit(), h, 0)

			p = rasm.Init(&Popover{String: "A wide caption"})
			w, _ = rasm.Natural(p, rd)
			require.GreaterOrEqual(t, w, scalar.Ceil(p.Width(rd, p.String)+float32(rd.Unit()+2*rd.Pad())))

			p = rasm.Init(&Popover{})
			w, _ = rasm.Natural(p, rd)
			require.GreaterOrEqual(t, w, 2*rd.LayoutUnit())
		})
	}

	for _, scale := range []float32{0.7, 1.4} {
		t.Run(fmt.Sprint("caption scale ", scale), func(t *testing.T) {
			rd := rasm.NewRenderer()

			rd.ViewScale, rd.TextScale = 1.25, 1.1

			p := rasm.Init(&Popover{String: "A wide caption"})
			p.Text.SetFontScale(scale)

			rd.TextScale = scale

			required := scalar.Ceil(max(p.Width(rd, p.String)+float32(rd.Unit()+2*rd.Pad()), 2*rd.LayoutUnit()))
			height := rd.LayoutUnit()

			rd.TextScale = 1.1

			w, h := rasm.Natural(p, rd)
			require.InDelta(t, required, w, 0)
			require.InDelta(t, height, h, 0)
			require.InDelta(t, 1.1, rd.TextScale, 0.0001)

			coretest.Frame(rd, 400, 100)

			p.X, p.Y, p.W, p.H = 0, 0, int(w), int(height)
			p.DrawTree(rd)
			require.InDelta(t, 1.1, rd.TextScale, 0.0001)
		})
	}
}

func TestPopover_Press(t *testing.T) {
	t.Run("paste stops when the popover closes", func(t *testing.T) {
		field := &textfield.TextField{Text: "draft"}
		owner := &Popover{Content: []rasm.Widget{field}}
		s := coretest.New(owner, 480, 360)

		defer s.Close()

		reads := 0

		s.Ctx.SetHost(rasm.HostFuncs{ClipGetFunc: func() (string, bool) {
			reads++

			s.Ctx.Popups.CloseAll()

			return "replacement", true
		}})
		owner.Press(&input.Event{})
		require.True(t, rasm.PasteValue(&field.Base))
		require.Equal(t, "draft", field.TextValue())
		require.True(t, owner.IsCollapsed())
		require.False(t, rasm.PasteValue(&field.Base))
		require.Equal(t, 1, reads)
	})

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
		ctx, root := coretest.PickerRig(t, rasm.Init(&column.Column{}))
		p := rasm.Init(&Popover{})

		p.SetText("Options")
		require.Equal(t, 2, p.ChildCount())
		require.Same(t, p.Text.BaseWidget(), p.ChildBase(1))

		body := p.ChildBase(0)
		root.Add(p)
		ctx.Layout()

		w, h := rasm.Natural(p, rd)
		require.InDelta(t, rasm.Unit(), h, 0)
		require.GreaterOrEqual(t, w, float32(2*rasm.Unit()))

		require.Equal(t, 1, p.Press(&input.Event{}))
		require.Equal(t, 1, ctx.Popups.Len())

		pop := ctx.Popups.At(0)
		require.Equal(t, "popover_panel", pop.Meta.Name)
		require.Same(t, p.BaseWidget(), ctx.Popups.Owner(0))
		require.Same(t, pop, body.Parent(), "the body moves into the panel")

		ctx.Popups.Open(&popoverpanel.PopoverPanel{Owner: &p.Base, Body: &p.Text.Base}, p, nil)
		require.Same(t, &p.Base, p.Text.Parent())
		require.Same(t, pop, ctx.Popups.At(0), "rejecting the caption keeps the body open")

		// the panel measures around the body with its padding
		pw, _ := rasm.Natural(pop, rd)
		require.GreaterOrEqual(t, pw, 10*rd.LayoutUnit()+2*rd.LayoutPad())

		// the panel's hit test finds the body, else itself
		rasm.Arrange(pop, 0, 0, pw, rd.LayoutUnit()+2*float32(popoverPad()), rd)

		tester, ok := pop.Widget().(rasm.HitTester)
		require.True(t, ok)
		require.NotNil(t, tester.Hit(2, 2))

		// a second press closes it and returns the body to its owner
		require.Equal(t, 1, p.Press(&input.Event{}))
		require.Zero(t, ctx.Popups.Len())
		require.Same(t, p.BaseWidget(), body.Parent())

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
		ctx, root := coretest.PickerRig(t, rasm.Init(&column.Column{}))

		ctx.WinW, ctx.WinH = 200, 120
		_ = root

		pop := rasm.Init(&Popover{})

		pop.X, pop.Y, pop.W, pop.H = 0, 0, 80, 24

		Body(pop).Add(rasm.Init(&text.Text{}))
		root.Add(pop)
		ctx.Layout()
		require.Equal(t, 1, pop.Press(&input.Event{Inside: true}))
		require.Equal(t, 1, ctx.Popups.Len())

		// The panel paints the popup background.
		pp := ctx.Popups.At(0)

		pp.X, pp.Y, pp.W, pp.H = 10, 10, 100, 40

		drawer, ok := pp.Widget().(rasm.Drawer)
		require.True(t, ok)
		drawer.Draw(rd)

		bg := colors.RGBA(rasm.DefaultTheme().MenuBack.Inner)
		px := coretest.Pixel(r, pp.X+pp.W/2, pp.Y+pp.H/2)
		require.InDelta(t, bg[2], float64(px&0xFF)/255, 0.03)
	})
}

func TestBody(t *testing.T) {
	t.Run("PopoverBodySurvivesClose", func(t *testing.T) {
		ctx, root := coretest.PickerRig(t, rasm.Init(&column.Column{}))
		pop := rasm.Init(&Popover{})

		pop.X, pop.Y, pop.W, pop.H = 0, 0, 80, 24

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
