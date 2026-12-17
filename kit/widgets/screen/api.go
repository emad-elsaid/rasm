// SPDX-License-Identifier: GPL-3.0-or-later

package screen

import "github.com/emad-elsaid/bui-go/kit"

// NewSidebar creates a Sidebar node.
func NewSidebar() *Sidebar {
	w := &Sidebar{}
	kit.InitBase(w, &w.Selection)

	return w
}

// NewEmptyAreaHeader creates a Areaheader node.
func NewEmptyAreaHeader() *Areaheader {
	w := &Areaheader{}
	kit.InitBase(w)

	return w
}
