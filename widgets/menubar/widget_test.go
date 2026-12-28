// SPDX-License-Identifier: GPL-3.0-or-later

package menubar

import (
	"testing"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/colors"
	"github.com/emad-elsaid/rasm/coretest"
	"github.com/emad-elsaid/rasm/icons"
	"github.com/emad-elsaid/rasm/input"
	"github.com/emad-elsaid/rasm/widgets/button"
	"github.com/emad-elsaid/rasm/widgets/column"
	"github.com/emad-elsaid/rasm/widgets/menu"
	"github.com/emad-elsaid/rasm/widgets/menubutton"
	"github.com/emad-elsaid/rasm/widgets/text"
	"github.com/stretchr/testify/require"
)

type popupFixture struct{ rasm.Base }

func (*popupFixture) WidgetInfo() rasm.Metadata {
	return rasm.Metadata{Name: "test-popup", Flags: rasm.ClsPopup}
}

func TestMenubar_Init(t *testing.T) {
	t.Run("MenubuttonHoverSwitchesOpenMenu", func(t *testing.T) {
		ctx, root := coretest.PickerRig(t, rasm.Init(&column.Column{}))
		bar := rasm.Init(&Menubar{})
		root.Add(bar)

		a := rasm.Init(&menubutton.Menubutton{Caption: text.Text{Text: "File"}})
		b := rasm.Init(&menubutton.Menubutton{Caption: text.Text{Text: "Edit"}})

		bar.Add(a)

		bar.Add(b)
		a.SetMenuItems([]menu.Item{{Text: "A"}})
		b.SetMenuItems([]menu.Item{{Text: "B"}})
		ctx.Layout()

		// an open popup owned by the first button
		pop := rasm.InitBase(&popupFixture{})
		ctx.Popups.Open(pop, a.BaseWidget(), nil)
		require.Equal(t, 1, ctx.Popups.Len())

		require.Equal(t, 1, b.PointerMove(&input.Event{}), "hovering switches the popup")
		require.Equal(t, 1, ctx.Popups.Len())
		require.Same(t, b.BaseWidget(), ctx.Popups.Owner(0))
		require.Equal(t, "B", menu.RowText(ctx.Popups.At(0), 0))

		// with no popup open it does nothing
		ctx.Popups.CloseAll()
		require.Zero(t, b.PointerMove(&input.Event{}))
	})

	t.Run("MenuItemsAndBar", func(t *testing.T) {
		ref1, ref2 := new("one"), new("two")
		data1 := map[string]int{"id": 1}
		subClicks, topClicks := 0, 0
		items := []menu.Item{
			{
				Text: "New", Icon: icons.File(), Shortcut: "Ctrl N", Checked: new(bool),
				Data: data1, Ref: ref1, OnClick: func() { topClicks++ },
			},
			{Text: "More", Sub: []menu.Item{
				{Text: "Child", Data: "child", Ref: ref2, OnClick: func() { subClicks++ }},
			}},
			menu.Separator(),
			{Text: "Off", Disabled: true},
		}
		spec := menu.Spec(items)

		require.Len(t, spec, 4)
		require.Equal(t, "New", spec[0].Text)
		require.Equal(t, icons.File(), spec[0].Icon)
		require.Equal(t, "Ctrl N", spec[0].Shortcut)
		require.Equal(t, 0, spec[0].Checked)
		require.Equal(t, 1, spec[0].Enabled)

		require.Equal(t, data1, spec[0].Data)
		require.Same(t, ref1, spec[0].Ref)
		require.Len(t, spec[1].Sub, 1)
		require.Equal(t, "Child", spec[1].Sub[0].Text)
		require.Equal(t, "child", spec[1].Sub[0].Data)
		require.Same(t, ref2, spec[1].Sub[0].Ref)
		require.Equal(t, "-", spec[2].Text)
		require.Equal(t, 0, spec[3].Enabled)
		require.Equal(t, -1, spec[3].Checked)

		spec[0].Fn(nil)
		spec[1].Sub[0].Fn(nil)
		require.Equal(t, 1, topClicks)
		require.Equal(t, 1, subClicks)

		mb := rasm.Init(&menubutton.Menubutton{Caption: text.Text{Text: "File", Icon: icons.File()}, Items: items})
		require.Equal(t, "menubutton", mb.Type())
		require.Equal(t, "File", mb.DisplayText())
		require.Equal(t, icons.File(), mb.Caption.Icon)

		right := rasm.Init(&text.Text{Text: "right"})
		bar := rasm.Init(&Menubar{
			Right:   []rasm.Widget{right},
			Content: []rasm.Widget{mb, rasm.Init(&menubutton.Menubutton{Caption: text.Text{Text: "Edit"}})},
		})
		require.Equal(t, "menubar", bar.Type())
		require.Equal(t, 3, bar.ChildCount())
	})
}

func TestMenubar_Arrange(t *testing.T) {
	t.Run("interleaved controls stay together", func(t *testing.T) {
		rd := rasm.NewRenderer()
		a := rasm.Init(&button.Button{Caption: text.Text{Text: "A"}})
		b := rasm.Init(&button.Button{Caption: text.Text{Text: "B"}})
		bar := rasm.Init(
			&Menubar{Content: []rasm.Widget{a, rasm.Init(&menubutton.Menubutton{Caption: text.Text{Text: "File"}}), b}},
		)
		rasm.Arrange(bar, 0, 0, 400, 40, rd)
		require.InDelta(t, 0.2*rd.LayoutUnit(), b.LayoutRect.Xmin-a.LayoutRect.Xmax, 0.001)
	})

	rd := rasm.NewRenderer()
	ctx, root := coretest.PickerRig(t, rasm.Init(&column.Column{}))
	bar := rasm.Init(&Menubar{})
	root.Add(bar)

	file := rasm.Init(&menubutton.Menubutton{Caption: text.Text{Text: "File"}})
	edit := rasm.Init(&menubutton.Menubutton{Caption: text.Text{Text: "Edit"}})

	right := rasm.Init(&button.Button{Caption: text.Text{Text: "Go"}})

	bar.Add(file)
	bar.Add(edit)
	bar.Add(right)
	ctx.Layout()

	w, h := rasm.Natural(bar, rd)
	p := 0.2 * rd.LayoutUnit()
	fw, _ := rasm.Natural(file, rd)
	ew, _ := rasm.Natural(edit, rd)
	rw, _ := rasm.Natural(right, rd)
	require.InDelta(t, fw+ew+rw+2*p, w, 0.0001)
	require.InDelta(t, rd.LayoutUnit()+2*p, h, 0.0001)

	rasm.Arrange(bar, 0.25, 0.75, 300, h, rd)
	require.InDelta(t, 0.25+p, file.LayoutRect.Xmin, 0.0001)
	require.InDelta(t, 0.25+p+fw, edit.LayoutRect.Xmin, 0.0001)
	require.InDelta(t, 300.25-p-rw, right.LayoutRect.Xmin, 0.0001)
	require.InDelta(t, 0.75+p, file.LayoutRect.Ymin, 0.0001)

	r := coretest.Frame(rd, 300, 30)
	bar.Draw(rd)

	px := coretest.Pixel(r, bar.W/2, bar.H/2)
	require.Equal(
		t,
		colors.RGBA(rasm.DefaultTheme().HeaderBg),
		colors.RGBA([4]uint8{uint8(px >> 16 & 0xff), uint8(px >> 8 & 0xff), uint8(px & 0xff), 255}),
	)
}
