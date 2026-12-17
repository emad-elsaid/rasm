// SPDX-License-Identifier: GPL-3.0-or-later

package menus

import (
	"github.com/emad-elsaid/bui-go/kit"
)

// PopoverOpts configures NewPopoverButton.
type PopoverOpts struct {
	kit.Opts
	Icon string
}

// NewPopoverButton opens a panel containing the supplied children.
func NewPopoverButton(text string, o PopoverOpts, children ...kit.Widget) *Popover {
	n := NewPopover()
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
func PopoverBody(popover *Popover) *kit.Column {
	if popover == nil || len(popover.Kids) == 0 {
		return nil
	}

	return kit.As[*kit.Column](popover.Kids[0])
}
