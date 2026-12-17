// SPDX-License-Identifier: GPL-3.0-or-later

package panel

import "github.com/emad-elsaid/bui-go/kit"

// NewTabs creates a Tabs node.
func NewTabs() *Tabs {
	w := &Tabs{}
	kit.InitBase(w, &w.Selection, &w.HoverIndex, &w.ChoiceItems, &w.HorizontalScroll)

	return w
}

// NewEmptySideTabs creates a Sidetabs node.
func NewEmptySideTabs() *Sidetabs {
	w := &Sidetabs{}
	kit.InitBase(w, &w.Selection, &w.HoverIndex, &w.ChoiceItems, &w.VerticalScroll, &w.IconItems)

	return w
}

// emptyPanel creates a Panel node.
func emptyPanel() *Panel {
	w := &Panel{}
	n := kit.InitBase(w, &w.Caption, &w.LeadingIcon, &w.Disclosure)
	body := &Content{}
	kit.InitBase(body, &body.StackLayout)
	body.Padding = kit.IRound(0.4 * float32(kit.Unit())) // Constructor default before a context renderer exists.
	w.Body = body
	n.Add(body)

	return w
}
