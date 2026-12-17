// SPDX-License-Identifier: GPL-3.0-or-later

package panel

import "github.com/emad-elsaid/bui-go/kit"

// NewTabs creates a Tabs node.
func NewTabs() *Tabs {
	w := &Tabs{}
	kit.InitBase(w)

	return w
}

// NewSidetabs creates a Sidetabs node.
func NewSidetabs() *Sidetabs {
	w := &Sidetabs{}
	kit.InitBase(w)

	return w
}

// NewPanel creates a Panel node.
func NewPanel() *Panel {
	w := &Panel{}
	n := kit.InitBase(w)
	body := kit.InitBase(&panelBodyWidget{})
	body.Padding = kit.IRound(0.4 * float32(kit.Unit())) // Constructor default before a context renderer exists.
	n.Body = body
	n.Add(body)
	n.Value = 1 // open

	return w
}
