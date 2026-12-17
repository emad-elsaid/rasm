// SPDX-License-Identifier: GPL-3.0-or-later

package menubar

import (
	"testing"

	"github.com/emad-elsaid/bui-go/kit"
	"github.com/emad-elsaid/bui-go/kit/widgets/button"
	"github.com/emad-elsaid/bui-go/kit/widgets/internal/menutest"
	"github.com/emad-elsaid/bui-go/kit/widgets/label"
	"github.com/emad-elsaid/bui-go/kit/widgets/menu"
	"github.com/emad-elsaid/bui-go/kit/widgets/menubutton"
	"github.com/stretchr/testify/require"
)

var testRD = kit.NewRenderer()

type popupFixture struct{ kit.Base }

func (*popupFixture) WidgetInfo() kit.Metadata {
	return kit.Metadata{Name: "test-popup", Flags: kit.ClsPopup}
}

func TestNew(t *testing.T) {
	t.Run("MenubuttonHoverSwitchesOpenMenu", func(t *testing.T) {
		ctx, root := menutest.PickerRig(t)
		bar := New(Opt{})
		root.Add(bar)
		a, b := menubutton.New("", nil, menubutton.Opt{}), menubutton.New("", nil, menubutton.Opt{})
		a.Text, b.Text = "File", "Edit"
		bar.Add(a)
		bar.Add(b)
		a.SetMenuItems([]menu.MenuItem{{Text: "A"}})
		b.SetMenuItems([]menu.MenuItem{{Text: "B"}})
		ctx.Layout()

		// an open popup owned by the first button
		pop := kit.InitBase(&popupFixture{})
		ctx.OpenPopup(pop, a.BaseWidget(), nil)
		require.Equal(t, 1, ctx.PopupCount())

		require.Equal(t, 1, b.PointerMove(&kit.InputEvent{}), "hovering switches the popup")
		require.Equal(t, 1, ctx.PopupCount())
		require.Same(t, b.BaseWidget(), ctx.PopupOwner(0))
		require.Equal(t, "B", menu.MenuRowText(ctx.Popup(0), 0))

		// with no popup open it does nothing
		ctx.ClosePopups()
		require.Zero(t, b.PointerMove(&kit.InputEvent{}))
	})

	t.Run("MenuItemsAndBar", func(t *testing.T) {
		type token struct{ name string }
		ref1, ref2 := &token{"one"}, &token{"two"}
		data1 := map[string]int{"id": 1}
		subClicks, topClicks := 0, 0
		items := []menu.MenuItem{
			{
				Text: "New", Icon: "FILE", Shortcut: "Ctrl N", Checked: new(bool),
				Data: data1, Ref: ref1, OnClick: func() { topClicks++ },
			},
			{Text: "More", Sub: []menu.MenuItem{
				{Text: "Child", Data: "child", Ref: ref2, OnClick: func() { subClicks++ }},
			}},
			menu.MenuSeparator(),
			{Text: "Off", Disabled: true},
		}
		spec := menu.Spec(items)
		require.Len(t, spec, 4)
		require.Equal(t, "New", spec[0].Text)
		require.Equal(t, kit.IconsLookup("FILE"), spec[0].Icon)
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

		mb := menubutton.New("File", items, menubutton.Opt{Icon: "FILE"})
		require.Equal(t, "menubutton", mb.Type())
		require.Equal(t, "File", mb.Text)
		require.Equal(t, kit.IconsLookup("FILE"), mb.Icon)

		right := label.New("right", label.Opt{})
		bar := New(Opt{Right: []kit.Widget{right}}, mb,
			menubutton.New("Edit", nil, menubutton.Opt{}))
		require.Equal(t, "menubar", bar.Type())
		require.Len(t, bar.Kids, 3)
		require.Zero(t, right.Weight)
	})
}

func TestMenubar_Arrange(t *testing.T) {
	ctx, root := menutest.PickerRig(t)
	bar := New(Opt{})
	root.Add(bar)
	file, edit := menubutton.New("", nil, menubutton.Opt{}), menubutton.New("", nil, menubutton.Opt{})
	file.Text, edit.Text = "File", "Edit"
	right := button.New("", button.Opt{})
	right.Text = "Go"
	bar.Add(file)
	bar.Add(edit)
	bar.Add(right)
	ctx.Layout()

	w, h := kit.Natural(bar, testRD)
	p := kit.IRound(0.2 * float32(kit.Unit()))
	fw, _ := kit.Natural(file, testRD)
	ew, _ := kit.Natural(edit, testRD)
	rw, _ := kit.Natural(right, testRD)
	require.Equal(t, fw+ew+rw+2*p, w)
	require.Equal(t, kit.Unit()+2*p, h)

	kit.Arrange(bar, 0, 0, 300, kit.Unit()+2*p, testRD)
	require.Equal(t, p, file.X)
	require.Equal(t, p+fw, edit.X)
	require.Equal(t, 300-p-rw, right.X)
	require.Equal(t, p, file.Y)

	r := menutest.DrawRig(testRD, 300, 30)
	bar.Draw(testRD)
	px := menutest.Pixel(r, bar.W/2, bar.H/2)
	require.Equal(
		t,
		kit.RGBA(kit.ActiveTheme().HeaderBg),
		kit.RGBA([4]uint8{uint8(px >> 16), uint8(px >> 8), uint8(px), 255}),
	)
}
