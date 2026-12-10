// Tests for Popover and ColorPicker.
//
// SPDX-License-Identifier: GPL-3.0-or-later
package popover

import (
	"testing"

	. "github.com/emad-elsaid/bui-go/ui/core"
	. "github.com/emad-elsaid/bui-go/ui/widgets"

	_ "github.com/emad-elsaid/bui-go/builtin"
	"github.com/emad-elsaid/bui-go/kit"
	"github.com/stretchr/testify/require"
)

func bind(root *kit.Node) *kit.Context {
	ctx := kit.NewContext(root)
	Bind(ctx)
	return ctx
}

func TestPopoverAndColorPicker(t *testing.T) {
	label := Label("inside", LabelOpts{})
	pop := Popover("Open", PopoverOpts{Icon: "FILE"}, label)
	require.Equal(t, "popover", pop.Type())
	require.Equal(t, "Open", pop.Text)
	require.Equal(t, kit.IconsLookup("FILE"), pop.Icon)
	body := PopoverBody(pop)
	require.NotNil(t, body)
	require.Len(t, body.Kids, 1)
	require.Same(t, label, body.Kids[0])
	require.Nil(t, PopoverBody(nil))

	root := Column(StackOpts{})
	ctx := bind(root)
	cp := ColorPicker("Color", Color{0.2, 0.4, 0.6, 1}, ColorPickerOpts{})
	root.Add(cp)
	require.Equal(t, "swatch", cp.Type())
	ctx.Configure(300, 200)
	ctx.Press(cp.X+cp.W/2, cp.Y+cp.H/2, 0)
	ctx.Release(cp.X+cp.W/2, cp.Y+cp.H/2, 0)
	require.Equal(t, 1, ctx.PopupCount())
	picker := ctx.Popup(0)
	require.Equal(t, "picker", picker.Type())
	for _, part := range []string{"area", "strip", "tabs", "slider0", "alpha", "hex", "dropper"} {
		require.NotNil(t, ColorPickerPart(picker, part), part)
	}
	require.Nil(t, ColorPickerPart(cp, "area"))
}
