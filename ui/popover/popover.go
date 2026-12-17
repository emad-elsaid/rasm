// Popover and ColorPicker: the upstream popover button and
// Blender's color field (kit/widgets/menus, kit/widgets/colorpicker).
//
// SPDX-License-Identifier: GPL-3.0-or-later

package popover

import (
	"github.com/emad-elsaid/bui-go/kit"
	"github.com/emad-elsaid/bui-go/kit/widgets/colorpicker"
	"github.com/emad-elsaid/bui-go/kit/widgets/menus"
	"github.com/emad-elsaid/bui-go/ui/core"
	"github.com/emad-elsaid/bui-go/ui/widgets"
)

// PopoverOpts is Popover.
type PopoverOpts struct {
	core.Opts
	Icon string
}

// Popover is a button that opens a panel of components: Blender's
// popover. Children go into its body, as upstream's Popover does.
func Popover(text string, o PopoverOpts, children ...*kit.Node) *kit.Node {
	n := menus.NewPopover().BaseWidget()
	o.Apply(n)
	n.SetText(text)
	if o.Icon != "" {
		n.SetIconName(o.Icon)
	}

	body := PopoverBody(n)
	for _, c := range children {
		if c != nil && body != nil {
			body.Add(c)
		}
	}

	return n
}

// PopoverBody is the node that holds a popover's children.
func PopoverBody(popover *kit.Node) *kit.Node {
	if popover == nil || !kit.Is[*menus.Popover](popover) || len(popover.Kids) == 0 {
		return nil
	}

	return popover.Kids[0]
}

// ColorPickerOpts is ColorPicker and ColorSwatch.
type ColorPickerOpts = widgets.SwatchOpts

// ColorPicker is Blender's color field: a swatch whose click opens the
// kit's color picker popup (HSV wheel or square, sliders, hex, alpha and
// eyedropper). It builds the same node as ColorSwatch.
func ColorPicker(label string, value core.Color, o ColorPickerOpts) *kit.Node {
	return widgets.ColorSwatch(label, value, o)
}

// ColorPickerPart is one named part of an open picker popup: "area",
// "strip", "tabs", "slider0".."slider2", "alpha", "hex" or "dropper".
func ColorPickerPart(picker *kit.Node, name string) *kit.Node {
	return colorpicker.PickerPart(picker, name)
}
